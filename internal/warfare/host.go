// Package warfare is how the quarrels of the gods reach the people: soldiers who
// march, camp before a town, fight and go home again. No one number decides a war.
// It turns on how many there are, what they have learnt, what they carry, who leads
// them, the ground they stand on, what there is to eat and whether they still want
// to be there.
package warfare

import (
	"github.com/Bondebut/GodSimu/internal/world"
)

const (
	// Militia is what one of the townsfolk on the walls is worth, a soldier being
	// One, per thousand.
	Militia = 50
	// PerYear is what a soldier learns in a year of service, and Drilled what a sound
	// barracks adds, per thousand.
	PerYear = 25
	Drilled = 100
	// GoodSteel, Engines and Machines are what the arts add to weapons and works, per
	// thousand.
	GoodSteel = 100
	Engines   = 100
	Machines  = 50
	// HeroLeads is what a hero adds at the head of an army, and VeteranLeads what
	// anyone else does for each year of service, per thousand.
	HeroLeads    = 250
	VeteranLeads = 10
	// Walled is what sound walls add to the defence, and Rough the most that hills,
	// woods and water around the town do, per thousand.
	Walled = 500
	Rough  = 200
	// The ring of land around a town that slows down whoever comes for it, in
	// milli-tiles, and how much of its share of rough ground counts, per thousand.
	RingFrom  = 3 * world.One
	RingUntil = 9 * world.One
	RoughPer  = 500
)

// Host is soldiers who fight side by side and what counts in a fight. Apart from
// the heads one thousand is usual.
type Host struct {
	Men    int64 `json:"men"`
	Folk   int64 `json:"folk,omitempty"` // townsfolk who help to hold the walls
	Drill  int64 `json:"drill"`          // what they have learnt
	Arms   int64 `json:"arms"`           // how many of them carry a weapon
	Craft  int64 `json:"craft"`          // how well it is made
	Morale int64 `json:"morale"`
	Lead   int64 `json:"lead"`   // whoever leads them
	Ground int64 `json:"ground"` // the land and the walls
}

// Might is what all of that comes to, in thousandths of one soldier who is armed
// and willing.
func (h *Host) Might() int64 {
	n := h.Men*h.Drill*(world.One+h.Arms)/(2*world.One) + h.Folk*Militia
	for _, by := range [...]int64{h.Craft, (world.One + h.Morale) / 2, h.Lead, h.Ground} {
		n = n * by / world.One
	}
	return n
}

// The reasons why a fight went the way it did, in the order told to the viewer.
const (
	ByLuck int64 = iota
	ByMen
	ByDrill
	ByArms
	ByCraft
	ByMorale
	ByLead
	ByGround
)

// reason is what the winner had most of compared with the loser.
func reason(won, lost *Host) int64 {
	why, most := ByLuck, int64(1100)
	for i, pair := range [...][2]int64{
		{won.Men*world.One + won.Folk*Militia, lost.Men*world.One + lost.Folk*Militia}, {won.Drill, lost.Drill}, {world.One + won.Arms, world.One + lost.Arms},
		{won.Craft, lost.Craft}, {world.One + won.Morale, world.One + lost.Morale}, {won.Lead, lost.Lead}, {won.Ground, lost.Ground},
	} {
		if ratio := pair[0] * world.One / max(pair[1], 1); ratio > most {
			why, most = int64(i)+1, ratio
		}
	}
	return why
}

// host takes stock of some of a town's people under arms.
func host(s *world.Settlement, among func(*world.Person) bool, weapons, morale int64) Host {
	h := Host{Drill: world.One, Craft: craft(s), Morale: morale, Lead: world.One, Ground: world.One}
	var served int64
	for i := range s.People.Persons {
		if n := &s.People.Persons[i]; among(n) {
			h.Men++
			served += n.Skill
		}
	}
	if h.Men == 0 {
		return h
	}
	h.Drill += served*PerYear/h.Men + Drilled*s.Strength(world.Barracks)/world.One
	h.Arms = min(weapons/h.Men, world.One)
	if n := leader(s, among); n != nil {
		h.Lead += lead(s, n)
	}
	return h
}

func craft(s *world.Settlement) int64 {
	n := int64(world.One)
	for art, by := range map[world.Art]int64{world.Metallurgy: GoodSteel, world.Engineering: Engines, world.Machinery: Machines} {
		if s.Knows(art) {
			n += by
		}
	}
	return n
}

