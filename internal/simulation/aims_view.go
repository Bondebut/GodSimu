package simulation

import (
	"github.com/Bondebut/GodSimu/internal/aims"
	"github.com/Bondebut/GodSimu/internal/economy"
	"github.com/Bondebut/GodSimu/internal/world"
)

// WonderView describes one kind of wonder to the viewer. Goods are in whole units.
type WonderView struct {
	Building int         `json:"building"` // number of the kind
	Key      string      `json:"key"`
	Art      int         `json:"art"`
	Near     int         `json:"near"` // building
	Woods    int64       `json:"woods"`
	People   int64       `json:"people"`
	Iron     bool        `json:"iron"` // and so a smelter
	Cost     world.Stock `json:"cost"`
	Faith    int64       `json:"faith"`
}

func viewWonders() []WonderView {
	var out []WonderView
	for _, k := range world.Wonders() {
		plan, ground := &economy.Blueprints[k], economy.GroundFor(k)
		v := WonderView{
			Building: int(k), Key: k.String(), Art: int(economy.Calls[k]) - 1, Near: int(ground.Near), Woods: ground.Woods,
			People: plan.People, Iron: plan.Cost[world.Iron] > 0, Faith: aims.VisionFaith,
		}
		for good, n := range plan.Cost {
			v.Cost[good] = n / world.One
		}
		out = append(out, v)
	}
	return out
}

// AimsView is what a god has done and could do next, and how far the world has come
// together.
type AimsView struct {
	Deeds   []DeedView  `json:"deeds"`
	Feats   []FeatView  `json:"feats"`
	Wonders []PlaceView `json:"wonders"`
	Work    *WorkView   `json:"work,omitempty"`
}

// DeedView leaves out nothing, but a goal of zero cannot be reached in this world.
type DeedView struct {
	Key   string `json:"key"`
	Have  int64  `json:"have"`
	Goal  int64  `json:"goal"`
	Faith int64  `json:"faith"`
	Day   int64  `json:"day"` // it was done, plus one, or zero
}

type FeatView struct {
	Key  string `json:"key"`
	Have int64  `json:"have"`
	Goal int64  `json:"goal"`
	Led  int    `json:"led"` // whoever does most for it
	Day  int64  `json:"day"`
}

// PlaceView is where a wonder stands or, while it does not, what the town on screen
// lacks for it.
type PlaceView struct {
	Region int            `json:"region"` // -1 for nowhere yet
	God    int            `json:"god"`
	Day    int64          `json:"day"`
	Lacks  []economy.Lack `json:"lacks"`
}

// WorkView is the wonder the town on screen dreams of or is building.
type WorkView struct {
	Building int   `json:"building"`
	Tile     int   `json:"tile"` // -1 while it is only a dream
	Done     int64 `json:"done"` // of the work, or of the goods to be saved up, per thousand
	Days     int64 `json:"days"` // before the dream fades
}

func viewAims(g *world.Globe, god *world.God, w *world.State) AimsView {
	var out AimsView
	for d, mark := range aims.Deeds(g, god) {
		out.Deeds = append(out.Deeds, DeedView{
			Key: world.Deed(d).String(), Have: min(mark.Have, mark.Goal), Goal: mark.Goal, Faith: aims.Rewards[d], Day: god.Deeds[d],
		})
	}
	for f := range world.FeatCount {
		mark, led := aims.Progress(g, f)
		done := g.Feats[f]
		if done.Day > 0 {
			led = done.Led
		}
		out.Feats = append(out.Feats, FeatView{Key: f.String(), Have: min(mark.Have, mark.Goal), Goal: mark.Goal, Led: led, Day: done.Day})
	}
	for _, k := range world.Wonders() {
		if at := g.Stands(k); at.Day > 0 {
			out.Wonders = append(out.Wonders, PlaceView{Region: at.Region, God: at.God, Day: at.Day, Lacks: []economy.Lack{}})
			continue
		}
		out.Wonders = append(out.Wonders, PlaceView{Region: -1, Lacks: append([]economy.Lack{}, economy.Lacks(w, k)...)})
	}
	s := &w.Settlement
	switch vision := w.Grace.Vision; {
	case s.Project.Kind.Wonder() && s.Project.Started:
		out.Work = &WorkView{
			Building: int(s.Project.Kind), Tile: s.Project.Tile,
			Done: s.Project.Work * world.One / economy.Blueprints[s.Project.Kind].Work,
		}
	case vision.Kind.Wonder():
		saved := int64(world.One)
		for good, n := range economy.Blueprints[vision.Kind].Cost {
			if n > 0 {
				saved = min(saved, s.Stock[good]*world.One/n)
			}
		}
		out.Work = &WorkView{Building: int(vision.Kind), Tile: -1, Done: saved, Days: vision.Until - w.Day()}
	}
	return out
}
