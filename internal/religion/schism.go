package religion

import (
	"github.com/Bondebut/GodSimu/internal/population"
	"github.com/Bondebut/GodSimu/internal/world"
)

const (
	// A new school can arise once the main one has this many followers, and there
	// are never more than MaxSchools.
	SchismFrom = 150
	MaxSchools = 3
	// SchismGap is how much better another teaching must fit life before people
	// begin to doubt the main one.
	SchismGap = 100
	// Breakaway is the share of households that follow a new prophet, per
	// thousand.
	Breakaway = 250
	// LastFollowers is the size below which a school fades away.
	LastFollowers = 4
	// OutgrownMonths is how long another school must be the largest before it
	// speaks for the faith.
	OutgrownMonths = 120

	// StrifeAt is the tension at which neighbours turn on each other.
	StrifeAt = 800
	// StrifeLeaves is the chance that a family outside the largest group leaves
	// then, per thousand.
	StrifeLeaves = 200
)

// Fits scores how well each teaching matches the life people lead, 0 to One.
func Fits(w *world.State) [world.TenetCount]int64 {
	s := &w.Settlement
	var jobs world.Hands
	var workers int64
	for i := range s.People.Persons {
		if job := s.People.Persons[i].Job; job != world.NoJob {
			jobs[job]++
			workers++
		}
	}
	workers = max(workers, 1)
	fits := [world.TenetCount]int64{
		world.Woods:   w.ForestCover() * 10,
		world.Harvest: jobs[world.Farmer] * world.One / workers,
		world.Forge:   ((jobs[world.Miner]+jobs[world.Sawyer]+jobs[world.Smith])*world.One/workers*4 + s.ToolCover()) / 2,
		world.Mercy:   400 + max(w.God.Reputation, 0)/2,
		world.Dread:   s.Religion.Dread,
	}
	if s.Hungry {
		fits[world.Harvest] += 200
		fits[world.Mercy] += 100
	}
	for t := range fits {
		fits[t] = min(fits[t], world.One)
	}
	return fits
}

// drift lets doubt grow while life and teaching disagree. In the end a prophet
// reads the old words anew and leads part of the faithful away. A school that
// outgrows the main one for years takes its place.
func drift(w *world.State, r *world.Rand) {
	s := &w.Settlement
	p, rel := &s.People, &s.Religion
	followers := p.Followers()
	largest, schools := rel.Main, 0
	for t := world.OldWays + 1; t < world.TenetCount; t++ {
		if followers[t] > followers[largest] {
			largest = t
		}
		if rel.Since[t] > 0 {
			schools++
		}
	}
	if largest == rel.Main {
		rel.Outgrown = 0
	} else if rel.Outgrown++; rel.Outgrown >= OutgrownMonths {
		w.Emit("DOCTRINE_CHANGED", map[string]int64{"from": int64(rel.Main), "to": int64(largest)})
		rel.Main, rel.Outgrown = largest, 0
	}

	fits := Fits(w)
	pick := world.OldWays
	for t := world.OldWays + 1; t < world.TenetCount; t++ {
		if rel.Since[t] == 0 && (pick == world.OldWays || fits[t] > fits[pick]) {
			pick = t
		}
	}
	gap := fits[pick] - fits[rel.Main] - SchismGap
	if pick == world.OldWays || schools >= MaxSchools || gap <= 0 {
		rel.Strain = max(rel.Strain-10, 0)
		return
	}
	rel.Strain = min(rel.Strain+gap/25, world.One)
	if rel.Strain < world.One || followers[rel.Main] < SchismFrom {
		return
	}
	split(w, r, pick)
}

func split(w *world.State, r *world.Rand, to world.Tenet) {
	s := &w.Settlement
	p, rel := &s.People, &s.Religion
	var prophet *world.Person
	for i := range p.Persons {
		n := &p.Persons[i]
		if n.Creed == rel.Main && n.Age >= s.Traits().Adult && n.ID != rel.Leader &&
			(prophet == nil || n.Piety > prophet.Piety) {
			prophet = n
		}
	}
	if prophet == nil {
		return
	}
	follows := map[int64]bool{}
	for _, h := range p.Households {
		follows[h.ID] = h.ID == prophet.Home || r.Intn(1000) < Breakaway
	}
	var joined int64
	for i := range p.Persons {
		if n := &p.Persons[i]; follows[n.Home] && n.Creed == rel.Main {
			n.Creed = to
			joined++
		}
	}
	rel.Since[to] = w.Day() + 1
	rel.Strain = 0
	rel.Tension = min(rel.Tension+150, world.One)
	w.EmitNamed(s.FullName(prophet), "SCHISM", map[string]int64{"from": int64(rel.Main), "to": int64(to), "followers": joined})
}

// quarrel lets tension grow where large groups believe different things, faster
// when people are hungry or the god demands one faith.
func quarrel(w *world.State, r *world.Rand) {
	s := &w.Settlement
	p, rel := &s.People, &s.Religion
	// People can be at odds over the teaching or over the god.
	followers := p.Followers()
	gods := make([]int64, len(w.Gods)+1)
	for i := range p.Persons {
		gods[p.Persons[i].Patron]++
	}
	major, schools := divided(followers[:])
	patron, flocks := divided(gods)
	minority := max(schools, flocks)
	change := minority/20 - 17
	if s.Hungry {
		change += 10
	}
	if rel.Zealous {
		change += min(minority/10, 15)
	}
	rel.Tension = world.Clamp(rel.Tension+change, 0, world.One)
	if rel.Tension < StrifeAt {
		return
	}
	rel.Tension -= 600
	Stir(s, 0, -60)
	w.Grace.Renown -= 40
	gone := map[int64]bool{}
	for i := range p.Persons {
		// A family goes with its first member.
		n := &p.Persons[i]
		if _, asked := gone[n.Home]; !asked {
			outside := n.Creed != world.Tenet(major)
			if flocks > schools {
				outside = n.Patron != patron
			}
			gone[n.Home] = outside && r.Intn(1000) < StrifeLeaves
		}
	}
	left := population.Leave(s, gone)
	w.Emit("STRIFE", map[string]int64{"people": left, "major": int64(major), "population": p.Total()})
}

// divided returns the largest group and the share of people outside it, per
// thousand. The first group keeps the old ways, which ask for little and offend
// few, so it counts for half.
func divided(groups []int64) (largest int, outside int64) {
	groups[0] /= 2
	var all int64
	for i, n := range groups {
		all += n
		if n > groups[largest] {
			largest = i
		}
	}
	return largest, (all - groups[largest]) * world.One / max(all, 1)
}

// prune drops schools with hardly anyone left.
func prune(w *world.State) {
	s := &w.Settlement
	rel := &s.Religion
	followers := s.People.Followers()
	for t := world.OldWays + 1; t < world.TenetCount; t++ {
		if t == rel.Main || rel.Since[t] == 0 || followers[t] >= LastFollowers {
			continue
		}
		for i := range s.People.Persons {
			if n := &s.People.Persons[i]; n.Creed == t {
				n.Creed = rel.Main
			}
		}
		rel.Since[t] = 0
		w.Emit("SCHOOL_FADED", map[string]int64{"tenet": int64(t)})
	}
}
