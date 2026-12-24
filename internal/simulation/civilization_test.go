package simulation

import (
	"testing"

	"github.com/Bondebut/GodSimu/internal/council"
	"github.com/Bondebut/GodSimu/internal/economy"
	"github.com/Bondebut/GodSimu/internal/race"
	"github.com/Bondebut/GodSimu/internal/world"
)

func TestSmithsNeedIronAndCharcoal(t *testing.T) {
	t.Parallel()
	for _, missing := range []world.Good{world.Iron, world.Charcoal} {
		s := &world.Settlement{Buildings: []world.Building{{Kind: world.Smithy, Condition: world.One}}}
		s.People.Cohorts[30][world.Male] = 100
		s.Stock[world.Iron], s.Stock[world.Charcoal] = 5*world.One, 5*world.One
		if used := economy.Produce(s, world.Smith, world.One); used == 0 || s.Stock[world.Tools] == 0 {
			t.Fatalf("a supplied smithy made nothing with %d work", used)
		}
		if made := s.Stock[world.Tools]; 5*world.One-s.Stock[world.Iron] < made {
			t.Errorf("%d tools from %d iron", made, 5*world.One-s.Stock[world.Iron])
		}
		tools := s.Stock[world.Tools]
		s.Stock[missing] = 0
		if used := economy.Produce(s, world.Smith, world.One); used != 0 || s.Stock[world.Tools] != tools {
			t.Errorf("a smithy without %s still worked", missing)
		}
	}
}

func TestLosingTheMineStopsTheChain(t *testing.T) {
	t.Parallel()
	w := newWorld(t, 4)
	runYears(t, w, 15)
	s := &w.Settlement
	before := s.Stock[world.Tools]
	if before == 0 {
		t.Fatal("no tools after 15 years")
	}
	for i := range s.Buildings {
		if s.Buildings[i].Kind == world.Mine {
			w.Tiles[s.Buildings[i].Tile].Building = world.NoBuilding
			s.Buildings = append(s.Buildings[:i], s.Buildings[i+1:]...)
			break
		}
	}
	s.Stock[world.Ore], s.Stock[world.Iron] = 0, 0
	runTicks(t, w, 3*world.TicksPerDay)
	if s.Stock[world.Tools] >= before {
		t.Errorf("%d tools before losing the ore, %d three days after", before, s.Stock[world.Tools])
	}
	runYears(t, w, 4)
	if s.Has(world.Mine) == 0 || s.Stock[world.Iron]+s.Stock[world.Ore] == 0 {
		t.Error("the village did not open a new mine")
	}
}

func TestPricesFollowSupply(t *testing.T) {
	t.Parallel()
	w := newWorld(t, 4)
	runYears(t, w, 10)
	s := &w.Settlement
	price := func(wood int64) int64 {
		s.Stock[world.Wood] = wood
		if err := (economy.System{}).Execute(t.Context(), w); err != nil {
			t.Fatal(err)
		}
		return s.Market.Price[world.Wood]
	}
	target := economy.Plan(s).Target[world.Wood]
	w.Tick++                    // not a market day
	coins := func(each int64) { // so much for everyone
		for i := range s.People.Households {
			s.People.Households[i].Coins = 0
		}
		s.Market.Treasury = each * s.People.Total()
		s.Market.CoinsIn, s.Market.CoinsOut = s.Market.Treasury, 0
	}
	coins(economy.PlentyFrom)
	if got := price(target); got < 980 || got > 1020 {
		t.Errorf("wood costs %d when supply meets demand, want its base price", got)
	}
	if got := price(target / 4); got < 1900 || got > 2100 {
		t.Errorf("wood costs %d at a quarter of the supply, want about twice the base", got)
	}
	if got := price(0); got != 4000 {
		t.Errorf("wood costs %d when there is none, want the ceiling", got)
	}
	if got := price(target * 1000); got != 250 {
		t.Errorf("wood costs %d in a glut, want the floor", got)
	}
	coins(economy.PlentyFrom + 50*world.One)
	if got := price(target); got < 1980 || got > 2020 {
		t.Errorf("wood costs %d where coins are plentiful, want about twice the base", got)
	}
}

