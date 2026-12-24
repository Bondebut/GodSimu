// Package fate brings what nobody decides: disasters, plagues, finds, strangers at
// the gate and signs in the sky. A year's events are settled on its first day, so that a prophet can see
// them coming.
package fate

import (
	"slices"

	"github.com/Bondebut/GodSimu/internal/population"
	"github.com/Bondebut/GodSimu/internal/religion"
	"github.com/Bondebut/GodSimu/internal/trade"
	"github.com/Bondebut/GodSimu/internal/world"
)

// Yearly chances per thousand.
const (
	// FloodChance is for a river that comes down through full woods. Every
	// percent of them missing adds FloodBare.
	FloodChance  = 30
	FloodBare    = 2
	BlightChance = 35
	FindChance   = 15 // for a vein
	// OwnRuins is the chance to come upon ruins that nobody has been through on a
	// town's own land, and NearRuins on empty land next door. An explorer makes it
	// Seeker times likelier. A town's ruins have to lie for Settling years before
	// anyone thinks of digging there.
	OwnRuins    = 120
	NearRuins   = 25
	Seeker      = 2
	Settling    = 5
	SignChance  = 40 // an eclipse over the whole world
	CometChance = 25
	StormChance = 90 // on the coast
	QuakeChance = 20 // below mountains
	FireChance  = 30
	FireDrought = 90 // added in a drought
	// PlagueChance is for a town of PlaguePeople or more. A harbour lets in more
	// than ships, and so do people without a roof.
	PlagueChance  = 15
	PlagueHarbour = 10
	PlaguePeople  = 150
	BitterChance  = 25 // twice that in the north
	SpringChance  = 6
	RefugeeChance = 30
	// SeenChance is the chance that a town with a temple foresees an event.
	SeenChance = 400
	// CatchChance is the chance that a blight follows a trade road.
	CatchChance = 350

	// Spared is the first years of a town, in which nothing befalls it.
	Spared = 3
	// SignDay is the day of the year an eclipse falls on.
	SignDay = 45
	// CometDay is the same for a comet, and CometPower what it lends every god.
	CometDay   = 200
	CometPower = 80 * world.One
	// BitterDays is how long a bitter winter keeps its grip.
	BitterDays = 70
	// SickDays is the time a plague takes to lose most of its hold, and NursedDays
	// the same where people know medicine. ImmuneYears is how long the town is
	// then safe from the next.
	SickDays    = 45
	NursedDays  = 25
	ImmuneYears = 8
	// SunkChance is the chance that a storm takes a ship on its way to or from
	// the coast it strikes.
	SunkChance = 500
	// BareWoods is the forest cover, in percent, below which people downstream
	// blame whoever rules upstream.
	BareWoods = 50
)

// Run settles a new year's events and lets today's happen.
func Run(g *world.Globe) {
	day := g.Day() % world.DaysPerYear
	if day == 0 && g.Tick > 0 {
		for _, w := range g.Regions {
			foresee(g, w)
		}
	}
	if day == SignDay && world.NewRand(g.Seed, world.StreamFate, -g.Tick).Intn(1000) < SignChance {
		eclipse(g)
	}
	if day == CometDay && world.NewRand(g.Seed, world.StreamFate, -g.Tick).Intn(1000) < CometChance {
		comet(g)
	}
	for _, w := range g.Regions {
		if !w.Settled() {
			w.Fate = nil
			continue
		}
		sicken(g, w)
		due := w.Fate
		w.Fate = nil
		for _, o := range due {
			if o.Day > g.Day() {
				w.Fate = append(w.Fate, o)
			} else {
				befall(g, w, o)
			}
		}
	}
}

// Upstream is the region the river comes from, or the region itself at the edge
// of the world.
func Upstream(g *world.Globe, w *world.State) *world.State {
	if w.Index >= g.Cols {
		return g.Regions[w.Index-g.Cols]
	}
	return w
}

// woods is the forest standing in a whole region, as a percent of what it could
// carry.
func woods(w *world.State) int64 {
	var trees, limit int64
	for i := range w.Tiles {
		if t := &w.Tiles[i]; t.Biome.Wild() {
			trees += t.Trees
			limit += t.TreeCap()
		}
	}
	if limit == 0 {
		return 100
	}
	return trees * 100 / limit
}

func foresee(g *world.Globe, w *world.State) {
	if !w.Settled() {
		return
	}
	s := &w.Settlement
	r := world.NewRand(w.Seed, world.StreamFate, g.Tick)
	bare := 100 - woods(Upstream(g, w))
	chances := [world.OmenCount]int64{
		world.Flood: FloodChance + bare*FloodBare, world.Blight: BlightChance, world.Ruins: digging(g, w),
	}
	if !s.Vein && s.Has(world.Mine) > 0 {
		chances[world.Vein] = FindChance
	}
	if w.Coast() {
		chances[world.Storm] = StormChance
	}
	if peaks(w) {
		chances[world.Quake] = QuakeChance
	}
	chances[world.Wildfire] = FireChance
	if w.Climate.InDrought {
		chances[world.Wildfire] += FireDrought
	}
	if s.People.Total() >= PlaguePeople && g.Day() >= s.Immune {
		chances[world.Plague] = PlagueChance + PlagueHarbour*int64(min(s.Has(world.Harbour), 1)) +
			max(s.People.Total()-s.Houses*world.BedsPerHouse, 0)*50/s.People.Total()
	}
	chances[world.Bitter] = BitterChance
	if w.Zone == world.North {
		chances[world.Bitter] *= 2
	}
	if !s.Spring {
		chances[world.Wellspring] = SpringChance
	}
	chances[world.Refugees] = RefugeeChance
	for k, chance := range chances {
		roll, day, strength, seen := r.Intn(1000), r.Between(20, 80), r.Between(150, 400), r.Intn(1000) < SeenChance
		if roll >= chance || w.Age() < Spared && world.OmenKind(k) != world.Ruins {
			continue
		}
		o := world.Omen{Kind: world.OmenKind(k), Day: g.Day() + day, Strength: strength}
		switch o.Kind {
		case world.Blight:
			o.Day += world.DaysPerSeason // it comes with the summer
			o.Strength += 150
		case world.Wildfire:
			o.Day += world.DaysPerSeason
		case world.Storm:
			o.Day += 2 * world.DaysPerSeason
		case world.Bitter:
			o.Day = g.Day() + 3*world.DaysPerSeason
		case world.Plague:
			o.Strength *= 2
		}
		if prophet := s.People.Person(s.Religion.Leader); seen && prophet != nil && s.Has(world.Temple) > 0 {
			o.Foretold = true
			w.EmitNamed(s.FullName(prophet), "PROPHECY", map[string]int64{"omen": int64(k), "days": o.Day - g.Day()})
		}
		w.Fate = append(w.Fate, o)
	}
}

