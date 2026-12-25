// Package population ages people, and decides births, deaths and moves.
package population

import (
	"context"

	"github.com/Bondebut/GodSimu/internal/figures"
	"github.com/Bondebut/GodSimu/internal/race"
	"github.com/Bondebut/GodSimu/internal/world"
)

// Yearly chance of death for a well-fed person, per thousand.
func mortality(age int) int64 {
	switch {
	case age == 0:
		return 120
	case age < 5:
		return 30
	case age < 15:
		return 6
	case age < 50:
		return 10
	case age < 60:
		return 25
	case age < 70:
		return 60
	case age < 80:
		return 120
	}
	return 250
}

const (
	// BirthRate is births per thousand well-fed wives of 16 to 44 per year, in
	// human years.
	BirthRate = 260
	// StarvingDeaths is the daily chance of death with no food at all, per
	// hundred thousand.
	StarvingDeaths = 800
	// FreezingDeaths is the same for no fuel at all.
	FreezingDeaths = 200
	// SickDeaths is the same at the height of a plague, for one usual person.
	SickDeaths = 170
	// Healed is the share of the usual deaths, and Nursed of those from sickness,
	// that are left where medicine is known, per thousand.
	Healed = 880
	Nursed = 500

	wellFed = 850_000

	ArrivalChance  = 250 // per thousand, each month outside winter
	ArrivalReserve = 120 // days of food left at harvest that draw newcomers
	leaveBelow     = 800_000
	// LeaveRate is the chance each month that a hungry family leaves, per
	// thousand. The poor are twice as likely to go.
	LeaveRate = 50
	// CrowdedLeave is the same where the land has no fields left for more people,
	// at a crowding of One: they go before the hunger comes. CrowdedBirths is how
	// much less often children are born there, per thousand.
	CrowdedLeave  = 6
	CrowdedBirths = 200
)

type System struct{}

func (System) Name() string    { return "population" }
func (System) Interval() int64 { return world.TicksPerDay }

func (System) Execute(_ context.Context, w *world.State) error {
	s := &w.Settlement
	if s.Tier == world.Abandoned {
		return nil
	}
	r := world.NewRand(w.Seed, world.StreamPopulation, w.Tick)
	if w.DayOfYear() == 0 && w.Tick > 0 {
		s.People.Birthday()
		for i := range s.People.Persons {
			if n := &s.People.Persons[i]; n.Job != world.NoJob {
				n.Skill = min(n.Skill+1, world.MaxSkill)
			}
		}
	}
	deaths(r, w)
	births(r, s)
	if w.DayOfYear()%world.DaysPerMonth == 0 && w.Tick > 0 {
		weddings(w)
		migrate(w)
	}
	updateTier(w)
	return nil
}

func deaths(r *world.Rand, w *world.State) {
	s := &w.Settlement
	p, traits := &s.People, s.Traits()
	const daily = world.PerBillion / 1000 / world.DaysPerYear
	want := shortfall(p.Nutrition)*StarvingDeaths*10 + shortfall(p.Warmth)*FreezingDeaths*10
	plague := s.Sick * SickDeaths * 10 * traits.Frail / world.One
	healed := int64(world.One)
	if s.Knows(world.Medicine) {
		plague, healed = plague*Nursed/world.One, Healed
	}
	if w.Grace.ShieldUntil > w.Day() {
		want, plague = want/2, plague/2
	}
	dead := map[int64]bool{}
	for i := range p.Persons {
		n := &p.Persons[i]
		age := traits.HumanAge(n.Age)
		extra, ill := want, plague
		if age < 5 || age >= 60 {
			extra, ill = extra*3/2, ill*3/2
		}
		usual := mortality(age) * daily * traits.Pace(n.Age) / world.One * healed / world.One
		if age >= 100 || n.Age >= race.MaxAge-1 {
			usual = world.PerBillion
		}
		if n.Army != 0 {
			extra, ill = 0, 0 // they eat from their own packs
		}
		roll := r.Intn(world.PerBillion)
		if roll >= usual+extra+ill {
			continue
		}
		dead[n.ID] = true
		p.Deaths++
		switch {
		case roll >= usual+extra:
			s.Taken++
		case roll >= usual:
			p.Starved++
		}
	}
	if len(dead) > 0 {
		Bury(w, dead)
	}
}

