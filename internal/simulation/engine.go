// Package simulation runs the world's systems in order, one tick at a time.
package simulation

import (
	"context"
	"fmt"

	"github.com/Bondebut/GodSimu/internal/climate"
	"github.com/Bondebut/GodSimu/internal/council"
	"github.com/Bondebut/GodSimu/internal/divine"
	"github.com/Bondebut/GodSimu/internal/economy"
	"github.com/Bondebut/GodSimu/internal/ecosystem"
	"github.com/Bondebut/GodSimu/internal/evolution"
	"github.com/Bondebut/GodSimu/internal/population"
	"github.com/Bondebut/GodSimu/internal/race"
	"github.com/Bondebut/GodSimu/internal/religion"
	"github.com/Bondebut/GodSimu/internal/settlement"
	"github.com/Bondebut/GodSimu/internal/world"
)

// System is one part of the world. It may only depend on the state it is given:
// no clocks, no global random numbers, no map iteration order.
type System interface {
	Name() string
	Interval() int64 // in ticks
	Execute(ctx context.Context, w *world.State) error
}

type Engine struct{ systems []System }

// New returns the engine with every system registered. The order is part of the
// rules: weather first, then nature, then what people make of it and believe about
// it, and last what the council decides from the outcome.
func New() *Engine {
	return &Engine{systems: []System{
		climate.System{},
		ecosystem.System{},
		settlement.System{},
		population.System{},
		economy.System{},
		religion.System{},
		divine.System{},
		evolution.System{},
		council.System{},
	}}
}

// Step runs one tick. If it returns an error the state is half-updated and must
// be thrown away; continue from the last save instead.
func (e *Engine) Step(ctx context.Context, w *world.State) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	for _, s := range e.systems {
		if w.Tick%s.Interval() != 0 {
			continue
		}
		if err := s.Execute(ctx, w); err != nil {
			return fmt.Errorf("tick %d: %s: %w", w.Tick, s.Name(), err)
		}
	}
	// Reading the whole map every tick would double the cost of a tick.
	if w.Tick%world.TicksPerDay == world.TicksPerDay-1 {
		if err := Validate(w); err != nil {
			return fmt.Errorf("tick %d: %w", w.Tick, err)
		}
	}
	w.Tick++
	return nil
}

func (e *Engine) Run(ctx context.Context, w *world.State, ticks int64) error {
	for range ticks {
		if err := e.Step(ctx, w); err != nil {
			return err
		}
	}
	return nil
}

// Validate reports a state that no correct rule could produce.
func Validate(w *world.State) error {
	s := &w.Settlement
	for good, n := range s.Stock {
		if n < 0 {
			return fmt.Errorf("negative store of %s: %d", world.Good(good), n)
		}
	}
	// Going through every family is slow, and a fault there does not heal, so
	// once a month is enough to catch it.
	if w.Day()%world.DaysPerMonth == 0 {
		if err := validatePeople(s); err != nil {
			return err
		}
	}
	if g := &w.God; g.Power < 0 || g.Faith < 0 || g.Exhaustion < 0 {
		return fmt.Errorf("the god is in debt: power %d, faith %d, exhaustion %d", g.Power, g.Faith, g.Exhaustion)
	}
	sites := len(s.Buildings)
	for _, b := range s.Buildings {
		if w.Tiles[b.Tile].Building != b.Kind {
			return fmt.Errorf("no %s on tile %d", b.Kind, b.Tile)
		}
	}
	if s.Project.Started {
		sites++
		if w.Tiles[s.Project.Tile].Building != s.Project.Kind {
			return fmt.Errorf("no %s going up on tile %d", s.Project.Kind, s.Project.Tile)
		}
	}
	var houses int64
	for i := range w.Tiles {
		t := &w.Tiles[i]
		if t.Trees < 0 || t.Trees > t.TreeCap() || t.Soil < 0 || t.Soil > t.SoilMax {
			return fmt.Errorf("tile %d out of range: %+v", i, *t)
		}
		if t.Building != world.NoBuilding {
			sites--
		}
		if t.Built() && t.Field || t.Houses > 0 && t.Building != world.NoBuilding {
			return fmt.Errorf("tile %d is used twice: %+v", i, *t)
		}
		if t.Sacred && (t.Field || t.Houses > 0) {
			return fmt.Errorf("holy ground on tile %d is in use: %+v", i, *t)
		}
		houses += t.Houses
	}
	if sites != 0 {
		return fmt.Errorf("the map has %d fewer building sites than the books", sites)
	}
	if houses != s.Houses {
		return fmt.Errorf("%d houses on the map, %d on the books", houses, s.Houses)
	}
	return nil
}

// validatePeople checks that the two levels of detail agree, that families hang
// together and that no coin has appeared or vanished.
func validatePeople(s *world.Settlement) error {
	p := &s.People
	var cohorts [race.MaxAge][2]int64
	members := map[int64]bool{}
	for i := range p.Persons {
		n := &p.Persons[i]
		if n.Devotion < 0 || n.Devotion > world.One || n.Creed != world.OldWays && s.Religion.Since[n.Creed] == 0 {
			return fmt.Errorf("person %d follows a faith that is not there: %+v", n.ID, *n)
		}
		cohorts[n.Age][n.Sex]++
		members[n.Home] = true
		if n.Spouse != 0 {
			if m := p.Person(n.Spouse); m == nil || m.Spouse != n.ID || m.Home != n.Home {
				return fmt.Errorf("person %d has a broken marriage", n.ID)
			}
		}
	}
	if cohorts != p.Cohorts {
		return fmt.Errorf("the cohorts do not match the %d people", len(p.Persons))
	}
	coins := s.Market.Treasury
	for _, h := range p.Households {
		if h.Coins < 0 || !members[h.ID] {
			return fmt.Errorf("household %d is empty or in debt: %d", h.ID, h.Coins)
		}
		delete(members, h.ID)
		coins += h.Coins
	}
	if len(members) > 0 {
		return fmt.Errorf("%d households are missing", len(members))
	}
	if want := s.Market.CoinsIn - s.Market.CoinsOut; coins != want || s.Market.Treasury < 0 {
		return fmt.Errorf("%d coins in the village, %d on the books", coins, want)
	}
	return nil
}
