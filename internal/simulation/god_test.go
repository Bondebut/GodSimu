package simulation

import (
	"errors"
	"strings"
	"testing"

	"github.com/Bondebut/GodSimu/internal/divine"
	"github.com/Bondebut/GodSimu/internal/evolution"
	"github.com/Bondebut/GodSimu/internal/race"
	"github.com/Bondebut/GodSimu/internal/religion"
	"github.com/Bondebut/GodSimu/internal/world"
)

// mighty is a god who can do anything for now.
func mighty(w *world.State) {
	g := w.God
	g.Faith, g.Knowledge, g.Exhaustion, g.Power = 1_000_000*world.One, 10_000*world.One, 0, 5000*world.One
	for p := range world.PowerCount {
		g.Unlocked[p] = true
	}
}

func cast(t *testing.T, w *world.State, p world.Power, tile int) {
	t.Helper()
	if err := divine.Cast(globeOf(w), w.God, w, p, tile); err != nil {
		t.Fatalf("cast %s: %v", p, err)
	}
}

func eventCount(w *world.State, kind string) (n int) {
	for _, e := range w.Events {
		if e.Type == kind {
			n++
		}
	}
	return n
}

func TestFaithComesFromBelieversByDevotion(t *testing.T) {
	t.Parallel()
	gain := func(devotion int64, believers int) int64 {
		w := newWorld(t, 4)
		runTicks(t, w, 1)
		for i := range w.Settlement.People.Persons {
			n := &w.Settlement.People.Persons[i]
			n.Creed, n.Patron, n.Devotion = world.OldWays, 0, 0
			if i < believers {
				n.Creed, n.Patron, n.Devotion = w.Settlement.Religion.Main, w.Ruler, devotion
			}
		}
		runTicks(t, w, world.TicksPerDay)
		return w.God.FaithDay
	}
	base := gain(400, 20)
	if base <= 0 {
		t.Fatal("twenty believers gave no faith")
	}
	if got := gain(800, 20); got != 2*base {
		t.Errorf("twice the devotion gave %d, want %d", got, 2*base)
	}
	if got := gain(400, 40); got != 2*base {
		t.Errorf("twice the believers gave %d, want %d", got, 2*base)
	}
	if got := gain(400, 0); got != 0 {
		t.Errorf("nobody believes, yet %d faith came in", got)
	}
}

func TestRainSavesTheHarvestInADrought(t *testing.T) {
	t.Parallel()
	harvest := func(rain bool) int64 {
		w := newWorld(t, 2)
		w.Climate.InDrought, w.Climate.DroughtDeficit, w.Climate.DroughtUntil = true, 600, 200
		runTicks(t, w, 40*world.TicksPerDay)
		if rain {
			mighty(w)
			cast(t, w, world.Rain, 0)
		}
		runTicks(t, w, 320*world.TicksPerDay)
		for _, e := range w.DrainEvents() {
			if e.Type == "HARVEST" {
				return e.Payload["per_field"]
			}
		}
		t.Fatal("no harvest")
		return 0
	}
	dry, helped, normal := harvest(false), harvest(true), int64(0)
	w := newWorld(t, 2)
	runYears(t, w, 1)
	for _, e := range w.DrainEvents() {
		if e.Type == "HARVEST" {
			normal = e.Payload["per_field"]
		}
	}
	if helped*100 < dry*110 {
		t.Errorf("called rain raised the harvest only from %d to %d", dry, helped)
	}
	if helped >= normal {
		t.Errorf("one rain undid the whole drought: %d a field, %d in a normal year", helped, normal)
	}
}

func TestAnsweredPrayersDeepenFaithAndIgnoredOnesWearIt(t *testing.T) {
	t.Parallel()
	outcome := func(answer bool) (*world.State, int64, int64) {
		w := newWorld(t, 4)
		runTicks(t, w, 10*world.TicksPerDay)
		w.Climate.InDrought, w.Climate.DroughtDeficit, w.Climate.DroughtUntil = true, 500, 400
		runTicks(t, w, world.TicksPerDay)
		if len(w.Grace.Prayers) != 1 || w.Grace.Prayers[0].Plea != world.PleaRain {
			t.Fatalf("prayers in a drought: %+v", w.Grace.Prayers)
		}
		if answer {
			mighty(w)
			cast(t, w, world.Rain, 0)
		}
		runTicks(t, w, (divine.PrayerDays+1)*world.TicksPerDay)
		var devotion int64
		for i := range w.Settlement.People.Persons {
			devotion += w.Settlement.People.Persons[i].Devotion
		}
		return w, devotion, w.God.Reputation
	}
	kind, devoted, loved := outcome(true)
	cold, doubting, blamed := outcome(false)
	if kind.God.Answered != 1 || kind.God.Unanswered != 0 || cold.God.Answered != 0 || cold.God.Unanswered != 1 {
		t.Errorf("answered %d and %d, unanswered %d and %d",
			kind.God.Answered, cold.God.Answered, kind.God.Unanswered, cold.God.Unanswered)
	}
	if devoted <= doubting || loved <= 0 || blamed >= 0 {
		t.Errorf("devotion %d when answered, %d when not; reputation %d and %d", devoted, doubting, loved, blamed)
	}
	if len(kind.Settlement.Religion.Sites) != 1 {
		t.Error("an answered prayer left no holy ground")
	}
}

