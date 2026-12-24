package world

import "github.com/Bondebut/GodSimu/internal/race"

const BedsPerHouse = 6

func (s *Settlement) Traits() *race.Race { return race.Get(s.Race) }

// DailyNeed is the food everyone at home eats in a day at full rations,
// milli-rations.
func (s *Settlement) DailyNeed() int64 {
	r, need := s.Traits(), int64(0)
	for age := range s.People.Cohorts {
		need += (s.People.Cohorts[age][Female] + s.People.Cohorts[age][Male]) * r.Need(age)
	}
	return need - s.People.away(r.Need)
}

// Workforce is the work the settlement can do in a day, milli-worker-days.
func (s *Settlement) Workforce() int64 {
	r, work := s.Traits(), int64(0)
	for age := range s.People.Cohorts {
		work += (s.People.Cohorts[age][Female] + s.People.Cohorts[age][Male]) * r.Ability(age)
	}
	return work - s.People.away(r.Ability)
}

// away adds up something about everyone who is out with an army, by age.
func (p *Population) away(of func(age int) int64) int64 {
	if p.Out == 0 {
		return 0
	}
	var n int64
	for i := range p.Persons {
		if p.Persons[i].Army != 0 {
			n += of(p.Persons[i].Age)
		}
	}
	return n
}

// Labour is the work one person can do at their job in a day, milli-worker-days.
// Those away with an army do none.
func (s *Settlement) Labour(n *Person) int64 {
	if n.Army != 0 {
		return 0
	}
	work := s.Traits().Ability(n.Age) * (One + n.Skill*SkillGain) / One * s.Talent(n.Job) / One
	if n.Devotion >= CreedFrom && n.Creed.honours(n.Job) {
		work = work * (One + CreedGain) / One
	}
	return work
}

// ToolCover is the share of the workers who have a tool, per thousand.
func (s *Settlement) ToolCover() int64 {
	return min(s.Stock[Tools]*One/max(s.Workforce(), 1), One)
}

// FoodOutlook compares the days the food in sight will feed everyone with the
// days it has to last.
func (w *State) FoodOutlook() (lasts, wait int64) {
	s := &w.Settlement
	f := &s.Farm
	food, wait := s.Stock[Food], w.DaysToHarvest()
	switch w.Season() {
	case Summer:
		// The standing crop shows what autumn will bring. If it is failing, the
		// store has to stretch across next year too.
		grown := min(f.Growth/(w.DayOfYear()+1), One)
		food += f.Fields * f.YieldGuess * grown / One
		wait += DaysPerYear
	case Autumn:
		food += f.Crop - f.Gathered
		wait = 3*DaysPerYear/2 - w.DayOfYear()
	}
	return food / max(s.DailyNeed(), 1), wait
}
