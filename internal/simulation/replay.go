package simulation

import (
	"encoding/json"
	"os"

	"github.com/Bondebut/GodSimu/internal/divine"
	"github.com/Bondebut/GodSimu/internal/evolution"
	"github.com/Bondebut/GodSimu/internal/learning"
	"github.com/Bondebut/GodSimu/internal/race"
	"github.com/Bondebut/GodSimu/internal/world"
)

// ViewerVersion changes whenever the viewer has to change to read a Scene or a
// Frame.
const ViewerVersion = 9

// Scene is what stays the same for as long as one region is watched.
type Scene struct {
	Version int `json:"version"`
	Region  int `json:"region"`
	Cols    int `json:"cols"`
	Rows    int `json:"rows"`
	// Span is the columns of each continent, or zero if the land is all one, and
	// Zones the climate of each.
	Span  int      `json:"span"`
	Zones []string `json:"zones"`
	You   int      `json:"you"` // god
	// Land is the biome of every fourth tile of the whole world, row by row.
	Land     []int                      `json:"land"`
	Seed     uint64                     `json:"seed"`
	Name     string                     `json:"name"`
	Race     string                     `json:"race"`
	Width    int                        `json:"width"`
	Height   int                        `json:"height"`
	CentreX  int                        `json:"centre_x"`
	CentreY  int                        `json:"centre_y"`
	Reach    int64                      `json:"reach"` // milli-tiles
	DaysYear int64                      `json:"days_per_year"`
	Biomes   []int                      `json:"biomes"`
	Avatar   world.Avatar               `json:"avatar"` // yours
	Paths    [race.PathCount]string     `json:"paths"`
	Gifts    [world.PowerCount]GiftView `json:"gifts"`
	Wonders  []WonderView               `json:"wonders"`
}

// GiftView describes one divine power to the viewer, in whole units.
type GiftView struct {
	Key       string `json:"key"`
	Rank      string `json:"rank"`
	Aimed     bool   `json:"aimed"`
	Radius    int64  `json:"radius"` // milli-tiles
	Faith     int64  `json:"faith"`
	Knowledge int64  `json:"knowledge"`
}

// Replay is the recording the viewer plays. The first frame lists every tile
// and later frames only the tiles that look different.
type Replay struct {
	Scene
	Frames []Frame `json:"frames"`
}

// LandScale is how many tiles one square of Scene.Land stands for along each side.
const LandScale = 4

// NewScene describes a region as a god sees it.
func NewScene(g *world.Globe, god *world.God, region int) Scene {
	w := g.Regions[region]
	s := &w.Settlement
	scene := Scene{
		Version: ViewerVersion, Region: region, Cols: g.Cols, Rows: g.Rows, You: god.ID,
		Seed: g.Seed, Race: s.Traits().Key, Name: s.Name,
		Width: w.Width, Height: w.Height, CentreX: s.X, CentreY: s.Y, Reach: world.Reach,
		DaysYear: world.DaysPerYear, Avatar: god.Avatar, Span: g.Span, Wonders: viewWonders(),
	}
	for i := range g.Continents() {
		scene.Zones = append(scene.Zones, g.Regions[i*g.Span].Zone.String())
	}
	for y := 0; y < g.Rows*world.MapSize; y += LandScale {
		for x := 0; x < g.Cols*world.MapSize; x += LandScale {
			part := g.Regions[y/world.MapSize*g.Cols+x/world.MapSize]
			scene.Land = append(scene.Land, int(part.At(x%world.MapSize, y%world.MapSize).Biome))
		}
	}
	for i := range w.Tiles {
		scene.Biomes = append(scene.Biomes, int(w.Tiles[i].Biome))
	}
	for i, path := range s.Traits().Paths {
		scene.Paths[i] = path.Key
	}
	for p, gift := range divine.Gifts {
		scene.Gifts[p] = GiftView{
			Key: world.Power(p).String(), Rank: gift.Rank.String(), Aimed: gift.Aimed, Radius: gift.Radius,
			Faith: gift.Faith, Knowledge: gift.Knowledge,
		}
	}
	return scene
}