func TestRefusedMiraclesChangeNothing(t *testing.T) {
	t.Parallel()
	w := newWorld(t, 4)
	runTicks(t, w, world.TicksPerDay)
	home := w.Settlement.Y*w.Width + w.Settlement.X
	refuse := func(name string, want error, wish func() error) {
		t.Helper()
		before := fingerprint(t, w)
		if err := wish(); !errors.Is(err, want) {
			t.Errorf("%s: got %v, want %v", name, err, want)
		}
		if fingerprint(t, w) != before {
			t.Errorf("%s: a refusal changed the world", name)
		}
	}
	refuse("rain before learning it", divine.Locked, func() error { return divine.Cast(globeOf(w), w.God, w, world.Rain, 0) })
	refuse("learn the last powers first", divine.NoKnowledge, func() error { return divine.Unlock(globeOf(w), w.God, world.Restore) })
	refuse("learn on no faith", divine.NoFaith, func() error { return divine.Unlock(globeOf(w), w.God, world.Rain) })
	refuse("learn what is known", divine.Known, func() error { return divine.Unlock(globeOf(w), w.God, world.Growth) })
	refuse("offer faith nobody gave", divine.NoFaith, func() error { return divine.Offer(w.God, 1_000_000) })
	refuse("offer less than nothing", divine.NoFaith, func() error { return divine.Offer(w.God, -5) })
	refuse("unknown policy", divine.Unknown, func() error { return divine.Counsel(w.God, w, "war") })
	for _, tile := range []int{-1, 0, len(w.Tiles), 1 << 40} {
		refuse("a far tile", divine.OutOfReach, func() error { return divine.Cast(globeOf(w), w.God, w, world.Fertility, tile) })
	}
	w.God.Power = 0
	refuse("no power", divine.NoPower, func() error { return divine.Cast(globeOf(w), w.God, w, world.Growth, home) })
	mighty(w)
	refuse("nothing to restore", divine.NoEffect, func() error { return divine.Cast(globeOf(w), w.God, w, world.Restore, 0) })
	w.God.Exhaustion = world.One
	refuse("too tired", divine.Exhausted, func() error { return divine.Cast(globeOf(w), w.God, w, world.Rain, 0) })
}

func TestOverreachingExhaustsTheGod(t *testing.T) {
	t.Parallel()
	w := newWorld(t, 4)
	runYears(t, w, 5)
	mighty(w)
	first := divine.Price(w.God, w, world.Rain)
	cast(t, w, world.Rain, 0)
	if again := divine.Price(w.God, w, world.Rain); again <= first {
		t.Errorf("rain costs %d, then %d when tired", first, again)
	}
	moisture := w.Climate.Moisture
	w.God.Exhaustion = world.One - 1
	cast(t, w, world.Shield, 0)
	if eventCount(w, "DIVINE_EXHAUSTION") != 1 || w.Climate.Moisture >= moisture {
		t.Error("nature did not push back")
	}
	runTicks(t, w, 120*world.TicksPerDay)
	if w.God.Exhaustion >= world.One {
		t.Error("the god never recovers")
	}
}

func TestWrathDestroysAndIsRemembered(t *testing.T) {
	t.Parallel()
	w := newWorld(t, 4)
	runYears(t, w, 12)
	mighty(w)
	s := &w.Settlement
	houses, people, deaths := s.Houses, s.People.Total(), s.People.Deaths
	cast(t, w, world.Wrath, s.Y*w.Width+s.X)
	if s.Houses >= houses || s.People.Total() >= people || s.People.Deaths-deaths != people-s.People.Total() {
		t.Errorf("houses %d to %d, people %d to %d", houses, s.Houses, people, s.People.Total())
	}
	if w.God.Reputation >= 0 || s.Religion.Dread == 0 {
		t.Error("nobody holds the wrath against the god")
	}
	if err := Validate(w); err != nil {
		t.Fatal(err)
	}
	if err := validatePeople(w); err != nil {
		t.Fatal(err)
	}
	runYears(t, w, 3)
	if s.Tier == world.Abandoned {
		t.Error("one blow ended the village")
	}
}

