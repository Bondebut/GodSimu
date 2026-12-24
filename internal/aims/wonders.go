package aims

import (
	"slices"

	"github.com/Bondebut/GodSimu/internal/divine"
	"github.com/Bondebut/GodSimu/internal/economy"
	"github.com/Bondebut/GodSimu/internal/world"
)

const (
	// VisionFaith is the faith it takes to send a whole town the same dream, and
	// VisionAuthority how far people have to listen to their god to act on it.
	VisionFaith     = 1000
	VisionAuthority = 250
	// VisionDays is how long they save up for it before the dream fades.
	VisionDays = 4 * world.DaysPerYear
	// Fame is the good name a wonder brings the god of those who built it.
	Fame = 150
	// Salvaged is the share of the materials saved when another town was first, per
	// thousand.
	Salvaged = 600

	// DreamChance is the chance each month, per thousand, that a god the world
	// plays thinks of a wonder, and DreamMost how many it is content with.
	DreamChance = 40
	DreamMost   = 2
	// DreamAge is how old the world has to be for that, and DreamRest how long they
	// all wait after a wonder has been finished. It leaves players a chance.
	DreamAge  = 25 * world.DaysPerYear
	DreamRest = 6 * world.DaysPerYear
)

const (
	Taken    divine.Refusal = "wonder_stands"
	NotReady divine.Refusal = "wonder_not_ready"
	Begun    divine.Refusal = "wonder_begun"
	Same     divine.Refusal = "already_so"
)

// Inspire has the people of a region dream of a wonder. They build it themselves,
// out of what they have.
func Inspire(g *world.Globe, god *world.God, w *world.State, key string) error {
	kind := world.NoBuilding
	for _, k := range world.Wonders() {
		if k.String() == key {
			kind = k
		}
	}
	s, vision := &w.Settlement, &w.Grace.Vision
	switch {
	case kind == world.NoBuilding:
		return divine.Unknown
	case !w.Settled():
		return divine.NoPeople
	case w.Ruler != god.ID:
		return divine.NotRuler
	case g.Stands(kind).Day > 0:
		return Taken
	case s.Project.Started && s.Project.Kind.Wonder():
		return Begun
	case vision.Kind == kind:
		return Same
	case len(economy.Lacks(w, kind)) > 0:
		return NotReady
	case w.Grace.Authority < VisionAuthority:
		return divine.NoAuthority
	case god.Faith < VisionFaith*world.One:
		return divine.NoFaith
	}
	god.Faith -= VisionFaith * world.One
	*vision = world.Vision{Kind: kind, By: god.ID, Until: w.Day() + VisionDays}
	// What is still only a plan makes way.
	if !s.Project.Started {
		s.Project = world.Project{Kind: kind}
	}
	w.Emit("VISION", map[string]int64{"building": int64(kind), "god": int64(god.ID)})
	return nil
}

// wonders keeps the books of what stands where, and settles races.
func wonders(g *world.Globe) {
	for _, kind := range world.Wonders() {
		if at := g.Stands(kind); at.Day > 0 && g.Regions[at.Region].Settlement.Has(kind) == 0 {
			g.Tell("WONDER_FELL", map[string]int64{"building": int64(kind), "region": int64(at.Region)}, at.God)
			*at = world.Wonder{}
		}
	}
	for _, w := range g.Regions {
		s := &w.Settlement
		// Two towns may finish on the same day. The one with the lower number wins,
		// as good a rule as any.
		s.Buildings = slices.DeleteFunc(s.Buildings, func(b world.Building) bool {
			if !b.Kind.Wonder() {
				return false
			}
			at := g.Stands(b.Kind)
			if at.Day == 0 {
				*at = world.Wonder{Region: w.Index, God: w.Ruler, Day: g.Day() + 1}
				if w.Ruler != 0 {
					w.God.Shame(-Fame)
				}
				w.Grace.Vision = world.Vision{}
				g.Tell("WONDER_DONE", map[string]int64{"building": int64(b.Kind), "region": int64(w.Index)}, w.Ruler)
				return false
			}
			if at.Region == w.Index {
				return false
			}
			w.Tiles[b.Tile].Building = world.NoBuilding
			beaten(g, w, b.Kind)
			return true
		})
		vision := &w.Grace.Vision
		building := s.Project.Kind.Wonder() && s.Project.Started
		switch {
		case s.Project.Kind.Wonder() && g.Stands(s.Project.Kind).Day > 0:
			kind := s.Project.Kind
			if building {
				w.Tiles[s.Project.Tile].Building = world.NoBuilding
			}
			s.Project = world.Project{}
			if building {
				beaten(g, w, kind)
			} else {
				fade(w)
			}
		case vision.Kind == world.NoBuilding || building:
		case g.Stands(vision.Kind).Day > 0 || g.Day() >= vision.Until || w.Ruler != vision.By:
			fade(w)
		}
	}
}

// beaten tells a town that all its work was for a second place. Part of what went
// into it can be used again.
func beaten(g *world.Globe, w *world.State, kind world.BuildingKind) {
	for good, n := range economy.Blueprints[kind].Cost {
		w.Settlement.Stock[good] += n * Salvaged / world.One
	}
	w.Grace.Vision = world.Vision{}
	w.Emit("WONDER_BEATEN", map[string]int64{"building": int64(kind), "region": int64(g.Stands(kind).Region)})
}

func fade(w *world.State) {
	kind := w.Grace.Vision.Kind
	w.Grace.Vision = world.Vision{}
	if p := &w.Settlement.Project; p.Kind.Wonder() && !p.Started {
		*p = world.Project{}
	}
	if kind != world.NoBuilding && w.Settled() {
		w.Emit("VISION_FADED", map[string]int64{"building": int64(kind)})
	}
}

// Dream is how a god the world plays comes by a wonder: now and then, one at a
// time, in the first of its towns that is ready.
func Dream(g *world.Globe, god *world.God) {
	r := world.NewRand(g.Seed, world.StreamAims, g.Tick*world.MaxRegions+int64(god.ID))
	if g.Day() < DreamAge || r.Intn(1000) >= DreamChance || god.Faith < 2*VisionFaith*world.One {
		return
	}
	own := 0
	for _, w := range g.Wonders {
		if w.Day > 0 && g.Day()-w.Day < DreamRest {
			return
		}
		if w.Day > 0 && w.God == god.ID {
			own++
		}
	}
	towns := g.Realm(god.ID)
	busy := slices.ContainsFunc(towns, func(w *world.State) bool { return w.Grace.Vision.Kind != world.NoBuilding })
	if own >= DreamMost || busy {
		return
	}
	kinds := world.Wonders()
	first := int(r.Intn(int64(len(kinds))))
	for i := range kinds {
		kind := kinds[(first+i)%len(kinds)]
		for _, w := range towns {
			if Inspire(g, god, w, kind.String()) == nil {
				return
			}
		}
	}
}
