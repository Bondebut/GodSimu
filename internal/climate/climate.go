// Package climate simulates one weather for the whole region.
package climate

import (
	"context"

	"github.com/Bondebut/GodSimu/internal/world"
)

const (
	DroughtChance = 90 // per thousand, each year
	DroughtMin    = 120
	DroughtMax    = 300
	// How much rain a drought takes away, One being all of a normal year's.
	DeficitMin = 350
	DeficitMax = 650
	// CalledRain is what a miracle adds to the rain while it lasts, and RainDebt
	// what the sky holds back for a while afterwards.
	CalledRain = 900
	RainDebt   = 150
)

// Mean temperature of each month in milli-degrees, from early spring.
var monthly = [world.MonthsPerYear]int64{8000, 12000, 16000, 20000, 23000, 22000, 17000, 11000, 6000, 1000, -1000, 3000}

type System struct{}

func (System) Name() string    { return "climate" }
func (System) Interval() int64 { return 2 * world.TicksPerDay }

func (System) Execute(_ context.Context, w *world.State) error {
	c := &w.Climate
	r := world.NewRand(w.Seed, world.StreamClimate, w.Tick)
	day := w.Day()

	if w.DayOfYear() == 0 && w.Year() > 1 && !c.InDrought && r.Intn(1000) < DroughtChance {
		c.DroughtUntil = day + r.Between(DroughtMin, DroughtMax)
		c.DroughtDeficit = r.Between(DeficitMin, DeficitMax)
		c.InDrought = true
		w.Emit("DROUGHT_STARTED", map[string]int64{"rain_lost_percent": c.DroughtDeficit / 10})
	}
	if c.InDrought && day >= c.DroughtUntil {
		c.InDrought = false
		w.Emit("DROUGHT_ENDED", nil)
	}

	// Slide between the middles of neighbouring months.
	pos := w.DayOfYear() + world.DaysPerYear - world.DaysPerMonth/2
	m, into := pos/world.DaysPerMonth%world.MonthsPerYear, pos%world.DaysPerMonth
	from, to := monthly[m], monthly[(m+1)%world.MonthsPerYear]
	c.Temperature = from + (to-from)*into/world.DaysPerMonth + r.Between(-3000, 3000)

	// Wet and dry spells last a few weeks.
	c.RainAnomaly = c.RainAnomaly*9/10 + r.Between(-180, 180)
	c.Rain = world.One + c.RainAnomaly
	if c.InDrought {
		c.Rain -= c.DroughtDeficit
	}
	switch god := &w.Grace; {
	case day < god.RainUntil:
		c.Rain += CalledRain
	case day < god.DryUntil && !c.InDrought:
		c.Rain -= RainDebt
	}
	c.Rain = world.Clamp(c.Rain, 0, 2*world.One)

	// Soil water follows the rain slowly, and heat dries it.
	target := world.Clamp(c.Rain*700/world.One-max(c.Temperature-15000, 0)/100, 0, world.One)
	c.Moisture += (target - c.Moisture) / 10
	return nil
}
