package simulation

import (
	"github.com/Bondebut/GodSimu/internal/divine"
	"github.com/Bondebut/GodSimu/internal/warfare"
	"github.com/Bondebut/GodSimu/internal/world"
)

// SiegeView is soldiers from elsewhere before a town or inside it.
type SiegeView struct {
	By   int   `json:"by"` // god
	Men  int64 `json:"men"`
	Days int64 `json:"days"` // since they came
	Tile int   `json:"tile"` // where their tents are
	Held bool  `json:"held"`
	Worn int64 `json:"worn"` // of the defence, per thousand
	// Left is the days before the town falls if every day is like today, or zero if
	// it never would.
	Left int64 `json:"left"`
}

func viewSiege(g *world.Globe, w *world.State) *SiegeView {
	q := &w.Settlement.Siege
	if q.By == 0 {
		return nil
	}
	out := &SiegeView{By: q.By, Days: g.Day() - q.Since, Tile: q.Tile, Held: q.Fallen != 0, Worn: q.Worn}
	for i := range g.Armies {
		if a := &g.Armies[i]; a.Camped && a.To == w.Index && a.God == q.By {
			out.Men += a.Men
		}
	}
	if gain := warfare.Gain(g, w, warfare.Push(g, w)); gain > 0 && !out.Held {
		out.Left = (world.One - q.Worn + gain - 1) / gain
	}
	return out
}

// ArmyView is an army as it can be seen on the map. What it carries and how it feels
// are known only to the god it fights for.
type ArmyView struct {
	God    int   `json:"god"`
	Home   int   `json:"home"` // region
	To     int   `json:"to"`
	Men    int64 `json:"men"`
	Gone   int64 `json:"gone"` // share of the way, per thousand
	Days   int64 `json:"days"` // left to go
	Camped bool  `json:"camped"`
	Back   bool  `json:"back"`
	Help   bool  `json:"help"` // it comes to help

	Lost     int64  `json:"lost,omitempty"`
	Captain  string `json:"captain,omitempty"`
	FoodDays int64  `json:"food_days,omitempty"`
	Arms     int64  `json:"arms,omitempty"` // how many of them are armed, per thousand
	Morale   int64  `json:"morale,omitempty"`
}

func viewArmies(g *world.Globe, you *world.God) []ArmyView {
	day := g.Day()
	out := []ArmyView{}
	for i := range g.Armies {
		a := &g.Armies[i]
		v := ArmyView{
			God: a.God, Home: a.Home, To: a.To, Men: a.Men, Camped: a.Camped, Back: a.Back, Help: warfare.Helps(g, a),
			Gone: world.Clamp((day-a.Left)*world.One/max(a.Due-a.Left, 1), 0, world.One), Days: max(a.Due-day, 0),
		}
		if s := &g.Regions[a.Home].Settlement; a.God == you.ID {
			v.Lost, v.FoodDays, v.Morale = a.Set-a.Men, a.Food/max(a.Men*warfare.Ration, 1), a.Morale
			v.Arms = min(a.Weapons/max(a.Men, 1), world.One)
			if n := s.People.Person(a.Captain); n != nil {
				v.Captain = s.FullName(n)
			}
		}
		out = append(out, v)
	}
	return out
}

// WarView is what the town on screen could bring to a fight, and where its soldiers
// could go. Of a town that is not yours it tells no more than what can be seen from
// outside.
type WarView struct {
	Threat   string        `json:"threat"`
	Soldiers int64         `json:"soldiers"` // at home
	Wanted   int64         `json:"wanted"`   // there and away
	Away     int64         `json:"away"`
	Weapons  int64         `json:"weapons"`
	Barracks bool          `json:"barracks"`
	Walls    int64         `json:"walls"`           // how sound they are, per thousand
	Guard    *warfare.Host `json:"guard,omitempty"` // what an enemy would find
	Call     *CallView     `json:"call,omitempty"`
	Targets  []TargetView  `json:"targets"`
}

// CallView is the word of a god that has not been followed yet.
type CallView struct {
	To    int            `json:"to"`   // region
	Days  int64          `json:"days"` // before nobody speaks of it any more
	Lacks []warfare.Lack `json:"lacks"`
}

// TargetView is a town that soldiers could march to: one of an enemy, or a friend's
// that is besieged.
type TargetView struct {
	Region int   `json:"region"`
	Help   bool  `json:"help"`
	Days   int64 `json:"days"` // of the way there
	Men    int64 `json:"men"`  // who would go
	Foes   int64 `json:"foes"` // soldiers they would find there, roughly
	Walled bool  `json:"walled"`
	// Odds weighs everyone who is on the way or has been called on against what waits
	// for them there, One being a match.
	Odds int64 `json:"odds"`
	// Why is what keeps any soldiers of yours from going there.
	Why string `json:"why,omitempty"`
}

// rough is a number as it looks from afar.
func rough(n int64) int64 { return (n + 2) / 5 * 5 }

func viewWar(g *world.Globe, god *world.God, w *world.State) WarView {
	s := &w.Settlement
	out := WarView{
		Threat: s.Watch.Threat.String(), Soldiers: s.Soldiers(), Barracks: s.Has(world.Barracks) > 0, Walls: s.Strength(world.Walls),
		Targets: []TargetView{},
	}
	if !w.Settled() || w.Ruler != god.ID {
		out.Soldiers = rough(out.Soldiers)
		return out
	}
	out.Wanted, out.Away, out.Weapons = s.Muster(), s.People.Out, s.Stock[world.Weapons]/world.One
	guard := warfare.Defence(w)
	out.Guard = &guard
	if o := &s.Watch; o.Target != 0 {
		to := g.Regions[o.Target-1]
		out.Call = &CallView{To: to.Index, Days: o.Until - g.Day(), Lacks: append([]warfare.Lack{}, warfare.Lacks(g, w, to)...)}
	}
	for _, to := range g.Regions {
		err := warfare.Business(g, god.ID, to)
		if to == w || !to.Settled() || err == divine.NotAtWar || err == divine.NoEffect {
			continue
		}
		days, open := warfare.Way(g, w, to, god.ID)
		if err == nil && !open {
			err = warfare.NoWay
		}
		t := TargetView{Region: to.Index, Help: g.Stance(god.ID, to.Ruler) != world.War, Days: days, Walled: to.Settlement.Strength(world.Walls) > 0}
		if err != nil {
			t.Why = err.Error()
		} else {
			men, foes := warfare.Ready(w), warfare.Expected(to)
			t.Men, t.Foes, t.Odds = men.Men, rough(foes.Men), warfare.Odds(g, w, to)
			if t.Help {
				t.Foes = to.Settlement.Siege.Men
			}
		}
		out.Targets = append(out.Targets, t)
	}
	return out
}
