package fate

import (
	"github.com/Bondebut/GodSimu/internal/figures"
	"github.com/Bondebut/GodSimu/internal/learning"
	"github.com/Bondebut/GodSimu/internal/world"
)

const (
	// FoundTools and FoundLore are the tools and the knowledge for the god that come
	// out of any ruins, milli-units. A great town left twice as much to read.
	FoundTools = 20 * world.One
	FoundLore  = 40 * world.One
	// Pathfinder is the chance that whoever found them becomes a known explorer, per
	// ten thousand.
	Pathfinder = 4000
)

// unexplored lists the ruins that nobody has been through yet which people from a
// town could come upon: on their own land first, then on empty land next door.
func unexplored(g *world.Globe, w *world.State) (own, near []*world.Ruin) {
	look := func(in *world.State) []*world.Ruin {
		var out []*world.Ruin
		for i := range in.Ruins {
			r := &in.Ruins[i]
			if r.Found == 0 && (r.Ancient() || g.Day()-r.Fell >= Settling*world.DaysPerYear) {
				out = append(out, r)
			}
		}
		return out
	}
	for _, i := range g.Neighbours(w.Index) {
		if !g.Regions[i].Settled() {
			near = append(near, look(g.Regions[i])...)
		}
	}
	return look(w), near
}

// digging is the chance that a town comes upon ruins this year, per thousand.
func digging(g *world.Globe, w *world.State) int64 {
	own, near := unexplored(g, w)
	chance := int64(len(own))*OwnRuins + int64(len(near))*NearRuins
	if w.Settlement.Famous(world.Explorer) {
		chance *= Seeker
	}
	return chance
}

// explore takes people through the ruins of a town that came before theirs. They
// carry home its tools, and what they can make out of its writings.
func explore(g *world.Globe, w *world.State) {
	own, near := unexplored(g, w)
	if len(own)+len(near) == 0 {
		return // someone else was there first
	}
	r := world.NewRand(w.Seed, world.StreamFate, g.Tick+4)
	from := own
	if len(own) == 0 {
		from = near
	}
	ruin := from[r.Intn(int64(len(from)))]
	ruin.Found, ruin.By = g.Day()+1, w.Index
	w.Settlement.Stock[world.Tools] += FoundTools
	lore := int64(FoundLore)
	if ruin.Great() {
		lore *= 2
	}
	if god := g.God(w.Ruler); god != nil {
		god.Knowledge += lore
	}
	w.EmitNamed(ruin.Name, "RUINS_FOUND", map[string]int64{
		"tools": FoundTools / world.One, "knowledge": lore / world.One, "race": int64(ruin.Race),
		"years": (g.Day() - ruin.Fell) / world.DaysPerYear, "people": ruin.People,
	})
	decipher(w, ruin)
	figures.Rise(w, world.Explorer, Pathfinder, nil)
}

// decipher teaches people one of the arts of whoever lived there. Of the others,
// and of what takes years of study, they learn only that it can be done.
func decipher(w *world.State, ruin *world.Ruin) {
	r := world.NewRand(w.Seed, world.StreamFate, w.Tick+3)
	lore := &w.Settlement.Lore
	pick, n := world.Art(-1), int64(0)
	for a, knew := range ruin.Arts {
		if !knew || lore.Known[a] {
			continue
		}
		lore.Heard[a] = true
		if art := world.Art(a); learning.Within(w, art) && learning.Lessons[a].Needs[world.Study] == 0 {
			if n++; r.Intn(n) == 0 {
				pick = art
			}
		}
	}
	if pick >= 0 {
		learning.Teach(w, pick, learning.Deciphered)
	}
}
