// Package territory follows who rules, who is believed and who is obeyed in each
// region, and lets people move and settle between them.
package territory

import (
	"slices"

	"github.com/Bondebut/GodSimu/internal/divine"
	"github.com/Bondebut/GodSimu/internal/economy"
	"github.com/Bondebut/GodSimu/internal/figures"
	"github.com/Bondebut/GodSimu/internal/population"
	"github.com/Bondebut/GodSimu/internal/religion"
	"github.com/Bondebut/GodSimu/internal/world"
)

const (
	// Custom is the control a ruler has by habit alone.
	Custom = 100
	// Foreign is how far followers of a god who does not rule would act on it,
	// per thousand of influence.
	Foreign = 600
	// PerStep is the control lost for every border between a town and its god's
	// seat, and PerTown for every town past Light.
	PerStep = 40
	PerTown = 60
	Light   = 3
	// Lead is how much more control another god needs before a region begins to
	// slip away, Loose the control below which it slips by itself, and Rise what
	// a free town asks of a new ruler.
	Lead  = 100
	Loose = 60
	Rise  = 250
	// SlipMonths is how long that has to go on.
	SlipMonths = 24
	// Force is the control soldiers win for their god in a town they hold, with one of
	// them for every PerSoldier people, and Cowed what its ruler loses. Under their
	// eyes the land slips HeldPace times as fast.
	Force      = 500
	PerSoldier = 20
	Cowed      = 400
	HeldPace   = 2

	// ColonyFrom is the size of town that sends out settlers, ColonySize how many
	// go, ColonyChance the chance per thousand each year, and ColonyRest the
	// years before the town does it again.
	ColonyFrom   = 300
	ColonySize   = 40
	ColonyChance = 350
	ColonyRest   = 8
	ColonyWood   = 400 * world.One
	// ColonyDay is late in winter, in time for the first sowing.
	ColonyDay = world.DaysPerYear - world.DaysPerMonth
	// Few is the size below which a young town may be given up, GiveUp the chance per
	// thousand each month that it is while it is starving, sick, freezing or beset by
	// beasts, and GiveUpWinter the same for no more than an ordinary winter.
	Few          = 75
	GiveUp       = 150
	GiveUpWinter = 12
	// Settlers is the chance that whoever leads people out to found a town makes a
	// name as an explorer, per ten thousand.
	Settlers = 5000
	// KeepFree is how many good regions are left for gods yet to come.
	KeepFree = 3
)

// Run does a day's work.
func Run(g *world.Globe) {
	for _, w := range g.Regions {
		if w.Settled() {
			control(g, w)
		}
	}
	if g.Day()%world.DaysPerMonth == 0 {
		for _, w := range g.Regions {
			slip(g, w)
			forsake(g, w)
		}
		reseat(g)
	}
	resettle(g)
	if g.Day()%world.DaysPerYear == ColonyDay {
		colonize(g)
	}
}

// control works out how far each god would be obeyed, and by whom the region is
// really held.
func control(g *world.Globe, w *world.State) {
	grace, siege := &w.Grace, &w.Settlement.Siege
	grace.Holder = 0
	held := w.Settlement.Held()
	if held && !slices.ContainsFunc(grace.Flocks, func(f world.Flock) bool { return f.God == siege.By }) {
		// Nobody there follows them, but they are obeyed all the same.
		grace.Flocks = append(grace.Flocks, world.Flock{God: siege.By})
		slices.SortFunc(grace.Flocks, func(a, b world.Flock) int { return a.God - b.God })
	}
	var most int64
	for i := range grace.Flocks {
		f := &grace.Flocks[i]
		if f.God != w.Ruler {
			f.Control = f.Influence * Foreign / world.One
		} else {
			steps := int64(g.Steps(w.Index, w.God.Seat))
			towns := int64(len(g.Realm(w.Ruler)))
			hold := world.Boons[w.Settlement.Politics.Rule].Hold - w.Settlement.Politics.Unrest/5
			if w.Settlement.Famous(world.Hero) {
				hold += world.HeroHold
			}
			if w.Settlement.Famous(world.Rebel) {
				hold -= world.RebelHold
			}
			if held {
				hold -= Cowed
			}
			f.Control = max(grace.Authority+Custom+hold-steps*PerStep-max(towns-Light, 0)*PerTown, 0)
		}
		if held && f.God == siege.By {
			f.Control += Force * min(siege.Men*PerSoldier*world.One/max(w.Settlement.People.Total(), 1), world.One) / world.One
		}
		if f.Control > most || f.Control == most && f.God == w.Ruler {
			grace.Holder, most = f.God, f.Control
		}
	}
}