type Frame struct {
	Day         int64         `json:"day"`
	Population  int64         `json:"population"`
	Houses      int64         `json:"houses"`
	FoodDays    int64         `json:"food_days"`
	Forest      int64         `json:"forest"` // percent
	Temperature int64         `json:"temperature"`
	Drought     bool          `json:"drought"`
	Tier        string        `json:"tier"`
	Policy      string        `json:"policy"`
	Conserve    bool          `json:"conserve"`
	Building    string        `json:"building,omitempty"` // public work under way
	Families    int64         `json:"families"`
	Treasury    int64         `json:"treasury"` // coins
	Traded      int64         `json:"traded"`   // coins, last market day
	Jobs        world.Hands   `json:"jobs"`     // heads, in the order of world.Job
	Stock       world.Stock   `json:"stock"`    // whole units, in the order of world.Good
	Prices      world.Stock   `json:"prices"`   // milli-coins
	Leading     *Family       `json:"leading,omitempty"`
	Events      []world.Event `json:"events,omitempty"`
	God         GodView       `json:"god"`
	Faith       FaithView     `json:"faith"`
	Society     SocietyView   `json:"society"`
	Path        int           `json:"path"` // from 1, 0 for none yet
	// Leanings is the strength of each path, per thousand.
	Leanings [race.PathCount]int64 `json:"leanings"`
	// Tiles is a flat list of index, look, index, look...
	Tiles []int64 `json:"tiles"`
	// Settled is whether anyone lives in the region on screen.
	Settled bool      `json:"settled"`
	Globe   GlobeView `json:"globe"`
	Aims    AimsView  `json:"aims"`
	War     WarView   `json:"war"`
	Wild    WildView  `json:"wild"`
	Story
}

// GodView is the state of the god, in whole units. Lists of powers follow
// Scene.Gifts.
type GodView struct {
	Power       int64                   `json:"power"`
	PowerMax    int64                   `json:"power_max"`
	Faith       int64                   `json:"faith"`
	FaithDay    int64                   `json:"faith_day"`
	Influence   int64                   `json:"influence"`
	Knowledge   int64                   `json:"knowledge"`
	Authority   int64                   `json:"authority"`
	Reputation  int64                   `json:"reputation"`
	Exhaustion  int64                   `json:"exhaustion"`
	Known       [world.PowerCount]bool  `json:"known"`
	Prices      [world.PowerCount]int64 `json:"prices"`
	Lasting     map[string]int64        `json:"lasting,omitempty"` // days left by power
	Prayers     map[string]int64        `json:"prayers,omitempty"` // days left by plea
	Counsel     string                  `json:"counsel,omitempty"`
	CounselDays int64                   `json:"counsel_days,omitempty"`
	CounselBy   int                     `json:"counsel_by,omitempty"`
}

// FaithView is what the settlement believes.
type FaithView struct {
	Followers [world.TenetCount]int64 `json:"followers"`
	Main      int                     `json:"main"`
	Tension   int64                   `json:"tension"`
	Zealous   bool                    `json:"zealous"`
	Leader    string                  `json:"leader,omitempty"`
	Sites     []int                   `json:"sites,omitempty"` // tiles
}

func viewGod(g *world.God, w *world.State) GodView {
	grace, day := &w.Grace, w.Day()
	flock := grace.Flock(g.ID)
	out := GodView{
		Power: g.Power / world.One, PowerMax: g.MaxPower() / world.One, Faith: g.Faith / world.One,
		FaithDay: g.FaithDay / world.One, Influence: flock.Influence, Knowledge: g.Knowledge / world.One,
		Authority: grace.Voice(g.ID, w.Ruler), Reputation: g.Reputation, Exhaustion: g.Exhaustion,
		Lasting: map[string]int64{}, Prayers: map[string]int64{},
	}
	for p := range world.PowerCount {
		out.Known[p] = divine.Knows(g, p)
		out.Prices[p] = (divine.Price(g, w, p) + world.One - 1) / world.One
	}
	for p, until := range map[world.Power]int64{world.Rain: grace.RainUntil, world.Shield: grace.ShieldUntil, world.Hearth: grace.HearthUntil} {
		if until > day {
			out.Lasting[p.String()] = until - day
		}
	}
	for _, p := range grace.Prayers {
		out.Prayers[p.Plea.String()] = p.Until - day
	}
	if grace.CounselUntil > day {
		out.Counsel, out.CounselDays, out.CounselBy = grace.Counsel.String(), grace.CounselUntil-day, grace.CounselBy
	}
	return out
}

