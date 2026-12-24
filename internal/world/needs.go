package world

const BedsPerHouse = 6

// DailyNeed is the food everyone eats in a day at full rations, milli-rations.
func (s *Settlement) DailyNeed() int64 {
	p := &s.People
	return p.Count(0, 4)*400 + p.Count(5, 14)*700 + p.Count(15, 59)*1000 + p.Count(60, MaxAge-1)*800
}

// Workforce is the work the settlement can do in a day, milli-worker-days.
func (s *Settlement) Workforce() int64 {
	p := &s.People
	return p.Count(10, 14)*500 + p.Count(15, 59)*1000 + p.Count(60, 69)*500
}
