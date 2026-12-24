package economy

import "github.com/Bondebut/GodSimu/internal/world"

// Produce puts one tick of a job's labour to work in its workshops and returns
// how much of it was used. A workshop stops when its product is not wanted or
// something it needs has run out.
func Produce(s *world.Settlement, job world.Job, labour int64) int64 {
	if labour <= 0 {
		return 0
	}
	plan := Plan(s)
	// First see what every workshop could take, then share the hands fairly.
	room := make([]int64, len(s.Buildings))
	var all int64
	for i := range s.Buildings {
		b := &s.Buildings[i]
		if r := &Recipes[b.Kind]; r.Job == job && r.Make > 0 {
			slots := Blueprints[b.Kind].Slots * world.One / world.TicksPerDay
			room[i] = min(slots, workFor(r, canMake(s, r, plan.Target[r.Out]), s.Yield(b)))
			all += room[i]
		}
	}
	if all == 0 {
		return 0
	}
	var used int64
	for i := range s.Buildings {
		if room[i] == 0 {
			continue
		}
		b := &s.Buildings[i]
		r := &Recipes[b.Kind]
		// An earlier workshop may have taken what this one was counting on.
		hands := min(room[i], room[i]*labour/all, workFor(r, canMake(s, r, plan.Target[r.Out]), s.Yield(b)))
		made := hands * r.Make / r.Work * s.Yield(b) / world.One
		for good, n := range r.In {
			s.Stock[good] = max(s.Stock[good]-(made*n+r.Make-1)/r.Make, 0)
		}
		s.Stock[r.Out] += made
		if r.Out == world.Ore {
			s.Dug += made
		}
		used += hands
	}
	return used
}

// canMake is how much the goods in store allow and the plan wants.
func canMake(s *world.Settlement, r *Recipe, target int64) int64 {
	most := max(target-s.Stock[r.Out], 0)
	for good, n := range r.In {
		if n == 0 {
			continue
		}
		have := s.Stock[good]
		if world.Good(good) == world.Wood {
			have -= s.People.Total() * WinterFuel
		}
		most = min(most, max(have, 0)*r.Make/n)
	}
	return most
}

func workFor(r *Recipe, amount, efficiency int64) int64 {
	return amount * r.Work / r.Make * world.One / efficiency
}

// WearTools uses up a day's worth of the tools in use.
func WearTools(s *world.Settlement) {
	worn := min(s.Stock[world.Tools], s.Workforce()) * wear(s) / world.One / world.DaysPerYear
	s.Stock[world.Tools] -= worn
	s.Market.Worn += worn
}
