package council

import (
	"cmp"
	"math"
	"slices"

	"github.com/Bondebut/GodSimu/internal/economy"
	"github.com/Bondebut/GodSimu/internal/world"
)

// PerScholar is how many people there are to each scholar where there is a school.
const PerScholar = 120

// wanted is how many people the council would like in each job. Soldiers come
// first, if there is anyone to fear. Workshops and woodcutting are filled by the
// worth of the work until the policy's share of workers is used up, and the rest
// work for food.
func wanted(w *world.State) world.Hands {
	s := &w.Settlement
	plan := economy.Plan(s)
	workers := s.Workforce() / world.One

	// Work per day, in milli-worker-days, that would keep each store supplied.
	var need, slots world.Hands
	flow := func(good world.Good) int64 {
		gap := max(plan.Target[good]-s.Stock[good], 0)
		return plan.Use[good]/world.DaysPerYear + gap/90
	}
	need[world.Woodcutter] = flow(world.Wood) * world.One / (economy.WoodPerDay * 8 / 10)
	slots[world.Woodcutter] = workers
	for i := range s.Buildings {
		b := &s.Buildings[i]
		r := &economy.Recipes[b.Kind]
		if r.Make == 0 {
			continue
		}
		slots[r.Job] += economy.Blueprints[b.Kind].Slots
		amount := flow(r.Out)
		if r.Out == world.Tools {
			amount = plan.Use[r.Out] / world.DaysPerYear
		}
		need[r.Job] += amount * r.Work / r.Make * world.One / s.Yield(b)
	}
	slots[world.Builder] = workers
	need[world.Builder] = workers * 20
	if s.Project.Kind != world.NoBuilding || s.Houses*world.BedsPerHouse < s.People.Total() {
		need[world.Builder] = workers * 60
	}
	if s.Has(world.MarketPlace) > 0 {
		slots[world.Merchant] = workers
		need[world.Merchant] = s.People.Total() * world.One / economy.Serves(s)
		if s.Council.Policy == world.TradeFirst {
			need[world.Merchant] = need[world.Merchant] * 3 / 2
		}
	}
	// A town keeps a scholar or two for its school, more if it lives for learning.
	slots[world.Scholar] = s.Has(world.School) * economy.Blueprints[world.School].Slots
	need[world.Scholar] = s.People.Total() * world.One / PerScholar
	if s.Council.Policy == world.Learning {
		need[world.Scholar] = need[world.Scholar] * 5 / 2
	}

	// Without a temple only half as many live by the faith.
	believers := s.People.Believers()
	slots[world.Priest] = workers
	need[world.Priest] = believers * world.One / (2 * world.PerPriest)
	if s.Has(world.Temple) > 0 {
		need[world.Priest] *= 2
	}

	value := economy.DayValue(s)
	for _, job := range [...]world.Job{world.Priest, world.Scholar} {
		value[job] = economy.PublicDay // they earn less but matter as much
	}
	value[world.Merchant] = math.MaxInt64 // there is no market without them
	order := []world.Job{world.Woodcutter, world.Builder, world.Miner, world.Sawyer, world.Smith, world.Merchant, world.Priest, world.Artisan, world.Scholar}
	slices.SortStableFunc(order, func(a, b world.Job) int { return cmp.Compare(value[b], value[a]) })
	var out world.Hands
	out[world.Soldier] = s.Muster()
	workers = max(workers-max(out[world.Soldier]-s.People.Out, 0), 0)
	budget := workers * workshopShare[s.Council.Policy] / world.One
	for _, job := range order {
		out[job] = min((need[job]+world.One-1)/world.One, slots[job], budget)
		budget -= out[job]
		workers -= out[job]
	}
	// Better foragers, such as elves, live more from the woods.
	out[world.Forager] = workers * s.Traits().Forage / world.One * 15 / 100
	out[world.Farmer] = workers - out[world.Forager]
	return out
}

// assign gives newcomers and the young a job, then lets a few people move to
// where they are wanted. Children take up a parent's trade.
func assign(s *world.Settlement) {
	p, r := &s.People, s.Traits()
	var have world.Hands
	for i := range p.Persons {
		have[p.Persons[i].Job]++
	}
	open := func(job world.Job) int64 { return s.Council.Wanted[job] - have[job] }
	value := economy.DayValue(s)
	value[world.Soldier] = math.MaxInt64 // nobody haggles when the town is in danger
	// best is the job short of hands whose work is worth most.
	best := func(n *world.Person) world.Job {
		pick := world.NoJob
		for job := world.Farmer; job < world.JobCount; job++ {
			if job == world.Priest && n.Creed == world.OldWays || job == world.Soldier && !s.Fit(n) {
				continue
			}
			if open(job) > 0 && (pick == world.NoJob || value[job] > value[pick]) {
				pick = job
			}
		}
		return pick
	}
	move := func(n *world.Person, job world.Job, skill int64) {
		have[n.Job]--
		have[job]++
		n.Job, n.Skill = job, skill
	}

	for i := range p.Persons {
		n := &p.Persons[i]
		if n.Army != 0 {
			continue
		}
		switch able := r.Ability(n.Age) > 0; {
		case !able && n.Job != world.NoJob:
			move(n, world.NoJob, 0) // too old to work
		case n.Job == world.Soldier && !s.Fit(n):
			job := best(n)
			if job == world.NoJob {
				job = world.Farmer
			}
			move(n, job, 0)
		case able && n.Job == world.NoJob:
			job, skill := world.NoJob, int64(0)
			for _, id := range [...]int64{n.Father, n.Mother} {
				if parent := p.Person(id); job == world.NoJob && parent != nil && parent.Job != world.NoJob && parent.Job != world.Soldier {
					job, skill = parent.Job, parent.Skill/2
				}
			}
			if job == world.NoJob || open(job) < -s.Council.Wanted[job]/10 {
				job, skill = best(n), 0
			}
			if job == world.NoJob {
				job = world.Farmer
			}
			move(n, job, skill)
		}
	}

	moves := max(int64(len(p.Persons))*Movers/world.One, 1)
	if s.Has(world.TownHall) > 0 {
		moves *= 2
	}
	// The least skilled leave the most crowded trades first.
	order := make([]int, len(p.Persons))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(p.Persons[a].Skill, p.Persons[b].Skill) })
	for _, i := range order {
		if moves == 0 {
			break
		}
		n := &p.Persons[i]
		if n.Job == world.NoJob || n.Army != 0 || open(n.Job) >= 0 {
			continue
		}
		job := best(n)
		if job == world.NoJob && n.Job == world.Soldier {
			job = world.Farmer // nobody stays under arms for want of other work
		}
		if job == world.NoJob {
			continue
		}
		move(n, job, 0)
		moves--
	}
}