func viewFaith(s *world.Settlement) FaithView {
	rel := &s.Religion
	out := FaithView{Followers: s.People.Followers(), Main: int(rel.Main), Tension: rel.Tension, Zealous: rel.Zealous}
	if n := s.People.Person(rel.Leader); n != nil {
		out.Leader = s.FullName(n)
	}
	for _, site := range rel.Sites {
		out.Sites = append(out.Sites, site.Tile)
	}
	return out
}

// SocietyView is how the settlement is governed and what it has learnt. Shares,
// moods and progress are per thousand.
type SocietyView struct {
	Rule     string                 `json:"rule"`
	Years    int64                  `json:"years"` // of this government
	Leader   string                 `json:"leader,omitempty"`
	Share    [world.BlocCount]int64 `json:"share"`
	Mood     [world.BlocCount]int64 `json:"mood"`
	Rising   string                 `json:"rising,omitempty"` // who may take over
	Unrest   int64                  `json:"unrest"`
	Tax      int64                  `json:"tax"`
	Strike   int64                  `json:"strike,omitempty"` // days left
	Boycott  int64                  `json:"boycott,omitempty"`
	Backed   string                 `json:"backed,omitempty"`
	BackedBy int                    `json:"backed_by,omitempty"`
	BackDays int64                  `json:"back_days,omitempty"`
	Levy     int64                  `json:"levy,omitempty"`
	LevyBy   int                    `json:"levy_by,omitempty"`
	LevyDays int64                  `json:"levy_days,omitempty"`

	Era  string               `json:"era"`
	Arts [world.ArtCount]bool `json:"arts"`
	// Near is the unknown art people are closest to, by its number plus one, and
	// NearBy how close.
	Near   int   `json:"near,omitempty"`
	NearBy int64 `json:"near_by,omitempty"`

	Joy    int64 `json:"joy"`
	Sick   int64 `json:"sick"`
	Spring bool  `json:"spring,omitempty"`

	Figures []FigureView `json:"figures"`
}

func viewSociety(w *world.State) SocietyView {
	s, day := &w.Settlement, w.Day()
	p := &s.Politics
	out := SocietyView{
		Rule: p.Rule.String(), Years: (day - p.Since) / world.DaysPerYear, Share: p.Share, Mood: p.Mood, Unrest: p.Unrest, Tax: p.Tax,
		Strike: max(p.Strike-day, 0), Boycott: max(p.Boycott-day, 0),
		Era: s.Lore.Era.String(), Arts: s.Lore.Known, Joy: s.Joy, Sick: s.Sick, Spring: s.Spring, Figures: viewFigures(w),
	}
	if n := s.People.Person(p.Leader); n != nil {
		out.Leader = s.FullName(n)
	}
	if p.Months > 0 {
		out.Rising = p.Rising.String()
	}
	if p.BackedUntil > day {
		out.Backed, out.BackedBy, out.BackDays = p.Backed.String(), p.BackedBy, p.BackedUntil-day
	}
	if p.LevyUntil > day {
		out.Levy, out.LevyBy, out.LevyDays = p.Levy, p.LevyBy, p.LevyUntil-day
	}
	for a := range world.ArtCount {
		if by := learning.Progress(w, a); !s.Knows(a) && by > out.NearBy {
			out.Near, out.NearBy = int(a)+1, by
		}
	}
	return out
}

// Family is the best-off household of the month.
type Family struct {
	Name    string `json:"name"`
	Head    string `json:"head"` // its oldest member
	Job     string `json:"job"`
	Members int64  `json:"members"`
	Coins   int64  `json:"coins"`
}

