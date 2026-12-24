package simulation

import (
	"testing"

	"github.com/Bondebut/GodSimu/internal/diplomacy"
	"github.com/Bondebut/GodSimu/internal/divine"
	"github.com/Bondebut/GodSimu/internal/learning"
	"github.com/Bondebut/GodSimu/internal/race"
	"github.com/Bondebut/GodSimu/internal/trade"
	"github.com/Bondebut/GodSimu/internal/world"
)

// newLands is a world of three continents with gods the world plays itself.
func newLands(t *testing.T, seed uint64, gods int) *world.Globe {
	t.Helper()
	g, err := world.NewWorld(seed, world.MaxContinents)
	if err != nil {
		t.Fatal(err)
	}
	for range gods {
		if _, err := g.Host(); err != nil {
			t.Fatal(err)
		}
	}
	return g
}

// savings is every coin in a town.
func savings(w *world.State) int64 {
	n := w.Settlement.Market.Treasury
	for _, h := range w.Settlement.People.Households {
		n += h.Coins
	}
	return n
}

// strike makes something befall a town today.
func strike(t *testing.T, w *world.State, kind world.OmenKind, strength int64) {
	t.Helper()
	w.Fate = append(w.Fate, world.Omen{Kind: kind, Day: w.Day(), Strength: strength})
	runTicks(t, w, world.TicksPerDay)
}

func last(t *testing.T, w *world.State, kind string) map[string]int64 {
	t.Helper()
	for i := len(w.Events) - 1; i >= 0; i-- {
		if w.Events[i].Type == kind {
			return w.Events[i].Payload
		}
	}
	t.Fatalf("no %s", kind)
	return nil
}

func TestContinentsLieApart(t *testing.T) {
	t.Parallel()
	for _, n := range []int{-1, 0, world.MaxContinents + 1} {
		if _, err := world.NewWorld(1, n); err == nil {
			t.Errorf("built a world of %d continents", n)
		}
	}
	for seed := range uint64(20) {
		g := newLands(t, seed, world.MaxStewards)
		if len(g.Regions) != world.MaxContinents*world.ContinentCols*world.ContinentRows {
			t.Fatalf("%d regions", len(g.Regions))
		}
		settled := map[int]int{}
		for i, w := range g.Regions {
			if land := g.Continent(i); int(w.Zone) != land {
				t.Fatalf("region %d of continent %d has climate %s", i, land, w.Zone)
			}
			for _, j := range g.Neighbours(i) {
				if g.Continent(i) != g.Continent(j) {
					t.Fatalf("regions %d and %d touch across the sea", i, j)
				}
			}
			if w.Settled() {
				settled[g.Continent(i)]++
			}
		}
		if len(settled) != world.MaxContinents {
			t.Errorf("seed %d: people live on %v", seed, settled)
		}
	}
}

// TestLifeOnEveryContinent is the balance target for a whole world: every climate
// and every race of it carries people for decades.
func TestLifeOnEveryContinent(t *testing.T) {
	t.Parallel()
	for seed := uint64(1); seed <= 2; seed++ {
		t.Run("", func(t *testing.T) {
			t.Parallel()
			g := newLands(t, seed, world.MaxStewards)
			seen := map[string]int{}
			for range 45 {
				runGlobe(t, g, world.DaysPerYear)
				for _, e := range g.DrainEvents() {
					seen[e.Type]++
				}
			}
			people, races := map[world.Zone]int64{}, map[race.ID]int64{}
			for _, w := range g.Regions {
				people[w.Zone] += w.Settlement.People.Total()
				races[w.Settlement.Race] += w.Settlement.People.Total()
			}
			for zone := range world.ZoneCount {
				if people[zone] < 500 {
					t.Errorf("%d people in the %s", people[zone], zone)
				}
			}
			if len(races) < 5 {
				t.Errorf("only %d races left", len(races))
			}
			for _, kind := range []string{"DISCOVERY", "ERA_BEGAN", "GOVERNMENT_CHANGED", "NEW_LEADER", "STRIKE",
				"STORM", "QUAKE", "WILDFIRE", "PLAGUE", "PLAGUE_ENDED", "BITTER_WINTER", "REFUGEES"} {
				if seen[kind] == 0 {
					t.Errorf("no %s in 45 years", kind)
				}
			}
			t.Log(people, races, seen)
		})
	}
}