func TestRestoreRebuildsTheVillage(t *testing.T) {
	t.Parallel()
	w := newWorld(t, 4)
	runYears(t, w, 12)
	mighty(w)
	s := &w.Settlement
	cast(t, w, world.Wrath, s.Y*w.Width+s.X)
	for i := range s.Buildings {
		s.Buildings[i].Condition = 100
	}
	w.God.Exhaustion = 0
	houses := s.Houses
	cast(t, w, world.Restore, 0)
	for _, b := range s.Buildings {
		if b.Condition != world.One {
			t.Errorf("%s is at %d", b.Kind, b.Condition)
		}
	}
	if s.Houses <= houses || s.Houses > houses+divine.NewHouses {
		t.Errorf("%d houses, then %d", houses, s.Houses)
	}
	if err := Validate(w); err != nil {
		t.Fatal(err)
	}
}

// TestAnythingAGodDoesIsSound throws every power at the world as often as it can
// be used, everywhere, and leaves the checking to Validate.
func TestAnythingAGodDoesIsSound(t *testing.T) {
	t.Parallel()
	for people := range race.Count {
		t.Run(race.Get(people).Key, func(t *testing.T) {
			t.Parallel()
			w := newWorldOf(t, 5, people)
			r := world.NewRand(1, 99, 0)
			worked := map[world.Power]int{}
			for day := range 25 * world.DaysPerYear {
				if day%9 == 0 {
					mighty(w)
					p := world.Power(r.Intn(int64(world.PowerCount)))
					if p == world.Wrath && r.Intn(4) > 0 {
						p = world.Restore
					}
					x := w.Settlement.X + int(r.Between(-12, 12))
					y := w.Settlement.Y + int(r.Between(-12, 12))
					if divine.Cast(globeOf(w), w.God, w, p, y*w.Width+x) == nil {
						worked[p]++
					}
					_ = divine.Decree(w.God, w, r.Intn(2) == 0)
				}
				runTicks(t, w, world.TicksPerDay)
			}
			for p := range world.PowerCount {
				if worked[p] == 0 {
					t.Errorf("%s never worked", p)
				}
			}
			t.Logf("%d people left, %v", w.Settlement.People.Total(), worked)
		})
	}
}

func TestCounselSwaysTheCouncilByAuthority(t *testing.T) {
	t.Parallel()
	policy := func(authority int64) world.Policy {
		w := newWorld(t, 4)
		runYears(t, w, 15)
		mighty(w)
		s := &w.Settlement
		s.Council.Policy, s.Council.Since = world.Balanced, 0
		if err := divine.Counsel(w.God, w, "food"); err != nil {
			t.Fatal(err)
		}
		s.People.Persons = append([]world.Person(nil), s.People.Persons...)
		if authority == 0 {
			for i := range s.People.Persons {
				s.People.Persons[i].Creed, s.People.Persons[i].Patron, s.People.Persons[i].Devotion = world.OldWays, 0, 0
			}
		}
		runTicks(t, w, 35*world.TicksPerDay)
		return s.Council.Policy
	}
	if got := policy(1); got != world.FoodFirst {
		t.Errorf("the faithful council chose %s", got)
	}
	if got := policy(0); got == world.FoodFirst {
		t.Error("a council that does not believe obeyed")
	}
}

func TestSchoolsSplit(t *testing.T) {
	t.Parallel()
	// Most villages keep one teaching all their days, so look at several.
	const seeds = 6
	var schisms [seeds]int
	t.Run("villages", func(t *testing.T) {
		for i := range seeds {
			t.Run("", func(t *testing.T) {
				t.Parallel()
				w := newWorld(t, uint64(i+1))
				for range 60 {
					runYears(t, w, 1)
					schisms[i] += eventCount(w, "SCHISM")
					w.DrainEvents()
				}
			})
		}
	})
	total := 0
	for _, n := range schisms {
		total += n
	}
	if total == 0 || total > seeds*3 {
		t.Errorf("schisms in 60 years under a silent god: %v", schisms)
	}
}

