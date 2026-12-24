package warfare

import (
	"slices"

	"github.com/Bondebut/GodSimu/internal/world"
)

const (
	// Tires is the heart that a day away from home costs, WinterTires what a day in
	// winter costs besides, and Famished what one without food does, per thousand.
	Tires       = 2
	WinterTires = 2
	Famished    = 40
	// Settled is the heart of soldiers who hold a town, which they come to over a
	// month or so.
	Settled = 550
	// SupplyDays is how often carts leave for an army, and Toll the share of a load
	// that is eaten on the way for every border, per thousand.
	SupplyDays = 10
	Toll       = 200
	// RescueDays is how often a realm looks to its towns in trouble, and Hope how much
	// of a match an army has to be for those it is sent against, per thousand.
	RescueDays = 5
	Hope       = 850
)

// Run lets a day of war pass.
func Run(g *world.Globe) {
	watch(g)
	for i := range g.Armies {
		campaign(g, &g.Armies[i])
	}
	for _, w := range g.Regions {
		if camp := camped(g, w); len(camp) > 0 {
			press(g, w, camp)
		}
	}
	g.Armies = slices.DeleteFunc(g.Armies, func(a world.Army) bool {
		if a.Men > 0 {
			return false
		}
		if w := g.Regions[a.Home]; a.Set > 0 && w.Settled() {
			w.Emit("ARMY_LOST", map[string]int64{"from": int64(a.To), "men": a.Set})
		}
		return true
	})
	for _, w := range g.Regions {
		if w.Settlement.Siege.By != 0 && len(camped(g, w)) == 0 {
			release(g, w, w.Index, TooFew)
		}
		if to := w.Settlement.Watch.Target; to != 0 && len(Lacks(g, w, g.Regions[to-1])) == 0 {
			march(g, w, g.Regions[to-1], Called)
		}
	}
	if g.Day()%RescueDays == 0 {
		rescue(g)
	}
}

// watch looks out for enemies within reach of every town, and lets go of calls that
// have lost their point.
func watch(g *world.Globe) {
	hostile := slices.ContainsFunc(g.Ties, func(t world.Tie) bool { return t.Stance >= world.Rival })
	for _, w := range g.Regions {
		o := &w.Settlement.Watch
		o.Threat = world.Quiet
		if !hostile || !w.Settled() || w.Ruler == 0 {
			forget(w)
			continue
		}
		for _, foe := range g.Regions {
			if !foe.Settled() || foe.Ruler == 0 || foe.Ruler == w.Ruler {
				continue
			}
			// In the order of the stances: a rival, an enemy, one at war.
			if fear := world.Threat(g.Stance(w.Ruler, foe.Ruler) - world.Rival + 1); fear > o.Threat && near(g, foe, w) {
				o.Threat = fear
			}
		}
		if o.Target == 0 {
			continue
		}
		if to := g.Regions[o.Target-1]; w.Ruler != o.By || Business(g, o.By, to) != nil {
			forget(w)
		} else if g.Day() >= o.Until {
			w.Emit("CALL_FADED", map[string]int64{"to": int64(to.Index), "god": int64(o.By)})
			forget(w)
		}
	}
}

