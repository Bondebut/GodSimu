package warfare

import (
	"cmp"
	"slices"

	"github.com/Bondebut/GodSimu/internal/divine"
	"github.com/Bondebut/GodSimu/internal/figures"
	"github.com/Bondebut/GodSimu/internal/population"
	"github.com/Bondebut/GodSimu/internal/religion"
	"github.com/Bondebut/GodSimu/internal/trade"
	"github.com/Bondebut/GodSimu/internal/world"
)

const (
	// Pace is how far a day wears down a town whose besiegers are its match, Mend what
	// the defenders repair in one and Overwhelming the most that greater numbers
	// count for, all per thousand. Even sides take over two months about it, and nobody
	// is done in less than four weeks.
	Pace         = 22
	Mend         = 8
	Overwhelming = 2000
	// Shielded is what is left of a day's gain under the shield of a god, per thousand.
	Shielded = 600
	// Skirmish is the soldiers lost each day of a siege on either side, per ten
	// thousand, when the other is its match, and Stray the same for the people in the
	// town.
	Skirmish = 12
	Stray    = 1
	// SallyDays is how often those inside think of coming out, and Sally how much
	// stronger they have to be in the open to do it, per thousand.
	SallyDays = 10
	Sally     = 1250

	// CampTiles is how far from the middle of the town the besiegers pitch their tents.
	CampTiles = 8

	// Breather is the days a town is left alone after a siege that failed, and Spent
	// after one that did not: there is nothing to come back for.
	Breather = 90
	Spent    = 2 * world.DaysPerYear

	// What soldiers take from a town that falls, per thousand of what there is, as far
	// as they can carry it: Load is what one of them can, in rations of food. The last
	// Untouched days of food are left alone.
	SackedCoins = 250
	SackedFood  = 200
	SackedGoods = 150
	Load        = 40 * world.One
	Untouched   = 60
	// CutDown is how many of the people die when a town falls, per ten thousand, and
	// Shaken the faith that is lost in the god who did not prevent it.
	CutDown = 120
	Shaken  = 80
	// Infamy is what sacking a town costs the name of the god who began the war.
	Infamy = 60

	// Grip is the soldiers it takes to hold a town, per thousand of its people.
	Grip = 25
)

// camped lists the armies that lie before a town or inside it and mean it no good.
func camped(g *world.Globe, w *world.State) []*world.Army {
	var out []*world.Army
	for i := range g.Armies {
		if a := &g.Armies[i]; a.Camped && a.To == w.Index && a.Men > 0 && a.God == w.Settlement.Siege.By {
			out = append(out, a)
		}
	}
	return out
}

func heads(armies []*world.Army) int64 {
	var n int64
	for _, a := range armies {
		n += a.Men
	}
	return n
}

func might(g *world.Globe, armies []*world.Army) int64 {
	var n int64
	for _, a := range armies {
		h := Of(g, a)
		n += h.Might()
	}
	return n
}

// arrive has an army pitch camp, or fall on those who did so before it.
func arrive(g *world.Globe, a *world.Army) {
	w := g.Regions[a.To]
	q := &w.Settlement.Siege
	if sided(g, a.God, w.Ruler) {
		if camp := camped(g, w); len(camp) > 0 {
			if battle(g, w, camp, a) {
				turn(g, a, Beaten)
				return
			}
			for _, foe := range camp {
				turn(g, foe, Beaten)
			}
		}
		turn(g, a, Finished)
		return
	}
	a.Camped = true
	if q.By == 0 {
		*q = world.Siege{By: a.God, Men: a.Men, Since: g.Day(), Tile: pitch(g, w, g.Regions[a.Home])}
		w.Emit("SIEGE_BEGAN", map[string]int64{"by": int64(a.God), "from": int64(a.Home), "men": a.Men})
		alarm(&w.Settlement)
	}
}

