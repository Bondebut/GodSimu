package world

// The world calendar. One world day is 30 real minutes and one world year is
// 7.5 real days, so a tick is 5 real minutes.
const (
	TicksPerDay   = 6
	DaysPerMonth  = 30
	MonthsPerYear = 12
	DaysPerSeason = 90
	DaysPerYear   = DaysPerMonth * MonthsPerYear
	TicksPerYear  = TicksPerDay * DaysPerYear
)

type Season int

const (
	Spring Season = iota
	Summer
	Autumn
	Winter
)

func (s Season) String() string {
	return [...]string{"spring", "summer", "autumn", "winter"}[s]
}

// Day is the number of whole days since the world began.
func (w *State) Day() int64 { return w.Tick / TicksPerDay }

// Year is the current year, counted from 1.
func (w *State) Year() int64 { return w.Day()/DaysPerYear + 1 }

// DayOfYear is 0 on the first day of spring.
func (w *State) DayOfYear() int64 { return w.Day() % DaysPerYear }

// Month is 0 for the first month of spring.
func (w *State) Month() int64 { return w.DayOfYear() / DaysPerMonth }

func (w *State) Season() Season { return Season(w.DayOfYear() / DaysPerSeason) }

// DaysToHarvest is how long the food in store has to last. The crop comes in all
// through autumn, so there is no wait then.
func (w *State) DaysToHarvest() int64 {
	if w.Season() == Autumn {
		return 0
	}
	return (2*DaysPerSeason - w.DayOfYear() + DaysPerYear) % DaysPerYear
}