// shortfall is 0 for people who have enough and One for people with nothing. It
// is squared so that a small lack does little harm.
func shortfall(level int64) int64 {
	lack := max(wellFed-level, 0) * world.One / wellFed
	return lack * lack / world.One
}

func births(r *world.Rand, s *world.Settlement) {
	p, traits := &s.People, s.Traits()
	total := p.Total()
	if total == 0 {
		return
	}
	rate := int64(BirthRate) * (world.PerBillion / 1000) / world.DaysPerYear
	rate = rate * world.Ramp(p.Nutrition, 500_000, wellFed) / world.One
	// Families without a roof of their own have half as many children.
	housed := min(s.Houses*world.BedsPerHouse, total)
	rate = rate * (total + housed) / (2 * total) * traits.Births / world.One
	rate = rate * (world.One - s.Farm.Crowding*CrowdedBirths/world.One) / world.One
	for i := range int(total) {
		n := &p.Persons[i]
		if age := traits.HumanAge(n.Age); n.Sex != world.Female || n.Spouse == 0 || age < 16 || age >= 45 {
			continue
		}
		if p.Out > 0 && (n.Army != 0 || p.Person(n.Spouse).Army != 0) {
			continue
		}
		if r.Intn(world.PerBillion) >= rate*traits.Pace(n.Age)/world.One {
			continue
		}
		child := world.Person{
			Home: n.Home, Mother: n.ID, Father: n.Spouse,
			Given: int(r.Intn(int64(len(traits.Given)))), Sex: world.Sex(r.Intn(2)),
		}
		p.Add(child)
		p.Births++
	}
}

func migrate(w *world.State) {
	s := &w.Settlement
	p := &s.People
	r := world.NewRand(w.Seed, world.StreamMigration, w.Tick)

	if p.Nutrition < leaveBelow {
		leave(w, r, LeaveRate)
		return
	}

	if s.Farm.Crowding > 0 {
		if w.Season() != world.Winter {
			leave(w, r, CrowdedLeave*s.Farm.Crowding/world.One)
		}
		return
	}

	free := s.Houses*world.BedsPerHouse - p.Total()
	if s.Council.Closed || w.Season() == world.Winter || free < 4 || s.Stock[world.Food] < s.DailyNeed()*(w.DaysToHarvest()+ArrivalReserve) ||
		r.Intn(1000) >= ArrivalChance {
		return
	}
	came := Welcome(w, r, min(r.Between(1, 2+p.Total()/100), free/4))
	w.Emit("FAMILIES_ARRIVED", map[string]int64{"people": came, "population": p.Total()})
}

// Welcome settles families from beyond the known world and returns how many people
// came. Each is two adults and two children. Ages are drawn in human years.
func Welcome(w *world.State, r *world.Rand, families int64) int64 {
	traits := w.Settlement.Traits()
	for range families {
		adult := func() int { return traits.Adult + int(r.Between(5, 20))*(traits.Elder-traits.Adult)/45 }
		child := func() int { return max(int(r.Between(1, 12))*traits.Adult/15, 1) }
		w.Settle(r, adult(), adult(), []int{child(), child()})
	}
	w.Settlement.People.Immigrants += families * 4
	return families * 4
}

// leave sends some families away, for hunger or for want of land. Whoever the town
// looks up to is begged to stay, and does.
func leave(w *world.State, r *world.Rand, rate int64) {
	s := &w.Settlement
	p := &s.People
	stays := map[int64]bool{}
	for _, f := range s.Figures {
		if n := p.Person(f.Person); n != nil {
			stays[n.Home] = true
		}
	}
	gone := map[int64]bool{}
	for i := range p.Households {
		h := &p.Households[i]
		chance := rate
		if h.Coins < world.CoinsPerSettler {
			chance *= 2
		}
		gone[h.ID] = r.Intn(1000) < chance && !stays[h.ID]
	}
	if left := Leave(w, gone); left > 0 {
		kind := "PEOPLE_LEFT"
		if p.Nutrition >= leaveBelow {
			kind = "LAND_SEEKERS"
		}
		w.Emit(kind, map[string]int64{"people": left, "population": p.Total()})
	}
}

