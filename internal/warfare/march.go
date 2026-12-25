package warfare

import (
	"cmp"
	"slices"

	"github.com/Bondebut/GodSimu/internal/divine"
	"github.com/Bondebut/GodSimu/internal/trade"
	"github.com/Bondebut/GodSimu/internal/world"
)

const (
	// TilesPerDay is how far an army gets in a day with all it carries, and ShipTiles
	// how far by sea.
	TilesPerDay = 6
	ShipTiles   = 24
	// Band is the fewest soldiers that set out, Stay the share of them that remain to
	// watch the gate, and Filled the share of those a town wants that it waits for,
	// the last two per thousand.
	Band   = 12
	Stay   = 200
	Filled = 700
	// Ration is what a soldier in the field gets through, a meal at home being One.
	// Packed is the days of food they carry besides those of the way there, and Kept
	// the days that have to stay at home.
	Ration = 1500
	Packed = 40
	Kept   = 45
	// Called is the heart people take from the word of their god. The word costs as
	// much faith as any other counsel and is remembered for as long. MusterDays is how
	// long it takes those who heard it to come together, and RestDays how long they
	// want to be left alone when they come home.
	Called     = 100
	MusterDays = 12
	RestDays   = 20
	// Nearly is how far a siege has to have come for the besiegers not to run home
	// when there is an enemy at their own gate.
	Nearly = 650
)

const (
	NoWay  divine.Refusal = "no_way_there"
	Gone   divine.Refusal = "army_is_out"
	NoArmy divine.Refusal = "no_army"
	Spared divine.Refusal = "left_in_peace"
	Others divine.Refusal = "besieged_by_another"
)

// Why soldiers went home.
const (
	Finished int64 = iota // they had done what they came for
	Recalled
	Over // there was nobody left to fight
	Starved
	Weary
	Beaten
	TooFew
	NeededAtHome
)

// Lack is one reason why a town does not march yet.
type Lack string

const (
	LackSoldiers Lack = "soldiers"
	LackDrill    Lack = "drill" // they have only just been called
	LackRest     Lack = "rest"  // they have only just come home
	LackFood     Lack = "food"
	LackSeason   Lack = "season"
	LackPeace    Lack = "besieged" // there is an army at its own gate, or on its way
	LackWay      Lack = "way"
)

// Way is the days it takes an army of a god from one region to another, and whether
// there is a way at all. Whoever is neither a friend nor an enemy lets no soldiers
// through.
func Way(g *world.Globe, from, to *world.State, god int) (int64, bool) {
	far := g.Apart(from, to) / world.One
	if trade.Overseas(g, from, to) {
		return far/ShipTiles + 1, lands(g, from, to)
	}
	seen := map[int]bool{from.Index: true}
	edge := []int{from.Index}
	for range trade.Farthest {
		var next []int
		for _, i := range edge {
			for _, n := range g.Neighbours(i) {
				if n == to.Index {
					return far/TilesPerDay + 1, true
				}
				if !seen[n] && passes(g, god, g.Regions[n].Ruler) {
					seen[n] = true
					next = append(next, n)
				}
			}
		}
		edge = next
	}
	return far/TilesPerDay + 1, false
}

func passes(g *world.Globe, god, land int) bool {
	return land == 0 || sided(g, god, land) || g.Stance(god, land) >= world.Enemy
}

// sided reports whether two gods stand by each other.
func sided(g *world.Globe, a, b int) bool {
	return a != 0 && b != 0 && (g.Stance(a, b) == world.Ally || g.Bond(a, b) != nil)
}

// lands reports whether ships from one region could put soldiers ashore in another.
func lands(g *world.Globe, from, to *world.State) bool {
	return from.Settlement.Has(world.Harbour) > 0 && to.Shore()
}

// near reports whether an army from one region could ever come to another.
func near(g *world.Globe, from, to *world.State) bool {
	if trade.Overseas(g, from, to) {
		return lands(g, from, to)
	}
	return g.Steps(from.Index, to.Index) <= trade.Farthest
}