// leader is the hero if they are there, or else whoever has served longest.
func leader(s *world.Settlement, among func(*world.Person) bool) *world.Person {
	if hero := s.People.Person(s.Figures[world.Hero].Person); hero != nil && among(hero) {
		return hero
	}
	var best *world.Person
	for i := range s.People.Persons {
		if n := &s.People.Persons[i]; among(n) && (best == nil || n.Skill > best.Skill) {
			best = n
		}
	}
	return best
}

func lead(s *world.Settlement, n *world.Person) int64 {
	if s.Figures[world.Hero].Person == n.ID {
		return HeroLeads
	}
	return n.Skill * VeteranLeads
}

// Of takes stock of an army.
func Of(g *world.Globe, a *world.Army) Host {
	return host(&g.Regions[a.Home].Settlement, a.Has, a.Weapons, a.Morale)
}

// Guard takes stock of the soldiers at home in a town, as they would fight in the
// open.
func Guard(w *world.State) Host {
	s := &w.Settlement
	return host(s, (*world.Person).Garrison, s.Stock[world.Weapons], Spirit(w))
}

// Defence is the same behind the walls, where everyone who can lends a hand.
func Defence(w *world.State) Host {
	s, h := &w.Settlement, Guard(w)
	h.Folk = max(s.Workforce()/world.One-h.Men, 0)
	h.Ground = world.One + rough(w) + Walled*s.Strength(world.Walls)/world.One
	if hero := s.People.Person(s.Figures[world.Hero].Person); hero != nil && hero.Army == 0 {
		h.Lead = world.One + HeroLeads // a hero does not wait to be asked
	}
	return h
}

// Expected is what those who come for a town have to reckon with: the defence there
// will be once its people have taken up arms.
func Expected(w *world.State) Host {
	s, h := &w.Settlement, Defence(w)
	if more := s.People.Total()*world.Pressed/world.One - s.People.Out - h.Men; more > 0 {
		green := world.One + Drilled*s.Strength(world.Barracks)/world.One
		h.Drill = (h.Drill*h.Men + green*more) / (h.Men + more)
		h.Men += more
		h.Folk = max(h.Folk-more, 0)
		h.Arms = min(s.Stock[world.Weapons]/h.Men, world.One)
	}
	return h
}

// Ready takes stock of the army a town could send out if its god called on it: as
// many as would come, with the weapons there are.
func Ready(w *world.State) Host {
	s, h := &w.Settlement, Guard(w)
	h.Men = Marching(max(h.Men, s.People.Total()*world.Roused/world.One-s.People.Out))
	h.Arms = min(s.Stock[world.Weapons]/max(h.Men, 1), world.One)
	h.Morale = min(h.Morale+Called, world.One)
	return h
}

// Odds weighs the soldiers of a town who would go to another, and all of the same god
// who have been called there or are on their way, against what waits for them. One is
// a match.
func Odds(g *world.Globe, from, to *world.State) int64 {
	host := Ready(from)
	ours := host.Might()
	for _, w := range g.Realm(from.Ruler) {
		if a := g.Army(w.Index); a != nil && a.To == to.Index && !a.Back {
			host = Of(g, a)
			ours += host.Might()
		} else if w != from && w.Settlement.Watch.Target == to.Index+1 {
			host = Ready(w)
			ours += host.Might()
		}
	}
	if sided(g, from.Ruler, to.Ruler) {
		host = Guard(to)
		return (ours + host.Might()) * world.One / max(might(g, camped(g, to)), 1)
	}
	host = Expected(to)
	return ours * world.One / max(host.Might(), 1)
}

// Marching is how many of a town's soldiers go when it sends out an army.
func Marching(soldiers int64) int64 { return soldiers - soldiers*Stay/world.One }

// Spirit is how willing people are to fight for their town and their god, 0 to One.
func Spirit(w *world.State) int64 {
	s := &w.Settlement
	n := 450 + w.Grace.Authority*3/10 + s.Joy/8 - s.Politics.Unrest/3 - s.Sick/4
	if s.Hungry {
		n -= 200
	}
	if s.Famous(world.Hero) {
		n += 80
	}
	return world.Clamp(n, 100, world.One)
}

// rough is how much the land around a town helps to hold it, per thousand.
func rough(w *world.State) int64 {
	var hard, all int64
	w.EachInReach(func(_ int, t *world.Tile, dist int64) {
		if dist < RingFrom || dist > RingUntil {
			return
		}
		all++
		if t.Biome == world.Mountain || t.Biome == world.Water || t.Biome == world.Sea || t.Biome == world.Swamp || t.Biome == world.Forest && !t.Cleared {
			hard++
		}
	})
	return min(hard*RoughPer/max(all, 1), Rough)
}
