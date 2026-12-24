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
	Wood        int64         `json:"wood"`
	Forest      int64         `json:"forest"` // percent
	Temperature int64         `json:"temperature"`
	Drought     bool          `json:"drought"`
	Tier        string        `json:"tier"`
	Events      []world.Event `json:"events,omitempty"`
	// Tiles is a flat list of index, look, index, look...
	Tiles []int64 `json:"tiles"`
}

type Recorder struct {
	replay Replay
	looks  []int64
}

// NewRecorder starts a recording at the world as it stands. Pending events are
// left for the caller to drain into the next frame.
func NewRecorder(w *world.State) *Recorder {
	r := &Recorder{looks: make([]int64, len(w.Tiles))}
	r.replay = Replay{
		Version: 1, Seed: w.Seed, Name: w.Settlement.Name,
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
// 20 for a field under crop, or 100 for each house.
func look(t *world.Tile) int64 {
	v := min(t.Trees/(100*world.One), 9)
	switch {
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
		FoodDays: s.Food / max(s.DailyNeed(), 1), Wood: s.Wood / world.One,
		Forest: ForestCover(w), Temperature: w.Climate.Temperature / world.One,
		Drought: w.Climate.InDrought, Tier: s.Tier.String(), Events: events,
		Tiles: []int64{},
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

// ForestCover is the wood standing within the settlement's reach, as a percent
// of what that land could carry.
func ForestCover(w *world.State) int64 {
	s := &w.Settlement
	var trees, limit int64
	for y := range w.Height {
		for x := range w.Width {
			t := w.At(x, y)
			if t.Biome == world.Forest && world.Distance(s.X, s.Y, x, y) <= world.Reach {
				trees += t.Trees
				limit += t.TreeCap()
			}
		}
	}
	if limit == 0 {
		return 0
	}
	return trees * 100 / limit
}