// slip lets a region change hands when its ruler has not been obeyed for years.
func slip(g *world.Globe, w *world.State) {
	grace := &w.Grace
	if !w.Settled() {
		if w.Ruler != 0 {
			g.Crown(w, 0)
		}
		return
	}
	mine, theirs := grace.Flock(w.Ruler).Control, grace.Flock(grace.Holder).Control
	rival := grace.Holder != w.Ruler && theirs >= mine+Lead && (w.Ruler != 0 || theirs >= Rise)
	loose := w.Ruler != 0 && mine < Loose
	held := w.Settlement.Held()
	if !rival && !loose || w.Ruler != 0 && (w.Index == w.God.Seat || divine.Sheltered(g, w.God)) || held && divine.Asleep(g, w.Ruler, w.Settlement.Siege.By) {
		grace.Slipping = max(grace.Slipping-1, 0)
		return
	}
	if grace.Slipping++; held {
		grace.Slipping += HeldPace - 1
	}
	if grace.Slipping < SlipMonths {
		return
	}
	from, to := w.Ruler, 0
	if rival {
		to = grace.Holder
	}
	w.Settlement.Religion.Zealous = false
	g.Crown(w, to)
	if to == 0 {
		w.Emit("UPRISING", map[string]int64{"from": int64(from)})
		return
	}
	g.Warm(from, to, -200)
	told := map[string]int64{"from": int64(from), "to": int64(to)}
	if held {
		told["force"] = 1
	}
	w.Emit("LAND_CHANGED_HANDS", told)
}

// forsake lets the last people of a young town that has met with more than it can
// bear pack up and go home. A god's first town holds on whatever comes, and so does
// one under a god's shield.
func forsake(g *world.Globe, w *world.State) {
	s := &w.Settlement
	if !w.Settled() || w.Ruler != 0 && w.God.Seat == w.Index || s.People.Total() >= Few || s.Tier != world.Outpost || g.Day() < w.Grace.ShieldUntil {
		return
	}
	var end world.End
	var chance int64
	try := func(when bool, why world.End, odds int64) {
		if when && odds > chance {
			end, chance = why, odds
		}
	}
	try(w.Season() == world.Winter, world.Frost, GiveUpWinter)
	try(g.Day() < w.Climate.BitterUntil, world.Frost, GiveUp)
	try(w.Wild.Raided > 0 && g.Day()-w.Wild.Raided < world.DaysPerMonth*2, world.Beasts, GiveUp)
	try(s.Hungry, world.Famine, GiveUp)
	try(s.Sick > 0, world.Sickness, GiveUp)
	if chance == 0 || world.NewRand(w.Seed, world.StreamColony, -g.Tick).Intn(1000) >= chance {
		return
	}
	population.Forsake(w, end)
}

// reseat moves a god whose first town has died to the largest one left.
func reseat(g *world.Globe) {
	for _, god := range g.Gods {
		if w := g.Regions[god.Seat]; w.Settled() && w.Ruler == god.ID {
			continue
		}
		var most int64
		for _, w := range g.Realm(god.ID) {
			if n := w.Settlement.People.Total(); n > most {
				god.Seat, most = w.Index, n
			}
		}
	}
}

// resettle finds a new home for families on the road: the best-fed town of their
// own people within reach. The others leave these lands.
func resettle(g *world.Globe) {
	for _, from := range g.Regions {
		road := from.Settlement.Abroad.Leaving
		from.Settlement.Abroad.Leaving = nil
		came := map[int][]world.Family{}
		for _, f := range road {
			if to := haven(g, from, int64(len(f.Members))); to != nil {
				settle(to, []world.Family{f})
				came[to.Index] = append(came[to.Index], f)
			}
		}
		for i, to := range g.Regions {
			var n int64
			for _, f := range came[i] {
				n += int64(len(f.Members))
			}
			if n > 0 {
				to.Emit("FAMILIES_MOVED", map[string]int64{"people": n, "from": int64(from.Index)})
			}
		}
	}
}

func haven(g *world.Globe, from *world.State, people int64) *world.State {
	var best *world.State
	var most int64
	for _, w := range g.Regions {
		s := &w.Settlement
		if w == from || !w.Settled() || s.Race != from.Settlement.Race || s.Hungry || s.Council.Closed ||
			g.Steps(from.Index, w.Index) > 2 || from.Ruler != 0 && w.Ruler != 0 && g.Stance(from.Ruler, w.Ruler) >= world.Enemy ||
			s.People.Total()+people > s.Houses*world.BedsPerHouse {
			continue
		}
		spare := s.Stock[world.Food]/max(s.DailyNeed(), 1) - w.DaysToHarvest()
		if spare > 60 && (best == nil || spare > most) {
			best, most = w, spare
		}
	}
	return best
}

