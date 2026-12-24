package settlement

import (
	"slices"

	"github.com/Bondebut/GodSimu/internal/economy"
	"github.com/Bondebut/GodSimu/internal/world"
)

const (
	// Repaired and Decayed are how much a building's condition changes in a
	// month with and without its upkeep.
	Repaired = 50
	Decayed  = 25
	// Weathered is the same as Decayed where masons know their stone.
	Weathered = 15
)

// houseDemand keeps a little spare room for growing families.
func houseDemand(s *world.Settlement) int64 {
	n := s.People.Total()
	if s.Houses*world.BedsPerHouse >= n+n/20+world.BedsPerHouse {
		return 0
	}
	if s.HouseWork == 0 && s.Stock[world.Planks] < economy.HousePlanks && s.Stock[world.Wood] < economy.HouseWood {
		return 0
	}
	return HouseWork - s.HouseWork
}

func buildHouse(w *world.State, labour int64) {
	if labour <= 0 {
		return
	}
	s := &w.Settlement
	if s.HouseWork == 0 {
		// Sawn planks go further than whole logs.
		switch {
		case s.Stock[world.Planks] >= economy.HousePlanks:
			s.Stock[world.Planks] -= economy.HousePlanks
		case s.Stock[world.Wood] >= economy.HouseWood:
			s.Stock[world.Wood] -= economy.HouseWood
		default:
			return // the workshops used it first
		}
	}
	s.HouseWork += labour
	if s.HouseWork < HouseWork {
		return
	}
	s.HouseWork = 0
	RaiseHouse(w)
}

// RaiseHouse stands a finished house on the nearest free ground. It reports
// whether there was any.
func RaiseHouse(w *world.State) bool {
	s := &w.Settlement
	site, best := -1, int64(0)
	w.EachInReach(func(i int, t *world.Tile, dist int64) {
		if !t.Biome.Dry() || t.Field || t.Building != world.NoBuilding || t.Sacred || t.Ruin || t.Houses >= housesPerTile {
			return
		}
		if site < 0 || dist < best {
			site, best = i, dist
		}
	})
	if site < 0 {
		return false
	}
	t := &w.Tiles[site]
	keepTimber(s, t.Trees)
	t.Trees = 0
	t.Houses++
	s.Houses++
	return true
}

// projectDemand is the work the public project can take now.
func projectDemand(s *world.Settlement) int64 {
	p := &s.Project
	if p.Kind == world.NoBuilding || !p.Started && !affordable(s, p.Kind) {
		return 0
	}
	return economy.Blueprints[p.Kind].Work - p.Work
}

func affordable(s *world.Settlement, kind world.BuildingKind) bool {
	for good, n := range economy.Blueprints[kind].Cost {
		if s.Stock[good] < n {
			return false
		}
	}
	return true
}

func buildProject(w *world.State, labour int64) {
	if labour <= 0 {
		return
	}
	s := &w.Settlement
	p := &s.Project
	if !p.Started {
		site := buildingSite(w, p.Kind)
		// A house started this tick may have used what was set aside.
		if site < 0 || !affordable(s, p.Kind) {
			return
		}
		for good, n := range economy.Blueprints[p.Kind].Cost {
			s.Stock[good] -= n
		}
		t := &w.Tiles[site]
		keepTimber(s, t.Trees)
		t.Trees, t.Cleared = 0, false
		t.Building = p.Kind
		p.Started, p.Tile = true, site
	}
	p.Work += labour
	if p.Work >= economy.Blueprints[p.Kind].Work {
		FinishProject(w)
	}
}

// FinishProject opens the building that is going up.
func FinishProject(w *world.State) {
	s := &w.Settlement
	p := &s.Project
	s.Buildings = append(s.Buildings, world.Building{Kind: p.Kind, Tile: p.Tile, Condition: world.One})
	w.Emit("BUILDING_DONE", map[string]int64{"building": int64(p.Kind)})
	*p = world.Project{}
}

// buildingSite is the nearest free tile: rock for quarries and mines, the seaside
// for a harbour, open or wooded ground for the rest. A temple goes up on holy ground if there is any.
func buildingSite(w *world.State, kind world.BuildingKind) int {
	site, best := -1, int64(0)
	if kind == world.Temple {
		for _, holy := range w.Settlement.Religion.Sites {
			if !w.Tiles[holy.Tile].Built() {
				return holy.Tile
			}
		}
	}
	onRock := kind == world.Quarry || kind == world.Mine
	w.EachInReach(func(i int, t *world.Tile, dist int64) {
		if !t.Biome.Dry() && t.Biome != world.Mountain || (t.Biome == world.Mountain) != onRock || t.Field || !t.Free() {
			return
		}
		if kind == world.Harbour && !shore(w, i) {
			return
		}
		if site < 0 || dist < best {
			site, best = i, dist
		}
	})
	return site
}

// maintain spends each building's monthly upkeep. One that goes without decays,
// works worse and in the end falls down. Nothing decays under a divine shield.
func maintain(w *world.State) {
	s := &w.Settlement
	for i := range s.Buildings {
		b := &s.Buildings[i]
		// Logs do for repairs until there is a sawmill.
		timber := world.Planks
		if s.Stock[timber] < economy.UpkeepPlanks {
			timber = world.Wood
		}
		if s.Tier != world.Abandoned && s.Stock[timber] >= economy.UpkeepPlanks && s.Stock[world.Stone] >= economy.UpkeepStone {
			s.Stock[timber] -= economy.UpkeepPlanks
			s.Stock[world.Stone] -= economy.UpkeepStone
			b.Condition = min(b.Condition+Repaired, world.One)
			continue
		}
		if w.Day() < w.Grace.ShieldUntil {
			continue
		}
		if s.Knows(world.Masonry) {
			b.Condition -= Weathered
		} else {
			b.Condition -= Decayed
		}
		if b.Condition <= 0 {
			t := &w.Tiles[b.Tile]
			t.Building, t.Ruin = world.NoBuilding, s.Tier == world.Abandoned
			w.Emit("BUILDING_LOST", map[string]int64{"building": int64(b.Kind)})
		}
	}
	s.Buildings = slices.DeleteFunc(s.Buildings, func(b world.Building) bool { return b.Condition <= 0 })
	if s.Tier == world.Abandoned && s.Project.Kind != world.NoBuilding {
		if s.Project.Started {
			w.Tiles[s.Project.Tile].Building = world.NoBuilding
		}
		s.Project = world.Project{}
	}
}

// shore reports whether a tile lies beside the sea.
func shore(w *world.State, i int) bool {
	x, y := i%w.Width, i/w.Width
	for _, d := range [...][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		if w.Inside(x+d[0], y+d[1]) && w.At(x+d[0], y+d[1]).Biome == world.Sea {
			return true
		}
	}
	return false
}
