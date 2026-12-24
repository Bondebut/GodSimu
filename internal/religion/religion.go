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
	// BetterName is how much better another god's reputation has to be before
	// people begin to turn to them, and WornThin the devotion below which a
	// believer can be won by another god's miracle.
	BetterName = 300
	WornThin   = 250

	// DreadLasts is the share of the memory of wrath kept each month, per
	// thousand.
	DreadLasts = 985
)

type System struct{}

func (System) Name() string    { return "religion" }
func (System) Interval() int64 { return world.DaysPerMonth * world.TicksPerDay }

func (System) Execute(_ context.Context, w *world.State) error {
	s := &w.Settlement
	if !w.Settled() {
		return nil
	}
	r := world.NewRand(w.Seed, world.StreamFaith, w.Tick)
	first := s.Religion.Main == world.OldWays
	if first {
		begin(w)
	}
	raise(w, r, first)
	believe(w, r)
	s.Religion.Dread = s.Religion.Dread * DreadLasts / world.One
	if s.Religion.Main != world.OldWays {
		drift(w, r)
	}
	quarrel(w, r)
	prune(w)
	lead(w)
	return nil
}

// begin finds the teaching that speaks for the faith in a new town: its ruler's,
// or where nobody rules the one most people brought with them.
func begin(w *world.State) {
	rel := &w.Settlement.Religion
	main := w.God.Avatar.Tenet()
	if main == world.OldWays {
		followers := w.Settlement.People.Followers()
		for t := world.OldWays + 1; t < world.TenetCount; t++ {
			if followers[t] > 0 && (main == world.OldWays || followers[t] > followers[main]) {
				main = t
			}
		}
	}
	if main != world.OldWays {
		rel.Main = main
		Teach(w, main)
	}
}

// Teach makes a school known in the settlement.
func Teach(w *world.State, t world.Tenet) {
	if rel := &w.Settlement.Religion; t != world.OldWays && rel.Since[t] == 0 {
		rel.Since[t] = w.Day() + 1
	}
}

// raise gives newcomers and the newborn their beginnings. Children take after
// their parents; strangers know only the old ways.
func raise(w *world.State, r *world.Rand, first bool) {
	s := &w.Settlement
	p := &s.People
	faithful := map[int64]bool{}
	if first && w.Ruler != 0 {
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
			n.Patron, n.Creed, n.Devotion = w.Ruler, s.Religion.Main, 300*n.Piety/world.One
			continue
		}
		for _, id := range [...]int64{n.Mother, n.Father} {
			if parent := p.Person(id); parent != nil && parent.Creed != world.OldWays && n.Age <= 1 {
				n.Piety = (n.Piety + parent.Piety) / 2
				n.Patron, n.Creed, n.Devotion = parent.Patron, parent.Creed, parent.Devotion/2
				break
			}
		}
	}
}

// believe moves everyone's devotion towards what their life supports, and lets
// people find, change or lose the faith.
func believe(w *world.State, r *world.Rand) {
	s := &w.Settlement
	p, rel := &s.People, &s.Religion
	ministry := s.Ministry()
	// The priests and the temple serve the ruler.
	rest := make([]int64, len(w.Gods)+1)
	for id := range rest {
		rest[id] = Rest + w.Patron(id).Reputation/5
	}
	rest[w.Ruler] += FromMinistry * ministry / world.One
	if s.Has(world.Temple) > 0 {
		rest[w.Ruler] += FromTemple
	}
	if saint := p.Person(s.Figures[world.Saint].Person); saint != nil {
		rest[saint.Patron] += world.SaintFaith
	}
	known := gather(w)
	chance := Convert + ConvertMinistry*ministry/world.One + ConvertPeers*known.all/max(p.Total(), 1) +
		w.God.Reputation/50
	if rel.Zealous {
		chance *= 3
	}
	better := known.best(w)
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
				if t, god := known.meet(w, r); god != 0 {
					Join(n, t, god)
				}
			}
			continue
		}
		goal := world.Clamp(rest[n.Patron]*n.Piety/world.One, 0, world.One)
		n.Devotion += (goal - n.Devotion) / 12
		switch {
		case n.Devotion < LapseBelow && r.Intn(1000) < Lapse:
			n.Patron, n.Creed, n.Devotion = 0, world.OldWays, 0
		case rel.Zealous && (n.Creed != rel.Main || n.Patron != w.Ruler) && w.Ruler != 0 && r.Intn(1000) < chance:
			Join(n, rel.Main, w.Ruler)
		case !rel.Zealous && fits[wiser] > fits[n.Creed]+SchismGap && r.Intn(1000) < Rethink:
			Join(n, wiser, n.Patron)
		case !rel.Zealous && better != 0 && w.Patron(better).Reputation > w.Patron(n.Patron).Reputation+BetterName && r.Intn(1000) < Rethink:
			Join(n, n.Creed, better)
		}
	}
}

