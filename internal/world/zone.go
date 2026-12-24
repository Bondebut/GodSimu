package world

// Zone is the climate of a whole continent.
type Zone uint8

const (
	Temperate Zone = iota
	South          // hot and dry, with green river banks and swamps
	North          // cold, high and bare
	ZoneCount
)

func (z Zone) String() string { return [...]string{"temperate", "south", "north"}[z] }

const (
	// ContinentCols and ContinentRows are the regions of one continent.
	ContinentCols = 4
	ContinentRows = 3
	// MaxContinents is one of each climate.
	MaxContinents = int(ZoneCount)

	// SeaSteps is how many borders a crossing between continents counts as. No
	// god's arm reaches that far, and no family walks it.
	SeaSteps = 4
	// SeaTiles is the length of the crossing.
	SeaTiles = 160
)

// Continent is the number of the continent a region lies on.
func (g *Globe) Continent(i int) int {
	if g.Span == 0 {
		return 0
	}
	return i % g.Cols / g.Span
}

// Continents is how many there are.
func (g *Globe) Continents() int {
	if g.Span == 0 {
		return 1
	}
	return g.Cols / g.Span
}

// Coast reports whether the sea is within the settlement's reach.
func (w *State) Coast() bool {
	found := false
	w.EachInReach(func(_ int, t *Tile, _ int64) { found = found || t.Biome == Sea })
	return found
}

// Shore reports whether the region has a coast at all, settled or not.
func (w *State) Shore() bool {
	for i := range w.Tiles {
		if w.Tiles[i].Biome == Sea {
			return true
		}
	}
	return false
}
