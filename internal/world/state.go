// Package world holds the state of the simulated world. All quantities are
// integers in thousandths ("milli") so that results are identical on every CPU.
package world

import "github.com/Bondebut/GodSimu/internal/race"

// One is 1.0 in milli-units.
const One = 1000

// RulesVersion changes whenever the rules or their numbers change. The same
// seed only gives the same world under the same rules.
const RulesVersion = 9

// OldestRules is the oldest save that can go on under today's rules. What the rules
// since then have added begins at zero there.
const OldestRules = 4

type Biome uint8

const (
	Water Biome = iota
	Grassland
	Forest
	Mountain
	Sea
	Desert
	Swamp
	Tundra
	BiomeCount
)

// Dry reports whether people can build on this kind of land.
func (b Biome) Dry() bool { return b != Water && b != Sea && b != Mountain }

// Arable reports whether anything can be grown on it.
func (b Biome) Arable() bool { return b.Dry() && b != Desert }

// Wild reports whether it is thick enough to need the work of clearing a wood.
func (b Biome) Wild() bool { return b == Forest || b == Swamp }

// Tile is 4 hectares of land.
type Tile struct {
	Biome   Biome `json:"b"`
	Trees   int64 `json:"t,omitempty"` // milli-units of standing wood
	Soil    int64 `json:"s,omitempty"` // current fertility, One is good land
	SoilMax int64 `json:"m,omitempty"` // fertility after a long rest
	Cleared bool  `json:"c,omitempty"` // ploughed before and not yet overgrown
	Field   bool  `json:"f,omitempty"` // under crop this year
	Houses  int64 `json:"h,omitempty"`
	// Building is the workshop or public building here, if any.
	Building BuildingKind `json:"w,omitempty"`
	// Sacred ground is left as it is, except for a temple.
	Sacred bool `json:"r,omitempty"`
	// Ruin is where a building of an older town has fallen down. People leave the
	// stones where they lie.
	Ruin bool `json:"u,omitempty"`
}

// Built reports whether houses or another building stand on the tile.
func (t *Tile) Built() bool { return t.Houses > 0 || t.Building != NoBuilding }

// Free reports whether people may plough the tile or build on it.
func (t *Tile) Free() bool { return !t.Built() && !t.Sacred && !t.Ruin }

// TreeCap is how much wood the tile can carry when left alone.
func (t *Tile) TreeCap() int64 {
	switch t.Biome {
	case Forest:
		return 1000 * One
	case Mountain:
		return 300 * One
	case Grassland:
		return 120 * One
	case Swamp:
		return 400 * One
	case Tundra:
		return 80 * One
	}
	return 0
}

// Climate is one region's weather.
type Climate struct {
	Temperature    int64 `json:"temperature"` // milli-degrees Celsius
	Rain           int64 `json:"rain"`        // One is a normal year
	RainAnomaly    int64 `json:"rain_anomaly"`
	Moisture       int64 `json:"moisture"` // soil water, 0 to One
	DroughtUntil   int64 `json:"drought_until"`
	InDrought      bool  `json:"in_drought"`
	DroughtDeficit int64 `json:"drought_deficit"`
	// BitterUntil is the day a bitter winter ends.
	BitterUntil int64 `json:"bitter_until,omitempty"`
}

// Farm follows one year's crop from planning to harvest. Work is in
// milli-worker-days.
type Farm struct {
	Fields int64 `json:"fields"`
	// Crowding is the share of the fields the settlement would need to live by itself
	// this year that it did not plant, for want of land or hands or because others
	// grow its food, per thousand.
	Crowding    int64 `json:"crowding"`
	SowNeed     int64 `json:"sow_need"`
	SowDone     int64 `json:"sow_done"`
	TendNeed    int64 `json:"tend_need"`
	TendDone    int64 `json:"tend_done"`
	Growth      int64 `json:"growth"` // sum of daily growth, One per perfect day
	Crop        int64 `json:"crop"`   // rations standing in the fields at harvest
	HarvestNeed int64 `json:"harvest_need"`
	HarvestDone int64 `json:"harvest_done"`
	Gathered    int64 `json:"gathered"`
	YieldGuess  int64 `json:"yield_guess"` // what the villagers expect of one field
}

type Tier int

const (
	Abandoned Tier = iota
	Outpost
	Village
	Town
)

func (t Tier) String() string {
	return [...]string{"abandoned", "outpost", "village", "town"}[t]
}

type Settlement struct {
	Name       string     `json:"name"`
	Founded    int64      `json:"founded"`        // day
	Fell       int64      `json:"fell,omitempty"` // day the last one left
	Peak       int64      `json:"peak,omitempty"` // the most people who ever lived here
	X          int        `json:"x"`
	Y          int        `json:"y"`
	Tier       Tier       `json:"tier"`
	Race       race.ID    `json:"race"`
	Stock      Stock      `json:"stock"`
	Houses     int64      `json:"houses"`
	HouseWork  int64      `json:"house_work"` // work done on the house being built
	ForageYear int64      `json:"forage_year"`
	ForageLast int64      `json:"forage_last"`
	Hungry     bool       `json:"hungry"`
	Farm       Farm       `json:"farm"`
	Buildings  []Building `json:"buildings,omitempty"`
	Project    Project    `json:"project"`
	Hands      Hands      `json:"hands"` // skilled work each job can do today
	Council    Council    `json:"council"`
	Market     Market     `json:"market"`
	People     Population `json:"people"`
	Religion   Religion   `json:"religion"`
	Evolution  Evolution  `json:"evolution"`
	Abroad     Abroad     `json:"abroad"`
	Vein       bool       `json:"vein,omitempty"` // a rich seam has been found
	// Dug is the ore taken out of the ground so far. The easy ore goes first.
	Dug      int64    `json:"dug,omitempty"`
	Lore     Lore     `json:"lore"`
	Politics Politics `json:"politics"`
	// Joy is how well people live beyond their needs, 0 to One.
	Joy int64 `json:"joy,omitempty"`
	// Sick is how far a plague has a hold on the town, 0 to One, and Immune the
	// day until which those who came through it cannot catch another.
	Sick   int64 `json:"sick,omitempty"`
	Immune int64 `json:"immune,omitempty"`
	// Taken is how many died of the last one.
	Taken int64 `json:"taken,omitempty"`
	// Spring is set where raw magic wells up from the ground.
	Spring bool `json:"spring,omitempty"`
	// Figures are the people of note who live here, by calling.
	Figures [CallingCount]Figure `json:"figures"`
	Watch   Watch                `json:"watch"`
	Siege   Siege                `json:"siege"`
}