// Business reports why soldiers of a god have none in a region, if so: they come
// for a town of someone their god is at war with, or to the help of a friend.
func Business(g *world.Globe, god int, to *world.State) error {
	q := &to.Settlement.Siege
	switch {
	case !to.Settled():
		return divine.NoPeople
	case sided(g, god, to.Ruler):
		if q.By == 0 || q.By == god || g.Stance(god, q.By) != world.War {
			return divine.NoEffect
		}
	case to.Ruler == 0 || g.Stance(god, to.Ruler) != world.War:
		return divine.NotAtWar
	case divine.Sheltered(g, to.God):
		return divine.Newcomer
	case q.By != 0 && q.By != god:
		return Others
	case q.By == 0 && g.Day() < q.Rest:
		return Spared
	}
	return nil
}

// Rouse has a god call on the people of one of their towns to march. They go of
// their own accord once they are ready to.
func Rouse(g *world.Globe, god *world.God, from, to *world.State) error {
	switch {
	case !from.Settled():
		return divine.NoPeople
	case from.Ruler != god.ID:
		return divine.NotRuler
	case from == to:
		return divine.NoEffect
	case g.Army(from.Index) != nil:
		return Gone
	}
	if err := Business(g, god.ID, to); err != nil {
		return err
	}
	if _, ok := Way(g, from, to, god.ID); !ok {
		return NoWay
	}
	if god.Faith < divine.CounselFaith*world.One {
		return divine.NoFaith
	}
	god.Faith -= divine.CounselFaith * world.One
	o := &from.Settlement.Watch
	o.Target, o.By, o.Since, o.Until = to.Index+1, god.ID, g.Day(), g.Day()+divine.CounselDays
	from.Emit("ROUSED", map[string]int64{"to": int64(to.Index), "god": int64(god.ID), "help": truth(sided(g, god.ID, to.Ruler))})
	return nil
}

// Recall takes back the word that would send a town's soldiers out, or bids them
// come home.
func Recall(g *world.Globe, god *world.God, from *world.State) error {
	if from.Ruler != god.ID {
		return divine.NotRuler
	}
	a := g.Army(from.Index)
	switch {
	case from.Settlement.Watch.Target != 0:
		forget(from)
	case a != nil && !a.Back:
		turn(g, a, Recalled)
	default:
		return NoArmy
	}
	return nil
}

func forget(w *world.State) {
	w.Settlement.Watch = world.Watch{Threat: w.Settlement.Watch.Threat, Tired: w.Settlement.Watch.Tired}
}

// Lacks lists what still keeps the soldiers of a town from marching to another.
func Lacks(g *world.Globe, from, to *world.State) []Lack {
	var out []Lack
	s := &from.Settlement
	days, open := Way(g, from, to, from.Ruler)
	atHome := s.Soldiers()
	men := Marching(atHome)
	if men < Band || atHome*world.One < (s.Muster()-s.People.Out)*Filled {
		out = append(out, LackSoldiers)
	}
	if o := &s.Watch; o.Target != 0 && g.Day() < o.Since+MusterDays {
		out = append(out, LackDrill)
	}
	if g.Day() < s.Watch.Tired {
		out = append(out, LackRest)
	}
	if s.Hungry || s.Stock[world.Food]-s.DailyNeed()*Kept < men*Ration*(days+Packed) {
		out = append(out, LackFood)
	}
	// Nobody begins a war in winter, but they would not leave a friend alone then.
	if from.Season() == world.Winter && !sided(g, from.Ruler, to.Ruler) {
		out = append(out, LackSeason)
	}
	if s.Siege.By != 0 || Coming(g, from) != nil {
		out = append(out, LackPeace)
	}
	if !open {
		out = append(out, LackWay)
	}
	return out
}

// Coming finds an army that is on its way to a town and means it no good, or nil.
func Coming(g *world.Globe, w *world.State) *world.Army {
	for i := range g.Armies {
		if a := &g.Armies[i]; a.To == w.Index && !a.Camped && !a.Back && !sided(g, a.God, w.Ruler) {
			return a
		}
	}
	return nil
}