func settle(w *world.State, families []world.Family) int64 {
	for _, f := range families {
		for i := range f.Members {
			religion.Teach(w, f.Members[i].Creed)
		}
	}
	return population.Arrive(w, families)
}

// colonize lets crowded towns send settlers to empty land nearby. Their god rules
// there too.
func colonize(g *world.Globe) {
	free := 0
	for _, w := range g.Regions {
		if g.Free(w) {
			free++
		}
	}
	for _, home := range g.Regions {
		s := &home.Settlement
		if free <= KeepFree || !home.Settled() || home.Ruler == 0 || s.Hungry || s.People.Total() < ColonyFrom || g.Day() < s.Abroad.Colony {
			continue
		}
		to := frontier(g, home.Index)
		if to == nil {
			continue
		}
		food := ColonySize * to.Stores()
		if s.Stock[world.Food] < food+s.DailyNeed()*(home.DaysToHarvest()+30) || s.Stock[world.Wood] < ColonyWood*2 {
			continue
		}
		r := world.NewRand(home.Seed, world.StreamColony, g.Tick)
		if r.Intn(1000) >= ColonyChance {
			continue
		}
		s.Abroad.Colony = g.Day() + ColonyRest*world.DaysPerYear
		found(g, home, to, r)
		free--
	}
}

// frontier is the empty land settlers would go to: next door if there is any, or
// else across the sea.
func frontier(g *world.Globe, from int) *world.State {
	home := &g.Regions[from].Settlement
	for _, i := range g.Neighbours(from) {
		if g.Free(g.Regions[i]) {
			return g.Regions[i]
		}
	}
	// Ships go further than carts.
	if g.Regions[from].Settlement.Has(world.Harbour) == 0 {
		return nil
	}
	var best *world.State
	for i, w := range g.Regions {
		if g.Free(w) && g.Continent(i) != g.Continent(from) && w.Shore() && (best == nil || suits(home, w) > suits(home, best)) {
			best = w
		}
	}
	return best
}

func suits(s *world.Settlement, w *world.State) int { return s.Traits().Suits[w.Zone] }

func found(g *world.Globe, home, to *world.State, r *world.Rand) {
	s := &home.Settlement
	size := map[int64]int64{}
	young := map[int64]bool{}
	for i := range s.People.Persons {
		n := &s.People.Persons[i]
		size[n.Home]++
		if age := s.Traits().HumanAge(n.Age); n.Spouse != 0 && age < 45 {
			young[n.Home] = true
		}
	}
	// Start somewhere in the roll of households and take willing couples.
	homes := s.People.Households
	gone := map[int64]bool{}
	var going int64
	start := r.Intn(int64(len(homes)))
	for i := range homes {
		h := homes[(int64(i)+start)%int64(len(homes))].ID
		if young[h] && going+size[h] <= ColonySize {
			gone[h] = true
			going += size[h]
		}
	}
	population.Leave(home, gone)
	families := s.Abroad.Leaving
	s.Abroad.Leaving = nil

	to.Clear(s.Race)
	to.Settlement.Lore = s.Lore // they take what they know with them
	to.Settlement.Lore.Era = world.Dawn
	g.Crown(to, home.Ruler)
	t := &to.Settlement
	to.Record(g.Day(), t.Name, "SETTLEMENT_FOUNDED", map[string]int64{"population": going, "from": int64(home.Index)})
	settle(to, families)
	figures.Rise(to, world.Explorer, Settlers, func(n *world.Person) bool { return n.Spouse != 0 })
	food, wood := going*to.Stores(), int64(ColonyWood)
	s.Stock[world.Food] -= food
	s.Stock[world.Wood] -= wood
	t.Stock[world.Food], t.Stock[world.Wood] = food, wood
	// The first roofs go up before anything else.
	t.Houses = min((going+world.BedsPerHouse-1)/world.BedsPerHouse, wood/economy.HouseWood)
	t.Stock[world.Wood] -= t.Houses * economy.HouseWood
	to.At(t.X, t.Y).Houses = t.Houses
	g.Tell("COLONY", map[string]int64{"region": int64(to.Index), "from": int64(home.Index), "people": going}, home.Ruler)
}
