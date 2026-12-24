// Package aims gives gods something to strive for: deeds of their own, feats the
// whole world achieves together, and wonders of which only one can stand. It never
// tells anyone what to do; it notices what has been done and is glad of it.
package aims

import (
	"github.com/Bondebut/GodSimu/internal/world"
)

// Rewards is the faith each deed is worth.
var Rewards = [world.DeedCount]int64{
	world.FirstMiracle: 50, world.FirstAnswer: 100, world.FirstVillage: 100, world.NewPower: 100,
	world.FirstMarket: 150, world.FirstTemple: 200, world.Flock200: 200, world.FirstPact: 250,
	world.FiveArts: 300, world.FirstTown: 400, world.SecondTown: 400, world.FoundPath: 400,
	world.NewAge: 800, world.People1500: 800, world.FirstWonder: 1500, world.GodlyAge: 2000,
}

const (
	// FeatFaith and FeatKnowledge go to every god when the world achieves a feat.
	// Whoever had the largest part in it gets twice as much.
	FeatFaith     = 1500
	FeatKnowledge = 30

	// PeopleEach is the people for each region that can be lived in, and
	// TradingShare the share of those regions that have to trade, per thousand.
	PeopleEach   = 250
	TradingShare = 600
	PeaceYears   = 25
	WondersUp    = 3
)

// Mark is how far along an aim is. A goal of zero is out of reach in this world.
type Mark struct{ Have, Goal int64 }

func (m Mark) reached() bool { return m.Goal > 0 && m.Have >= m.Goal }

// Run looks once a day at what has come about.
func Run(g *world.Globe) {
	wonders(g)
	for i := range g.Ties {
		if g.Ties[i].Stance == world.War {
			g.Unrest = g.Day()
		}
	}
	for _, god := range g.Gods {
		for d, mark := range Deeds(g, god) {
			if god.Deeds[d] == 0 && mark.reached() {
				god.Deeds[d] = g.Day() + 1
				reward(g, god, world.Deed(d))
			}
		}
	}
	for f := range world.FeatCount {
		if g.Feats[f].Day > 0 {
			continue
		}
		if mark, led := Progress(g, f); mark.reached() {
			g.Feats[f] = world.Done{Day: g.Day() + 1, Led: led}
			celebrate(g, f, led)
		}
	}
	g.Unread = false
}

func reward(g *world.Globe, god *world.God, d world.Deed) {
	if g.Unread {
		return
	}
	god.Faith += Rewards[d] * world.One
	if !god.Steward {
		g.Regions[god.Seat].Emit("DEED", map[string]int64{"deed": int64(d), "god": int64(god.ID), "faith": Rewards[d]})
	}
}

func celebrate(g *world.Globe, f world.Feat, led int) {
	if g.Unread {
		return
	}
	for _, god := range g.Gods {
		share := int64(1)
		if god.ID == led {
			share = 2
		}
		god.Faith += share * FeatFaith * world.One
		god.Knowledge += share * FeatKnowledge * world.One
	}
	g.Tell("FEAT", map[string]int64{"feat": int64(f), "faith": FeatFaith}, led)
}