// alarm has people take up arms as soon as an enemy is before the town, those first
// who know their trade the least. The council would take until the end of the month.
func alarm(s *world.Settlement) {
	short := s.Muster() - s.People.Out - s.Soldiers()
	var able []*world.Person
	for i := range s.People.Persons {
		if n := &s.People.Persons[i]; n.Army == 0 && n.Job != world.Soldier && s.Fit(n) {
			able = append(able, n)
		}
	}
	slices.SortStableFunc(able, func(a, b *world.Person) int { return cmp.Compare(a.Skill, b.Skill) })
	for _, n := range able[:world.Clamp(short, 0, int64(len(able)))] {
		n.Job, n.Skill = world.Soldier, 0
	}
}

// pitch finds a place for the tents: open ground on the side they came from, out of
// reach of the walls.
func pitch(g *world.Globe, w, from *world.State) int {
	s := &w.Settlement
	dx := (from.Index%g.Cols-w.Index%g.Cols)*world.MapSize + from.Settlement.X - s.X
	dy := (from.Index/g.Cols-w.Index/g.Cols)*world.MapSize + from.Settlement.Y - s.Y
	far := max(world.Distance(0, 0, dx, dy)/world.One, 1)
	x, y := s.X+int(int64(dx)*CampTiles/far), s.Y+int(int64(dy)*CampTiles/far)
	best, least := s.Y*w.Width+s.X, int64(1<<62)
	w.EachInReach(func(i int, t *world.Tile, dist int64) {
		if dist < RingFrom*2 || t.Built() || t.Biome == world.Mountain || t.Biome == world.Water || t.Biome == world.Sea {
			return
		}
		if d := world.Distance(i%w.Width, i/w.Width, x, y); d < least {
			best, least = i, d
		}
	})
	return best
}

// press lets a day pass before the walls, or inside them.
func press(g *world.Globe, w *world.State, camp []*world.Army) {
	q := &w.Settlement.Siege
	q.Men = heads(camp)
	if q.Fallen != 0 {
		hold(g, w, camp)
		return
	}
	inside := Defence(w)
	push := Push(g, w)
	if days := g.Day() - q.Since; days > 0 && days%SallyDays == 0 {
		if out := Guard(w); out.Men > 0 && out.Might()*world.One >= might(g, camp)*Sally && !battle(g, w, camp, nil) {
			for _, a := range camp {
				turn(g, a, Beaten)
			}
			return
		}
	}
	q.Worn = world.Clamp(q.Worn+Gain(g, w, push), 0, world.One)

	r := world.NewRand(w.Seed, world.StreamWar, w.Tick)
	back := min(world.One*world.One/max(push, 1), 2*world.One)
	for _, a := range camp {
		a.Men -= population.Slay(g.Regions[a.Home], r, a.Has, share(r, a.Men, Skirmish*back/world.One, 10_000))
		if push > world.One*5/4 {
			a.Morale = min(a.Morale+1, world.One) // they can see the end of it
		}
	}
	population.Slay(w, r, (*world.Person).Garrison, share(r, inside.Men, Skirmish*push/world.One, 10_000))
	population.Slay(w, r, func(n *world.Person) bool { return n.Army == 0 && n.Job != world.Soldier }, share(r, w.Settlement.People.Total(), Stray*push/world.One, 10_000))
	if q.Worn >= world.One {
		storm(g, w, camp, r)
	}
}

// Push is how the besiegers of a town measure up to those inside, One being a
// match.
func Push(g *world.Globe, w *world.State) int64 {
	inside := Defence(w)
	return min(might(g, camped(g, w))*world.One/max(inside.Might(), 1), Overwhelming)
}

// Gain is how much closer a day like today brings a town to its fall. A shield puts
// that off, and so does it for people whose god is far away.
func Gain(g *world.Globe, w *world.State, push int64) int64 {
	n := push*Pace/world.One - Mend
	if n <= 0 {
		return n
	}
	if w.Day() < w.Grace.ShieldUntil {
		n = n * Shielded / world.One
	}
	if divine.Asleep(g, w.Ruler, w.Settlement.Siege.By) {
		n /= 2
	}
	return n
}

