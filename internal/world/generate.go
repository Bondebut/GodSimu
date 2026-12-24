package world

import "errors"

const (
	MapSize = 64 // 2 x 2 chunks of 32 x 32 tiles
	// Reach is how far from the centre villagers work, in milli-tiles.
	Reach = 12 * One
)

// noise is a smooth field of values in [0, One], built from random corner
// heights spaced `cell` tiles apart.
func noise(r *Rand, cell int) []int64 {
	n := MapSize/cell + 2
	corners := make([]int64, n*n)
	for i := range corners {
		corners[i] = r.Intn(One + 1)
	}
	out := make([]int64, MapSize*MapSize)
	c := int64(cell)
	for y := range MapSize {
		for x := range MapSize {
			i := (y/cell)*n + x/cell
			fx, fy := int64(x%cell), int64(y%cell)
			top := corners[i]*(c-fx) + corners[i+1]*fx
			bottom := corners[i+n]*(c-fx) + corners[i+n+1]*fx
			out[y*MapSize+x] = (top*(c-fy) + bottom*fy) / (c * c)
		}
	}
	return out
}

// New builds a world with one young settlement on the first day of spring.
func New(seed uint64) (*State, error) {
	// Some landscapes have nowhere to settle; draw again rather than fail.
	for attempt := range int64(64) {
		w := &State{Rules: RulesVersion, Seed: seed, Width: MapSize, Height: MapSize}
		w.shapeLand(NewRand(seed, StreamTerrain, attempt))
		if x, y, ok := w.bestSite(); ok {
			w.found(x, y)
			return w, nil
		}
	}
	return nil, errors.New("no landscape for this seed can support a settlement")
}

func (w *State) shapeLand(r *Rand) {
	w.Tiles = make([]Tile, MapSize*MapSize)
	height, heightFine := noise(r, 16), noise(r, 8)
	wet, wetFine := noise(r, 16), noise(r, 8)
	soil := noise(r, 8)

	for i := range w.Tiles {
		t := &w.Tiles[i]
		h := (height[i]*2 + heightFine[i]) / 3
		m := (wet[i]*2 + wetFine[i]) / 3
		switch {
		case h > 680:
			t.Biome = Mountain
			t.SoilMax = 200
		case m > 500:
			t.Biome = Forest
			t.SoilMax = 700 + soil[i]*300/One
		default:
			t.Biome = Grassland
			t.SoilMax = 800 + soil[i]*400/One
		}
		t.Trees = t.TreeCap() * r.Between(600, 950) / One
	}

	// A river wanders from the north edge to the south edge.
	x := int(r.Between(MapSize/4, MapSize*3/4))
	for y := range MapSize {
		x = int(Clamp(int64(x)+r.Between(-1, 1), 2, MapSize-3))
		*w.At(x, y) = Tile{Biome: Water}
		*w.At(x+1, y) = Tile{Biome: Water}
	}
	for i := range w.Tiles {
		w.Tiles[i].Soil = w.Tiles[i].SoilMax
	}
}

// bestSite looks for good open soil beside the river with woods in reach.
func (w *State) bestSite() (bx, by int, ok bool) {
	const margin, reach = 13, int(Reach / One)
	best := int64(-1)
	for y := margin; y < w.Height-margin; y++ {
		for x := margin; x < w.Width-margin; x++ {
			if w.At(x, y).Biome != Grassland {
				continue
			}
			var open, openTiles, wood int64
			river := false
			for ty := y - reach; ty <= y+reach; ty++ {
				for tx := x - reach; tx <= x+reach; tx++ {
					d := Distance(x, y, tx, ty)
					if d > Reach {
						continue
					}
					t := w.At(tx, ty)
					switch t.Biome {
					case Water:
						river = river || d <= 3*One
					case Grassland:
						open += t.SoilMax
						openTiles++
					case Forest:
						wood += One
					}
				}
			}
			if !river || openTiles < 120 || wood < 40*One {
				continue
			}
			// Woods beyond 150 tiles add nothing.
			if score := open + 2*min(wood, 150*One); score > best {
				best, bx, by, ok = score, x, y, true
			}
		}
	}
	return bx, by, ok
}

func (w *State) found(x, y int) {
	s := &w.Settlement
	*s = Settlement{Name: "Greenhaven", X: x, Y: y, Tier: Outpost, Houses: 10}
	home := w.At(x, y)
	home.Houses, home.Trees = s.Houses, 0
	p := &s.People
	p.Nutrition, p.Warmth = 1_000_000, 1_000_000
	for age := 18; age < 38; age++ { // 40 adults
		p.Cohorts[age] = [2]int64{1, 1}
	}
	for age := 1; age < 11; age++ { // 20 children
		p.Cohorts[age] = [2]int64{1, 1}
	}
	s.Food = p.Total() * 240 * One
	s.Wood = 150 * One
	s.Farm.YieldGuess = 1200 * One
	w.Climate = Climate{Temperature: 8 * One, Rain: One, Moisture: 600}
	w.Emit("SETTLEMENT_FOUNDED", map[string]int64{"population": p.Total(), "x": int64(x), "y": int64(y)})
}
