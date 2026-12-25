// Package learning lets a civilization find new arts in the work it does. There is
// no tree to climb and nobody picks the next step: farmers think of better farming,
// and a town of traders hears of things long before it would have found them.
package learning

import (
	"context"

	"github.com/Bondebut/GodSimu/internal/figures"
	"github.com/Bondebut/GodSimu/internal/world"
)

const (
	// Hearsay is the share of the experience it takes to work out an art that
	// people have heard of elsewhere, per thousand.
	Hearsay = 500
	// Schooled is how much faster everyone learns with a full school, and Devoted
	// how much under a policy of learning, per thousand.
	Schooled = 500
	Devoted  = 300
	// Welling is how much faster people grasp what prayer and study have to teach
	// beside a spring of magic, per thousand.
	Welling = 1000
	// Collected is how much faster people learn beside the great library, per
	// thousand.
	Collected = 600
	// Invented is the chance that an art people worked out by themselves makes a name
	// for one of those whose work it grew out of, per ten thousand.
	Invented = 4000
	// KingdomArts is how many arts it takes to be called a kingdom.
	KingdomArts = 3
)

// How people came by an art.
const (
	WorkedOut  int64 = iota // by themselves
	HeardOf                 // others knew it first
	Deciphered              // from what a fallen town left behind
)

// Lesson is what an art grows out of.
type Lesson struct {
	// Needs is the experience it takes in each practice, in years of one person's
	// work.
	Needs [world.PracticeCount]int64
	// After are the arts it builds on.
	After []world.Art
	// Sea marks what only people on the coast can learn.
	Sea bool
}

type years = [world.PracticeCount]int64

var Lessons = [world.ArtCount]Lesson{
	world.Rotation:    {Needs: years{world.Tilling: 500}},
	world.Forestry:    {Needs: years{world.Wilds: 250}},
	world.Masonry:     {Needs: years{world.Raising: 200}},
	world.Letters:     {Needs: years{world.Dealing: 35}},
	world.Metallurgy:  {Needs: years{world.Making: 450}},
	world.Seafaring:   {Needs: years{world.Wilds: 300, world.Dealing: 20}, Sea: true},
	world.Irrigation:  {Needs: years{world.Tilling: 2200, world.Raising: 150}, After: []world.Art{world.Rotation}},
	world.Medicine:    {Needs: years{world.Wilds: 600, world.Praying: 40}, After: []world.Art{world.Letters}},
	world.Coinage:     {Needs: years{world.Dealing: 110}, After: []world.Art{world.Letters}},
	world.Theology:    {Needs: years{world.Praying: 130}, After: []world.Art{world.Letters}},
	world.Machinery:   {Needs: years{world.Making: 900, world.Study: 60}, After: []world.Art{world.Metallurgy, world.Letters}},
	world.Engineering: {Needs: years{world.Raising: 2200, world.Study: 450}, After: []world.Art{world.Masonry, world.Letters}},
	world.Arcana:      {Needs: years{world.Praying: 1100, world.Study: 520}, After: []world.Art{world.Theology}},
}

// practised is the side of life each job teaches. Soldiers learn nothing that is of
// use to others.
var practised = [world.JobCount]world.Practice{
	world.Farmer: world.Tilling, world.Forager: world.Wilds, world.Woodcutter: world.Wilds,
	world.Builder: world.Raising, world.Miner: world.Raising,
	world.Sawyer: world.Making, world.Smith: world.Making, world.Artisan: world.Making,
	world.Merchant: world.Dealing, world.Priest: world.Praying, world.Scholar: world.Study,
}

type System struct{}

func (System) Name() string    { return "learning" }
func (System) Interval() int64 { return world.DaysPerMonth * world.TicksPerDay }

func (System) Execute(_ context.Context, w *world.State) error {
	s := &w.Settlement
	if !w.Settled() {
		return nil
	}
	practise(s)
	discover(w)
	advance(w)
	return nil
}

// practise adds a month of experience.
func practise(s *world.Settlement) {
	var heads [world.PracticeCount]int64
	var scholars int64
	for i := range s.People.Persons {
		n := &s.People.Persons[i]
		if n.Job == world.NoJob || n.Job == world.Soldier {
			continue
		}
		heads[practised[n.Job]]++
		if n.Job == world.Scholar {
			scholars++
		}
	}
	pace := s.Talent(world.Scholar)
	pace += pace * Schooled / world.One * min(scholars, 6) / 6 * s.Strength(world.School) / world.One
	if s.Council.Policy == world.Learning {
		pace += Devoted
	}
	pace += Collected * s.Strength(world.GreatLibrary) / world.One
	for k, n := range heads {
		rate := pace
		p := world.Practice(k)
		if s.Spring && (p == world.Praying || p == world.Study) {
			rate += Welling
		}
		if s.Famous(world.Inventor) && (p == world.Making || p == world.Raising) {
			rate += world.InventorEye
		}
		s.Lore.Done[k] += n * rate / world.MonthsPerYear
	}
}

// Within reports whether people have what an art builds on.
func Within(w *world.State, a world.Art) bool {
	for _, before := range Lessons[a].After {
		if !w.Settlement.Knows(before) {
			return false
		}
	}
	return !Lessons[a].Sea || w.Coast()
}

// Progress is how close people are to an art, 0 to One. It is zero for one they
// have no way to yet.
func Progress(w *world.State, a world.Art) int64 {
	if !Within(w, a) {
		return 0
	}
	s, lesson := &w.Settlement, &Lessons[a]
	least := int64(world.One)
	for k, need := range lesson.Needs {
		if need == 0 {
			continue
		}
		if s.Lore.Heard[a] {
			need = need * Hearsay / world.One
		}
		least = min(least, s.Lore.Done[k]/need)
	}
	return least
}

// discover finds at most one art a month, so that each has its moment.
func discover(w *world.State) {
	for a := range world.ArtCount {
		if w.Settlement.Knows(a) || Progress(w, a) < world.One {
			continue
		}
		how := WorkedOut
		if w.Settlement.Lore.Heard[a] {
			how = HeardOf
		}
		Teach(w, a, how)
		if how == WorkedOut {
			figures.Rise(w, world.Inventor, Invented, func(n *world.Person) bool {
				return n.Job != world.NoJob && n.Job != world.Soldier && Lessons[a].Needs[practised[n.Job]] > 0
			})
		}
		return
	}
}

// Teach makes an art known and tells how people came by it.
func Teach(w *world.State, a world.Art, how int64) {
	w.Settlement.Lore.Known[a] = true
	w.Emit("DISCOVERY", map[string]int64{"art": int64(a), "heard": how})
}

// advance sees whether a new era has begun. An era once reached is not lost.
func advance(w *world.State) {
	s := &w.Settlement
	era := world.Dawn
	switch {
	case s.Has(world.Monument) > 0:
		era = world.Godly
	case s.Has(world.Tower) > 0:
		era = world.Arcane
	case s.Has(world.Works) > 0:
		era = world.Industrial
	case s.Has(world.TownHall) > 0 && s.Lore.Count() >= KingdomArts:
		era = world.Kingdom
	case s.Tier >= world.Village:
		era = world.Tribal
	}
	if era > s.Lore.Era {
		s.Lore.Era = era
		w.Emit("ERA_BEGAN", map[string]int64{"era": int64(era)})
	}
}
