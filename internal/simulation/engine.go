// Package simulation runs the world's systems in order, one tick at a time.
package simulation

import (
	"context"
	"fmt"

	"github.com/Bondebut/GodSimu/internal/climate"
	"github.com/Bondebut/GodSimu/internal/ecosystem"
	"github.com/Bondebut/GodSimu/internal/population"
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
// rules: weather first, then nature, then what people make of it.
func New() *Engine {
	return &Engine{systems: []System{
		climate.System{},
		ecosystem.System{},
		settlement.System{},
		population.System{},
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
	if s.Food < 0 || s.Wood < 0 {
		return fmt.Errorf("negative store: food %d, wood %d", s.Food, s.Wood)
	}
	for age, c := range s.People.Cohorts {
		if c[0] < 0 || c[1] < 0 {
			return fmt.Errorf("negative number of people aged %d", age)
		}
	}
	var houses int64
	for i := range w.Tiles {
		t := &w.Tiles[i]
		if t.Trees < 0 || t.Trees > t.TreeCap() || t.Soil < 0 || t.Soil > t.SoilMax {
			return fmt.Errorf("tile %d out of range: %+v", i, *t)
		}
		houses += t.Houses
	}
	if houses != s.Houses {
		return fmt.Errorf("%d houses on the map, %d on the books", houses, s.Houses)
	}
	return nil
}
