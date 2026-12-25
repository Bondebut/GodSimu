// Package council is the village's own government. Every month it weighs up its
// policy, picks the next public building and guides people into jobs. It does
// not order anyone to do a day's work.
package council

import (
	"context"

	"github.com/Bondebut/GodSimu/internal/economy"
	"github.com/Bondebut/GodSimu/internal/world"
)

const (
	// Steady is how attractive the balanced policy always is.
	Steady = 400
	// Margin is how much better another policy must look before the council
	// changes its mind, and MinTerm the days it waits unless people go hungry.
	Margin  = 100
	MinTerm = 90
	// CounselWeight is what the god's counsel adds to a policy at full authority.
	CounselWeight = 700
	// OwnWay is how much whoever governs leans towards the policy they favour.
	OwnWay = 180

	// ProtectBelow and ProtectUntil are the forest cover, in percent, at which
	// the council starts and stops protecting the woods.
	ProtectBelow = 50
	ProtectUntil = 65

	// Movers is the share of the workers who can change jobs in a month, per
	// thousand. A town hall doubles it.
	Movers = 50
)

// workshopShare is the most workers, per thousand, the council wants outside
// food work.
var workshopShare = [world.PolicyCount]int64{world.Balanced: 350, world.FoodFirst: 200, world.Industry: 500, world.TradeFirst: 420, world.Learning: 420}

type System struct{}

func (System) Name() string    { return "council" }
func (System) Interval() int64 { return world.DaysPerMonth * world.TicksPerDay }

func (System) Execute(_ context.Context, w *world.State) error {
	s := &w.Settlement
	if s.Tier == world.Abandoned {
		return nil
	}
	review(w)
	protectWoods(w)
	planProject(w)
	s.Council.Wanted = wanted(w)
	assign(s)
	return nil
}

// Utilities scores each policy by how badly it is needed now.
func Utilities(w *world.State) [world.PolicyCount]int64 {
	s := &w.Settlement
	lasts, wait := w.FoodOutlook()
	secure := world.Ramp(lasts*world.One/max(wait, 1), 800, 1400)
	if wait == 0 {
		secure = world.One
	}
	u := [world.PolicyCount]int64{world.Balanced: Steady, world.FoodFirst: world.One - secure}
	if s.Hungry {
		u[world.FoodFirst] += 300
	}
	if s.People.Total() >= economy.Blueprints[world.Sawmill].People {
		u[world.Industry] = (world.One - s.ToolCover()) * 700 / world.One * secure / world.One * s.Traits().Craft / world.One
		// Workshops are no use without wood to burn in them.
		fuel := s.People.Total() * economy.WinterFuel
		u[world.Industry] = u[world.Industry] * min(s.Stock[world.Wood]*world.One/fuel, world.One) / world.One
	}
	// Trade pays where there are markets to reach, and study where there is a school.
	if s.Has(world.MarketPlace) > 0 {
		earned := (s.Abroad.Earned + s.Abroad.Spent) / max(s.People.Total(), 1)
		u[world.TradeFirst] = (200 + 400*world.Ramp(earned, 0, 2*world.One)/world.One) * secure / world.One
	}
	if s.Has(world.School) > 0 {
		u[world.Learning] = (300 + s.Religion.Tension/5) * secure / world.One
	}
	// The council of elders is there to feed people, and does that anyway.
	if s.Politics.Rule != world.Commons {
		u[world.Boons[s.Politics.Rule].Favours] += OwnWay
	}
	// The god's counsel weighs as much as the faithful have a say.
	if w.Day() < w.Grace.CounselUntil {
		u[w.Grace.Counsel] += w.Grace.Voice(w.Grace.CounselBy, w.Ruler) * CounselWeight / world.One
	}
	return u
}

// review changes the policy when another is clearly better, and records why.
func review(w *world.State) {
	s := &w.Settlement
	c := &s.Council
	if c.Fixed || w.Day()-c.Since < MinTerm && !s.Hungry && w.Tick > 0 {
		return
	}
	u := Utilities(w)
	best := c.Policy
	for p := range u {
		if u[p] > u[best] {
			best = world.Policy(p)
		}
	}
	if best == c.Policy || u[best] < u[c.Policy]+Margin {
		return
	}
	w.Emit("POLICY_CHANGED", map[string]int64{
		"from": int64(c.Policy), "to": int64(best),
		"balanced": u[world.Balanced], "food": u[world.FoodFirst], "industry": u[world.Industry],
		"trade": u[world.TradeFirst], "learning": u[world.Learning],
	})
	c.Policy, c.Since = best, w.Day()
}