func TestTheSeaNeedsHarbours(t *testing.T) {
	t.Parallel()
	g := newLands(t, 1, 0)
	for _, people := range []race.ID{race.Human, race.Orc} {
		if _, err := g.Enter(world.Avatar{}, people); err != nil {
			t.Fatal(err)
		}
	}
	var a, b *world.State
	for _, w := range g.Regions {
		switch {
		case w.Ruler == 0:
		case a == nil:
			a = w
		case b == nil && trade.Overseas(g, a, w):
			b = w
		}
	}
	if b == nil {
		t.Fatal("everyone lives on one continent")
	}
	for _, w := range []*world.State{a, b} {
		w.Settlement.Buildings = append(w.Settlement.Buildings, world.Building{Kind: world.MarketPlace, Condition: world.One})
	}
	befriend(t, g, a.Ruler, b.Ruler, world.OfferTrade, world.Terms{})
	if trade.Open(g, a, b) {
		t.Error("goods crossed the sea without a ship")
	}
	a.Settlement.Buildings = append(a.Settlement.Buildings, world.Building{Kind: world.Harbour, Condition: world.One})
	if trade.Open(g, a, b) {
		t.Error("a ship had nowhere to land")
	}
	b.Settlement.Buildings = append(b.Settlement.Buildings, world.Building{Kind: world.Harbour, Condition: world.One})
	if !trade.Open(g, a, b) {
		t.Error("two harbours cannot trade")
	}
	want(t, "enmity", diplomacy.Declare(g, a.Ruler, b.Ruler, world.Enemy), nil)
	if trade.Open(g, a, b) {
		t.Error("enemies trade by sea")
	}
}

func TestArtsComeFromWork(t *testing.T) {
	t.Parallel()
	w := newWorld(t, 2)
	runYears(t, w, 12)
	lore := &w.Settlement.Lore
	if lore.Count() == 0 || lore.Era < world.Tribal {
		t.Fatalf("%d arts and era %s after 12 years", lore.Count(), lore.Era)
	}
	*lore = world.Lore{}
	lesson := learning.Lessons[world.Rotation]
	lore.Done[world.Tilling] = lesson.Needs[world.Tilling] * world.One * 6 / 10
	if p := learning.Progress(w, world.Rotation); p != 600 {
		t.Errorf("progress is %d", p)
	}
	// Hearing of it from others is worth half the way.
	lore.Heard[world.Rotation] = true
	if learning.Progress(w, world.Rotation) < world.One {
		t.Error("hearsay does not help")
	}
	if learning.Progress(w, world.Irrigation) != 0 {
		t.Error("irrigation came before the rotation it builds on")
	}
	if learning.Within(w, world.Seafaring) != w.Coast() {
		t.Error("seafaring does not go by the coast")
	}
	w.DrainEvents()
	runTicks(t, w, world.DaysPerMonth*world.TicksPerDay)
	if !w.Settlement.Knows(world.Rotation) || last(t, w, "DISCOVERY")["heard"] != 1 {
		t.Error("nobody learnt the rotation")
	}
}

// uproar puts a town in the state in which one bloc has had enough.
func uproar(t *testing.T, w *world.State, bloc world.Bloc, kind string) map[string]int64 {
	t.Helper()
	p := &w.Settlement.Politics
	for range 100 {
		if eventCount(w, kind) > 0 {
			return last(t, w, kind)
		}
		p.Quiet = 0
		for b := range p.Mood {
			p.Mood[b] = 500
		}
		p.Mood[bloc] = -world.One
		runTicks(t, w, world.DaysPerMonth*world.TicksPerDay)
	}
	t.Fatalf("no %s", kind)
	return nil
}

func TestTheAngryAct(t *testing.T) {
	t.Parallel()
	w := newWorld(t, 3)
	runYears(t, w, 30)
	s := &w.Settlement
	p := &s.Politics
	w.DrainEvents()

	uproar(t, w, world.Commons, "RIOT")
	if days := uproar(t, w, world.Guilds, "STRIKE")["days"]; p.Strike+world.DaysPerMonth <= w.Day() || p.Strike > w.Day()+days {
		t.Error("the guilds are still at work")
	}
	uproar(t, w, world.Clergy, "DENOUNCED")
	// Every coin that changes hands is still somewhere.
	m := &s.Market
	if got := m.CoinsIn - m.CoinsOut; got != savings(w) {
		t.Errorf("%d coins in town, the books say %d", savings(w), got)
	}
}

func TestPowerFollowsWeight(t *testing.T) {
	t.Parallel()
	w := newWorld(t, 3)
	runYears(t, w, 30)
	s := &w.Settlement
	p := &s.Politics
	// Hand all the wealth to three families.
	var pot int64
	for i := range s.People.Households {
		pot += s.People.Households[i].Coins
		s.People.Households[i].Coins = 0
	}
	keep := func() {
		for i := range s.People.Households {
			pot += s.People.Households[i].Coins
			s.People.Households[i].Coins = 0
		}
		for i := range 3 {
			s.People.Households[i].Coins = pot / 3
		}
		s.People.Households[0].Coins += pot % 3
		pot = 0
	}
	p.Rule, p.Since = world.Commons, 0
	for range 5 * world.MonthsPerYear {
		keep()
		runTicks(t, w, world.DaysPerMonth*world.TicksPerDay)
		if p.Rule == world.Nobles {
			break
		}
	}
	if p.Rule != world.Nobles || eventCount(w, "GOVERNMENT_CHANGED") == 0 {
		t.Fatalf("three families own everything and the %s rule, shares %v", p.Rule, p.Share)
	}
	if s.People.Person(p.Leader) == nil {
		t.Error("a monarchy without a monarch")
	}
}

