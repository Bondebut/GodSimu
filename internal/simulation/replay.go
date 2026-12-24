package simulation

import (
	"encoding/json"
	"os"

	"github.com/Bondebut/GodSimu/internal/divine"
	"github.com/Bondebut/GodSimu/internal/evolution"
	"github.com/Bondebut/GodSimu/internal/race"
	"github.com/Bondebut/GodSimu/internal/world"
)

// ViewerVersion changes whenever the viewer has to change to read a Scene or a
// Frame.
const ViewerVersion = 3

// Scene is what stays the same for as long as a world is watched.
type Scene struct {
	Version  int                        `json:"version"`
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
	Avatar   world.Avatar               `json:"avatar"`
	Paths    [race.PathCount]string     `json:"paths"`
	Gifts    [world.PowerCount]GiftView `json:"gifts"`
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

// NewScene describes the world as it stands.
func NewScene(w *world.State) Scene {
	s := &w.Settlement
	scene := Scene{
		Version: ViewerVersion, Seed: w.Seed, Race: s.Traits().Key, Name: s.Name,
		Width: w.Width, Height: w.Height, CentreX: s.X, CentreY: s.Y, Reach: world.Reach,
		DaysYear: world.DaysPerYear, Avatar: w.God.Avatar,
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
	Path        int           `json:"path"` // from 1, 0 for none yet
	// Leanings is the strength of each path, per thousand.
	Leanings [race.PathCount]int64 `json:"leanings"`
	// Tiles is a flat list of index, look, index, look...
	Tiles []int64 `json:"tiles"`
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

func viewGod(w *world.State) GodView {
	g, day := &w.God, w.Day()
	out := GodView{
		Power: g.Power / world.One, PowerMax: g.MaxPower() / world.One, Faith: g.Faith / world.One,
		FaithDay: g.FaithDay / world.One, Influence: g.Influence, Knowledge: g.Knowledge / world.One,
		Authority: g.Authority, Reputation: g.Reputation, Exhaustion: g.Exhaustion,
		Lasting: map[string]int64{}, Prayers: map[string]int64{},
	}
	for p := range world.PowerCount {
		out.Known[p] = divine.Knows(g, p)
		out.Prices[p] = (divine.Price(w, p) + world.One - 1) / world.One
	}
	for p, until := range map[world.Power]int64{world.Rain: g.RainUntil, world.Shield: g.ShieldUntil, world.Hearth: g.HearthUntil} {
		if until > day {
			out.Lasting[p.String()] = until - day
		}
	}
	for _, p := range g.Prayers {
		out.Prayers[p.Plea.String()] = p.Until - day
	}
	if g.CounselUntil > day {
		out.Counsel, out.CounselDays = g.Counsel.String(), g.CounselUntil-day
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

// Lens remembers what a viewer has seen of the map, so that each frame carries
// only what changed since the last.
type Lens struct{ looks []int64 }

func NewLens(w *world.State) *Lens {
	l := &Lens{looks: make([]int64, len(w.Tiles))}
	for i := range l.looks {
		l.looks[i] = -1
	}
	return l
}

type Recorder struct {
	replay Replay
	lens   *Lens
}

// NewRecorder starts a recording at the world as it stands. Pending events are
// left for the caller to drain into the next frame.
func NewRecorder(w *world.State) *Recorder {
	r := &Recorder{lens: NewLens(w), replay: Replay{Scene: NewScene(w)}}
	r.Frame(w, nil)
	return r
}

// look packs what the viewer draws: trees 0-9, plus 10 for bare ploughed land,
// 20 for a field under crop, or 100 for each house. Other buildings, finished or
// not, are 10000 times their kind.
func look(t *world.Tile) int64 {
	v := min(t.Trees/(100*world.One), 9)
	switch {
	case t.Building != world.NoBuilding:
		v = 10_000 * int64(t.Building)
	case t.Houses > 0:
		v += 100 * t.Houses
	case t.Field:
		v += 20
	case t.Cleared:
		v += 10
	}
	return v
}

func (r *Recorder) Frame(w *world.State, events []world.Event) {
	r.replay.Frames = append(r.replay.Frames, r.lens.Frame(w, events))
}

// Frame shows the world as it stands, and what has happened since the last one.
func (l *Lens) Frame(w *world.State, events []world.Event) Frame {
	s := &w.Settlement
	f := Frame{
		Day: w.Day(), Population: s.People.Total(), Houses: s.Houses,
		FoodDays: s.Stock[world.Food] / max(s.DailyNeed(), 1),
		Forest:   w.ForestCover(), Temperature: w.Climate.Temperature / world.One,
		Drought: w.Climate.InDrought, Tier: s.Tier.String(), Events: events,
		Policy: s.Council.Policy.String(), Conserve: s.Council.Conserve,
		Families: int64(len(s.People.Households)), Treasury: s.Market.Treasury / world.One,
		Traded: s.Market.Traded / world.One, Prices: s.Market.Price, Leading: leading(s),
		God: viewGod(w), Faith: viewFaith(s), Path: s.Evolution.Path, Leanings: evolution.Scores(s),
		Tiles: []int64{},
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