// Age is how many years the settlement has stood.
func (w *State) Age() int64 { return (w.Day() - w.Settlement.Founded) / DaysPerYear }

// Event is something worth telling the player about.
type Event struct {
	ID      int64            `json:"event_id"`
	Tick    int64            `json:"tick"`
	Type    string           `json:"event_type"`
	Payload map[string]int64 `json:"payload,omitempty"`
	Name    string           `json:"name,omitempty"`
	// Region is where it happened, or -1 for news of the whole world. Gods are
	// those it concerns, if it is about gods.
	Region int   `json:"region"`
	Gods   []int `json:"gods,omitempty"`
}

// State is one region: a square of land with at most one settlement. It is the
// unit one worker simulates, and nothing outside it may be read or changed while
// it runs, except to read the gods.
type State struct {
	Index int `json:"index"`
	// Ruler is the god whose region this is, or zero.
	Ruler int `json:"ruler,omitempty"`
	// God is the ruler, or a nameless one where nobody rules, and Gods all of
	// them. They belong to the globe.
	God  *God   `json:"-"`
	Gods []*God `json:"-"`

	// Zone is the climate of the continent the region lies on.
	Zone Zone `json:"zone,omitempty"`
	// Habitable land has a site good enough for a settlement.
	Habitable bool `json:"habitable"`

	Seed       uint64     `json:"seed"`
	Tick       int64      `json:"tick"`
	Width      int        `json:"width"`
	Height     int        `json:"height"`
	Tiles      []Tile     `json:"tiles"`
	Climate    Climate    `json:"climate"`
	Wild       Wild       `json:"wild"`
	Settlement Settlement `json:"settlement"`
	Grace      Grace      `json:"grace"`
	Fate       []Omen     `json:"fate,omitempty"`
	// Ruins are the towns that once stood here, and Annals all that has happened
	// since the first of those that anyone remembers.
	Ruins     []Ruin `json:"ruins,omitempty"`
	Annals    Annals `json:"annals"`
	NextEvent int64  `json:"next_event"`

	// Events holds what happened since the caller last drained it. It is an
	// outbox, not part of the saved world.
	Events []Event `json:"-"`
}

// Settled reports whether anyone lives here.
func (w *State) Settled() bool { return w.Settlement.Tier != Abandoned }

// Patron finds a god by ID. Zero gives the nameless one.
func (w *State) Patron(id int) *God {
	if id <= 0 || id > len(w.Gods) {
		return &nobody
	}
	return w.Gods[id-1]
}

func (w *State) At(x, y int) *Tile { return &w.Tiles[y*w.Width+x] }

func (w *State) Inside(x, y int) bool {
	return x >= 0 && y >= 0 && x < w.Width && y < w.Height
}

func (w *State) Emit(kind string, payload map[string]int64) {
	w.EmitNamed("", kind, payload)
}

// EmitNamed records an event about one named person or family.
func (w *State) EmitNamed(name, kind string, payload map[string]int64) {
	w.NextEvent++
	w.Events = append(w.Events, Event{ID: w.NextEvent, Tick: w.Tick, Type: kind, Payload: payload, Name: name, Region: w.Index})
	w.Record(w.Day(), name, kind, payload)
}

// DrainEvents returns the pending events and empties the outbox.
func (w *State) DrainEvents() []Event {
	events := w.Events
	w.Events = nil
	return events
}

func Clamp(v, lo, hi int64) int64 { return max(lo, min(v, hi)) }

// Ramp rises linearly from 0 at lo to One at hi.
func Ramp(v, lo, hi int64) int64 { return Clamp((v-lo)*One/(hi-lo), 0, One) }

// Distance between tiles, in milli-tiles, using a cheap octagonal estimate.
func Distance(x1, y1, x2, y2 int) int64 {
	dx, dy := int64(x1-x2), int64(y1-y2)
	dx, dy = max(dx, -dx), max(dy, -dy)
	return max(dx, dy)*One + min(dx, dy)*400
}

// EachInReach visits the land the villagers can walk to, in a fixed order.
func (w *State) EachInReach(visit func(i int, t *Tile, dist int64)) {
	s := &w.Settlement
	const r = Reach / One
	for y := max(s.Y-r, 0); y <= min(s.Y+r, w.Height-1); y++ {
		for x := max(s.X-r, 0); x <= min(s.X+r, w.Width-1); x++ {
			if d := Distance(s.X, s.Y, x, y); d <= Reach {
				visit(y*w.Width+x, w.At(x, y), d)
			}
		}
	}
}

// ForestCover is the wood standing within the settlement's reach, as a percent
// of what that land could carry.
func (w *State) ForestCover() int64 {
	var trees, limit int64
	w.EachInReach(func(_ int, t *Tile, _ int64) {
		if t.Biome.Wild() {
			trees += t.Trees
			limit += t.TreeCap()
		}
	})
	return trees * 100 / max(limit, 1)
}
