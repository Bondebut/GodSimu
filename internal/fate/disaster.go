package fate

import (
	"slices"

	"github.com/Bondebut/GodSimu/internal/learning"
	"github.com/Bondebut/GodSimu/internal/trade"
	"github.com/Bondebut/GodSimu/internal/world"
)

// guarded is the strength left of a blow under a god's shield.
func guarded(w *world.State, strength int64) int64 {
	if w.Day() < w.Grace.ShieldUntil {
		return strength / 2
	}
	return strength
}

// wreck takes down up to so many of the houses on the tiles a test picks out, and
// returns how many fell.
func wreck(w *world.State, most int64, hit func(i int, t *world.Tile) bool) int64 {
	var fell int64
	w.EachInReach(func(i int, t *world.Tile, _ int64) {
		if n := min(t.Houses, most-fell); n > 0 && hit(i, t) {
			t.Houses -= n
			fell += n
		}
	})
	w.Settlement.Houses -= fell
	return fell
}

// within reports whether a kind of land lies within so many tiles.
func within(w *world.State, i, n int, kind world.Biome) bool {
	x, y := i%w.Width, i/w.Width
	for ty := y - n; ty <= y+n; ty++ {
		for tx := x - n; tx <= x+n; tx++ {
			if w.Inside(tx, ty) && w.At(tx, ty).Biome == kind {
				return true
			}
		}
	}
	return false
}

// peaks reports whether there are mountains around the town.
func peaks(w *world.State) bool {
	n := 0
	w.EachInReach(func(_ int, t *world.Tile, _ int64) {
		if t.Biome == world.Mountain {
			n++
		}
	})
	return n >= 12
}

// storm batters the harbour and the homes by the sea, and takes ships on their way.
func storm(g *world.Globe, w *world.State, strength int64) {
	s := &w.Settlement
	strength = guarded(w, strength)
	for i := range s.Buildings {
		if b := &s.Buildings[i]; b.Kind == world.Harbour {
			b.Condition = max(b.Condition-strength*2, 0)
		}
	}
	houses := wreck(w, 1+strength/80, func(i int, _ *world.Tile) bool { return within(w, i, 3, world.Sea) })
	r := world.NewRand(w.Seed, world.StreamFate, g.Tick+1)
	ships := 0
	lit := func(i int) bool { return g.Regions[i].Settlement.Has(world.Lighthouse) > 0 }
	g.Caravans = slices.DeleteFunc(g.Caravans, func(c world.Caravan) bool {
		sunk := (c.From == w.Index || c.To == w.Index) && trade.Overseas(g, g.Regions[c.From], g.Regions[c.To]) &&
			!lit(c.From) && !lit(c.To) && r.Intn(1000) < SunkChance
		if sunk {
			ships++
		}
		return sunk
	})
	w.Emit("STORM", map[string]int64{"houses": houses, "ships": int64(ships)})
}

// quake brings down houses and cracks every building. Sometimes the broken rock
// gives up ore that was too deep to reach.
func quake(w *world.State, strength int64) {
	s := &w.Settlement
	strength = guarded(w, strength)
	if s.Knows(world.Masonry) {
		strength = strength * 2 / 3
	}
	for i := range s.Buildings {
		s.Buildings[i].Condition = max(s.Buildings[i].Condition-strength, 0)
	}
	houses := wreck(w, s.Houses*strength/4/world.One, func(int, *world.Tile) bool { return true })
	s.Dug -= s.Dug / 4
	w.Emit("QUAKE", map[string]int64{"houses": houses, "buildings": int64(len(s.Buildings))})
}

// burn sets fire to the woods. The ash does the soil good. The fire goes further
// when the land is dry.
func burn(w *world.State, strength int64) {
	s := &w.Settlement
	strength = guarded(w, strength)
	r := world.NewRand(w.Seed, world.StreamFate, w.Tick+2)
	start, n := -1, int64(0)
	w.EachInReach(func(i int, t *world.Tile, _ int64) {
		if t.Biome == world.Forest && t.Trees > t.TreeCap()/3 {
			if n++; r.Intn(n) == 0 {
				start = i
			}
		}
	})
	if start < 0 {
		return
	}
	radius := (1 + strength/100) * world.One
	if w.Climate.InDrought || w.Climate.Moisture < 350 {
		radius += 2 * world.One
	}
	near := func(i int) bool {
		return world.Distance(start%w.Width, start/w.Width, i%w.Width, i/w.Width) <= radius
	}
	var wood, fields int64
	w.EachInReach(func(i int, t *world.Tile, _ int64) {
		if !near(i) {
			return
		}
		wood += t.Trees
		t.Trees = 0
		if t.Field {
			fields++
		} else {
			t.Soil = min(t.Soil+50, t.SoilMax)
		}
	})
	if s.Farm.Fields > 0 {
		s.Farm.Growth -= s.Farm.Growth * min(fields, s.Farm.Fields) / s.Farm.Fields
	}
	houses := wreck(w, 1+strength/50, func(i int, _ *world.Tile) bool { return near(i) })
	w.Emit("WILDFIRE", map[string]int64{"wood": wood / world.One, "fields": fields, "houses": houses, "tile": int64(start)})
}

// infect starts a plague in a town that can catch one.
func infect(w *world.State, strength int64) {
	s := &w.Settlement
	if s.Sick > 0 || w.Day() < s.Immune {
		return
	}
	s.Sick, s.Taken = guarded(w, strength), 0
	w.Emit("PLAGUE", map[string]int64{"strength": s.Sick / 10})
}

// sicken lets a plague run its course, and once a month follow the trade roads.
func sicken(g *world.Globe, w *world.State) {
	s := &w.Settlement
	if s.Sick == 0 {
		return
	}
	days := int64(SickDays)
	if s.Knows(world.Medicine) {
		days = NursedDays
	}
	s.Sick = max(s.Sick-max(s.Sick/days, 2), 0)
	if s.Sick == 0 {
		s.Immune = g.Day() + ImmuneYears*world.DaysPerYear
		w.Emit("PLAGUE_ENDED", map[string]int64{"dead": s.Taken})
		return
	}
	if g.Day()%world.DaysPerMonth != 0 || s.Sick < 150 {
		return
	}
	for _, to := range g.Regions {
		t := &to.Settlement
		if t.Sick > 0 || g.Day() < t.Immune || t.People.Total() < PlaguePeople || !trade.Open(g, w, to) ||
			slices.ContainsFunc(to.Fate, func(o world.Omen) bool { return o.Kind == world.Plague }) {
			continue
		}
		if world.NewRand(to.Seed, world.StreamFate, g.Tick+int64(w.Index)+100).Intn(1000) < CatchChance {
			to.Fate = append(to.Fate, world.Omen{Kind: world.Plague, Day: g.Day() + 10, Strength: s.Sick * 5 / 4})
		}
	}
}

// decipher teaches people one of the arts of whoever lived here before. What takes
// years of study they only learn to look for.
func decipher(w *world.State) {
	r := world.NewRand(w.Seed, world.StreamFate, w.Tick+3)
	pick, n := world.Art(-1), int64(0)
	for a := range world.ArtCount {
		if !w.Settlement.Knows(a) && learning.Within(w, a) {
			if n++; r.Intn(n) == 0 {
				pick = a
			}
		}
	}
	switch {
	case pick < 0:
	case learning.Lessons[pick].Needs[world.Study] > 0:
		w.Settlement.Lore.Heard[pick] = true
	default:
		learning.Teach(w, pick)
	}
}
