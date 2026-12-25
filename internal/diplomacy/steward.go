package diplomacy

import (
	"cmp"
	"slices"

	"github.com/Bondebut/GodSimu/internal/aims"
	"github.com/Bondebut/GodSimu/internal/divine"
	"github.com/Bondebut/GodSimu/internal/trade"
	"github.com/Bondebut/GodSimu/internal/warfare"
	"github.com/Bondebut/GodSimu/internal/world"
)

const (
	// Friendly and Close are the trust a steward needs to ally and to serve.
	Friendly = 250
	Close    = 200
	// Wary, Hostile and Furious are the trust at which it becomes a rival, an
	// enemy and goes to war.
	Wary    = -300
	Hostile = -500
	Furious = -700
	// Weary is the days of war after which it wants peace.
	Weary = world.DaysPerYear
	// Mightier is how many times stronger a suzerain has to be, per thousand.
	Mightier = 1500
	// FairTribute is the most a steward will pay.
	FairTribute = 150
	// TruceYears is how long after a war it does not think of turning on the other
	// again.
	TruceYears = 12
	// Blows is the days between a steward's own strikes in a war.
	Blows = 180
	// Bold is how much of a match its armies have to be for a town before a steward
	// calls on them. It sends no more than Joined at once and stops at Sure.
	Bold   = 850
	Sure   = 1500
	Joined = 3
	// Grasp is the days a steward goes on with a war while it holds a town.
	Grasp = 3 * world.DaysPerYear
)

// steward plays a god nobody has taken: it cares for its people every day and
// deals with the others once a month.
func steward(g *world.Globe, god *world.God) {
	for _, w := range g.Realm(god.ID) {
		divine.Care(g, w)
	}
	if g.Day()%world.DaysPerMonth != int64(god.ID)%world.DaysPerMonth || len(g.Realm(god.ID)) == 0 {
		return
	}
	for _, o := range slices.Clone(g.Offers) {
		if o.To == god.ID {
			// What cannot be accepted now is turned down.
			if !agrees(g, god, &o) || Answer(g, god.ID, o.ID, true) != nil {
				_ = Answer(g, god.ID, o.ID, false)
			}
		}
	}
	for _, other := range g.Gods {
		if other != god && len(g.Realm(other.ID)) > 0 {
			approach(g, god, other)
		}
	}
	aims.Dream(g, god)
	if c := g.Lord(god.ID); c != nil {
		serve(g, god, c)
	}
	for _, c := range slices.Clone(g.Contracts) {
		if c.Suzerain == god.ID && c.Called > 0 {
			defend(g, god, c.Vassal)
		}
	}
}

// Strength is what a god could bring to bear: people, the faith they give, and the
// tools they work with.
func Strength(g *world.Globe, god int) int64 {
	var n int64
	for _, w := range g.Realm(god) {
		n += w.Settlement.People.Total() * (world.One + w.Settlement.ToolCover()/2) / world.One
	}
	return n + g.God(god).FaithDay/world.One
}

// agrees is a steward's judgement of an offer.
func agrees(g *world.Globe, god *world.God, o *world.Offer) bool {
	from := g.God(o.From)
	tie := *g.Tie(o.From, god.ID)
	// A good name opens doors.
	trust := tie.Trust + from.Reputation/5
	switch o.Kind {
	case world.OfferTrade:
		return trust > -200
	case world.OfferAlliance:
		return trust >= Friendly
	case world.OfferPeace:
		return tie.Stance != world.War || g.Day()-tie.Since >= Weary/2 || Strength(g, o.From) > Strength(g, god.ID)
	case world.OfferProtection:
		if c := g.Lord(god.ID); c != nil && c.Suzerain != o.From {
			return false
		}
		return trust >= Close && o.Terms.Tribute <= FairTribute && o.Terms.Defend &&
			Strength(g, o.From)*world.One >= Strength(g, god.ID)*Mightier
	case world.OfferService:
		return trust >= 0
	}
	return false
}

// approach takes the next step with another god, if there is one worth taking.
func approach(g *world.Globe, god, other *world.God) {
	tie := *g.Tie(god.ID, other.ID)
	if g.Bond(god.ID, other.ID) != nil {
		return
	}
	near := slices.ContainsFunc(g.Realm(god.ID), func(a *world.State) bool {
		return slices.ContainsFunc(g.Realm(other.ID), func(b *world.State) bool { return trade.Within(g, a, b) })
	})
	if !near {
		return
	}
	truce := g.Day() < tie.Truce
	ask := func(kind world.OfferKind) { _ = Propose(g, god.ID, other.ID, kind, world.Terms{}) }
	switch tie.Stance {
	case world.Neutral:
		markets := func(id int) bool {
			return slices.ContainsFunc(g.Realm(id), func(w *world.State) bool { return w.Settlement.Has(world.MarketPlace) > 0 })
		}
		switch {
		case tie.Trust <= Wary && !truce:
			_ = Declare(g, god.ID, other.ID, world.Rival)
		case tie.Trust > -100 && markets(god.ID) && markets(other.ID):
			ask(world.OfferTrade)
		}
	case world.TradePartner:
		switch {
		case tie.Trust <= Wary:
			_ = Declare(g, god.ID, other.ID, world.Rival)
		case tie.Trust >= Friendly+100:
			ask(world.OfferAlliance)
		}
	case world.Ally:
		if tie.Trust <= Wary {
			_ = Declare(g, god.ID, other.ID, world.Neutral)
		}
	case world.Rival:
		switch {
		case tie.Trust <= Hostile && !truce:
			_ = Declare(g, god.ID, other.ID, world.Enemy)
		case tie.Trust > Wary/2:
			ask(world.OfferPeace)
		}
	case world.Enemy:
		switch {
		case tie.Trust <= Furious && god.Avatar.Temper == "stern":
			_ = Declare(g, god.ID, other.ID, world.War)
		case tie.Trust > Hostile:
			ask(world.OfferPeace)
		}
	case world.War:
		if days := g.Day() - tie.Since; days >= Grasp || days >= Weary && !gripping(g, god, other) {
			ask(world.OfferPeace)
			return
		}
		smite(g, god, other)
		command(g, god, other)
	}
}

