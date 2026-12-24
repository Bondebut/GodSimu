// Package simulation runs the world: each region's systems in order, tick by tick, and
// once a day whatever passes between regions.
package simulation

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/Bondebut/GodSimu/internal/aims"
	"github.com/Bondebut/GodSimu/internal/climate"
	"github.com/Bondebut/GodSimu/internal/council"
	"github.com/Bondebut/GodSimu/internal/diplomacy"
	"github.com/Bondebut/GodSimu/internal/divine"
	"github.com/Bondebut/GodSimu/internal/economy"
	"github.com/Bondebut/GodSimu/internal/ecosystem"
	"github.com/Bondebut/GodSimu/internal/evolution"
	"github.com/Bondebut/GodSimu/internal/fate"
	"github.com/Bondebut/GodSimu/internal/figures"
	"github.com/Bondebut/GodSimu/internal/learning"
	"github.com/Bondebut/GodSimu/internal/politics"
	"github.com/Bondebut/GodSimu/internal/population"
	"github.com/Bondebut/GodSimu/internal/race"
	"github.com/Bondebut/GodSimu/internal/religion"
	"github.com/Bondebut/GodSimu/internal/settlement"
	"github.com/Bondebut/GodSimu/internal/territory"
	"github.com/Bondebut/GodSimu/internal/trade"
	"github.com/Bondebut/GodSimu/internal/warfare"
	"github.com/Bondebut/GodSimu/internal/wildlife"
	"github.com/Bondebut/GodSimu/internal/world"
)

// System is one part of life in a region. It may only depend on the region it is
// given and on the gods, whom it must not change: no clocks, no global random
// numbers, no map iteration order, no other region. That is what lets regions run
// side by side and still give the same world every time.
type System interface {
	Name() string
	Interval() int64 // in ticks
	Execute(ctx context.Context, w *world.State) error
}

type Engine struct {
	systems []System
	// shared is what happens between regions, once a day while they stand still.
	shared []func(*world.Globe)
}

// New returns the engine with every system registered. The order is part of the
// rules: weather first, then nature, then what people make of it and believe about
// it, who among them makes a name, and last what the council decides from the
// outcome. Between regions the animals wander first, then come the gods, who rules,
// what is traded, who marches against whom, what befalls, and what the gods make of
// each other. Then all of it is held against what gods strive for, and written down.
func New() *Engine {
	return &Engine{
		systems: []System{
			climate.System{},
			ecosystem.System{},
			wildlife.System{},
			settlement.System{},
			population.System{},
			economy.System{},
			religion.System{},
			divine.System{},
			learning.System{},
			evolution.System{},
			politics.System{},
			figures.System{},
			council.System{},
		},
		shared: []func(*world.Globe){wildlife.Roam, divine.Reign, territory.Run, trade.Run, warfare.Run, fate.Run, diplomacy.Run, aims.Run, (*world.Globe).Chronicle},
	}
}

// Run advances the world. If it returns an error other than a cancelled context
// the state is half-updated and must be thrown away; continue from the last save
// instead.
func (e *Engine) Run(ctx context.Context, g *world.Globe, ticks int64) error {
	for ticks > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		// Regions are on their own until the first tick of the next day is over.
		alone := min((world.TicksPerDay-g.Tick%world.TicksPerDay)%world.TicksPerDay+1, ticks)
		if err := e.runRegions(g, alone); err != nil {
			return err
		}
		if (g.Tick+alone-1)%world.TicksPerDay == 0 {
			// The day's first tick is still going on.
			setTick(g, g.Tick+alone-1)
			for _, run := range e.shared {
				run(g)
			}
			if g.Tick%world.TicksPerDay == 0 && g.Day()%world.DaysPerMonth == 0 {
				if err := validateGods(g); err != nil {
					return fmt.Errorf("tick %d: %w", g.Tick, err)
				}
			}
			setTick(g, g.Tick+1)
		} else {
			setTick(g, g.Tick+alone)
		}
		ticks -= alone
	}
	return nil
}

func setTick(g *world.Globe, tick int64) {
	g.Tick = tick
	for _, w := range g.Regions {
		w.Tick = tick
	}
}

// runRegions gives every region to a worker. Each owns its region alone until all
// of them are done.
func (e *Engine) runRegions(g *world.Globe, ticks int64) error {
	errs := make([]error, len(g.Regions))
	run := func(i int) {
		w := g.Regions[i]
		for range ticks {
			if errs[i] = e.step(w); errs[i] != nil {
				return
			}
		}
	}
	workers := min(runtime.GOMAXPROCS(0), len(g.Regions))
	if workers == 1 {
		for i := range g.Regions {
			run(i)
		}
		return errors.Join(errs...)
	}
	var next atomic.Int64
	var wait sync.WaitGroup
	for range workers {
		wait.Go(func() {
			for i := next.Add(1) - 1; i < int64(len(g.Regions)); i = next.Add(1) - 1 {
				run(int(i))
			}
		})
	}
	wait.Wait()
	return errors.Join(errs...)
}

