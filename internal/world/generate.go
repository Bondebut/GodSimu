package world

import (
	"errors"
	"fmt"

	"github.com/Bondebut/GodSimu/internal/race"
)

const (
	MapSize = 64 // 2 x 2 chunks of 32 x 32 tiles
	// Reach is how far from the centre villagers work, in milli-tiles.
	Reach = 12 * One
)

// noise is a smooth field of values in [0, One] over a map of the given size,
// built from random corner heights spaced `cell` tiles apart.
func noise(r *Rand, width, height, cell int) []int64 {
	n := width/cell + 2
	corners := make([]int64, n*(height/cell+2))
	for i := range corners {
		corners[i] = r.Intn(One + 1)
	}
	out := make([]int64, width*height)
	c := int64(cell)
	for y := range height {
		for x := range width {
			i := (y/cell)*n + x/cell
			fx, fy := int64(x%cell), int64(y%cell)
			top := corners[i]*(c-fx) + corners[i+1]*fx
			bottom := corners[i+n]*(c-fx) + corners[i+n+1]*fx
			out[y*width+x] = (top*(c-fy) + bottom*fy) / (c * c)
		}
	}
	return out
}

// NewGlobe builds an empty land of cols x rows regions with borders but no shores,
// without a god or a settlement, on the first day of spring.
func NewGlobe(seed uint64, cols, rows int) (*Globe, error) {
	if cols < 1 || rows < 1 || cols*rows > MaxRegions {
		return nil, fmt.Errorf("a world has between 1 and %d regions", MaxRegions)
	}
	g := &Globe{Rules: RulesVersion, Seed: seed, Cols: cols, Rows: rows, Regions: make([]*State, cols*rows)}
	if err := g.raise(0, cols, Temperate, false); err != nil {
		return nil, err
	}
	g.wire()
	return g, nil
}

// NewWorld builds a world of up to three continents, each with shores of its own
// and a climate of its own.
func NewWorld(seed uint64, continents int) (*Globe, error) {
	if continents < 1 || continents > MaxContinents {
		return nil, fmt.Errorf("a world has between 1 and %d continents", MaxContinents)
	}
	cols := continents * ContinentCols
	g := &Globe{Rules: RulesVersion, Seed: seed, Cols: cols, Rows: ContinentRows, Span: ContinentCols, Regions: make([]*State, cols*ContinentRows)}
	for i := range continents {
		if err := g.raise(i*ContinentCols, ContinentCols, Zone(i), true); err != nil {
			return nil, err
		}
	}
	g.wire()
	return g, nil
}

// raise fills some columns of the map with land. Some landscapes have too few
// places to settle, so it draws again rather than fail.
func (g *Globe) raise(left, cols int, zone Zone, shores bool) error {
	for attempt := range int64(200) {
		land := shapeLand(NewRand(g.Seed, StreamTerrain, int64(left)*1000+attempt), cols, g.Rows, zone)
		if shores {
			flood(NewRand(g.Seed, StreamCoast, int64(left)*1000+attempt), land, cols*MapSize)
		}
		good := 0
		for k := range cols * g.Rows {
			col, row := k%cols, k/cols
			i := row*g.Cols + left + col
			w := &State{Index: i, Seed: g.Seed, Width: MapSize, Height: MapSize, Zone: zone}
			if i > 0 {
				w.Seed = NewRand(g.Seed, StreamRegion, int64(i)).next()
			}
			for y := range MapSize {
				from := (row*MapSize+y)*cols*MapSize + col*MapSize
				w.Tiles = append(w.Tiles, land[from:from+MapSize]...)
			}
			w.Climate = Climate{Temperature: 8 * One, Rain: One, Moisture: 600}
			w.Rewild()
			w.Haunt()
			if _, _, w.Habitable = w.bestSite(race.Get(race.Human)); w.Habitable {
				good++
			}
			g.Regions[i] = w
		}
		if good*4 >= cols*g.Rows*3 {
			return nil
		}
	}
	return errors.New("no landscape for this seed can support its settlements")
}

// MaxRegions keeps a world within what one computer can run and save.
const MaxRegions = 36

// New builds a world of a single region with one young settlement of the given
// race, watched over by a god.
func New(seed uint64, people race.ID, god Avatar) (*Globe, error) {
	g, err := NewGlobe(seed, 1, 1)
	if err != nil {
		return nil, err
	}
	if _, err := g.Enter(god, people); err != nil {
		return nil, err
	}
	return g, nil
}

