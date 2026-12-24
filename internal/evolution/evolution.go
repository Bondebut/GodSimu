// Package evolution turns the way a people has lived into what their
// civilization becomes. Nobody chooses the path; years of habit do.
package evolution

import (
	"context"

	"github.com/Bondebut/GodSimu/internal/race"
	"github.com/Bondebut/GodSimu/internal/world"
)

const (
	// AverageMonths is how many months the running average of a habit spans.
	AverageMonths = 60
	// Threshold is how strong a path must be, 0 to One, to lead anywhere, and
	// Needed the months it has to stay ahead of the others.
	Threshold = 600
	Needed    = 60
	// A civilization already on a path changes only when another is this much
	// stronger for TurnMonths.
	TurnLead   = 150
	TurnMonths = 180
	// People is the least a settlement needs to become anything.
	People = 200
)

type System struct{}

func (System) Name() string    { return "evolution" }
func (System) Interval() int64 { return world.DaysPerMonth * world.TicksPerDay }

func (System) Execute(_ context.Context, w *world.State) error {
	s := &w.Settlement
	if s.Tier == world.Abandoned {
		return nil
	}
	e := &s.Evolution
	now := today(w)
	for h := range e.Habits {
		e.Habits[h] += (now[h]*world.One - e.Habits[h]) / AverageMonths
	}
	scores := Scores(s)
	best := 0
	for i := range scores {
		if scores[i] > scores[best] {
			best = i
		}
	}
	leads := scores[best] >= Threshold && s.People.Total() >= People && s.Tier >= world.Village
	needed := int64(Needed)
	if e.Path != 0 {
		leads = leads && best != e.Path-1 && scores[best] >= scores[e.Path-1]+TurnLead
		needed = TurnMonths
	}
	for i := range e.Months {
		if leads && i == best {
			e.Months[i]++
		} else {
			e.Months[i] = max(e.Months[i]-1, 0)
		}
	}
	if e.Months[best] < needed {
		return nil
	}
	w.Emit("CIVILIZATION_EVOLVED", map[string]int64{"race": int64(s.Race), "from": int64(e.Path), "to": int64(best + 1)})
	e.Path, e.Since = best+1, w.Day()
	e.Months = [race.PathCount]int64{}
	return nil
}

// Scores is the strength of each path open to this people, 0 to One.
func Scores(s *world.Settlement) [race.PathCount]int64 {
	var out [race.PathCount]int64
	for i, path := range s.Traits().Paths {
		for _, h := range path.Habits {
			out[i] += s.Evolution.Habits[h]
		}
		out[i] /= int64(len(path.Habits)) * world.One
	}
	return out
}

// today measures each habit as it stands now, 0 to One.
func today(w *world.State) [race.HabitCount]int64 {
	s := &w.Settlement
	p := &s.People
	total := max(p.Total(), 1)
	var jobs world.Hands
	var workers, skill, elders int64
	for i := range p.Persons {
		n := &p.Persons[i]
		if n.Job != world.NoJob {
			jobs[n.Job]++
			workers++
			skill += n.Skill
		}
		if n.Age >= s.Traits().Elder {
			elders++
		}
	}
	workers = max(workers, 1)
	unity := (world.One - max(s.Religion.Tension, s.Politics.Unrest)) * 7 / 10
	if s.Has(world.TownHall) > 0 {
		unity += 300
	}
	learning := world.Ramp(skill*world.One/workers, 2*world.One, 10*world.One)
	learning = max(learning, world.Ramp(int64(s.Lore.Count()), 2, int64(world.ArtCount)))
	plenty := int64(world.One)
	if s.Hungry {
		plenty = 0
	}
	crafts := (jobs[world.Miner] + jobs[world.Sawyer] + jobs[world.Smith] + jobs[world.Artisan]) * world.One / workers
	return [race.HabitCount]int64{
		race.Size:      world.Ramp(total, 100, 800),
		race.Unity:     unity,
		race.Learning:  learning,
		race.Trading:   world.Ramp(s.Market.Traded/total, 0, 6*world.One),
		race.Plenty:    plenty,
		race.Devotion:  w.Grace.Influence,
		race.Wonder:    w.Grace.Wonder,
		race.Wildness:  world.Ramp(w.ForestCover(), 30, 90),
		race.Lineage:   (world.Ramp(w.Age(), 0, 59) + world.Ramp(elders*world.One/total, 0, 120)) / 2,
		race.Mining:    world.Ramp(jobs[world.Miner]*world.One/workers, 0, 25),
		race.Crafts:    s.ToolCover(),
		race.Workshops: world.Ramp(crafts, 0, 180),
	}
}
