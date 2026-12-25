package world

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/Bondebut/GodSimu/internal/race"
)

// Globe is the whole shared world: a grid of regions, the gods, and everything
// that passes between them. Regions run side by side; what concerns more than one
// of them happens here, once a day, while they all stand still.
type Globe struct {
	Rules int    `json:"rules_version"`
	Seed  uint64 `json:"seed"`
	Tick  int64  `json:"tick"`
	Cols  int    `json:"cols"`
	Rows  int    `json:"rows"`
	// Span is the columns of each continent. Zero means the land is all one.
	Span      int        `json:"span,omitempty"`
	Regions   []*State   `json:"regions"`
	Gods      []*God     `json:"gods"`
	Ties      []Tie      `json:"ties,omitempty"`
	Offers    []Offer    `json:"offers,omitempty"`
	Contracts []Contract `json:"contracts,omitempty"`
	Caravans  []Caravan  `json:"caravans,omitempty"`
	Armies    []Army     `json:"armies,omitempty"` // by rising ID
	NextArmy  int64      `json:"next_army,omitempty"`
	// Feats and Wonders are what the world has achieved, and Unrest the last day on
	// which any gods were at war.
	Feats   [FeatCount]Done     `json:"feats"`
	Wonders [WonderCount]Wonder `json:"wonders"`
	Unrest  int64               `json:"unrest,omitempty"`
	// Unread is set on a world from before there were deeds. What it had already
	// done is then noted without a word.
	Unread bool `json:"unread,omitempty"`
	// Annals is the history of the whole world, and Read the last line of each
	// region's own that has been looked at for it.
	Annals    Annals  `json:"annals"`
	Read      []int64 `json:"read,omitempty"`
	NextOffer int64   `json:"next_offer"`
	NextEvent int64   `json:"next_event"`

	// Events is news of the whole world, an outbox like State.Events.
	Events []Event `json:"-"`
}

// nobody rules where there is no god. It is never changed.
var nobody God

func (g *Globe) Day() int64 { return g.Tick / TicksPerDay }

// God finds a god by ID, or returns nil.
func (g *Globe) God(id int) *God {
	if id <= 0 || id > len(g.Gods) {
		return nil
	}
	return g.Gods[id-1]
}

// wire lets every region see the gods.
func (g *Globe) wire() {
	for _, w := range g.Regions {
		w.Gods = g.Gods
		w.God = w.Patron(w.Ruler)
	}
}

// Crown makes a god the ruler of a region, or nobody with zero.
func (g *Globe) Crown(w *State, god int) {
	w.Ruler, w.God = god, w.Patron(god)
	w.Grace.Slipping = 0
}

// Realm lists the settled regions a god rules, by rising index.
func (g *Globe) Realm(god int) []*State {
	var out []*State
	for _, w := range g.Regions {
		if w.Ruler == god && w.Settled() {
			out = append(out, w)
		}
	}
	return out
}

// Free reports whether a region has room for a new settlement: a good site, and
// nobody living there now.
func (g *Globe) Free(w *State) bool {
	ruin := w.Settlement.Name != ""
	return w.Habitable && !w.Settled() && !(ruin && w.Day()-w.Settlement.Fell < RuinYears*DaysPerYear)
}

// RuinYears is how long a dead town's land lies empty before anyone settles there
// again.
const RuinYears = 10

// Neighbours lists the regions that share a border with one, by rising index.
func (g *Globe) Neighbours(i int) []int {
	x, y := i%g.Cols, i/g.Cols
	var out []int
	for _, d := range [...][2]int{{0, -1}, {-1, 0}, {1, 0}, {0, 1}} {
		if nx, ny := x+d[0], y+d[1]; nx >= 0 && ny >= 0 && nx < g.Cols && ny < g.Rows && g.Continent(ny*g.Cols+nx) == g.Continent(i) {
			out = append(out, ny*g.Cols+nx)
		}
	}
	return out
}

// Apart is the distance between two towns, in milli-tiles. All sea crossings are as
// long as each other.
func (g *Globe) Apart(a, b *State) int64 {
	if g.Continent(a.Index) != g.Continent(b.Index) {
		return SeaTiles * One
	}
	return Distance(
		a.Index%g.Cols*MapSize+a.Settlement.X, a.Index/g.Cols*MapSize+a.Settlement.Y,
		b.Index%g.Cols*MapSize+b.Settlement.X, b.Index/g.Cols*MapSize+b.Settlement.Y)
}

// Tell records news about gods. It is for everyone to hear.
func (g *Globe) Tell(kind string, payload map[string]int64, gods ...int) {
	g.NextEvent++
	g.Events = append(g.Events, Event{ID: g.NextEvent, Tick: g.Tick, Type: kind, Payload: payload, Region: -1, Gods: gods})
	g.Annals.write(Entry{Day: g.Day(), Kind: kind, Payload: payload, Gods: gods}, renown)
}

// DrainEvents returns the pending events of every region and of the world in the
// order they happened, and empties the outboxes.
func (g *Globe) DrainEvents() []Event {
	var out []Event
	for _, w := range g.Regions {
		out = append(out, w.DrainEvents()...)
	}
	out = append(out, g.Events...)
	g.Events = nil
	slices.SortStableFunc(out, func(a, b Event) int { return int(a.Tick - b.Tick) })
	return out
}