// gripping reports whether a god's soldiers hold a town of another, or are about to
// take one.
func gripping(g *world.Globe, god, other *world.God) bool {
	return slices.ContainsFunc(g.Realm(other.ID), func(w *world.State) bool {
		return w.Settlement.Siege.By == god.ID && w.Settlement.Siege.Worn >= warfare.Nearly
	})
}

// command is what a steward does with its armies in a war: it sends them out, one
// campaign at a time, against the town they stand the best chance with. It leaves
// those alone whose god is far away.
func command(g *world.Globe, god, other *world.God) {
	if divine.Asleep(g, other.ID, god.ID) {
		return
	}
	var free []*world.State
	for _, w := range g.Realm(god.ID) {
		if g.Army(w.Index) != nil || w.Settlement.Watch.Target != 0 {
			return
		}
		if w.Settlement.Siege.By == 0 && warfare.Coming(g, w) == nil {
			free = append(free, w)
		}
	}
	var target *world.State
	var best int64
	var sent []*world.State
	for _, w := range g.Realm(other.ID) {
		if warfare.Business(g, god.ID, w) != nil {
			continue
		}
		var able []*world.State
		for _, h := range free {
			if _, open := warfare.Way(g, h, w, god.ID); open && warfare.Ready(h).Men >= warfare.Band {
				able = append(able, h)
			}
		}
		slices.SortStableFunc(able, func(a, b *world.State) int {
			x, y := warfare.Ready(a), warfare.Ready(b)
			return cmp.Compare(y.Might(), x.Might())
		})
		inside := warfare.Expected(w)
		var sum int64
		n := 0
		for n < min(len(able), Joined) && sum*world.One < inside.Might()*Sure {
			host := warfare.Ready(able[n])
			sum += host.Might()
			n++
		}
		if odds := sum * world.One / max(inside.Might(), 1); odds >= Bold && odds > best {
			target, best, sent = w, odds, able[:n]
		}
	}
	for _, h := range sent {
		_ = warfare.Rouse(g, god, h, target)
	}
}

// serve is what a steward does under a suzerain: it renews while things go well,
// and rebels when it has been wronged and could stand alone.
func serve(g *world.Globe, god *world.God, c *world.Contract) {
	trust := g.Tie(god.ID, c.Suzerain).Trust
	switch {
	case trust <= Wary && Strength(g, god.ID)*world.One >= Strength(g, c.Suzerain)*world.One/2:
		_ = Release(g, god.ID, god.ID, true)
	case c.Until-g.Day() <= RenewDays && trust >= Close:
		_ = Propose(g, god.ID, c.Suzerain, world.OfferService, c.Terms)
	}
}

// defend turns on whoever attacked a vassal, or shields it if that is not
// possible.
func defend(g *world.Globe, god *world.God, vassal int) {
	for _, t := range slices.Clone(g.Ties) {
		if t.Stance != world.War || t.Aggressor == 0 || t.Aggressor == vassal || t.A != vassal && t.B != vassal {
			continue
		}
		if g.Stance(god.ID, t.Aggressor) < world.Enemy {
			_ = Declare(g, god.ID, t.Aggressor, world.Enemy)
		}
	}
	for _, w := range g.Realm(vassal) {
		if divine.Cast(g, god, w, world.Shield, 0) == nil {
			return
		}
	}
}

// smite strikes the heart of an enemy's largest town, now and then.
func smite(g *world.Globe, god, other *world.God) {
	if !divine.Knows(god, world.Wrath) {
		_ = divine.Unlock(g, god, world.Wrath)
		return
	}
	var target *world.State
	for _, w := range g.Realm(other.ID) {
		if target == nil || w.Settlement.People.Total() > target.Settlement.People.Total() {
			target = w
		}
	}
	if target == nil || g.Day() < target.Grace.StruckUntil+Blows-divine.StrikeRest {
		return
	}
	s := &target.Settlement
	if short := divine.Price(god, target, world.Wrath) - god.Power; short > 0 {
		_ = divine.Offer(god, min(short*divine.FaithPerPower/world.One+1, god.Faith/world.One))
	}
	_ = divine.Cast(g, god, target, world.Wrath, s.Y*target.Width+s.X)
}