func TestCouncilTurnsToFoodWhenStoresFail(t *testing.T) {
	t.Parallel()
	for _, held := range []bool{false, true} {
		w := newWorld(t, 4)
		runYears(t, w, 10)
		s := &w.Settlement
		if held {
			if err := s.Council.Hold("industry", w.Day()); err != nil {
				t.Fatal(err)
			}
		} else {
			s.Council.Policy, s.Council.Since = world.Balanced, 0
		}
		s.Stock[world.Food] = 0
		if u := council.Utilities(w); u[world.FoodFirst] <= u[world.Balanced] {
			t.Errorf("utilities %v with empty stores", u)
		}
		runTicks(t, w, world.TicksPerDay)
		want := world.FoodFirst
		if held {
			want = world.Industry
		}
		if s.Council.Policy != want {
			t.Errorf("held %v: policy is %s", held, s.Council.Policy)
		}
	}
}

func TestFamiliesCarryOn(t *testing.T) {
	t.Parallel()
	w := newWorld(t, 2)
	runYears(t, w, 40)
	s := &w.Settlement
	p := &s.People
	sameTrade, grown, grandchildren := 0, 0, 0
	for i := range p.Persons {
		n := &p.Persons[i]
		if n.Mother != 0 && n.Mother == n.Father {
			t.Fatalf("person %d has one parent twice", n.ID)
		}
		if m := p.Person(n.Spouse); m != nil && (m.Sex == n.Sex || n.Mother != 0 && n.Mother == m.Mother) {
			t.Errorf("person %d is married to person %d", n.ID, m.ID)
		}
		father := p.Person(n.Father)
		if father == nil {
			continue
		}
		if father.Father != 0 {
			grandchildren++
		}
		if n.Job != world.NoJob && father.Job != world.NoJob {
			grown++
			if n.Job == father.Job {
				sameTrade++
			}
		}
	}
	if grandchildren == 0 {
		t.Error("no third generation after 40 years")
	}
	if sameTrade*2 < grown {
		t.Errorf("only %d of %d working children follow their father", sameTrade, grown)
	}
	// A workshop with full stores rests for a while, so look at a whole year.
	worked := map[world.Job]bool{}
	for range world.MonthsPerYear {
		runTicks(t, w, world.DaysPerMonth*world.TicksPerDay)
		for i := range p.Persons {
			worked[p.Persons[i].Job] = true
		}
	}
	for job := world.NoJob; job < world.JobCount; job++ {
		if worked[job] == (job == world.Soldier) { // there are none in peace
			t.Errorf("somebody is a %s: %t", job, worked[job])
		}
	}
}

func TestRacesDiffer(t *testing.T) {
	t.Parallel()
	human, elf, dwarf := race.Get(race.Human), race.Get(race.Elf), race.Get(race.Dwarf)
	if elf.HumanAge(100) >= 60 || dwarf.HumanAge(70) >= 60 || human.HumanAge(60) != 60 {
		t.Error("elves and dwarves should outlive humans")
	}
	for id := range race.Count {
		r := race.Get(id)
		last := -1
		for age := range race.MaxAge {
			if r.HumanAge(age) < last {
				t.Fatalf("%s grows younger at %d", r.Key, age)
			}
			last = r.HumanAge(age)
		}
		if last < 100 {
			t.Errorf("%s can outlive the cohorts: %d human years at the end", r.Key, last)
		}
	}
	s := world.Settlement{Race: race.Dwarf}
	if s.Talent(world.Miner) <= s.Talent(world.Farmer) {
		t.Error("dwarves should mine better than they farm")
	}
}

func TestHoldRejectsUnknownPolicy(t *testing.T) {
	t.Parallel()
	var c world.Council
	if c.Hold("war", 0) == nil {
		t.Error("an unknown policy was accepted")
	}
}
