package world

import (
	"errors"

	"github.com/Bondebut/GodSimu/internal/race"
)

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

// New builds a world with one young settlement of the given race on the first day
// of spring, watched over by a god.
func New(seed uint64, people race.ID, god Avatar) (*State, error) {
	if err := god.Complete(); err != nil {
		return nil, err
	}
	// Some landscapes have nowhere to settle; draw again rather than fail.
	for attempt := range int64(64) {
		w := &State{Rules: RulesVersion, Seed: seed, Width: MapSize, Height: MapSize}
		w.shapeLand(NewRand(seed, StreamTerrain, attempt))
		if x, y, ok := w.bestSite(race.Get(people)); ok {
			w.God.Avatar = god
			w.God.Power = FirstPower
			w.found(x, y, people)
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

// bestSite looks for good open soil beside the river with woods and rock in
// reach, weighed by what the race likes.
func (w *State) bestSite(r *race.Race) (bx, by int, ok bool) {
	const margin, reach = 13, int(Reach / One)
	best := int64(-1)
	for y := margin; y < w.Height-margin; y++ {
		for x := margin; x < w.Width-margin; x++ {
			if w.At(x, y).Biome != Grassland {
				continue
			}
			var open, openTiles, wood, rock int64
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
					case Mountain:
						rock += One
					}
				}
			}
			if !river || openTiles < 120 || wood < 40*One || rock < 4*One {
				continue
			}
			// Woods beyond 150 tiles and rock beyond 40 add nothing.
			if score := open + r.LikesWoods*min(wood, 150*One) + r.LikesRock*min(rock, 40*One); score > best {
				best, bx, by, ok = score, x, y, true
			}
		}
	}
	return bx, by, ok
}

// FirstPower is what a new god can spend before anyone has prayed.
const FirstPower = 200 * One

// CoinsPerSettler is the purse each newcomer brings, milli-coins.
const CoinsPerSettler = 20 * One

func (w *State) found(x, y int, people race.ID) {
	s := &w.Settlement
	*s = Settlement{Name: "Greenhaven", Race: people, X: x, Y: y, Tier: Outpost, Houses: 10}
	home := w.At(x, y)
	home.Houses, home.Trees = s.Houses, 0
	p := &s.People
	p.Nutrition, p.Warmth = 1_000_000, 1_000_000
	r := s.Traits()
	draw := NewRand(w.Seed, StreamPeople, 0)
	for i := range 20 { // couples, each with a child
		age := r.Adult + 3 + i*(r.Elder-r.Adult)/45
		w.Settle(draw, age, age, []int{max((i%10+1)*r.Adult/15, 1)})
	}
	s.Stock[Food] = p.Total() * 240 * One
	s.Stock[Wood] = 150 * One
	s.Farm.YieldGuess = 1200 * One
	w.Climate = Climate{Temperature: 8 * One, Rain: One, Moisture: 600}
	w.Emit("SETTLEMENT_FOUNDED", map[string]int64{"population": p.Total(), "x": int64(x), "y": int64(y)})
}

// Settle adds a married couple and their children as a new household.
func (w *State) Settle(r *Rand, wifeAge, husbandAge int, children []int) {
	s := &w.Settlement
	p, traits := &s.People, s.Traits()
	coins := int64(2+len(children)) * CoinsPerSettler
	home := p.AddHousehold(int(r.Intn(int64(len(traits.Family)))), coins)
	s.Market.CoinsIn += coins
	given := func() int { return int(r.Intn(int64(len(traits.Given)))) }
	wife := p.Add(Person{Home: home, Given: given(), Sex: Female, Age: wifeAge})
	husband := p.Add(Person{Home: home, Given: given(), Sex: Male, Age: husbandAge, Spouse: wife})
	p.Person(wife).Spouse = husband
	for _, age := range children {
		p.Add(Person{Home: home, Given: given(), Sex: Sex(r.Intn(2)), Age: age, Mother: wife, Father: husband})
	}
}
