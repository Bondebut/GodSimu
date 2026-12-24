package simulation

import (
	"encoding/json"
	"os"

	"github.com/Bondebut/GodSimu/internal/world"
)

// Replay is the recording the viewer plays. The first frame lists every tile
// and later frames only the tiles that look different.
type Replay struct {
	Version  int     `json:"version"`
	Seed     uint64  `json:"seed"`
	Name     string  `json:"name"`
	Race     string  `json:"race"`
	Width    int     `json:"width"`
	Height   int     `json:"height"`
	DaysYear int64   `json:"days_per_year"`
	Biomes   []int   `json:"biomes"`
	Frames   []Frame `json:"frames"`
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
	// Tiles is a flat list of index, look, index, look...
	Tiles []int64 `json:"tiles"`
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

type Recorder struct {
	replay Replay
	looks  []int64
}

// NewRecorder starts a recording at the world as it stands. Pending events are
// left for the caller to drain into the next frame.
func NewRecorder(w *world.State) *Recorder {
	s := &w.Settlement
	r := &Recorder{looks: make([]int64, len(w.Tiles))}
	r.replay = Replay{
		Version: 2, Seed: w.Seed, Race: s.Traits().Key, Name: s.Name,
		Width: w.Width, Height: w.Height, DaysYear: world.DaysPerYear,
	}
	for i := range w.Tiles {
		r.replay.Biomes = append(r.replay.Biomes, int(w.Tiles[i].Biome))
		r.looks[i] = -1
	}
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
	s := &w.Settlement
	f := Frame{
		Day: w.Day(), Population: s.People.Total(), Houses: s.Houses,
		FoodDays: s.Stock[world.Food] / max(s.DailyNeed(), 1),
		Forest:   w.ForestCover(), Temperature: w.Climate.Temperature / world.One,
		Drought: w.Climate.InDrought, Tier: s.Tier.String(), Events: events,
		Policy: s.Council.Policy.String(), Conserve: s.Council.Conserve,
		Families: int64(len(s.People.Households)), Treasury: s.Market.Treasury / world.One,
		Traded: s.Market.Traded / world.One, Prices: s.Market.Price, Leading: leading(s),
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
		if v := look(&w.Tiles[i]); v != r.looks[i] {
			r.looks[i] = v
			f.Tiles = append(f.Tiles, int64(i), v)
		}
	}
	r.replay.Frames = append(r.replay.Frames, f)
}

func (r *Recorder) Write(path string) error {
	data, err := json.Marshal(r.replay)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
