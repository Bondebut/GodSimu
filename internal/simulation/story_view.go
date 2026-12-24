package simulation

import (
	"github.com/Bondebut/GodSimu/internal/race"
	"github.com/Bondebut/GodSimu/internal/world"
)

// WildView is the animal life of the region on screen, in heads.
type WildView struct {
	Herd   int64 `json:"herd"`
	Pack   int64 `json:"pack"`
	Range  int64 `json:"range"`  // the herd that the land could feed
	Grass  int64 `json:"grass"`  // 0 to One
	Hunted int64 `json:"hunted"` // over the last year
}

func viewWild(w *world.State) WildView {
	l := &w.Wild
	return WildView{Herd: l.Herd / world.One, Pack: l.Pack / world.One, Range: l.Range / world.One, Grass: l.Grass, Hunted: l.Bag / world.One}
}

// FigureView is a living person of note.
type FigureView struct {
	Calling string `json:"calling"`
	Name    string `json:"name"`
	Age     int    `json:"age"`
	Job     string `json:"job"`
	Years   int64  `json:"years"` // since they became known
}

func viewFigures(w *world.State) []FigureView {
	s := &w.Settlement
	out := []FigureView{}
	for c, f := range s.Figures {
		if n := s.People.Person(f.Person); n != nil {
			out = append(out, FigureView{
				Calling: world.Calling(c).String(), Name: s.FullName(n), Age: n.Age, Job: n.Job.String(),
				Years: (w.Day() - f.Since) / world.DaysPerYear,
			})
		}
	}
	return out
}

// Story is what there is to tell: the lines of history that the viewer has not read
// yet, and every ruin in the world if there is news of any of them.
type Story struct {
	Annals    []world.Entry `json:"annals,omitempty"`    // of the town on screen
	Chronicle []world.Entry `json:"chronicle,omitempty"` // of the world
	Ruins     []RuinView    `json:"ruins,omitempty"`
}

// RuinView is a fallen town. Of those older than memory nobody knows more than what
// can be seen from afar until someone has been there.
type RuinView struct {
	Region  int    `json:"region"`
	X       int    `json:"x"`
	Y       int    `json:"y"`
	Known   bool   `json:"known"`
	Ancient bool   `json:"ancient"`
	Great   bool   `json:"great"` // whether a monument still stands
	Name    string `json:"name,omitempty"`
	Race    string `json:"race,omitempty"`
	Era     string `json:"era,omitempty"`
	End     string `json:"end,omitempty"`
	People  int64  `json:"people,omitempty"`
	Founded int64  `json:"founded,omitempty"` // day
	Fell    int64  `json:"fell,omitempty"`
	Found   int64  `json:"found,omitempty"` // day it was explored, plus one
	By      int    `json:"by"`              // region they came from
	Arts    []int  `json:"arts,omitempty"`
}

func viewRuins(g *world.Globe) []RuinView {
	out := []RuinView{}
	for i, w := range g.Regions {
		for _, r := range w.Ruins {
			v := RuinView{Region: i, X: r.X, Y: r.Y, Ancient: r.Ancient(), Great: r.Great(), Known: !r.Ancient() || r.Found > 0}
			if v.Known {
				v.Name, v.Race, v.Era, v.End, v.People = r.Name, race.Get(r.Race).Key, r.Era.String(), r.End.String(), r.People
				v.Founded, v.Fell, v.Found, v.By = r.Founded, r.Fell, r.Found, r.By
				for a, knew := range r.Arts {
					if knew {
						v.Arts = append(v.Arts, a)
					}
				}
			}
			out = append(out, v)
		}
	}
	return out
}

// story is what is new since the last frame.
func (l *Lens) story(g *world.Globe, w *world.State) Story {
	out := Story{Annals: w.Annals.After(l.town), Chronicle: g.Annals.After(l.world)}
	l.town, l.world = w.Annals.Written, g.Annals.Written
	var now [2]int
	for _, in := range g.Regions {
		for i := range in.Ruins {
			now[0]++
			if in.Ruins[i].Found > 0 {
				now[1]++
			}
		}
	}
	if now != l.ruins {
		l.ruins, out.Ruins = now, viewRuins(g)
	}
	return out
}