// march sends the soldiers of a town on their way. Those who have served longest
// go, and a hero does not stay behind.
func march(g *world.Globe, from, to *world.State, heart int64) {
	s := &from.Settlement
	p := &s.People
	if hero := p.Person(s.Figures[world.Hero].Person); hero != nil && hero.Army == 0 && hero.Job != world.Soldier && s.Fit(hero) {
		hero.Job, hero.Skill = world.Soldier, 0
	}
	var going []*world.Person
	for i := range p.Persons {
		if n := &p.Persons[i]; n.Garrison() {
			going = append(going, n)
		}
	}
	rank := func(n *world.Person) int64 {
		if n.ID == s.Figures[world.Hero].Person {
			return world.MaxSkill + 1
		}
		return n.Skill
	}
	slices.SortStableFunc(going, func(a, b *world.Person) int { return cmp.Compare(rank(b), rank(a)) })
	going = going[:Marching(int64(len(going)))]
	if len(going) == 0 {
		return
	}
	men := int64(len(going))
	days, _ := Way(g, from, to, from.Ruler)
	g.NextArmy++
	a := world.Army{
		ID: g.NextArmy, God: from.Ruler, Home: from.Index, To: to.Index, Set: men, Men: men, Captain: going[0].ID,
		Weapons: min(s.Stock[world.Weapons], men*world.One), Food: min(men*Ration*(days+Packed), s.Stock[world.Food]),
		Morale: min(Spirit(from)+heart, world.One), Left: g.Day(), Due: g.Day() + days,
	}
	s.Stock[world.Weapons] -= a.Weapons
	s.Stock[world.Food] -= a.Food
	for _, n := range going {
		n.Army = a.ID
	}
	p.Out += men
	forget(from)
	from.EmitNamed(s.FullName(going[0]), "ARMY_LEFT", map[string]int64{
		"to": int64(to.Index), "men": men, "god": int64(a.God), "help": truth(sided(g, a.God, to.Ruler)),
	})
	g.Armies = append(g.Armies, a)
}

// Helps reports whether an army goes where it does to help.
func Helps(g *world.Globe, a *world.Army) bool { return sided(g, a.God, g.Regions[a.To].Ruler) }

// turn sends an army home from wherever it is.
func turn(g *world.Globe, a *world.Army, why int64) {
	if a.Back {
		return
	}
	day := g.Day()
	camped := a.Camped
	if camped {
		days, _ := Way(g, g.Regions[a.To], g.Regions[a.Home], a.God)
		a.Left, a.Due = day, day+days
	} else {
		// As far back as they have come.
		done := day - a.Left
		a.Left, a.Due = day-(a.Due-a.Left-done), day+done
	}
	a.Back, a.Camped = true, false
	if camped {
		depart(g, a, why)
	}
}

// depart ends a siege or lets go of a town once the last who came for it have left.
func depart(g *world.Globe, a *world.Army, why int64) {
	w := g.Regions[a.To]
	if w.Settlement.Siege.By == a.God && len(camped(g, w)) == 0 {
		release(g, w, a.Home, why)
	}
}

func release(g *world.Globe, w *world.State, from int, why int64) {
	q := &w.Settlement.Siege
	kind, rest := "SIEGE_LIFTED", int64(Breather)
	if q.Fallen != 0 {
		kind, rest = "TOWN_FREED", Spent
	}
	told := map[string]int64{"by": int64(q.By), "from": int64(from), "why": why, "days": g.Day() - q.Since}
	*q = world.Siege{Rest: g.Day() + rest}
	if w.Settled() && why != Finished {
		w.Emit(kind, told)
	}
}

// home lets those who are left put down their packs and share out what they
// brought.
func home(g *world.Globe, a *world.Army) {
	w := g.Regions[a.Home]
	s := &w.Settlement
	name := ""
	for i := range s.People.Persons {
		if n := &s.People.Persons[i]; a.Has(n) {
			n.Army = 0
			if n.ID == a.Captain {
				name = s.FullName(n)
			}
		}
	}
	s.People.Out -= a.Men
	s.Watch.Tired = g.Day() + RestDays
	s.Stock[world.Weapons] += a.Weapons
	s.Stock[world.Food] += a.Food
	for good, n := range a.Loot {
		s.Stock[good] += n
	}
	s.Market.Treasury += a.Coins
	s.Market.CoinsIn += a.Coins
	w.EmitNamed(name, "ARMY_HOME", map[string]int64{
		"men": a.Men, "lost": a.Set - a.Men, "from": int64(a.To), "coins": a.Coins / world.One, "food": a.Loot[world.Food] / world.One,
	})
	*a = world.Army{Home: a.Home, To: a.To} // nobody is left in it
}