func befall(g *world.Globe, w *world.State, o world.Omen) {
	s := &w.Settlement
	switch o.Kind {
	case world.Flood:
		flood(g, w, o.Strength)
	case world.Blight:
		if s.Farm.Fields == 0 {
			return
		}
		s.Farm.Growth -= s.Farm.Growth * o.Strength / world.One
		w.Emit("BLIGHT", map[string]int64{"lost_percent": o.Strength / 10})
		spread(g, w, o)
	case world.Vein:
		s.Vein = true
		s.Dug /= 2 // much of it lies near the surface
		w.Emit("VEIN_FOUND", nil)
	case world.Ruins:
		explore(g, w)
	case world.Storm:
		storm(g, w, o.Strength)
	case world.Quake:
		quake(w, o.Strength)
	case world.Wildfire:
		burn(w, o.Strength)
	case world.Plague:
		infect(w, o.Strength)
	case world.Bitter:
		w.Climate.BitterUntil = g.Day() + BitterDays
		w.Emit("BITTER_WINTER", map[string]int64{"days": BitterDays})
	case world.Wellspring:
		s.Spring = true
		w.Emit("WELLSPRING", nil)
	case world.Refugees:
		if s.Hungry || s.Council.Closed {
			return
		}
		r := world.NewRand(w.Seed, world.StreamFate, o.Day)
		w.Emit("REFUGEES", map[string]int64{"people": population.Welcome(w, r, r.Between(3, 7))})
	}
}

// flood takes stores and riverside homes, and leaves good mud behind.
func flood(g *world.Globe, w *world.State, strength int64) {
	s := &w.Settlement
	if w.Day() < w.Grace.ShieldUntil {
		strength /= 2
	}
	lost := s.Stock[world.Food] * strength / world.One
	if s.Has(world.Granary) > 0 {
		lost /= 2
	}
	s.Stock[world.Food] -= lost
	s.Farm.Growth -= s.Farm.Growth * strength / 2 / world.One
	w.Climate.Moisture = min(w.Climate.Moisture+200, world.One)
	limit := 1 + strength/100
	var houses int64
	w.EachInReach(func(i int, t *world.Tile, _ int64) {
		if !t.Biome.Dry() || !riverside(w, i) {
			return
		}
		t.Soil = min(t.Soil+60, t.SoilMax)
		if washed := min(t.Houses, limit-houses); washed > 0 {
			t.Houses -= washed
			s.Houses -= washed
			houses += washed
		}
	})
	up := Upstream(g, w)
	cover := woods(up)
	if cover < BareWoods && up.Ruler != w.Ruler {
		g.Warm(up.Ruler, w.Ruler, -60)
	}
	w.Emit("FLOOD", map[string]int64{"food": lost / world.One, "houses": houses, "upstream": int64(up.Index), "woods_percent": cover})
	rescue(w, houses)
}

func riverside(w *world.State, i int) bool {
	x, y := i%w.Width, i/w.Width
	for tx := x - 2; tx <= x+2; tx++ {
		if w.Inside(tx, y) && w.At(tx, y).Biome == world.Water {
			return true
		}
	}
	return false
}

// spread carries a blight to the towns next door that trade with this one.
func spread(g *world.Globe, w *world.State, o world.Omen) {
	for _, i := range g.Neighbours(w.Index) {
		to := g.Regions[i]
		sick := slices.ContainsFunc(to.Fate, func(o world.Omen) bool { return o.Kind == world.Blight })
		r := world.NewRand(to.Seed, world.StreamFate, g.Tick+int64(w.Index)+1)
		if day := w.DayOfYear() + 10; !sick && day < 170 && trade.Open(g, w, to) && r.Intn(1000) < CatchChance && o.Strength > 200 {
			to.Fate = append(to.Fate, world.Omen{Kind: world.Blight, Day: g.Day() + 10, Strength: o.Strength * 2 / 3})
		}
	}
}

// eclipse makes the faithful look to their gods: those of good name gain by it and
// the others lose.
func eclipse(g *world.Globe) {
	for _, w := range g.Regions {
		for _, f := range w.Grace.Flocks {
			by := int64(80)
			if g.God(f.God).Reputation < 0 {
				by = -80
			}
			religion.Stir(&w.Settlement, f.God, by)
		}
	}
	g.Tell("ECLIPSE", nil)
}

// comet lends every god a little of the power it trails.
func comet(g *world.Globe) {
	for _, god := range g.Gods {
		god.Power = max(god.Power, min(god.Power+CometPower, god.MaxPower()))
	}
	g.Tell("COMET", map[string]int64{"power": CometPower / world.One})
}