func leading(s *world.Settlement) *Family {
	p := &s.People
	if len(p.Households) == 0 {
		return nil
	}
	home := p.Households[0]
	for _, h := range p.Households {
		if h.Coins > home.Coins {
			home = h
		}
	}
	f := &Family{Name: s.FamilyName(home.ID), Coins: home.Coins / world.One}
	var head *world.Person
	for i := range p.Persons {
		if n := &p.Persons[i]; n.Home == home.ID {
			f.Members++
			if head == nil || n.Age > head.Age {
				head = n
			}
		}
	}
	f.Head, f.Job = s.FullName(head), head.Job.String()
	return f
}

// Lens remembers what a viewer has seen of the map and read of history, so that each
// frame carries only what changed since the last.
type Lens struct {
	looks []int64
	// town and world are the last lines read of the two histories, and ruins how
	// many ruins there were and how many of them explored.
	town, world int64
	ruins       [2]int
}

func NewLens(w *world.State) *Lens {
	l := &Lens{looks: make([]int64, len(w.Tiles)), ruins: [2]int{-1, -1}}
	for i := range l.looks {
		l.looks[i] = -1
	}
	return l
}

// Recorder films one region as one god sees it.
type Recorder struct {
	replay Replay
	lens   *Lens
	god    *world.God
}

// NewRecorder starts a recording at the world as it stands. Pending events are
// left for the caller to drain into the next frame.
func NewRecorder(g *world.Globe, god *world.God) *Recorder {
	r := &Recorder{god: god, lens: NewLens(g.Regions[god.Seat]), replay: Replay{Scene: NewScene(g, god, god.Seat)}}
	r.Frame(g, nil)
	return r
}

// look packs what the viewer draws: trees 0-9, plus 10 for bare ploughed land,
// 20 for a field under crop, 30 for ruins, or 100 for each house. Other buildings,
// finished or not, are 10000 times their kind.
func look(t *world.Tile) int64 {
	v := min(t.Trees/(100*world.One), 9)
	switch {
	case t.Building != world.NoBuilding:
		v = 10_000 * int64(t.Building)
	case t.Houses > 0:
		v += 100 * t.Houses
	case t.Field:
		v += 20
	case t.Ruin:
		v += 30
	case t.Cleared:
		v += 10
	}
	return v
}

func (r *Recorder) Frame(g *world.Globe, events []world.Event) {
	r.replay.Frames = append(r.replay.Frames, r.lens.Frame(g, r.god, r.replay.Region, events))
}

// Frame shows a region as it stands to a god, and what has happened since the last
// one.
func (l *Lens) Frame(g *world.Globe, god *world.God, region int, events []world.Event) Frame {
	w := g.Regions[region]
	s := &w.Settlement
	f := Frame{
		Day: w.Day(), Population: s.People.Total(), Houses: s.Houses,
		FoodDays: s.Stock[world.Food] / max(s.DailyNeed(), 1),
		Forest:   w.ForestCover(), Temperature: w.Climate.Temperature / world.One,
		Drought: w.Climate.InDrought, Tier: s.Tier.String(), Events: events,
		Policy: s.Council.Policy.String(), Conserve: s.Council.Conserve,
		Families: int64(len(s.People.Households)), Treasury: s.Market.Treasury / world.One,
		Traded: s.Market.Traded / world.One, Prices: s.Market.Price, Leading: leading(s),
		God: viewGod(god, w), Faith: viewFaith(s), Society: viewSociety(w), Path: s.Evolution.Path, Leanings: evolution.Scores(s),
		Tiles: []int64{}, Settled: w.Settled(), Globe: ViewGlobe(g, god), Aims: viewAims(g, god, w),
		War: viewWar(g, god, w), Wild: viewWild(w), Story: l.story(g, w),
	}
	if s.Project.Kind != world.NoBuilding {
		f.Building = s.Project.Kind.String()
	}
	for i := range s.People.Persons {
		f.Jobs[s.People.Persons[i].Job]++
	}
	for good, n := range s.Stock {
		f.Stock[good] = n / world.One
	}
	for i := range w.Tiles {
		if v := look(&w.Tiles[i]); v != l.looks[i] {
			l.looks[i] = v
			f.Tiles = append(f.Tiles, int64(i), v)
		}
	}
	return f
}

func (r *Recorder) Write(path string) error {
	data, err := json.Marshal(r.replay)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