// Leave sends the chosen households out onto the road with all they own, and
// returns how many people went. Those with someone away in an army wait for them.
func Leave(w *world.State, gone map[int64]bool) int64 {
	s := &w.Settlement
	p := &s.People
	for i := range p.Persons {
		if p.Persons[i].Army != 0 {
			delete(gone, p.Persons[i].Home)
		}
	}
	figures.Depart(w, gone)
	for i := range p.Households {
		h := &p.Households[i]
		if !gone[h.ID] {
			continue
		}
		family := world.Family{Name: h.Name, Coins: h.Coins}
		for k := range p.Persons {
			if p.Persons[k].Home == h.ID {
				family.Members = append(family.Members, p.Persons[k])
			}
		}
		s.Abroad.Leaving = append(s.Abroad.Leaving, family)
		s.Market.CoinsOut += h.Coins
		h.Coins = 0
	}
	before := p.Total()
	p.Remove(func(n *world.Person) bool { return gone[n.Home] })
	closeEmpty(s)
	left := before - p.Total()
	p.Emigrants += left
	return left
}

// Arrive takes in families from elsewhere. They bring their coins, their faith,
// their trades and their good name.
func Arrive(w *world.State, families []world.Family) int64 {
	s := &w.Settlement
	p := &s.People
	var came int64
	for _, f := range families {
		home := p.AddHousehold(f.Name, f.Coins)
		s.Market.CoinsIn += f.Coins
		// Relatives elsewhere are out of touch from now on.
		ids := map[int64]int64{}
		first := len(p.Persons)
		for _, n := range f.Members {
			old := n.ID
			n.Home = home
			ids[old] = p.Add(n)
			came++
		}
		for i := first; i < len(p.Persons); i++ {
			n := &p.Persons[i]
			n.Mother, n.Father, n.Spouse = ids[n.Mother], ids[n.Father], ids[n.Spouse]
			figures.Greet(w, n.ID)
		}
	}
	p.Immigrants += came
	return came
}

// updateTier promotes on people, food, housing and public buildings together. Demotion waits until
// numbers fall well below the threshold, so the title does not flicker.
func updateTier(w *world.State) {
	s := &w.Settlement
	n := s.People.Total()
	before := s.Tier
	s.Peak = max(s.Peak, n)
	if n == 0 {
		w.Fall(ending(w))
		return
	}
	secure := s.Stock[world.Food] >= s.DailyNeed()*90 && s.Houses*world.BedsPerHouse*10 >= n*9
	switch {
	case s.Tier == world.Outpost && n >= 100 && secure:
		s.Tier = world.Village
	case s.Tier == world.Village && n >= 400 && secure && s.Has(world.MarketPlace) > 0 && s.Has(world.TownHall) > 0:
		s.Tier = world.Town
	case s.Tier == world.Village && n < 70:
		s.Tier = world.Outpost
	case s.Tier == world.Town && n < 300:
		s.Tier = world.Village
	}
	if s.Tier != before {
		w.Emit("TIER_CHANGED", map[string]int64{"from": int64(before), "to": int64(s.Tier), "population": n})
	}
}

// ending is what the last of the people died of.
func ending(w *world.State) world.End {
	s := &w.Settlement
	switch {
	case s.Sick > 0:
		return world.Sickness
	case s.People.Nutrition < 600_000:
		return world.Famine
	case s.People.Warmth < 600_000:
		return world.Frost
	}
	return world.Dwindled
}

// Forsake has everyone pack up and go, and leaves the town to fall down. Soldiers
// who are away hear of it and join their families on the road.
func Forsake(w *world.State, end world.End) int64 {
	p := &w.Settlement.People
	for i := range p.Persons {
		p.Persons[i].Army = 0
	}
	p.Out = 0
	all := map[int64]bool{}
	for _, h := range w.Settlement.People.Households {
		all[h.ID] = true
	}
	left := Leave(w, all)
	w.Fall(end)
	return left
}
