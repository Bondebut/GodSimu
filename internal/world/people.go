package world

import (
	"slices"

	"github.com/Bondebut/GodSimu/internal/race"
)

type Sex int

const (
	Female Sex = iota
	Male
)

// Person is one villager. Zero for a relative means unknown or no longer alive
// in the settlement.
type Person struct {
	ID     int64 `json:"id"`
	Home   int64 `json:"home"` // household
	Given  int   `json:"given"`
	Sex    Sex   `json:"sex"`
	Age    int   `json:"age"`
	Mother int64 `json:"mother,omitempty"`
	Father int64 `json:"father,omitempty"`
	Spouse int64 `json:"spouse,omitempty"`
	Job    Job   `json:"job,omitempty"`
	Skill  int64 `json:"skill,omitempty"` // years in the job, up to MaxSkill
	// Patron is the god the person follows, Creed the school, and Devotion how
	// deeply, 0 to One. Those who keep the old ways have no patron.
	Patron   int   `json:"patron,omitempty"`
	Creed    Tenet `json:"creed,omitempty"`
	Devotion int64 `json:"devotion,omitempty"`
	// Piety is an inborn leaning towards belief, One being usual. Zero means the
	// person has yet to be brought to the faith or the old ways.
	Piety int64 `json:"piety,omitempty"`
	// Calling and Known are what a person of note on the road is known for, and
	// since which day. At home the town keeps that itself.
	Calling Calling `json:"calling,omitempty"`
	Known   int64   `json:"known,omitempty"`
	// Army is the army a soldier is away with, or zero for everyone at home.
	Army int64 `json:"army,omitempty"`
}

// Household shares a purse and a name.
type Household struct {
	ID    int64 `json:"id"`
	Name  int   `json:"name"`
	Coins int64 `json:"coins"` // milli-coins
}

// Population is kept at two levels of detail that must always agree: every
// person, and the number of people by age in years and sex.
type Population struct {
	Persons    []Person              `json:"persons"`    // by rising ID
	Households []Household           `json:"households"` // by rising ID
	Cohorts    [race.MaxAge][2]int64 `json:"cohorts"`
	NextPerson int64                 `json:"next_person"`
	NextHome   int64                 `json:"next_home"`
	Nutrition  int64                 `json:"nutrition"` // millionths; 1,000,000 is well fed
	Warmth     int64                 `json:"warmth"`    // millionths
	Births     int64                 `json:"births"`
	Deaths     int64                 `json:"deaths"`
	Starved    int64                 `json:"starved"` // the part of Deaths due to hunger or cold
	Immigrants int64                 `json:"immigrants"`
	Emigrants  int64                 `json:"emigrants"`
	Marriages  int64                 `json:"marriages"`
	// Out is how many are away with an army, and Slain the part of Deaths due to war.
	Out   int64 `json:"out,omitempty"`
	Slain int64 `json:"slain,omitempty"`
}

func (p *Population) Total() int64 { return int64(len(p.Persons)) }

// Add gives the newcomer an ID and counts them.
func (p *Population) Add(n Person) int64 {
	p.NextPerson++
	n.ID = p.NextPerson
	p.Persons = append(p.Persons, n)
	p.Cohorts[n.Age][n.Sex]++
	return n.ID
}

func (p *Population) AddHousehold(name int, coins int64) int64 {
	p.NextHome++
	p.Households = append(p.Households, Household{ID: p.NextHome, Name: name, Coins: coins})
	return p.NextHome
}

// Person returns nil if nobody here has that ID. The pointer is good until
// people are added or removed.
func (p *Population) Person(id int64) *Person {
	i, ok := slices.BinarySearchFunc(p.Persons, id, func(a Person, id int64) int { return int(a.ID - id) })
	if !ok {
		return nil
	}
	return &p.Persons[i]
}

func (p *Population) Household(id int64) *Household {
	i, ok := slices.BinarySearchFunc(p.Households, id, func(a Household, id int64) int { return int(a.ID - id) })
	if !ok {
		return nil
	}
	return &p.Households[i]
}

// Remove takes out everyone gone reports true for and unties their marriages.
// Households are left as they are, even when empty.
func (p *Population) Remove(gone func(*Person) bool) {
	left := map[int64]bool{}
	p.Persons = slices.DeleteFunc(p.Persons, func(n Person) bool {
		if !gone(&n) {
			return false
		}
		left[n.ID] = true
		p.Cohorts[n.Age][n.Sex]--
		if n.Army != 0 {
			p.Out--
		}
		return true
	})
	for i := range p.Persons {
		if left[p.Persons[i].Spouse] {
			p.Persons[i].Spouse = 0
		}
	}
}

// Birthday moves everyone up a year.
func (p *Population) Birthday() {
	p.Cohorts = [race.MaxAge][2]int64{}
	for i := range p.Persons {
		n := &p.Persons[i]
		n.Age++
		p.Cohorts[n.Age][n.Sex]++
	}
}

// FullName is how the chronicle refers to a person.
func (s *Settlement) FullName(n *Person) string {
	r := s.Traits()
	return r.Given[n.Given] + " " + s.FamilyName(n.Home)
}

func (s *Settlement) FamilyName(home int64) string {
	h := s.People.Household(home)
	return s.Traits().Family[h.Name]
}