// share is a part of something that is too small to come out even: the rest of it is
// a matter of chance.
func share(r *world.Rand, n, part, of int64) int64 {
	whole := n * part
	out := whole / of
	if r.Intn(of) < whole%of {
		out++
	}
	return out
}

// storm lets the besiegers in. They take what they can carry. Then they stay, unless
// this is where the story of the town's god began, or that god is far away: such a
// town can be robbed but not taken.
func storm(g *world.Globe, w *world.State, camp []*world.Army, r *world.Rand) {
	s := &w.Settlement
	q := &s.Siege
	by, from := q.By, camp[0].Home
	asleep := divine.Asleep(g, w.Ruler, by)
	mild := int64(1)
	if asleep {
		mild = 2
	}
	var coins, food int64
	for _, a := range camp {
		// The first take the most, for there is less left for those behind them.
		c := s.Market.Treasury * SackedCoins / world.One / mild * a.Men / max(q.Men, 1)
		s.Market.Treasury -= c
		s.Market.CoinsOut += c
		a.Coins += c
		coins += c
		room := a.Men * Load
		take := func(good world.Good, most int64) {
			n := max(min(most, room/trade.Weight[good]), 0)
			s.Stock[good] -= n
			a.Loot[good] += n
			room -= n * trade.Weight[good]
		}
		arms := min(s.Stock[world.Weapons], a.Men*world.One)
		s.Stock[world.Weapons] -= arms
		a.Weapons += arms
		for _, good := range [...]world.Good{world.Tools, world.Spice, world.Furs, world.Wine, world.Iron} {
			take(good, s.Stock[good]*SackedGoods/world.One/mild)
		}
		before := a.Loot[world.Food]
		take(world.Food, (s.Stock[world.Food]-s.DailyNeed()*Untouched)*SackedFood/world.One/mild)
		food += a.Loot[world.Food] - before
		a.Morale = min(a.Morale+200, world.One)
	}
	dead := population.Slay(w, r, func(n *world.Person) bool { return n.Army == 0 }, share(r, s.People.Total(), CutDown/mild, 10_000))
	// The town lays down its arms.
	for i := range s.People.Persons {
		if n := &s.People.Persons[i]; n.Garrison() {
			n.Job, n.Skill = world.NoJob, 0
		}
	}
	for i := range s.Buildings {
		if b := &s.Buildings[i]; b.Kind == world.Walls {
			b.Condition = max(b.Condition/2, 1)
		}
	}
	religion.Stir(s, w.Ruler, -Shaken)
	s.Religion.Dread = min(s.Religion.Dread+200, world.One)
	forget(w)
	if g.Tie(by, w.Ruler).Aggressor == by {
		g.God(by).Shame(Infamy)
	}
	g.Warm(by, w.Ruler, -100)

	stay := w.Index != w.God.Seat && !asleep
	q.Fallen = g.Day() + 1
	w.Emit("TOWN_TAKEN", map[string]int64{
		"by": int64(by), "from": int64(from), "men": q.Men, "coins": coins / world.One, "food": food / world.One,
		"dead": dead, "held": truth(stay), "days": g.Day() - q.Since,
	})
	for _, a := range camp {
		at := g.Regions[a.Home]
		religion.Stir(&at.Settlement, by, Shaken/2)
		figures.Rise(at, world.Hero, Glory, a.Has)
		if !stay {
			turn(g, a, Finished)
		}
	}
}

func truth(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

// hold is a day in a town that has fallen. The soldiers live off it for as long as
// there are enough of them.
func hold(g *world.Globe, w *world.State, camp []*world.Army) {
	s := &w.Settlement
	if s.Siege.Men*world.One < s.People.Total()*Grip {
		for _, a := range camp {
			turn(g, a, TooFew)
		}
	}
}