// crowd counts the believers of each school and god.
type crowd struct {
	all  int64
	each [world.TenetCount][]int64
}

func gather(w *world.State) crowd {
	var c crowd
	for t := range c.each {
		c.each[t] = make([]int64, len(w.Gods)+1)
	}
	for i := range w.Settlement.People.Persons {
		if n := &w.Settlement.People.Persons[i]; n.Creed != world.OldWays {
			c.each[n.Creed][n.Patron]++
			c.all++
		}
	}
	return c
}

// best is the god of best name among those with followers here, or zero if there
// is only one to choose from.
func (c *crowd) best(w *world.State) int {
	best, rivals := 0, 0
	for id := 1; id <= len(w.Gods); id++ {
		var n int64
		for t := range c.each {
			n += c.each[t][id]
		}
		if n == 0 {
			continue
		}
		rivals++
		if best == 0 || w.Patron(id).Reputation > w.Patron(best).Reputation {
			best = id
		}
	}
	if rivals < 2 {
		return 0
	}
	return best
}

// meet picks the school and god a convert hears of first: the main one and the
// ruler under a decree of one faith, or else those of a believer met by chance.
func (c *crowd) meet(w *world.State, r *world.Rand) (world.Tenet, int) {
	rel := &w.Settlement.Religion
	if rel.Zealous || c.all == 0 {
		return rel.Main, w.Ruler
	}
	k := r.Intn(c.all)
	for t := range c.each {
		for id, n := range c.each[t] {
			if k -= n; k < 0 {
				return world.Tenet(t), id
			}
		}
	}
	return rel.Main, w.Ruler
}

// Join brings one person into a god's school.
func Join(n *world.Person, t world.Tenet, god int) {
	n.Patron, n.Creed, n.Devotion = god, t, max(n.Devotion, 200*n.Piety/world.One)
}

// Stir changes the devotion of a god's followers, the pious most of all. Zero
// stirs every believer.
func Stir(s *world.Settlement, god int, by int64) {
	for i := range s.People.Persons {
		if n := &s.People.Persons[i]; n.Creed != world.OldWays && (god == 0 || n.Patron == god) {
			weight := n.Piety
			if by < 0 {
				weight = 2*world.One - n.Piety // doubt comes easiest to the half-hearted
			}
			n.Devotion = world.Clamp(n.Devotion+by*weight/world.One, 0, world.One)
		}
	}
}

// Win brings each follower of the old ways to a god with a chance per thousand,
// and returns how many came. A god from elsewhere also wins those whose faith in
// another has worn thin.
func Win(w *world.State, r *world.Rand, chance int64, god *world.God) int64 {
	s := &w.Settlement
	t := s.Religion.Main
	if god.ID != w.Ruler || t == world.OldWays {
		t = god.Avatar.Tenet()
	}
	var won int64
	for i := range s.People.Persons {
		n := &s.People.Persons[i]
		if n.Piety == 0 || n.Patron == god.ID || n.Creed != world.OldWays && (god.ID == w.Ruler || n.Devotion >= WornThin) {
			continue
		}
		if r.Intn(1000) < chance {
			Join(n, t, god.ID)
			won++
		}
	}
	if won > 0 {
		Teach(w, t)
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