func TestGodsHaveASayInPolitics(t *testing.T) {
	t.Parallel()
	run := func(meddle func(w *world.State)) world.Politics {
		w := newWorld(t, 4)
		runYears(t, w, 20)
		mighty(w)
		meddle(w)
		runTicks(t, w, 4*world.DaysPerMonth*world.TicksPerDay)
		return w.Settlement.Politics
	}
	plain := run(func(*world.State) {})
	helped := run(func(w *world.State) {
		faith := w.God.Faith
		want(t, "backing the guilds", divine.Back(w.God, w, "guilds"), nil)
		if w.God.Faith != faith-divine.CounselFaith*world.One {
			t.Error("backing them cost nothing")
		}
	})
	if helped.Share[world.Guilds] <= plain.Share[world.Guilds] || helped.Mood[world.Guilds] <= plain.Mood[world.Guilds] {
		t.Errorf("the backing of a god did nothing: %v, %v", plain, helped)
	}
	light := run(func(w *world.State) { want(t, "lighter taxes", divine.Levy(w.God, w, -1), nil) })
	heavy := run(func(w *world.State) { want(t, "heavier taxes", divine.Levy(w.God, w, 1), nil) })
	if light.Tax >= plain.Tax || heavy.Tax <= plain.Tax {
		t.Errorf("taxes are %d, %d and %d", light.Tax, plain.Tax, heavy.Tax)
	}
	w := newWorld(t, 4)
	mighty(w)
	want(t, "an unknown group", divine.Back(w.God, w, "bakers"), divine.Unknown)
	want(t, "an unknown levy", divine.Levy(w.God, w, 5), divine.Unknown)
	w.God.Faith = 0
	want(t, "backing without faith", divine.Back(w.God, w, "guilds"), divine.NoFaith)
}

func TestDisasters(t *testing.T) {
	t.Parallel()
	w := newWorld(t, 3)
	runYears(t, w, 25)
	s := &w.Settlement

	houses := s.Houses
	strike(t, w, world.Quake, 400)
	if fell := last(t, w, "QUAKE")["houses"]; fell == 0 || s.Houses > houses-fell+1 { // one may have been finished that day
		t.Errorf("%d houses, then %d after %d fell", houses, s.Houses, fell)
	}
	strike(t, w, world.Wildfire, 400)
	if last(t, w, "WILDFIRE")["wood"] == 0 {
		t.Error("a fire burnt nothing")
	}
	strike(t, w, world.Wellspring, 0)
	if !s.Spring {
		t.Error("no spring")
	}
	s.Hungry, s.Council.Closed = false, false
	n := s.People.Total()
	strike(t, w, world.Refugees, 0)
	if came := last(t, w, "REFUGEES")["people"]; came == 0 || s.People.Total() < n+came-5 {
		t.Errorf("%d people, then %d after %d came", n, s.People.Total(), came)
	}
	strike(t, w, world.Bitter, 0)
	if w.Climate.BitterUntil <= w.Day() {
		t.Error("the winter is mild")
	}
}

// TestPlaguesPass checks that a plague kills, ends, is counted apart from hunger,
// leaves people immune for a while, and that medicine makes it milder.
func TestPlaguesPass(t *testing.T) {
	t.Parallel()
	taken := func(medicine bool) (all int64) {
		for seed := uint64(1); seed <= 3; seed++ {
			w := newWorld(t, seed)
			runYears(t, w, 25)
			s := &w.Settlement
			s.Immune = 0
			w.DrainEvents()
			strike(t, w, world.Plague, 800)
			if s.Sick == 0 {
				t.Fatal("nobody fell ill")
			}
			for days := 0; s.Sick > 0; days++ {
				s.Lore.Known[world.Medicine] = medicine
				runTicks(t, w, world.TicksPerDay)
				if days > world.DaysPerYear {
					t.Fatal("the plague never ends")
				}
			}
			dead := last(t, w, "PLAGUE_ENDED")["dead"]
			if dead > s.People.Total()/3 {
				t.Errorf("the plague took %d and left %d", dead, s.People.Total())
			}
			all += dead
			strike(t, w, world.Plague, 800)
			if s.Sick > 0 {
				t.Error("those who came through it fell ill at once")
			}
		}
		return all
	}
	without, with := taken(false), taken(true)
	if without == 0 || with >= without {
		t.Errorf("plagues took %d without medicine and %d with it", without, with)
	}
}