func TestDividedNeighboursQuarrel(t *testing.T) {
	t.Parallel()
	strife := func(divided bool) (n int) {
		w := newWorld(t, 1)
		runYears(t, w, 10)
		rel := &w.Settlement.Religion
		if divided {
			rel.Since[world.Dread] = w.Day()
		}
		for range 13 * 12 {
			for i := range w.Settlement.People.Persons {
				p := &w.Settlement.People.Persons[i]
				p.Patron, p.Creed, p.Devotion = 1, rel.Main, 500
				if divided && p.Home%2 == 0 {
					p.Creed = world.Dread
				}
			}
			runTicks(t, w, world.TicksPerDay*world.DaysPerMonth)
		}
		return eventCount(w, "STRIFE")
	}
	if n := strife(true); n == 0 {
		t.Error("two halves of a village believed different things for thirteen years in peace")
	}
	if n := strife(false); n != 0 {
		t.Errorf("a village of one mind quarrelled %d times", n)
	}
}

func TestOneFaithWinsConvertsAndStirsTension(t *testing.T) {
	t.Parallel()
	run := func(zealous bool) (share, tension int64) {
		w := newWorld(t, 4)
		runYears(t, w, 6)
		p := &w.Settlement.People
		rel := &w.Settlement.Religion
		rel.Since[world.Dread] = 1
		for i := range p.Persons { // a third each
			switch p.Persons[i].Home % 3 {
			case 0:
				p.Persons[i].Creed, p.Persons[i].Patron, p.Persons[i].Devotion = world.OldWays, 0, 0
			case 1:
				religion.Join(&p.Persons[i], world.Dread, w.Ruler)
			default:
				religion.Join(&p.Persons[i], rel.Main, w.Ruler)
			}
		}
		w.Grace.Authority = world.One
		if zealous {
			if err := divine.Decree(w.God, w, true); err != nil {
				t.Fatal(err)
			}
		}
		runTicks(t, w, 8*world.DaysPerMonth*world.TicksPerDay)
		return p.Followers()[rel.Main] * world.One / p.Total(), rel.Tension
	}
	free, calm := run(false)
	forced, tense := run(true)
	if forced <= free || tense <= calm {
		t.Errorf("one faith: main school %d against %d, tension %d against %d", forced, free, tense, calm)
	}
}

// TestHowPeopleLiveDecidesWhatTheyBecome gives the same village two gods.
func TestHowPeopleLiveDecidesWhatTheyBecome(t *testing.T) {
	t.Parallel()
	become := func(active bool) string {
		w := newWorld(t, 4)
		for range 30 * world.DaysPerYear {
			if active {
				divine.Care(globeOf(w), w)
				if p := divine.Price(w.God, w, world.Growth) - w.God.Power; w.God.Exhaustion < 300 && p > 0 {
					_ = divine.Offer(w.God, p*divine.FaithPerPower/world.One+1)
				}
				if w.God.Exhaustion < 300 {
					s := &w.Settlement
					_ = divine.Cast(globeOf(w), w.God, w, world.Growth, s.Y*w.Width+s.X+int(w.Day()%9))
				}
			}
			runTicks(t, w, world.TicksPerDay)
			if way := w.Settlement.Way(); way != nil {
				return way.Key
			}
		}
		return ""
	}
	if got := become(false); got != "merchant" {
		t.Errorf("without wonders they became %q", got)
	}
	if got := become(true); got != "arcane" {
		t.Errorf("amid wonders they became %q", got)
	}
}

func TestPathsAreWithinReach(t *testing.T) {
	t.Parallel()
	for id := range race.Count {
		for i, path := range race.Get(id).Paths {
			s := &world.Settlement{Race: id}
			for _, h := range path.Habits {
				s.Evolution.Habits[h] = 1_000_000
			}
			scores := evolution.Scores(s)
			for k := range scores {
				if path.Key == "" || k != i && scores[k] >= scores[i] {
					t.Errorf("%s %q cannot stand out: %v", race.Get(id).Key, path.Key, scores)
				}
			}
			s.Evolution.Path = i + 1
			if s.Way().Key != path.Key {
				t.Errorf("path %d is %q", i+1, s.Way().Key)
			}
		}
	}
}

func TestAvatarRejectsWhatDoesNotExist(t *testing.T) {
	t.Parallel()
	a := world.Avatar{Name: "  อรุณา ", Element: "fire"}
	if err := a.Complete(); err != nil || a.Name != "อรุณา" || a.Tenet() != world.Forge || a.Temper != "kind" {
		t.Errorf("%+v: %v", a, err)
	}
	for _, bad := range []world.Avatar{{Element: "plastic"}, {Name: strings.Repeat("ก", 25)}, {Epithet: "a\nb"}} {
		if bad.Complete() == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
}