// WorldFull is returned when no region is left for another god.
var WorldFull = errors.New("world_full")

// Enter brings a new god into the world, with a young settlement in a region of
// its own.
func (g *Globe) Enter(avatar Avatar, people race.ID) (*God, error) {
	if err := avatar.Complete(); err != nil {
		return nil, err
	}
	i := g.allot(people)
	if i < 0 {
		return nil, WorldFull
	}
	god := &God{ID: len(g.Gods) + 1, Avatar: avatar, Since: g.Day(), Power: FirstPower}
	g.Gods = append(g.Gods, god)
	g.wire()
	g.begin(god, i, people)
	if len(g.Gods) > 1 {
		g.Tell("GOD_ARRIVED", map[string]int64{"region": int64(i)}, god.ID)
	}
	return god, nil
}

// Again gives a god whose last town has died a new beginning elsewhere.
func (g *Globe) Again(god *God, people race.ID) error {
	i := g.allot(people)
	if i < 0 {
		return WorldFull
	}
	g.begin(god, i, people)
	god.Since = g.Day()
	god.Bold = false
	return nil
}

func (g *Globe) begin(god *God, i int, people race.ID) {
	god.Seat = i
	g.Crown(g.Regions[i], god.ID)
	g.Regions[i].found(people)
}

// Homely is what a climate that suits them counts for when people pick a region,
// against being near to others.
const Homely = 2

// allot picks the region where a newcomer has the most room to grow, in a climate
// that suits their people, without being far from everyone else, or -1.
func (g *Globe) allot(people race.ID) int {
	best, most := -1, 0
	suits := race.Get(people).Suits
	for i, w := range g.Regions {
		if !g.Free(w) {
			continue
		}
		room := 0
		for _, n := range g.Neighbours(i) {
			if g.Free(g.Regions[n]) {
				room++
			}
		}
		near := g.Cols + g.Rows
		for k, other := range g.Regions {
			if other.Settled() {
				near = min(near, g.Steps(i, k))
			}
		}
		score := 1 + room*3 + 2*(g.Cols+g.Rows-near)
		if g.Continents() > 1 {
			score += Homely*suits[w.Zone] + 2*room // there is a whole world to choose from
		}
		if score > most {
			best, most = i, score
		}
	}
	return best
}

// Steps is how many borders lie between two regions. A sea counts as SeaSteps.
func (g *Globe) Steps(a, b int) int {
	if g.Continent(a) != g.Continent(b) {
		return SeaSteps
	}
	dx, dy := a%g.Cols-b%g.Cols, a/g.Cols-b/g.Cols
	return max(dx, -dx) + max(dy, -dy)
}

// shapeLand draws the whole map at once, so that hills, woods and rivers carry on
// across the borders between regions.
func shapeLand(r *Rand, cols, rows int, zone Zone) []Tile {
	width, height := cols*MapSize, rows*MapSize
	tiles := make([]Tile, width*height)
	hills, hillsFine := noise(r, width, height, 16), noise(r, width, height, 8)
	wet, wetFine := noise(r, width, height, 16), noise(r, width, height, 8)
	soil := noise(r, width, height, 8)

	for i := range tiles {
		t := &tiles[i]
		h := (hills[i]*2 + hillsFine[i]) / 3
		m := (wet[i]*2 + wetFine[i]) / 3
		t.Biome, t.SoilMax = ground(zone, h, m, soil[i])
		t.Trees = t.TreeCap() * r.Between(600, 950) / One
	}

	// A river wanders from the north edge to the south edge of every column.
	for col := range cols {
		left := int64(col * MapSize)
		x := left + r.Between(MapSize/4, MapSize*3/4)
		for y := range height {
			x = Clamp(x+r.Between(-1, 1), left+2, left+MapSize-3)
			at := y*width + int(x)
			tiles[at], tiles[at+1] = Tile{Biome: Water}, Tile{Biome: Water}
			if zone == South {
				// Whatever the desert is like, the river banks are green.
				for near := max(at-GreenBank, y*width); near <= min(at+1+GreenBank, (y+1)*width-1); near++ {
					if t := &tiles[near]; t.Biome == Desert {
						*t = Tile{Biome: Grassland, SoilMax: 1000 + soil[near]*300/One}
						t.Trees = t.TreeCap() / 2
					}
				}
			}
		}
	}
	for i := range tiles {
		tiles[i].Soil = tiles[i].SoilMax
	}
	return tiles
}