// campaign is a day in the life of an army.
func campaign(g *world.Globe, a *world.Army) {
	from, to := g.Regions[a.Home], g.Regions[a.To]
	s := &from.Settlement
	a.Men = 0
	for i := range s.People.Persons {
		if a.Has(&s.People.Persons[i]) {
			a.Men++
		}
	}
	if a.Men == 0 {
		return
	}
	if s.People.Person(a.Captain) == nil {
		a.Captain = leader(s, a.Has).ID
	}
	if a.Back {
		feed(g, a)
		if g.Day() >= a.Due {
			if camp := camped(g, from); from.Settlement.Besieged() && len(camp) > 0 && !battle(g, from, camp, a) {
				for _, foe := range camp {
					turn(g, foe, Beaten)
				}
			}
			home(g, a)
		}
		return
	}
	if a.Camped && to.Ruler == a.God {
		turn(g, a, Finished) // the land is theirs
		return
	}
	if from.Ruler != a.God || Business(g, a.God, to) != nil {
		turn(g, a, Over)
		return
	}
	if s.Besieged() && !(a.Camped && to.Settlement.Siege.Worn >= Nearly) {
		turn(g, a, NeededAtHome)
		return
	}
	holding := a.Camped && to.Settlement.Held()
	if !feed(g, a) {
		a.Morale -= Famished
	}
	switch {
	case holding:
		a.Morale += (Settled - a.Morale) / 30
	case g.Regions[a.To].Season() == world.Winter:
		a.Morale -= Tires + WinterTires
	default:
		a.Morale -= Tires
	}
	a.Morale = max(a.Morale, 0)
	switch {
	case a.Morale < Broken && a.Food == 0 && !holding:
		turn(g, a, Starved)
	case a.Morale < Broken:
		turn(g, a, Weary)
	case !a.Camped && g.Day() >= a.Due:
		arrive(g, a)
	case a.Camped && !holding && (g.Day()-a.Due)%SupplyDays == 0:
		supply(g, a)
	}
}

// feed gives an army its food for a day, and reports whether there was enough.
func feed(g *world.Globe, a *world.Army) bool {
	need := a.Men * Ration
	if to := g.Regions[a.To]; a.Camped {
		switch s := &to.Settlement; {
		case s.Held():
			had := min(need, s.Stock[world.Food])
			s.Stock[world.Food] -= had
			need -= had
		case to.Season() == world.Summer || to.Season() == world.Autumn:
			need /= 2 // the rest grows all around them
		}
	}
	had := min(need, a.Food)
	a.Food -= had
	return had == need
}

// supply sends food and weapons after an army for as long as its town has some to
// spare and the way is open.
func supply(g *world.Globe, a *world.Army) {
	from, to := g.Regions[a.Home], g.Regions[a.To]
	s := &from.Settlement
	if _, open := Way(g, from, to, a.God); !open || s.Hungry || s.Siege.By != 0 {
		return
	}
	cost := world.One + int64(g.Steps(from.Index, to.Index))*Toll
	food := min(a.Men*Ration*Packed-a.Food, (s.Stock[world.Food]-s.DailyNeed()*Kept)*world.One/cost)
	if food > 0 {
		s.Stock[world.Food] -= food * cost / world.One
		a.Food += food
	}
	if arms := min(a.Men*world.One-a.Weapons, s.Stock[world.Weapons]); arms > 0 {
		s.Stock[world.Weapons] -= arms
		a.Weapons += arms
	}
}

// rescue has the towns of a realm come to each other's help without being told to.
// The strongest that is free goes, if there is any hope in it.
func rescue(g *world.Globe) {
	for _, w := range g.Regions {
		s := &w.Settlement
		if s.Siege.By == 0 || !w.Settled() || w.Ruler == 0 {
			continue
		}
		if slices.ContainsFunc(g.Armies, func(a world.Army) bool { return !a.Back && a.To == w.Index && sided(g, a.God, w.Ruler) }) {
			continue
		}
		foe := might(g, camped(g, w))
		if s.Besieged() {
			own := Guard(w)
			foe -= own.Might()
		}
		var best *world.State
		var most int64
		for _, h := range g.Realm(w.Ruler) {
			if h == w || h.Settlement.Watch.Target != 0 || g.Army(h.Index) != nil || len(Lacks(g, h, w)) > 0 {
				continue
			}
			out := Guard(h)
			out.Men = Marching(out.Men)
			if n := out.Might(); n > most {
				best, most = h, n
			}
		}
		if best != nil && most*world.One >= foe*Hope {
			march(g, best, w, 0)
		}
	}
}
