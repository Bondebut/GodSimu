// Package figures brings forth people of note. Nobody makes them up: an inventor
// comes out of a busy workshop, a hero out of danger and a rebel out of anger, and
// each does something for the town, or to it, for as long as they live there.
package figures

import (
	"context"

	"github.com/Bondebut/GodSimu/internal/world"
)

// Chances are per ten thousand.
const (
	Certain = 10_000
	// Most is how many people of note a town brings forth in quiet times. Danger and
	// anger do not wait for one of them to die.
	Most = 3

	// What each worker adds to the monthly chance that one of their kind makes a
	// name, and how many of them count.
	PerMaker    = 5
	PerWanderer = 4
	PerMerchant = 15
	PerPriest   = 15
	PerScholar  = 25
	Makers      = 20
	Wanderers   = 20
	Merchants   = 6
	Priests     = 6
	Scholars    = 4
	// Overdue is how many times likelier it all is while there is nobody at all to
	// look up to.
	Overdue = 3
	// Troubled is how many times likelier a saint is while people are sick or
	// hungry.
	Troubled = 3
	// Wealthy is how many times the usual family's savings make a merchant prince.
	Wealthy = 5
	// Bitter is the unrest above which a rebel may come forward. Every AngerPer of
	// it above that adds one to the chance.
	Bitter   = 280
	AngerPer = 4
)

type System struct{}

func (System) Name() string    { return "figures" }
func (System) Interval() int64 { return world.DaysPerMonth * world.TicksPerDay }

func (System) Execute(_ context.Context, w *world.State) error {
	s := &w.Settlement
	if !w.Settled() || w.Tick == 0 {
		return nil
	}
	var heads world.Hands
	for i := range s.People.Persons {
		heads[s.People.Persons[i].Job]++
	}
	alive := 0
	for _, f := range s.Figures {
		if f.Person != 0 {
			alive++
		}
	}
	for c := world.NoCalling + 1; c < world.CallingCount; c++ {
		if c != world.Rebel && alive >= Most {
			continue
		}
		likely := chance(s, c, &heads)
		if alive == 0 {
			likely *= Overdue
		}
		if Rise(w, c, likely, nil) {
			alive++
		}
	}
	return nil
}

// chance is how likely it is that someone makes a name for a calling this month.
func chance(s *world.Settlement, c world.Calling, heads *world.Hands) int64 {
	switch c {
	case world.Inventor:
		return PerMaker * min(heads[world.Sawyer]+heads[world.Smith]+heads[world.Artisan]+heads[world.Builder]+heads[world.Miner], Makers)
	case world.Explorer:
		return PerWanderer * min(heads[world.Forager]+heads[world.Woodcutter], Wanderers)
	case world.Magnate:
		return PerMerchant * min(heads[world.Merchant], Merchants)
	case world.Saint:
		n := PerPriest * min(heads[world.Priest], Priests)
		if s.Sick > 0 || s.Hungry {
			n *= Troubled
		}
		return n
	case world.Sage:
		return PerScholar * min(heads[world.Scholar], Scholars)
	case world.Rebel:
		return max(s.Politics.Unrest-Bitter, 0) / AngerPer
	}
	return 0 // heroes come of what happens, not of how people live
}

// suits is how well a person fits a calling. Those with zero do not.
func suits(s *world.Settlement, c world.Calling, n *world.Person) int64 {
	age := s.Traits().HumanAge(n.Age)
	job := func(jobs ...world.Job) int64 {
		for _, j := range jobs {
			if n.Job == j {
				return n.Skill + 1
			}
		}
		return 0
	}
	switch c {
	case world.Inventor:
		return job(world.Sawyer, world.Smith, world.Artisan, world.Builder, world.Miner)
	case world.Explorer:
		return job(world.Forager, world.Woodcutter)
	case world.Magnate:
		home := s.People.Household(n.Home)
		if home.Coins/world.One*int64(len(s.People.Households)) < Wealthy*(s.Market.CoinsIn-s.Market.CoinsOut-s.Market.Treasury)/world.One {
			return 0
		}
		return job(world.Merchant)
	case world.Saint:
		return job(world.Priest) * n.Devotion
	case world.Sage:
		return job(world.Scholar)
	case world.Hero, world.Rebel:
		if age < 17 || age > 50 || n.ID == s.Politics.Leader || n.ID == s.Religion.Leader {
			return 0
		}
		return 1
	}
	return 0
}

