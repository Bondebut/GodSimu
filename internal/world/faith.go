package world

import "github.com/Bondebut/GodSimu/internal/race"

// Tenet is what a school of the faith holds highest. The zero value is the old
// ways: the spirits of the river and the ancestors, who belong to no god.
type Tenet int

const (
	OldWays Tenet = iota
	Woods
	Harvest
	Forge
	Mercy
	Dread
	TenetCount
)

func (t Tenet) String() string {
	return [...]string{"old_ways", "woods", "harvest", "forge", "mercy", "dread"}[t]
}

// CreedGain is the extra work a devout person does in the jobs their school
// honours, per thousand, and CreedFrom the devotion it takes.
const (
	CreedGain = 80
	CreedFrom = 400
)

// honours reports whether the school holds a job sacred.
func (t Tenet) honours(j Job) bool {
	switch t {
	case Woods:
		return j == Forager || j == Woodcutter
	case Harvest:
		return j == Farmer
	case Forge:
		return j == Miner || j == Sawyer || j == Smith || j == Artisan
	case Mercy:
		return j == Builder || j == Merchant
	}
	return false
}

// Site is ground made holy by a miracle.
type Site struct {
	Tile  int   `json:"tile"`
	Power Power `json:"power"`
	Day   int64 `json:"day"`
}

// Religion is what the settlement believes. Each person's own school and
// devotion are kept with the person.
type Religion struct {
	// Main is the school that speaks for the faith.
	Main Tenet `json:"main"`
	// Since is the day each school began, plus one. Zero means it does not exist.
	Since    [TenetCount]int64 `json:"since"`
	Strain   int64             `json:"strain"`  // how far life has drifted from the main teaching
	Tension  int64             `json:"tension"` // between the schools, 0 to One
	Dread    int64             `json:"dread"`   // memory of divine wrath, 0 to One
	Zealous  bool              `json:"zealous"` // one faith for all, by divine decree
	Outgrown int64             `json:"outgrown"`
	Leader   int64             `json:"leader,omitempty"` // person
	Sites    []Site            `json:"sites,omitempty"`
}

// Followers counts the people of each school.
func (p *Population) Followers() [TenetCount]int64 {
	var n [TenetCount]int64
	for i := range p.Persons {
		n[p.Persons[i].Creed]++
	}
	return n
}

// Believers is everyone who follows the god, whatever their school.
func (p *Population) Believers() int64 {
	return p.Total() - p.Followers()[OldWays]
}

// Priests counts those who serve the faith as their work.
func (p *Population) Priests() int64 {
	var n int64
	for i := range p.Persons {
		if p.Persons[i].Job == Priest {
			n++
		}
	}
	return n
}

// Ministry is how well the priests can serve the believers, per thousand.
func (s *Settlement) Ministry() int64 {
	return min(s.People.Priests()*PerPriest*One/max(s.People.Believers(), 1), One)
}

// PerPriest is how many believers one priest can serve.
const PerPriest = 40

// Evolution follows what the civilization is turning into. It grows out of how
// people have lived, not out of a choice.
type Evolution struct {
	// Path is the number of the path taken, from 1. Zero means none yet.
	Path  int   `json:"path"`
	Since int64 `json:"since"`
	// Habits is the running average of each trait of life over some five years,
	// millionths.
	Habits [race.HabitCount]int64 `json:"habits"`
	// Months is how long each path has been the strongest.
	Months [race.PathCount]int64 `json:"months"`
}

// Way is the path the settlement has taken, or nil.
func (s *Settlement) Way() *race.Path {
	if s.Evolution.Path == 0 {
		return nil
	}
	return &s.Traits().Paths[s.Evolution.Path-1]
}
