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
	// ActivityMonument and ActivityTheology are what a monument to the gods and a
	// studied faith add to all of that. A spring of magic counts like the latter.
	ActivityMonument = 300
	ActivityTheology = 100
	// ActivityCathedral is what the great cathedral adds, and Shelved how much more
	// its ruler learns from the priests of a town with the great library.
	ActivityCathedral = 250
	Shelved           = 500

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

	// Afar is the share of the faith given outside the god's seat that reaches
	// it, per thousand. It keeps a large realm from growing ever faster.
	Afar = 600
)

// System counts the faithful of one region and hears its prayers.
type System struct{}

func (System) Name() string    { return "divine" }
func (System) Interval() int64 { return world.TicksPerDay }

func (System) Execute(_ context.Context, w *world.State) error {
	g := &w.Grace
	if w.Day()%WonderFades == 0 {
		g.Wonder = max(g.Wonder-1, 0)
	}
	standing(w)
	hearPrayers(w)
	return nil
}

// Reign runs the gods' own day, once every region has finished its part.
func Reign(g *world.Globe) {
	for _, god := range g.Gods {
		god.Exhaustion = max(god.Exhaustion-Rested, 0)
		if g.Day()%world.DaysPerMonth == 0 {
			god.Reputation -= god.Reputation / 40
		}
		god.FaithDay, god.Influence = 0, 0
		for _, w := range g.Regions {
			grace := &w.Grace
			if w.Ruler == god.ID {
				god.Shame(-grace.Renown)
				god.Unanswered += grace.Unanswered
				grace.Renown, grace.Unanswered = 0, 0
				read := world.One + Shelved*w.Settlement.Strength(world.GreatLibrary)/world.One
				god.Knowledge += learn(god, w.Settlement.People.Priests()*PriestLearns*read/world.One)
			}
			flock := grace.Flock(god.ID)
			god.FaithDay += faithGain(w, god, flock.Devotion)
			god.Influence = max(god.Influence, flock.Influence)
		}
		god.Faith += god.FaithDay - god.Faith/FaithFades
		if god.Power < OwnPowerMax {
			god.Power = min(god.Power+OwnPower, OwnPowerMax)
		}
	}
	for _, w := range g.Regions {
		if w.Ruler == 0 {
			w.Grace.Renown, w.Grace.Unanswered = 0, 0
		}
	}
}

func learn(g *world.God, n int64) int64 {
	if g.Avatar.Temper == "wise" {
		return n * 5 / 4
	}
	return n
}

// faithGain is believers x devotion x activity for one day. Each believer counts
// for as much as they believe. Priests and temple serve only the ruler.
func faithGain(w *world.State, god *world.God, devotion int64) int64 {
	if w.Ruler == god.ID {
		devotion = devotion * Activity(&w.Settlement) / world.One
	}
	if w.Index != god.Seat {
		devotion = devotion * Afar / world.One
	}
	return devotion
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
	extra := world.Boons[s.Politics.Rule].Faith + ActivityMonument*s.Strength(world.Monument)/world.One
	extra += ActivityCathedral * s.Strength(world.Cathedral) / world.One
	if s.Knows(world.Theology) {
		extra += ActivityTheology
	}
	if s.Spring {
		extra += ActivityTheology
	}
	a = a * (world.One + extra) / world.One
	return a
}

// standing works out how much each god means here, and the ruler's influence and
// authority.
func standing(w *world.State) {
	g, s := &w.Grace, &w.Settlement
	flocks := make([]world.Flock, len(w.Gods))
	for i := range s.People.Persons {
		if n := &s.People.Persons[i]; n.Patron != 0 {
			flocks[n.Patron-1].People++
			flocks[n.Patron-1].Devotion += n.Devotion
		}
	}
	old := g.Flocks
	g.Flocks = nil
	for i, f := range flocks {
		if f.People == 0 {
			continue
		}
		f.God = i + 1
		share := f.People * world.One / max(s.People.Total(), 1)
		f.Influence = share * (500 + f.Devotion/f.People/2) / world.One
		for _, before := range old {
			if before.God == f.God {
				f.Control = before.Control
			}
		}
		g.Flocks = append(g.Flocks, f)
	}
	voice := 400 + 400*s.Ministry()/world.One
	if s.Has(world.Temple) > 0 {
		voice += 200
	}
	g.Influence = g.Flock(w.Ruler).Influence
	g.Authority = g.Influence * voice / world.One
}

// hearPrayers raises a plea when people are in need, and lets the unanswered ones
// turn into doubt.
func hearPrayers(w *world.State) {
	g, s := &w.Grace, &w.Settlement
	day := w.Day()
	kept := g.Prayers[:0]
	for _, p := range g.Prayers {
		if p.Plea == world.PleaSafety && s.Siege.By == 0 {
			continue // they were spared, whoever they owe it to
		}
		if day < p.Until {
			kept = append(kept, p)
			continue
		}
		g.Unanswered++
		g.Quiet[p.Plea] = day + PrayerRest
		g.Renown -= 30
		religion.Stir(s, w.Ruler, -60)
		w.Emit("PRAYER_UNANSWERED", map[string]int64{"plea": int64(p.Plea)})
	}
	g.Prayers = kept
	// Whoever believes may pray, and any god may answer.
	if s.People.Believers() == 0 {
		return
	}
	need := [world.PleaCount]bool{
		world.PleaRain:   w.Climate.InDrought && day >= g.RainUntil && w.Season() != world.Winter,
		world.PleaFood:   s.Hungry,
		world.PleaWarmth: s.People.Warmth < 850_000 && w.Season() == world.Winter && day >= g.HearthUntil,
		world.PleaWoods:  w.ForestCover() < 45,
		world.PleaHealth: s.Sick > 150,
		world.PleaSafety: s.Besieged() && day >= g.ShieldUntil,
	}
	for plea, asked := range need {
		if !asked || day < g.Quiet[plea] || waiting(g, world.Plea(plea)) {
			continue
		}
		g.Prayers = append(g.Prayers, world.Prayer{Plea: world.Plea(plea), Until: day + PrayerDays})
		w.Emit("PRAYER", map[string]int64{"plea": int64(plea), "days": PrayerDays})
	}
}

func waiting(g *world.Grace, plea world.Plea) bool {
	for _, p := range g.Prayers {
		if p.Plea == plea {
			return true
		}
	}
	return false
}
