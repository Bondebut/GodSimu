package simulation

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/Bondebut/GodSimu/internal/world"
)

func newWorld(t *testing.T, seed uint64) *world.State {
	t.Helper()
	w, err := world.New(seed)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func runYears(t *testing.T, w *world.State, years int64) {
	t.Helper()
	runTicks(t, w, years*world.TicksPerYear)
}

func runTicks(t *testing.T, w *world.State, ticks int64) {
	t.Helper()
	if err := New().Run(context.Background(), w, ticks); err != nil {
		t.Fatal(err)
	}
}

// fingerprint covers the saved state and the pending events.
func fingerprint(t *testing.T, w *world.State) string {
	t.Helper()
	data, err := json.Marshal(struct {
		State  *world.State
		Events []world.Event
	}{w, w.Events})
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
	c := newWorld(t, 8)
	runYears(t, c, 15)
	if fingerprint(t, a) == fingerprint(t, c) {
		t.Fatal("different seeds gave the same world")
	}
}

func TestResumeFromSave(t *testing.T) {
	t.Parallel()
	const total = 12 * world.TicksPerYear
	whole := newWorld(t, 3)
	runTicks(t, whole, total)
	want := whole.DrainEvents()

	// Stop at awkward moments: mid-day, mid-harvest, at a new year.
	for _, stop := range []int64{1, 5*world.TicksPerYear + 200*world.TicksPerDay + 3, 9 * world.TicksPerYear} {
		w := newWorld(t, 3)
		runTicks(t, w, stop)
		got := w.DrainEvents()
		path := filepath.Join(t.TempDir(), "save.json")
		if err := w.Save(path); err != nil {
			t.Fatal(err)
		}
		back, err := world.Load(path)
		if err != nil {
			t.Fatal(err)
		}
		runTicks(t, back, total-stop)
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
	w := newWorld(t, 1)
	w.Rules++
	path := filepath.Join(t.TempDir(), "save.json")
	if err := w.Save(path); err != nil {
		t.Fatal(err)
	}
	if _, err := world.Load(path); err == nil {
		t.Fatal("a save from other rules was accepted")
	}
}

// TestVillagesEndure is the balance target: left alone for a century, a village
// grows, meets hard years, and comes through them.
func TestVillagesEndure(t *testing.T) {
	t.Parallel()
	for seed := uint64(1); seed <= 12; seed++ {
		t.Run(string(rune('a'+seed-1)), func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, seed)
			start := w.Settlement.People.Total()
			before, hungry := start, 0
			for year := int64(1); year <= 100; year++ {
				runYears(t, w, 1)
				p := &w.Settlement.People
				n := p.Total()
				if got := start + p.Births - p.Deaths + p.Immigrants - p.Emigrants; got != n {
					t.Fatalf("seed %d year %d: %d people, but the books say %d", seed, year, n, got)
				}
				if n < 50 || n > 1200 {
					t.Errorf("seed %d year %d: %d people", seed, year, n)
				}
				if n*100 < before*45 {
					t.Errorf("seed %d year %d: fell from %d to %d in a year", seed, year, before, n)
				}
				if year == 20 && n < 2*start {
					t.Errorf("seed %d: only %d people after 20 years", seed, n)
				}
				if ForestCover(w) < 5 {
					t.Errorf("seed %d year %d: the woods are gone", seed, year)
				}
				for _, e := range w.DrainEvents() {
					if e.Type == "FOOD_SHORTAGE" {
						hungry++
					}
				}
				before = n
			}
			if hungry == 0 {
				t.Errorf("seed %d: a century without one hungry year", seed)
			}
			t.Logf("seed %d: %d people, %d shortages, forest %d%%, %d of %d deaths from want", seed,
				before, hungry, ForestCover(w), w.Settlement.People.Starved, w.Settlement.People.Deaths)
		})
	}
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
				return e.Payload["per_field"], ForestCover(w)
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
	w.Settlement.Food = 0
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
	cut := ForestCover(w)
	w.Settlement.People.Cohorts = [world.MaxAge][2]int64{}
	runYears(t, w, 60)
	s := &w.Settlement
	if s.Tier != world.Abandoned || s.Houses != 0 {
		t.Errorf("empty village is %s with %d houses", s.Tier, s.Houses)
	}
	if healed := ForestCover(w); healed < cut+10 {
		t.Errorf("forest was %d%% and is %d%% after 60 years alone", cut, healed)
	}
}

func TestEverySeedHasASite(t *testing.T) {
	t.Parallel()
	for seed := range uint64(300) {
		newWorld(t, seed)
	}
}

func TestReplayFramesRebuildTheMap(t *testing.T) {
	t.Parallel()
	w := newWorld(t, 6)
	rec := NewRecorder(w)
	for range 30 {
		runTicks(t, w, world.DaysPerMonth*world.TicksPerDay)
		rec.Frame(w, w.DrainEvents())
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
	if err := New().Run(ctx, w, 5); err == nil || w.Tick != 0 {
		t.Fatalf("err %v at tick %d", err, w.Tick)
	}
}
