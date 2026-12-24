// Package religion follows what people believe. Faith spreads from person to
// person, drifts as life changes, and can split or set neighbours at odds.
package religion

import (
	"context"

	"github.com/Bondebut/GodSimu/internal/world"
)

const (
	// FirstBelievers is the share of the founding families who already follow the
	// god, per thousand.
	FirstBelievers = 600

	// A usual person's devotion settles at Rest, more with priests, a temple and
	// a god of good name.
	Rest         = 250
	FromMinistry = 250
	FromTemple   = 100

	// Monthly chances per thousand of taking up the faith: at rest, with priests
	// to preach, and with every neighbour a believer.
	Convert         = 5
	ConvertMinistry = 20
	ConvertPeers    = 25
	// Lapse is the monthly chance that someone below LapseBelow gives it up.
	Lapse      = 80
	LapseBelow = 130
	// Rethink is the monthly chance that a believer moves to a school whose
	// teaching fits life much better than their own.
	Rethink = 3

	// DreadLasts is the share of the memory of wrath kept each month, per
	// thousand.
	DreadLasts = 985
)

type System struct{}

func (System) Name() string    { return "religion" }
func (System) Interval() int64 { return world.DaysPerMonth * world.TicksPerDay }

func (System) Execute(_ context.Context, w *world.State) error {
	s := &w.Settlement
	if s.Tier == world.Abandoned {
		return nil
	}
	r := world.NewRand(w.Seed, world.StreamFaith, w.Tick)
	if w.Tick == 0 {
		s.Religion.Main = w.God.Avatar.Tenet()
		s.Religion.Since[s.Religion.Main] = 1
	}
	raise(w, r)
	believe(w, r)
	s.Religion.Dread = s.Religion.Dread * DreadLasts / world.One
	drift(w, r)
	quarrel(w, r)
	prune(w)
	lead(w)
	return nil
}

// raise gives newcomers and the newborn their beginnings. Children take after
// their parents; strangers know only the old ways.
func raise(w *world.State, r *world.Rand) {
	s := &w.Settlement
	p := &s.People
	faithful := map[int64]bool{}
	if w.Tick == 0 {
		for _, h := range p.Households {
			faithful[h.ID] = r.Intn(1000) < FirstBelievers
		}
	}
	for i := range p.Persons {
		n := &p.Persons[i]
		if n.Piety != 0 {
			continue
		}
		n.Piety = r.Between(500, 1500)
		if faithful[n.Home] {
			n.Creed, n.Devotion = s.Religion.Main, 300*n.Piety/world.One
			continue
		}
		for _, id := range [...]int64{n.Mother, n.Father} {
			if parent := p.Person(id); parent != nil && parent.Creed != world.OldWays && n.Age <= 1 {
				n.Piety = (n.Piety + parent.Piety) / 2
				n.Creed, n.Devotion = parent.Creed, parent.Devotion/2
				break
			}
		}
	}
}

// believe moves everyone's devotion towards what their life supports, and lets
// people find or lose the faith.
func believe(w *world.State, r *world.Rand) {
	s := &w.Settlement
	p, rel := &s.People, &s.Religion
	ministry := s.Ministry()
	rest := Rest + FromMinistry*ministry/world.One + w.God.Reputation/5
	if s.Has(world.Temple) > 0 {
		rest += FromTemple
	}
	followers := p.Followers()
	believers := p.Total() - followers[world.OldWays]
	chance := Convert + ConvertMinistry*ministry/world.One + ConvertPeers*believers/max(p.Total(), 1) +
		w.God.Reputation/50
	if rel.Zealous {
		chance *= 3
	}
	fits := Fits(w)
	wiser := world.OldWays // the living school closest to life
	for t := range fits {
		if rel.Since[t] > 0 && (wiser == world.OldWays || fits[t] > fits[wiser]) {
			wiser = world.Tenet(t)
		}
	}
	for i := range p.Persons {
		n := &p.Persons[i]
		if n.Creed == world.OldWays {
			if r.Intn(1000) < chance {
				Join(n, meet(followers, rel, r))
			}
			continue
		}
		goal := world.Clamp(rest*n.Piety/world.One, 0, world.One)
		n.Devotion += (goal - n.Devotion) / 12
		switch {
		case n.Devotion < LapseBelow && r.Intn(1000) < Lapse:
			n.Creed, n.Devotion = world.OldWays, 0
		case rel.Zealous && n.Creed != rel.Main && r.Intn(1000) < chance:
			Join(n, rel.Main)
		case !rel.Zealous && fits[wiser] > fits[n.Creed]+SchismGap && r.Intn(1000) < Rethink:
			Join(n, wiser)
		}
	}
}

// meet picks the school a convert hears of first: the main one under a decree of
// one faith, or else that of a believer met by chance.
func meet(followers [world.TenetCount]int64, rel *world.Religion, r *world.Rand) world.Tenet {
	var believers int64
	for t := world.OldWays + 1; t < world.TenetCount; t++ {
		believers += followers[t]
	}
	if rel.Zealous || believers == 0 {
		return rel.Main
	}
	k := r.Intn(believers)
	for t := world.OldWays + 1; t < world.TenetCount; t++ {
		if k -= followers[t]; k < 0 {
			return t
		}
	}
	return rel.Main
}

// Join brings one person into a school.
func Join(n *world.Person, t world.Tenet) {
	n.Creed, n.Devotion = t, max(n.Devotion, 200*n.Piety/world.One)
}

// Stir changes the devotion of every believer, the pious most of all.
func Stir(s *world.Settlement, by int64) {
	for i := range s.People.Persons {
		if n := &s.People.Persons[i]; n.Creed != world.OldWays {
			weight := n.Piety
			if by < 0 {
				weight = 2*world.One - n.Piety // doubt comes easiest to the half-hearted
			}
			n.Devotion = world.Clamp(n.Devotion+by*weight/world.One, 0, world.One)
		}
	}
}

// Win brings each follower of the old ways into the faith with a chance per
// thousand, and returns how many came.
func Win(s *world.Settlement, r *world.Rand, chance int64) int64 {
	var won int64
	for i := range s.People.Persons {
		if n := &s.People.Persons[i]; n.Creed == world.OldWays && n.Piety != 0 && r.Intn(1000) < chance {
			Join(n, s.Religion.Main)
			won++
		}
	}
	return won
}

// lead names the most devout priest, or without priests the most devout elder,
// as the voice of the faith. A leader keeps the place for as long as they serve.
func lead(w *world.State) {
	s := &w.Settlement
	p, rel := &s.People, &s.Religion
	fits := func(n *world.Person) bool {
		return n != nil && n.Creed == rel.Main && n.Age >= s.Traits().Adult
	}
	priests := p.Priests() > 0
	if n := p.Person(rel.Leader); fits(n) && (n.Job == world.Priest || !priests) {
		return
	}
	rel.Leader = 0
	var best int64 = -1
	for i := range p.Persons {
		if n := &p.Persons[i]; fits(n) && (n.Job == world.Priest || !priests) && n.Devotion > best {
			rel.Leader, best = n.ID, n.Devotion
		}
	}
	if n := p.Person(rel.Leader); n != nil {
		w.EmitNamed(s.FullName(n), "FAITH_LEADER", map[string]int64{"tenet": int64(rel.Main)})
	}
}
