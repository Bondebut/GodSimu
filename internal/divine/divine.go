// Package divine is what the god is, receives and can do. A god never gives
// orders to anyone; it changes the conditions people live under and pays for it.
package divine

import (
	"context"

	"github.com/Bondebut/GodSimu/internal/religion"
	"github.com/Bondebut/GodSimu/internal/world"
)

const (
	// FaithPerPower is the faith given up for one unit of power.
	FaithPerPower = 20
	// FaithFades is the days in which unused faith would all be forgotten at the
	// rate of the first day. It keeps a large following from piling up endless
	// faith.
	FaithFades = 180
	// OwnPower is the power that comes back each day without any faith, up to
	// OwnPowerMax, milli-units, so that a forgotten god can begin again.
	OwnPower    = 300
	OwnPowerMax = 100 * world.One

	// Activity is how much more faith the believers give, per thousand, with
	// enough priests, with a sound temple, and for each holy place.
	ActivityMinistry = 500
	ActivityTemple   = 300
	ActivitySite     = 100

	// Rested is the exhaustion that wears off in a day.
	Rested = 3
	// WonderFades is the days it takes to lose one part in a thousand of the
	// memory of miracles.
	WonderFades = 8

	// PriestLearns is the knowledge one priest gathers for the god in a day,
	// milli-units.
	PriestLearns = 40

	// PrayerDays is how long people wait for an answer, and PrayerRest how long
	// before they ask for the same thing again.
	PrayerDays = 60
	PrayerRest = 180
)

// System runs the god's own day.
type System struct{}

func (System) Name() string    { return "divine" }
func (System) Interval() int64 { return world.TicksPerDay }

func (System) Execute(_ context.Context, w *world.State) error {
	g, s := &w.God, &w.Settlement
	g.Exhaustion = max(g.Exhaustion-Rested, 0)
	if w.Day()%WonderFades == 0 {
		g.Wonder = max(g.Wonder-1, 0)
	}
	if w.DayOfYear()%world.DaysPerMonth == 0 {
		g.Reputation -= g.Reputation / 40
	}
	g.FaithDay = faithGain(s)
	g.Faith += g.FaithDay - g.Faith/FaithFades
	standing(w)
	if g.Power < OwnPowerMax {
		g.Power = min(g.Power+OwnPower, OwnPowerMax)
	}
	g.Knowledge += learn(g, s.People.Priests()*PriestLearns)
	hearPrayers(w)
	return nil
}

func learn(g *world.God, n int64) int64 {
	if g.Avatar.Temper == "wise" {
		return n * 5 / 4
	}
	return n
}

// faithGain is believers x devotion x activity for one day. Each believer counts
// for as much as they believe.
func faithGain(s *world.Settlement) int64 {
	var devotion int64
	for i := range s.People.Persons {
		if n := &s.People.Persons[i]; n.Creed != world.OldWays {
			devotion += n.Devotion
		}
	}
	return devotion * Activity(s) / world.One
}

// Activity is how busy the religious life is, One being private prayer alone.
func Activity(s *world.Settlement) int64 {
	a := world.One + ActivityMinistry*s.Ministry()/world.One + ActivitySite*int64(len(s.Religion.Sites))
	for i := range s.Buildings {
		if b := &s.Buildings[i]; b.Kind == world.Temple {
			a += ActivityTemple * b.Efficiency() / world.One
		}
	}
	if way := s.Way(); way != nil {
		a = a * (world.One + way.Faith) / world.One
	}
	return a
}

// standing works out the god's influence and authority from who believes.
func standing(w *world.State) {
	g, s := &w.God, &w.Settlement
	var devotion int64
	believers := s.People.Believers()
	for i := range s.People.Persons {
		devotion += s.People.Persons[i].Devotion
	}
	share := believers * world.One / max(s.People.Total(), 1)
	g.Influence = share * (500 + devotion/max(believers, 1)/2) / world.One
	voice := 400 + 400*s.Ministry()/world.One
	if s.Has(world.Temple) > 0 {
		voice += 200
	}
	g.Authority = g.Influence * voice / world.One
}

// hearPrayers raises a plea when people are in need, and lets the unanswered ones
// turn into doubt.
func hearPrayers(w *world.State) {
	g, s := &w.God, &w.Settlement
	day := w.Day()
	kept := g.Prayers[:0]
	for _, p := range g.Prayers {
		if day < p.Until {
			kept = append(kept, p)
			continue
		}
		g.Unanswered++
		g.Quiet[p.Plea] = day + PrayerRest
		g.Reputation = max(g.Reputation-30, -world.One)
		religion.Stir(s, -60)
		w.Emit("PRAYER_UNANSWERED", map[string]int64{"plea": int64(p.Plea)})
	}
	g.Prayers = kept
	if s.People.Believers() == 0 {
		return
	}
	need := [world.PleaCount]bool{
		world.PleaRain:   w.Climate.InDrought && day >= g.RainUntil && w.Season() != world.Winter,
		world.PleaFood:   s.Hungry,
		world.PleaWarmth: s.People.Warmth < 850_000 && w.Season() == world.Winter && day >= g.HearthUntil,
		world.PleaWoods:  w.ForestCover() < 45,
	}
	for plea, asked := range need {
		if !asked || day < g.Quiet[plea] || waiting(g, world.Plea(plea)) {
			continue
		}
		g.Prayers = append(g.Prayers, world.Prayer{Plea: world.Plea(plea), Until: day + PrayerDays})
		w.Emit("PRAYER", map[string]int64{"plea": int64(plea), "days": PrayerDays})
	}
}

func waiting(g *world.God, plea world.Plea) bool {
	for _, p := range g.Prayers {
		if p.Plea == plea {
			return true
		}
	}
	return false
}
