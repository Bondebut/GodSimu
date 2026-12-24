// Package population ages people, and decides births, deaths and moves.
package population

import (
	"context"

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
	// BirthRate is births per thousand well-fed women of 16 to 44 per year.
	BirthRate = 200
	// StarvingDeaths is the daily chance of death with no food at all, per
	// hundred thousand.
	StarvingDeaths = 800
	// FreezingDeaths is the same for no fuel at all.
	FreezingDeaths = 200

	wellFed = 850_000

	ArrivalChance  = 250 // per thousand, each month outside winter
	ArrivalReserve = 120 // days of food left at harvest that draw newcomers
	leaveBelow     = 800_000
	LeaveRate      = 80 // per thousand of the hungry, each month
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
		birthday(&s.People)
	}
	deaths(r, &s.People)
	births(r, s)
	if w.DayOfYear()%world.DaysPerMonth == 0 && w.Tick > 0 {
		migrate(w)
	}
	updateTier(w)
	return nil
}

// birthday moves everyone up a year on the first day of spring.
func birthday(p *world.Population) {
	last := world.MaxAge - 1
	for sex := range 2 {
		p.Deaths += p.Cohorts[last][sex]
	}
	copy(p.Cohorts[1:], p.Cohorts[:last])
	p.Cohorts[0] = [2]int64{}
}

func deaths(r *world.Rand, p *world.Population) {
	hunger := shortfall(p.Nutrition) * StarvingDeaths * 10
	cold := shortfall(p.Warmth) * FreezingDeaths * 10
	for age := range p.Cohorts {
		extra := hunger + cold
		if age < 5 || age >= 60 {
			extra = extra * 3 / 2
		}
		usual := mortality(age) * (world.PerBillion / 1000) / world.DaysPerYear
		for sex := range p.Cohorts[age] {
			n := p.Cohorts[age][sex]
			old := r.Binomial(n, usual)
			hungry := r.Binomial(n-old, extra)
			p.Cohorts[age][sex] -= old + hungry
			p.Deaths += old + hungry
			p.Starved += hungry
		}
	}
}

// shortfall is 0 for people who have enough and One for people with nothing. It
// is squared so that a small lack does little harm.
func shortfall(level int64) int64 {
	lack := max(wellFed-level, 0) * world.One / wellFed
	return lack * lack / world.One
}

func births(r *world.Rand, s *world.Settlement) {
	p := &s.People
	total := p.Total()
	if total == 0 {
		return
	}
	var mothers int64
	for age := 16; age < 45; age++ {
		mothers += p.Cohorts[age][world.Female]
	}
	rate := int64(BirthRate) * (world.PerBillion / 1000) / world.DaysPerYear
	rate = rate * world.Ramp(p.Nutrition, 500_000, wellFed) / world.One
	// Families without a roof of their own have half as many children.
	housed := min(s.Houses*world.BedsPerHouse, total)
	rate = rate * (total + housed) / (2 * total)
	born := r.Binomial(mothers, rate)
	girls := r.Binomial(born, world.PerBillion*49/100)
	p.Cohorts[0][world.Female] += girls
	p.Cohorts[0][world.Male] += born - girls
	p.Births += born
}

func migrate(w *world.State) {
	s := &w.Settlement
	p := &s.People
	r := world.NewRand(w.Seed, world.StreamMigration, w.Tick)

	if p.Nutrition < leaveBelow {
		var left int64
		for age := range p.Cohorts {
			for sex := range p.Cohorts[age] {
				n := r.Binomial(p.Cohorts[age][sex], LeaveRate*(world.PerBillion/1000))
				p.Cohorts[age][sex] -= n
				left += n
			}
		}
		if left > 0 {
			p.Emigrants += left
			w.Emit("PEOPLE_LEFT", map[string]int64{"people": left, "population": p.Total()})
		}
		return
	}

	free := s.Houses*world.BedsPerHouse - p.Total()
	if w.Season() == world.Winter || free < 4 || s.Food < s.DailyNeed()*(w.DaysToHarvest()+ArrivalReserve) ||
		r.Intn(1000) >= ArrivalChance {
		return
	}
	// Each family is two adults and two children.
	families := min(r.Between(1, 2+p.Total()/100), free/4)
	for range families {
		p.Cohorts[r.Between(20, 35)][world.Female]++
		p.Cohorts[r.Between(20, 35)][world.Male]++
		p.Cohorts[r.Between(1, 12)][r.Intn(2)]++
		p.Cohorts[r.Between(1, 12)][r.Intn(2)]++
	}
	p.Immigrants += families * 4
	w.Emit("FAMILIES_ARRIVED", map[string]int64{"people": families * 4, "population": p.Total()})
}

// updateTier promotes on people, food and housing together. Demotion waits until
// numbers fall well below the threshold, so the title does not flicker.
func updateTier(w *world.State) {
	s := &w.Settlement
	n := s.People.Total()
	before := s.Tier
	secure := s.Food >= s.DailyNeed()*90 && s.Houses*world.BedsPerHouse*10 >= n*9
	switch {
	case n == 0:
		s.Tier = world.Abandoned
	case s.Tier == world.Outpost && n >= 100 && secure:
		s.Tier = world.Village
	case s.Tier == world.Village && n >= 400 && secure:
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