// GreenBank is how far from a river the desert gives way to grass, in tiles.
const GreenBank = 6

// ground is the kind of land and its fertility for a height, a wetness and a draw
// of soil, each 0 to One.
func ground(zone Zone, h, m, soil int64) (Biome, int64) {
	switch zone {
	case South:
		switch {
		case h > 680:
			return Mountain, 200
		case m > 560 && h < 420:
			return Swamp, 750 + soil*250/One
		case m > 520:
			return Forest, 700 + soil*300/One
		case m < 420:
			return Desert, 150
		}
		return Grassland, 750 + soil*400/One
	case North:
		switch {
		case h > 640:
			return Mountain, 200
		case m > 500:
			return Forest, 700 + soil*250/One
		case h > 470:
			return Tundra, 450 + soil*250/One
		}
		return Grassland, 850 + soil*400/One
	}
	switch {
	case h > 680:
		return Mountain, 200
	case m > 500:
		return Forest, 700 + soil*300/One
	}
	return Grassland, 800 + soil*400/One
}

// flood draws the shores: the edges of the land sink into the sea, more in some
// places than in others.
func flood(r *Rand, tiles []Tile, width int) {
	height := len(tiles) / width
	bays := noise(r, width, height, 16)
	for i := range tiles {
		x, y := i%width, i/width
		edge := min(x, y, width-1-x, height-1-y)
		if int64(edge) < 2+bays[i]*12/One {
			tiles[i] = Tile{Biome: Sea}
		}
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
			var open, openTiles, wood, rock, marsh, sea int64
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
					case Grassland, Tundra:
						open += t.SoilMax
						openTiles++
					case Forest:
						wood += One
					case Swamp:
						marsh++
					case Sea:
						sea++
					case Mountain:
						rock += One
					}
				}
			}
			if !river || openTiles < 120 || wood < 40*One || rock < 4*One {
				continue
			}
			// Woods beyond 150 tiles and rock beyond 40 add nothing.
			score := open + r.LikesWoods*min(wood, 150*One) + r.LikesRock*min(rock, 40*One)
			// A shore is worth having, and swamps to those who can live off them.
			score += min(sea, 10)*2*One + min(marsh, 60)*max(r.Fish-One, 0)
			if score > best {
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

// names are the towns' names by region.
var names = [...]string{
	"Greenhaven", "Ravenmoor", "Brightwater", "Stonebrook", "Oakhollow", "Windmere", "Ashvale", "Redcliff", "Silverford",
	"Thornwick", "Goldmeadow", "Frosthollow", "Mistwood", "Sunridge", "Blackfen", "Eagleton", "Larkfield", "Westerby",
	"Ironvale", "Moonford", "Highbarrow", "Willowmere", "Stagrun", "Fallowden", "Kingsreach", "Duskwater", "Hazelmoor",
	"Coldspring", "Amberfield", "Wolfden", "Seaward", "Rookhill", "Emberton", "Starbrook", "Longdale", "Dawnmere",
}

// again numbers the towns that go up where two or more have stood.
var again = [...]string{"III", "IV", "V", "VI", "VII", "VIII", "IX", "X"}

// christen names a new town. One that goes up where others stood keeps their name
// alive.
func (w *State) christen() string {
	name := names[w.Index%len(names)]
	switch n := w.Towns(); n {
	case 0:
		return name
	case 1:
		return "New " + name
	default:
		return name + " " + again[min(n-2, len(again)-1)]
	}
}

// Clear makes the land ready for a new settlement of the given race on the best
// site. What is left of an older one stays where it is, except where the first
// houses go up: there its stones are used again.
func (w *State) Clear(people race.ID) {
	x, y, _ := w.bestSite(race.Get(people))
	var stones int64
	for i := range w.Tiles {
		t := &w.Tiles[i]
		t.Ruin = t.Ruin || t.Built()
		t.Houses, t.Building, t.Field, t.Sacred = 0, NoBuilding, false, false
		if t.Ruin && Distance(x, y, i%w.Width, i/w.Width) <= Footing {
			t.Ruin = false
			stones += OldStones
		}
	}
	w.Grace = Grace{}
	w.Fate = nil
	w.Settlement = Settlement{Name: w.christen(), Founded: w.Day(), Race: people, X: x, Y: y, Tier: Outpost, Vein: w.Settlement.Vein}
	w.Settlement.Stock[Stone] = stones
	w.Settlement.Council.Since, w.Settlement.Politics.Since = w.Day(), w.Day()
	w.Settlement.Farm.YieldGuess = 1200 * One
	w.Settlement.People.Nutrition, w.Settlement.People.Warmth = 1_000_000, 1_000_000
	w.At(x, y).Trees = 0
}

// Stores is the food that lasts one person from today to 60 days past the next
// harvest there is still time to sow for.
func (w *State) Stores() int64 {
	const harvest = 2 * DaysPerSeason
	if w.DayOfYear() == 0 {
		return (harvest + 60) * One
	}
	return (DaysPerYear - w.DayOfYear() + harvest + 60) * One
}

func (w *State) found(people race.ID) {
	w.Clear(people)
	s := &w.Settlement
	s.Houses = 10
	w.At(s.X, s.Y).Houses = s.Houses
	p := &s.People
	r := s.Traits()
	draw := NewRand(w.Seed, StreamPeople, w.Tick)
	for i := range 20 { // couples, each with a child
		age := r.Adult + 3 + i*(r.Elder-r.Adult)/45
		w.Settle(draw, age, age, []int{max((i%10+1)*r.Adult/15, 1)})
	}
	s.Stock[Food] = p.Total() * w.Stores()
	s.Stock[Wood] = 150 * One
	w.EmitNamed(s.Name, "SETTLEMENT_FOUNDED", map[string]int64{"population": p.Total(), "x": int64(s.X), "y": int64(s.Y)})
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

// Stewards are the gods the world plays itself.
var stewards = [...]struct {
	avatar Avatar
	people race.ID
}{
	{Avatar{Name: "Sylvara", Kin: "elf", Look: "moonlit", Attire: "leaves", Symbol: "tree", Element: "nature", Temper: "wise"}, race.Elf},
	{Avatar{Name: "Durgan", Kin: "dwarf", Sex: "male", Build: "sturdy", Look: "bronze", Attire: "armour", Symbol: "peak", Element: "earth", Temper: "stern"}, race.Dwarf},
	{Avatar{Name: "Maelis", Kin: "human", Build: "tall", Symbol: "wave", Element: "water", Temper: "kind"}, race.Human},
	{Avatar{Name: "Orveth", Kin: "beast", Sex: "neither", Build: "tall", Look: "dusk", Symbol: "flame", Element: "fire", Temper: "stern"}, race.Human},
	{Avatar{Name: "Ithriel", Kin: "elf", Sex: "male", Look: "dawn", Symbol: "sun", Element: "fire", Temper: "kind"}, race.Elf},
	{Avatar{Name: "Grashka", Kin: "orc", Build: "sturdy", Look: "bronze", Attire: "armour", Symbol: "flame", Element: "earth", Temper: "stern"}, race.Orc},
	{Avatar{Name: "Ssathis", Kin: "lizardfolk", Sex: "male", Look: "dawn", Symbol: "wave", Element: "water", Temper: "wise"}, race.Lizardfolk},
	{Avatar{Name: "Kizzara", Kin: "insectoid", Sex: "neither", Look: "dusk", Attire: "leaves", Symbol: "moon", Element: "nature", Temper: "kind"}, race.Insectoid},
}

// arrivals is the order they come in, by how many continents there are, so that
// no continent stays empty for long.
var arrivals = [MaxContinents][len(stewards)]int{
	{0, 1, 2, 3, 4, 5, 6, 7},
	{0, 5, 2, 6, 1, 7, 4, 3},
	{0, 5, 1, 6, 2, 7, 4, 3},
}

// MaxStewards is how many gods the world can play itself.
const MaxStewards = len(stewards)

// Host brings in the next god that the world plays itself.
func (g *Globe) Host() (*God, error) {
	n := 0
	for _, god := range g.Gods {
		if god.Steward {
			n++
		}
	}
	if n >= MaxStewards {
		return nil, WorldFull
	}
	next := stewards[arrivals[g.Continents()-1][n]]
	god, err := g.Enter(next.avatar, next.people)
	if err == nil {
		god.Steward = true
	}
	return god, err
}

// A world of one continent has room for a handful of gods and the towns they send
// out.
const (
	Cols = 4
	Rows = 3
)