// step runs one tick of one region. It is not interrupted, so that all regions
// always reach the same tick.
func (e *Engine) step(w *world.State) error {
	for _, s := range e.systems {
		if w.Tick%s.Interval() != 0 {
			continue
		}
		if err := s.Execute(context.Background(), w); err != nil {
			return fmt.Errorf("region %d, tick %d: %s: %w", w.Index, w.Tick, s.Name(), err)
		}
	}
	// Reading the whole map every tick would double the cost of a tick.
	if w.Tick%world.TicksPerDay == world.TicksPerDay-1 {
		if err := Validate(w); err != nil {
			return fmt.Errorf("region %d, tick %d: %w", w.Index, w.Tick, err)
		}
	}
	w.Tick++
	return nil
}

// validateGods checks what lies between the regions.
func validateGods(g *world.Globe) error {
	for _, god := range g.Gods {
		if god.Power < 0 || god.Faith < 0 || god.Exhaustion < 0 {
			return fmt.Errorf("god %d is in debt: power %d, faith %d, exhaustion %d", god.ID, god.Power, god.Faith, god.Exhaustion)
		}
	}
	served := map[int]bool{}
	for _, c := range g.Contracts {
		if served[c.Vassal] || g.Lord(c.Suzerain) != nil || c.Suzerain == c.Vassal {
			return fmt.Errorf("god %d serves twice or is served by a vassal: %+v", c.Vassal, c)
		}
		served[c.Vassal] = true
	}
	for _, c := range g.Caravans {
		if c.Amount <= 0 {
			return fmt.Errorf("an empty caravan: %+v", c)
		}
	}
	return validateArmies(g)
}

// validateArmies checks that every soldier who is away is with an army, and that
// every town in trouble has one before it.
func validateArmies(g *world.Globe) error {
	away := map[int]int64{}
	camps := map[int]int{}
	for i := range g.Armies {
		a := &g.Armies[i]
		if a.Men <= 0 || a.Food < 0 || a.Weapons < 0 || a.Coins < 0 || a.Morale < 0 || a.Morale > world.One || away[a.Home] > 0 {
			return fmt.Errorf("an army that cannot be: %+v", *a)
		}
		p := &g.Regions[a.Home].Settlement.People
		for k := range p.Persons {
			if n := &p.Persons[k]; n.Army == a.ID {
				away[a.Home]++
				if n.Job != world.Soldier {
					return fmt.Errorf("a %s in army %d: %+v", n.Job, a.ID, *n)
				}
			}
		}
		if away[a.Home] != a.Men {
			return fmt.Errorf("%d of %d soldiers of army %d are on the roll at home", away[a.Home], a.Men, a.ID)
		}
		if a.Camped {
			camps[a.To] = a.God
		}
	}
	for i, w := range g.Regions {
		if p := &w.Settlement.People; p.Out != away[i] {
			return fmt.Errorf("region %d: %d soldiers away, %d with the armies", i, p.Out, away[i])
		}
		if by := w.Settlement.Siege.By; by != camps[i] {
			return fmt.Errorf("region %d is besieged by god %d and has the army of god %d before it", i, by, camps[i])
		}
	}
	return nil
}

// Validate reports a state that no correct rule could produce.
func Validate(w *world.State) error {
	s := &w.Settlement
	if l := &w.Wild; l.Grass < 0 || l.Grass > world.One || l.Herd < 0 || l.Pack < 0 {
		return fmt.Errorf("the wild is out of range: %+v", *l)
	}
	for c, f := range s.Figures {
		if f.Person != 0 && s.People.Person(f.Person) == nil {
			return fmt.Errorf("the %s is no longer here: %+v", world.Calling(c), f)
		}
	}
	for good, n := range s.Stock {
		if n < 0 {
			return fmt.Errorf("negative store of %s: %d", world.Good(good), n)
		}
	}
	// Going through every family is slow, and a fault there does not heal, so
	// once a month is enough to catch it.
	if w.Day()%world.DaysPerMonth == 0 {
		if err := validatePeople(w); err != nil {
			return err
		}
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
		if t.Ruin && (t.Field || t.Built()) {
			return fmt.Errorf("the ruins on tile %d are in use: %+v", i, *t)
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
func validatePeople(w *world.State) error {
	s := &w.Settlement
	p := &s.People
	var cohorts [race.MaxAge][2]int64
	members := map[int64]bool{}
	var out int64
	for i := range p.Persons {
		n := &p.Persons[i]
		if n.Devotion < 0 || n.Devotion > world.One || n.Creed != world.OldWays && s.Religion.Since[n.Creed] == 0 {
			return fmt.Errorf("person %d follows a faith that is not there: %+v", n.ID, *n)
		}
		if n.Patron < 0 || n.Patron > len(w.Gods) || (n.Patron == 0) != (n.Creed == world.OldWays) {
			return fmt.Errorf("person %d follows a god who is not there: %+v", n.ID, *n)
		}
		cohorts[n.Age][n.Sex]++
		members[n.Home] = true
		if n.Army != 0 {
			out++
		}
		if n.Spouse != 0 {
			if m := p.Person(n.Spouse); m == nil || m.Spouse != n.ID || m.Home != n.Home {
				return fmt.Errorf("person %d has a broken marriage", n.ID)
			}
		}
	}
	if cohorts != p.Cohorts || out != p.Out {
		return fmt.Errorf("the cohorts do not match the %d people, of whom %d are away", len(p.Persons), out)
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