// Rise makes someone in the town known for a calling, with a chance per ten
// thousand, unless there is one already. Those who took part in what happened, if
// anyone in particular did, are the only ones it can be.
func Rise(w *world.State, c world.Calling, chance int64, among func(*world.Person) bool) bool {
	s := &w.Settlement
	if chance <= 0 || !w.Settled() || s.Famous(c) {
		return false
	}
	r := world.NewRand(w.Seed, world.StreamFigures, w.Tick*int64(world.CallingCount)+int64(c))
	if r.Intn(Certain) >= chance {
		return false
	}
	var pick *world.Person
	var all int64
	for i := range s.People.Persons {
		n := &s.People.Persons[i]
		if n.Age < s.Traits().Adult || known(s, n.ID) || among != nil && !among(n) {
			continue
		}
		fit := suits(s, c, n)
		if among != nil {
			fit = max(fit, 1)
		}
		if fit <= 0 {
			continue
		}
		if all += fit; r.Intn(all) < fit {
			pick = n
		}
	}
	if pick == nil {
		return false
	}
	s.Figures[c] = world.Figure{Person: pick.ID, Since: w.Day()}
	w.EmitNamed(s.FullName(pick), "FIGURE_ROSE", map[string]int64{"calling": int64(c), "age": int64(pick.Age), "job": int64(pick.Job)})
	return true
}

func known(s *world.Settlement, id int64) bool {
	for _, f := range s.Figures {
		if f.Person == id {
			return true
		}
	}
	return false
}

// years is how long someone has been known.
func years(w *world.State, f world.Figure) int64 { return (w.Day() - f.Since) / world.DaysPerYear }

// Mourn tells of the people of note among the dead. It has to come before the
// burial, while there is still a name to tell.
func Mourn(w *world.State, dead map[int64]bool) {
	s := &w.Settlement
	for c, f := range s.Figures {
		if f.Person == 0 || !dead[f.Person] {
			continue
		}
		n := s.People.Person(f.Person)
		w.EmitNamed(s.FullName(n), "FIGURE_DIED", map[string]int64{"calling": int64(c), "age": int64(n.Age), "years": years(w, f)})
		s.Figures[c] = world.Figure{}
	}
}

// Depart lets people of note take their name with them when their family moves
// away.
func Depart(w *world.State, gone map[int64]bool) {
	s := &w.Settlement
	for c, f := range s.Figures {
		n := s.People.Person(f.Person)
		if n == nil || !gone[n.Home] {
			continue
		}
		n.Calling, n.Known = world.Calling(c), f.Since
		w.EmitNamed(s.FullName(n), "FIGURE_LEFT", map[string]int64{"calling": int64(c), "years": years(w, f)})
		s.Figures[c] = world.Figure{}
	}
}

// Greet finds a place for a newcomer whose name has come before them. Where the
// town already has one of their kind they live on quietly.
func Greet(w *world.State, id int64) {
	s := &w.Settlement
	n := s.People.Person(id)
	if n.Calling == world.NoCalling {
		return
	}
	if !s.Famous(n.Calling) {
		s.Figures[n.Calling] = world.Figure{Person: id, Since: n.Known}
		w.EmitNamed(s.FullName(n), "FIGURE_CAME", map[string]int64{"calling": int64(n.Calling), "age": int64(n.Age)})
	}
	n.Calling, n.Known = world.NoCalling, 0
}