// Save replaces the file in one step, so a crash leaves the old save intact.
func (g *Globe) Save(path string) error {
	data, err := json.Marshal(g)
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

func Load(path string) (*Globe, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	g := &Globe{}
	if err := json.Unmarshal(data, g); err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	if g.Rules < OldestRules || g.Rules > RulesVersion {
		return nil, fmt.Errorf("%s was saved under rules version %d, this build can continue %d to %d", path, g.Rules, OldestRules, RulesVersion)
	}
	if err := g.check(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	g.Unread = g.Unread || g.Rules < 7
	if g.Rules < 8 {
		g.Annals.Told = map[string]bool{}
		for _, w := range g.Regions {
			w.recall()
			maps.Copy(g.Annals.Told, w.Annals.Told)
		}
		for _, god := range g.Gods {
			if god.Left != nil {
				god.Left.Herds = g.Standing(god).Herds // nobody had counted them
			}
		}
	}
	g.Rules = RulesVersion
	g.wire()
	return g, nil
}

// recall gives a region from before there was wildlife or history what it would have
// had: animals, the ruins of the ancients, and the little that is still known of the
// towns that have stood there.
func (w *State) recall() {
	w.Rewild()
	w.Haunt()
	s := &w.Settlement
	if s.Name == "" {
		return
	}
	s.Peak = s.People.Total()
	w.Record(s.Founded, s.Name, "SETTLEMENT_FOUNDED", nil)
	w.catchUp()
	if !w.Settled() {
		w.Ruins = append(w.Ruins, Ruin{
			Name: s.Name, Race: s.Race, Founded: s.Founded, Fell: s.Fell,
			Era: s.Lore.Era, Arts: s.Lore.Known, End: Dwindled, X: s.X, Y: s.Y,
		})
		w.Record(s.Fell, s.Name, "TOWN_FELL", map[string]int64{"years": (s.Fell - s.Founded) / DaysPerYear, "end": int64(Dwindled)})
	}
}

// catchUp crosses off the firsts that the town must have had before its history was
// begun.
func (w *State) catchUp() {
	s, a := &w.Settlement, &w.Annals
	a.over("HARVEST", 0)
	for _, b := range s.Buildings {
		a.over("BUILDING_DONE", int64(b.Kind))
	}
	for p := range PowerCount {
		a.over("MIRACLE", int64(p))
	}
	for t := Outpost; t <= s.Tier; t++ {
		a.over("TIER_CHANGED", int64(t))
	}
	for e := Dawn; e <= s.Lore.Era; e++ {
		a.over("ERA_BEGAN", int64(e))
	}
	for art, known := range s.Lore.Known {
		if known {
			a.over("DISCOVERY", int64(art))
		}
	}
}

// check looks for damage that would make the rules reach outside the world.
func (g *Globe) check() error {
	if g.Cols <= 0 || g.Rows <= 0 || len(g.Regions) != g.Cols*g.Rows {
		return errors.New("the regions do not fill the map")
	}
	if g.Span < 0 || g.Span > 0 && g.Cols%g.Span != 0 {
		return errors.New("the continents do not fill the map")
	}
	for i, god := range g.Gods {
		if god == nil || god.ID != i+1 || god.Seat < 0 || god.Seat >= len(g.Regions) {
			return fmt.Errorf("god %d is out of place", i+1)
		}
		if err := god.Avatar.Complete(); err != nil {
			return err
		}
	}
	known := func(ids ...int) bool {
		return !slices.ContainsFunc(ids, func(id int) bool { return g.God(id) == nil })
	}
	for i, w := range g.Regions {
		switch {
		case w == nil || w.Index != i || w.Tick != g.Tick:
			return fmt.Errorf("region %d is out of step", i)
		case w.Width != MapSize || w.Height != MapSize || len(w.Tiles) != MapSize*MapSize:
			return fmt.Errorf("region %d: map size does not match its tiles", i)
		case w.Settlement.Race < 0 || w.Settlement.Race >= race.Count:
			return fmt.Errorf("region %d: unknown race %d", i, w.Settlement.Race)
		case w.Zone >= ZoneCount:
			return fmt.Errorf("region %d: unknown climate %d", i, w.Zone)
		case w.Settlement.Politics.Rule < 0 || w.Settlement.Politics.Rule >= BlocCount:
			return fmt.Errorf("region %d: unknown government %d", i, w.Settlement.Politics.Rule)
		case w.Ruler != 0 && !known(w.Ruler):
			return fmt.Errorf("region %d is ruled by god %d, who does not exist", i, w.Ruler)
		case w.Settlement.Siege.By != 0 && !known(w.Settlement.Siege.By):
			return fmt.Errorf("region %d is besieged by god %d, who does not exist", i, w.Settlement.Siege.By)
		case w.Settlement.Watch.Threat < 0 || w.Settlement.Watch.Threat >= ThreatCount || w.Settlement.Watch.Target < 0 || w.Settlement.Watch.Target > len(g.Regions):
			return fmt.Errorf("region %d: unknown enemies %+v", i, w.Settlement.Watch)
		}
	}
	for _, w := range g.Wonders {
		if w.Region < 0 || w.Region >= len(g.Regions) {
			return errors.New("a wonder that stands nowhere")
		}
	}
	for _, t := range g.Ties {
		if !known(t.A, t.B) {
			return errors.New("a tie to a god who does not exist")
		}
	}
	for _, o := range g.Offers {
		if !known(o.From, o.To) {
			return errors.New("an offer from a god who does not exist")
		}
	}
	for _, c := range g.Contracts {
		if !known(c.Suzerain, c.Vassal) {
			return errors.New("a contract with a god who does not exist")
		}
	}
	for _, c := range g.Caravans {
		if c.From < 0 || c.To < 0 || c.From >= len(g.Regions) || c.To >= len(g.Regions) || c.Good < 0 || c.Good >= GoodCount {
			return errors.New("a caravan to nowhere")
		}
	}
	for _, a := range g.Armies {
		if a.Home < 0 || a.To < 0 || a.Home >= len(g.Regions) || a.To >= len(g.Regions) || !known(a.God) {
			return errors.New("an army from nowhere")
		}
	}
	return nil
}