// Deeds measures a god against every deed.
func Deeds(g *world.Globe, god *world.God) [world.DeedCount]Mark {
	var realm, flock, arts int64
	var tier world.Tier
	var market, temple, path, monument, wonder bool
	var era world.Era
	towns := g.Realm(god.ID)
	for _, w := range towns {
		s := &w.Settlement
		realm += s.People.Total()
		tier = max(tier, s.Tier)
		arts = max(arts, int64(s.Lore.Count()))
		era = max(era, s.Lore.Era)
		path = path || s.Evolution.Path > 0
		market = market || s.Has(world.MarketPlace) > 0
		temple = temple || s.Has(world.Temple) > 0
		monument = monument || s.Has(world.Monument) > 0
	}
	for _, w := range g.Regions {
		if w.Settled() {
			flock += w.Grace.Flock(god.ID).People
		}
	}
	for _, w := range g.Wonders {
		wonder = wonder || w.Day > 0 && w.God == god.ID
	}
	learnt := false
	for _, known := range god.Unlocked {
		learnt = learnt || known
	}
	friends := false
	for _, other := range g.Gods {
		if other != god {
			stance := g.Stance(god.ID, other.ID)
			friends = friends || stance == world.TradePartner || stance == world.Ally || g.Bond(god.ID, other.ID) != nil
		}
	}
	once := func(done bool) Mark {
		if done {
			return Mark{1, 1}
		}
		return Mark{0, 1}
	}
	out := [world.DeedCount]Mark{
		world.FirstMiracle: once(god.Miracles > 0), world.FirstAnswer: once(god.Answered > 0),
		world.FirstVillage: once(tier >= world.Village), world.NewPower: once(learnt),
		world.FirstMarket: once(market), world.FirstTemple: once(temple),
		world.Flock200: {flock, 200}, world.FirstPact: once(friends), world.FiveArts: {arts, 5},
		world.FirstTown: once(tier >= world.Town), world.SecondTown: {int64(len(towns)), 2}, world.FoundPath: once(path),
		world.NewAge: once(era >= world.Industrial), world.People1500: {realm, 1500},
		world.FirstWonder: once(wonder), world.GodlyAge: once(monument),
	}
	// Some things take others, or somewhere to go.
	if len(g.Gods) < 2 {
		out[world.FirstPact] = Mark{}
	}
	if habitable(g) < 2 {
		out[world.SecondTown], out[world.People1500] = Mark{}, Mark{}
	}
	return out
}

func habitable(g *world.Globe) (n int64) {
	for _, w := range g.Regions {
		if w.Habitable {
			n++
		}
	}
	return n
}

// Progress is how far the world has come with a feat, and the god with the largest
// part in it, or zero.
func Progress(g *world.Globe, f world.Feat) (Mark, int) {
	part := make([]int64, len(g.Gods)+1) // by god
	var m Mark
	switch f {
	case world.Peopled:
		m.Goal = PeopleEach * habitable(g)
		for _, w := range g.Regions {
			n := w.Settlement.People.Total()
			m.Have += n
			part[w.Ruler] += n
		}
	case world.Connected:
		if m.Goal = habitable(g) * TradingShare / world.One; m.Goal < 2 {
			return Mark{}, 0
		}
		for _, w := range g.Regions {
			var moved int64
			for good := range w.Settlement.Abroad.Sent {
				moved += w.Settlement.Abroad.Sent[good] + w.Settlement.Abroad.Got[good]
			}
			if w.Settled() && moved >= world.One {
				m.Have++
				part[w.Ruler]++
			}
		}
	case world.Learned:
		m.Goal = int64(world.ArtCount)
		var known [world.ArtCount]bool
		for _, w := range g.Regions {
			if !w.Settled() {
				continue
			}
			for a, knows := range w.Settlement.Lore.Known {
				known[a] = known[a] || knows
			}
			part[w.Ruler] = max(part[w.Ruler], int64(w.Settlement.Lore.Count()))
		}
		for _, knows := range known {
			if knows {
				m.Have++
			}
		}
	case world.Peaceful:
		if len(g.Gods) < 2 {
			return Mark{}, 0
		}
		// Peace belongs to everyone.
		return Mark{(g.Day() - g.Unrest) / world.DaysPerYear, PeaceYears}, 0
	case world.Adorned:
		m.Goal = WondersUp
		for _, w := range g.Wonders {
			if w.Day > 0 {
				m.Have++
				part[w.God]++
			}
		}
	}
	led := 0
	for god := 1; god < len(part); god++ {
		if part[god] > 0 && (led == 0 || part[god] > part[led]) {
			led = god
		}
	}
	return m, led
}
