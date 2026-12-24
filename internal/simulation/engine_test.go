package simulation

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	"github.com/Bondebut/GodSimu/internal/divine"
	"github.com/Bondebut/GodSimu/internal/race"
	"github.com/Bondebut/GodSimu/internal/world"
)

func newWorld(t *testing.T, seed uint64) *world.State {
	t.Helper()
	return newWorldOf(t, seed, race.Human)
}

func newWorldOf(t *testing.T, seed uint64, people race.ID) *world.State {
	t.Helper()
	g, err := world.New(seed, people, world.Avatar{})
	if err != nil {
		t.Fatal(err)
	}
	return only(g)
}

// alone finds the world a lone region belongs to, so that tests of life in one
// region need not carry both around.
var alone sync.Map

func only(g *world.Globe) *world.State {
	alone.Store(g.Regions[0], g)
	return g.Regions[0]
}

func globeOf(w *world.State) *world.Globe {
	g, _ := alone.Load(w)
	return g.(*world.Globe)
}

func runYears(t *testing.T, w *world.State, years int64) {
	t.Helper()
	runTicks(t, w, years*world.TicksPerYear)
}

func runTicks(t *testing.T, w *world.State, ticks int64) {
	t.Helper()
	if err := New().Run(context.Background(), globeOf(w), ticks); err != nil {
		t.Fatal(err)
	}
}

// tend runs the world with a god who answers prayers by itself.
func tend(t *testing.T, w *world.State, years int64) {
	t.Helper()
	for range years * world.DaysPerYear {
		divine.Care(globeOf(w), w)
		runTicks(t, w, world.TicksPerDay)
	}
}

