// Package world holds the state of the simulated world. All quantities are
// integers in thousandths ("milli") so that results are identical on every CPU.
package world

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// One is 1.0 in milli-units.
const One = 1000

// RulesVersion changes whenever the rules or their numbers change. A saved world
// can only be continued under the rules that produced it.
const RulesVersion = 1

type Biome uint8

const (
	Water Biome = iota
	Grassland
	Forest
	Mountain
)

// Tile is 4 hectares of land.
type Tile struct {
	Biome   Biome `json:"b"`
	Trees   int64 `json:"t,omitempty"` // milli-units of standing wood
	Soil    int64 `json:"s,omitempty"` // current fertility, One is good land
	SoilMax int64 `json:"m,omitempty"` // fertility after a long rest
	Cleared bool  `json:"c,omitempty"` // ploughed before and not yet overgrown
	Field   bool  `json:"f,omitempty"` // under crop this year
	Houses  int64 `json:"h,omitempty"`
}

// TreeCap is how much wood the tile can carry when left alone.
func (t *Tile) TreeCap() int64 {
	switch t.Biome {
	case Forest:
		return 1000 * One
	case Mountain:
		return 300 * One
	case Grassland:
		return 120 * One
	}
	return 0
}

// Climate is shared by the whole region.
type Climate struct {
	Temperature    int64 `json:"temperature"` // milli-degrees Celsius
	Rain           int64 `json:"rain"`        // One is a normal year
	RainAnomaly    int64 `json:"rain_anomaly"`
	Moisture       int64 `json:"moisture"` // soil water, 0 to One
	DroughtUntil   int64 `json:"drought_until"`
	InDrought      bool  `json:"in_drought"`
	DroughtDeficit int64 `json:"drought_deficit"`
}

const MaxAge = 100

type Sex int

const (
	Female Sex = iota
	Male
)

// Population counts people by age in years and sex.
type Population struct {
	Cohorts    [MaxAge][2]int64 `json:"cohorts"`
	Nutrition  int64            `json:"nutrition"` // millionths; 1,000,000 is well fed
	Warmth     int64            `json:"warmth"`    // millionths
	Births     int64            `json:"births"`
	Deaths     int64            `json:"deaths"`
	Starved    int64            `json:"starved"` // the part of Deaths due to hunger or cold
	Immigrants int64            `json:"immigrants"`
	Emigrants  int64            `json:"emigrants"`
}

func (p *Population) Count(fromAge, toAge int) int64 {
	var n int64
	for a := fromAge; a <= toAge; a++ {
		n += p.Cohorts[a][Female] + p.Cohorts[a][Male]
	}
	return n
}

func (p *Population) Total() int64 { return p.Count(0, MaxAge-1) }

// Farm follows one year's crop from planning to harvest. Work is in
// milli-worker-days.
type Farm struct {
	Fields      int64 `json:"fields"`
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

// Labour is how the last tick's work was shared out, in milli-worker-days.
type Labour struct {
	Farm   int64 `json:"farm"`
	Forage int64 `json:"forage"`
	Wood   int64 `json:"wood"`
	Build  int64 `json:"build"`
	Idle   int64 `json:"idle"`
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
	X          int        `json:"x"`
	Y          int        `json:"y"`
	Tier       Tier       `json:"tier"`
	Food       int64      `json:"food"` // milli-rations; a ration feeds an adult for a day
	Wood       int64      `json:"wood"` // milli-units
	Houses     int64      `json:"houses"`
	HouseWork  int64      `json:"house_work"` // work done on the house being built
	ForageYear int64      `json:"forage_year"`
	ForageLast int64      `json:"forage_last"`
	Hungry     bool       `json:"hungry"`
	Farm       Farm       `json:"farm"`
	Labour     Labour     `json:"labour"`
	People     Population `json:"people"`
}

// Event is something worth telling the player about.
type Event struct {
	ID      int64            `json:"event_id"`
	Tick    int64            `json:"tick"`
	Type    string           `json:"event_type"`
	Payload map[string]int64 `json:"payload,omitempty"`
}

type State struct {
	Rules      int        `json:"rules_version"`
	Seed       uint64     `json:"seed"`
	Tick       int64      `json:"tick"`
	Width      int        `json:"width"`
	Height     int        `json:"height"`
	Tiles      []Tile     `json:"tiles"`
	Climate    Climate    `json:"climate"`
	Settlement Settlement `json:"settlement"`
	NextEvent  int64      `json:"next_event"`

	// Events holds what happened since the caller last drained it. It is an
	// outbox, not part of the saved world.
	Events []Event `json:"-"`
}

func (w *State) At(x, y int) *Tile { return &w.Tiles[y*w.Width+x] }

func (w *State) Inside(x, y int) bool {
	return x >= 0 && y >= 0 && x < w.Width && y < w.Height
}

func (w *State) Emit(kind string, payload map[string]int64) {
	w.NextEvent++
	w.Events = append(w.Events, Event{ID: w.NextEvent, Tick: w.Tick, Type: kind, Payload: payload})
}

// DrainEvents returns the pending events and empties the outbox.
func (w *State) DrainEvents() []Event {
	events := w.Events
	w.Events = nil
	return events
}

// Save replaces the file in one step, so a crash leaves the old save intact.
func (w *State) Save(path string) error {
	data, err := json.Marshal(w)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".eon-save-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func Load(path string) (*State, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	w := &State{}
	if err := json.Unmarshal(data, w); err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	if w.Rules != RulesVersion {
		return nil, fmt.Errorf("%s was saved under rules version %d, this build uses %d", path, w.Rules, RulesVersion)
	}
	if w.Width <= 0 || w.Height <= 0 || len(w.Tiles) != w.Width*w.Height {
		return nil, fmt.Errorf("%s: map size does not match its tiles", path)
	}
	return w, nil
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
