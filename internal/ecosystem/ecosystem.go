// Package ecosystem grows forests and restores soil.
package ecosystem

import (
	"context"

	"github.com/Bondebut/GodSimu/internal/world"
)

const (
	// TreeGrowth is the yearly growth rate of a sparse wood, per thousand.
	TreeGrowth = 100
	// Tended is how much faster the woods in reach grow while the council
	// protects them and people plant and thin, per thousand.
	Tended = 1500
	// Forested is how much faster they grow for people who know forestry, per
	// thousand.
	Forested = 1250
	// Rooted is what the world tree adds to that, per thousand.
	Rooted = 500
	// SeedPerYear is what a fully wooded neighbour seeds onto a tile, milli-units.
	SeedPerYear = 1500
	// SoilRest is the share of lost fertility a resting tile regains per year,
	// per thousand.
	SoilRest = 80
	// Browsed is how much less of the young wood comes up where twice as many
	// animals graze as the land can feed, per thousand.
	Browsed = 600
	// Overgrown is the wood at which an old field has to be cleared again.
	Overgrown = 40 * world.One

	intervalDays  = 2
	stepsPerYear  = world.DaysPerYear / intervalDays
	normalWetness = 600
)

type System struct{}

func (System) Name() string    { return "ecosystem" }
func (System) Interval() int64 { return intervalDays * world.TicksPerDay }

func (System) Execute(_ context.Context, w *world.State) error {
	growForest(w)
	if w.DayOfYear() == world.DaysPerYear-intervalDays {
		restSoil(w)
	}
	return nil
}

func growForest(w *world.State) {
	// Trees grow only while it is warm, and suffer when it is dry.
	season := world.Ramp(w.Climate.Temperature, 3000, 13000)
	wet := min(w.Climate.Moisture*world.One/normalWetness, world.One)
	// Around half the year is too cold, so the warm half counts double.
	vigour := 2 * season * wet / world.One

	care := int64(world.One)
	if w.Settlement.Council.Conserve {
		care = Tended
	}
	if w.Settled() && w.Settlement.Knows(world.Forestry) {
		care = care * Forested / world.One
	}

	care = care * (world.One + Rooted*w.Settlement.Strength(world.WorldTree)/world.One) / world.One
	young := world.One - Browsed*world.Ramp(w.Wild.Crowd(), world.One, 2*world.One)/world.One

	cover := make([]int64, len(w.Tiles))
	for i := range w.Tiles {
		cover[i] = w.Tiles[i].Trees / 1000 // One at 1000 units, a full forest
	}
	for y := range w.Height {
		for x := range w.Width {
			t := w.At(x, y)
			limit := t.TreeCap()
			if limit == 0 || t.Field || t.Built() {
				continue
			}
			var around int64
			for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				if w.Inside(x+d[0], y+d[1]) {
					around += cover[(y+d[1])*w.Width+x+d[0]]
				}
			}
			room := (limit - t.Trees) * world.One / limit
			grown := t.Trees * TreeGrowth / 1000 * room / world.One
			seeded := SeedPerYear * around / world.One * room / world.One * young / world.One
			if care != world.One && t.Biome.Wild() && world.Distance(w.Settlement.X, w.Settlement.Y, x, y) <= world.Reach {
				grown, seeded = grown*care/world.One, seeded*care/world.One
			}
			t.Trees = min(t.Trees+(grown+seeded)*vigour/world.One/stepsPerYear, limit)
			if t.Trees > Overgrown {
				t.Cleared = false
			}
		}
	}
}

func restSoil(w *world.State) {
	for i := range w.Tiles {
		t := &w.Tiles[i]
		if !t.Field {
			t.Soil += (t.SoilMax - t.Soil) * SoilRest / 1000
		}
	}
}