// fingerprint covers the saved state and the pending events.
func fingerprint(t *testing.T, w *world.State) string {
	t.Helper()
	data, err := json.Marshal(struct {
		State  *world.Globe
		Events []world.Event
	}{globeOf(w), w.Events})
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestSameSeedSameWorld(t *testing.T) {
	t.Parallel()
	a, b := newWorld(t, 7), newWorld(t, 7)
	runYears(t, a, 15)
	runYears(t, b, 15)
	if fingerprint(t, a) != fingerprint(t, b) {
		t.Fatal("two runs of the same seed differ")
	}
	c := newWorldOf(t, 7, race.Dwarf)
	runYears(t, c, 1)
	if c.Settlement.Traits().Key != "dwarf" {
		t.Fatal("asked for dwarves")
	}
	c = newWorld(t, 8)
	runYears(t, c, 15)
	if fingerprint(t, a) == fingerprint(t, c) {
		t.Fatal("different seeds gave the same world")
	}
}

func TestResumeFromSave(t *testing.T) {
	t.Parallel()
	const total = 12 * world.TicksPerYear
	// A god at work has to resume as exactly as everything else.
	run := func(w *world.State, ticks int64) {
		for range ticks {
			if w.Tick%world.TicksPerDay == 0 {
				divine.Care(globeOf(w), w)
			}
			runTicks(t, w, 1)
		}
	}
	whole := newWorld(t, 3)
	run(whole, total)
	want := whole.DrainEvents()

	// Stop at awkward moments: mid-day, mid-harvest, at a new year.
	for _, stop := range []int64{1, 5*world.TicksPerYear + 200*world.TicksPerDay + 3, 9 * world.TicksPerYear} {
		w := newWorld(t, 3)
		run(w, stop)
		got := w.DrainEvents()
		path := filepath.Join(t.TempDir(), "save.json")
		if err := globeOf(w).Save(path); err != nil {
			t.Fatal(err)
		}
		saved, err := world.Load(path)
		if err != nil {
			t.Fatal(err)
		}
		back := only(saved)
		run(back, total-stop)
		got = append(got, back.DrainEvents()...)
		if fingerprint(t, back) != fingerprint(t, whole) {
			t.Errorf("world resumed at tick %d ended differently", stop)
		}
		if a, _ := json.Marshal(got); string(a) != mustJSON(t, want) {
			t.Errorf("events of the world resumed at tick %d differ", stop)
		}
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestLoadRejectsOtherRules(t *testing.T) {
	t.Parallel()
	w := globeOf(newWorld(t, 1))
	w.Rules++
	path := filepath.Join(t.TempDir(), "save.json")
	if err := w.Save(path); err != nil {
		t.Fatal(err)
	}
	if _, err := world.Load(path); err == nil {
		t.Fatal("a save from other rules was accepted")
	}
}

// TestLoadContinuesOldRules checks that a world from the rules before these goes on
// under these, and is saved as one of them.
func TestLoadContinuesOldRules(t *testing.T) {
	t.Parallel()
	w := newWorld(t, 1)
	runYears(t, w, 2)
	g := globeOf(w)
	g.Rules = world.OldestRules
	path := filepath.Join(t.TempDir(), "save.json")
	if err := g.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := world.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Rules != world.RulesVersion {
		t.Errorf("rules version %d, want %d", loaded.Rules, world.RulesVersion)
	}
	runGlobe(t, loaded, world.DaysPerYear)
}

// TestVillagesEndure is the balance target: for a century, a village of any race
// grows, builds, meets hard years, and comes through them. It has to hold whether
// the god sleeps or answers every prayer it can.
func TestVillagesEndure(t *testing.T) {
	t.Parallel()
	for people, seeds := range [race.Count]uint64{race.Human: 12, race.Elf: 6, race.Dwarf: 6, race.Orc: 6, race.Lizardfolk: 6, race.Insectoid: 6} {
		for seed := uint64(1); seed <= seeds; seed++ {
			// Half the worlds have an attentive god.
			care := seed%2 == 0
			t.Run(fmt.Sprintf("%s-%d-care=%v", race.Get(race.ID(people)).Key, seed, care), func(t *testing.T) {
				t.Parallel()
				endure(t, newWorldOf(t, seed, race.ID(people)), care)
			})
		}
	}
	// The worst weather known: two droughts in a row in year 81.
	for people := range race.Count {
		t.Run(race.Get(people).Key+"-9", func(t *testing.T) {
			t.Parallel()
			endure(t, newWorldOf(t, 9, people), false)
		})
	}
}

func endure(t *testing.T, w *world.State, care bool) {
	s := &w.Settlement
	p := &s.People
	start := p.Total()
	before, hungry, policies := start, 0, 0
	town := false
	for year := int64(1); year <= 100; year++ {
		if care {
			tend(t, w, 1)
		} else {
			runYears(t, w, 1)
		}
		n := p.Total()
		if got := start + p.Births - p.Deaths + p.Immigrants - p.Emigrants; got != n {
			t.Fatalf("year %d: %d people, but the books say %d", year, n, got)
		}
		if n < 50 || n > 1200 {
			t.Errorf("year %d: %d people", year, n)
		}
		if n*100 < before*38 {
			t.Errorf("year %d: fell from %d to %d in a year", year, before, n)
		}
		if year == 20 {
			if n < 2*start {
				t.Errorf("only %d people after 20 years", n)
			}
			for kind := world.Sawmill; kind < world.TownHall; kind++ {
				if s.Has(kind) == 0 {
					t.Errorf("no %s after 20 years", kind)
				}
			}
			if s.Stock[world.Tools] == 0 || p.Marriages == 0 || s.Market.Traded == 0 {
				t.Errorf("after 20 years: %d tools, %d marriages, %d coins traded",
					s.Stock[world.Tools], p.Marriages, s.Market.Traded)
			}
		}
		if cover := w.ForestCover(); cover < 5 {
			t.Errorf("year %d: the woods are gone", year)
		}
		town = town || s.Tier == world.Town
		for _, e := range w.DrainEvents() {
			switch e.Type {
			case "FOOD_SHORTAGE":
				hungry++
			case "POLICY_CHANGED":
				policies++
			}
		}
		before = n
	}
	if s.Evolution.Path == 0 {
		t.Error("the civilization never became anything")
	}
	if w.God.Miracles > 0 != care {
		t.Errorf("%d miracles", w.God.Miracles)
	}
	if hungry == 0 {
		t.Error("a century without one hungry year")
	}
	if policies == 0 {
		t.Error("the council never changed its policy")
	}
	if !town {
		t.Error("never became a town")
	}
	t.Logf("%d people, %d shortages, %d changes of policy, forest %d%%, %d of %d deaths from want",
		before, hungry, policies, w.ForestCover(), p.Starved, p.Deaths)
}

func TestDroughtCutsHarvest(t *testing.T) {
	t.Parallel()
	harvest := func(drought bool) (perField, forest int64) {
		w := newWorld(t, 2)
		w.Climate.InDrought = drought
		w.Climate.DroughtDeficit = 600
		w.Climate.DroughtUntil = 200
		runYears(t, w, 1)
		for _, e := range w.DrainEvents() {
			if e.Type == "HARVEST" {
				return e.Payload["per_field"], w.ForestCover()
			}
		}
		t.Fatal("no harvest")
		return 0, 0
	}
	wet, wetForest := harvest(false)
	dry, dryForest := harvest(true)
	// The village is founded on moist soil, so the first weeks are spared.
	if dry*10 > wet*8 {
		t.Errorf("a field gave %d in a drought and %d without", dry, wet)
	}
	if dryForest > wetForest {
		t.Errorf("forest cover %d%% in a drought, %d%% without", dryForest, wetForest)
	}
}

func TestVillageSurvivesLosingItsFood(t *testing.T) {
	t.Parallel()
	w := newWorld(t, 4)
	runYears(t, w, 20)
	n := w.Settlement.People.Total()
	w.Settlement.Stock[world.Food] = 0
	w.DrainEvents()
	runYears(t, w, 1)
	after := w.Settlement.People.Total()
	if after >= n {
		t.Errorf("losing every store cost nothing: %d people, then %d", n, after)
	}
	runYears(t, w, 19)
	if later := w.Settlement.People.Total(); later < n*8/10 {
		t.Errorf("%d people before, %d after, %d nineteen years on", n, after, later)
	}
}

func TestLandHealsWhenPeopleAreGone(t *testing.T) {
	t.Parallel()
	w := newWorld(t, 5)
	runYears(t, w, 60)
	cut := w.ForestCover()
	people, market := &w.Settlement.People, &w.Settlement.Market
	people.Remove(func(*world.Person) bool { return true })
	people.Households = nil
	market.CoinsOut = market.CoinsIn - market.Treasury
	runYears(t, w, 60)
	s := &w.Settlement
	if s.Tier != world.Abandoned || s.Houses != 0 {
		t.Errorf("empty village is %s with %d houses", s.Tier, s.Houses)
	}
	if healed := w.ForestCover(); healed < cut+10 {
		t.Errorf("forest was %d%% and is %d%% after 60 years alone", cut, healed)
	}
}

func TestEverySeedHasASite(t *testing.T) {
	t.Parallel()
	for seed := range uint64(300) {
		for people := range race.Count {
			newWorldOf(t, seed, people)
		}
	}
}

func TestReplayFramesRebuildTheMap(t *testing.T) {
	t.Parallel()
	w := newWorld(t, 6)
	rec := NewRecorder(globeOf(w), w.God)
	for range 30 {
		runTicks(t, w, world.DaysPerMonth*world.TicksPerDay)
		rec.Frame(globeOf(w), w.DrainEvents())
	}
	looks := make([]int64, len(w.Tiles))
	for _, f := range rec.replay.Frames {
		for i := 0; i < len(f.Tiles); i += 2 {
			looks[f.Tiles[i]] = f.Tiles[i+1]
		}
	}
	for i := range w.Tiles {
		if want := look(&w.Tiles[i]); looks[i] != want {
			t.Fatalf("tile %d shows %d, want %d", i, looks[i], want)
		}
	}
}

func TestCancelStopsBetweenTicks(t *testing.T) {
	t.Parallel()
	w := newWorld(t, 1)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := New().Run(ctx, globeOf(w), 5); err == nil || w.Tick != 0 {
		t.Fatalf("err %v at tick %d", err, w.Tick)
	}
}