// protectWoods also turns settlers away while there is too little to go round.
func protectWoods(w *world.State) {
	s := &w.Settlement
	c := &s.Council
	cover := w.ForestCover()
	lasts, wait := w.FoodOutlook()
	c.Closed = c.Policy == world.FoodFirst && lasts*10 < wait*13 || s.Stock[world.Wood] < s.People.Total()*economy.WinterFuel/3
	switch {
	case !c.Conserve && cover < ProtectBelow && !s.Hungry:
		c.Conserve = true
		w.Emit("WOODS_PROTECTED", map[string]int64{"forest_percent": cover})
	case c.Conserve && (cover >= ProtectUntil || s.Hungry):
		c.Conserve = false
		w.Emit("WOODS_OPENED", map[string]int64{"forest_percent": cover})
	}
}

// planProject picks the public building wanted most. Hungry people start none.
func planProject(w *world.State) {
	s := &w.Settlement
	if s.Project.Started || s.Hungry {
		return
	}
	s.Project = world.Project{}
	// A dream sent by the god comes before anything else, once it can be built.
	if kind := w.Grace.Vision.Kind; kind.Wonder() && len(economy.Lacks(w, kind)) == 0 {
		s.Project.Kind = kind
		return
	}
	best := int64(0)
	for k := range economy.Blueprints {
		kind := world.BuildingKind(k)
		if kind == world.NoBuilding || kind.Wonder() || !possible(w, kind) {
			continue
		}
		if score := urgency(s, kind); score > best {
			best = score
			s.Project.Kind = kind
		}
	}
}

// possible reports whether people know how to put up a building, the goods it is
// made of can be had here, and it would be of use on this land.
func possible(w *world.State, kind world.BuildingKind) bool {
	s := &w.Settlement
	if art := economy.Calls[kind]; art > 0 && !s.Knows(art-1) {
		return false
	}
	switch kind {
	case world.Vineyard, world.SpiceGarden, world.FurLodge:
		if economy.Estates[w.Zone] != kind || s.Has(world.MarketPlace) == 0 {
			return false
		}
	case world.Harbour:
		if s.Has(kind) > 0 || !w.Coast() {
			return false
		}
	case world.Barracks, world.Walls:
		if s.Watch.Threat < world.Menaced {
			return false
		}
	case world.Monument:
		// Something has to lift the stones.
		if s.Has(world.Works)+s.Has(world.Tower) == 0 || !s.Knows(world.Theology) {
			return false
		}
	}
	cost := &economy.Blueprints[kind].Cost
	return (cost[world.Iron] == 0 || s.Has(world.Smelter) > 0) && (cost[world.Planks] == 0 || s.Has(world.Sawmill) > 0) && (cost[world.Stone] == 0 || s.Has(world.Quarry) > 0)
}

// urgency compares the people a building would serve with those it takes to
// justify one. It is zero when there is no call for it.
func urgency(s *world.Settlement, kind world.BuildingKind) int64 {
	want := economy.Blueprints[kind].People
	people := s.People.Total()
	has := s.Has(kind)
	switch kind {
	case world.Granary:
		// One for every 300 people.
		people -= has * 300
		if s.Council.Policy == world.FoodFirst {
			want = want * 3 / 4
		}
	case world.Mine, world.Kiln, world.Smelter, world.Smithy:
		if s.Council.Policy == world.Industry {
			want = want * 3 / 4
		}
		if has > 0 {
			return 0
		}
	case world.Temple:
		if s.People.Believers()*2 < people {
			return 0
		}
		fallthrough
	default:
		if has > 0 {
			return 0
		}
	}
	if people < want {
		return 0
	}
	if kind == world.Barracks || kind == world.Walls {
		people *= int64(s.Watch.Threat) // fear lends a hand
	}
	return people * world.One / want
}
