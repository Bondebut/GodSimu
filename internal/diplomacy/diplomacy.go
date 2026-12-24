// Package diplomacy is how gods deal with each other: offers and answers,
// friendship and war, and the contracts that bind a vassal to a suzerain.
package diplomacy

import (
	"slices"

	"github.com/Bondebut/GodSimu/internal/divine"
	"github.com/Bondebut/GodSimu/internal/figures"
	"github.com/Bondebut/GodSimu/internal/world"
)

const (
	// OfferDays is how long an offer waits: a world year, which is a week for a
	// player who has a life.
	OfferDays = world.DaysPerYear
	// MaxOffers is the most offers one god can have open.
	MaxOffers = 10
	// Notice is the days two gods must be enemies before either can go to war.
	Notice = 30

	// ContractYears is the term of a contract, and RenewDays how long before the
	// end a new one can be agreed.
	ContractYears = 3
	RenewDays     = 180
	MaxVassals    = 3
	MaxTribute    = 300 // per thousand
	// AnswerCall is the days a suzerain has to stand by an attacked vassal.
	AnswerCall = 30
	// LeaveFaith is what a vassal pays to be released before the term ends.
	LeaveFaith = 500 * world.One

	// Clash is the trust lost each month between gods whose elements are opposed,
	// and Coveted the influence at which a god's following on another's land
	// begins to cost trust.
	Clash   = 7
	Coveted = 100

	// Champion is the chance that a war makes a hero in each of the towns it
	// concerns, per ten thousand.
	Champion = 2000
)

const (
	NoSuchGod   divine.Refusal = "no_such_god"
	NoOffer     divine.Refusal = "offer_gone"
	Pointless   divine.Refusal = "already_so"
	AtWar       divine.Refusal = "at_war"
	TooSoon     divine.Refusal = "enemy_too_short"
	Bound       divine.Refusal = "bound_by_contract"
	TooMany     divine.Refusal = "too_many"
	BadTerms    divine.Refusal = "bad_terms"
	NoContract  divine.Refusal = "no_contract"
	NotYetRenew divine.Refusal = "too_early_to_renew"
)

// Propose sends an offer to another god.
func Propose(g *world.Globe, from, to int, kind world.OfferKind, terms world.Terms) error {
	if g.God(to) == nil || g.God(from) == nil || from == to {
		return NoSuchGod
	}
	if kind < 0 || kind >= world.OfferCount {
		return divine.Unknown
	}
	if kind != world.OfferProtection && kind != world.OfferService {
		terms = world.Terms{}
	}
	o := world.Offer{From: from, To: to, Kind: kind, Terms: terms, Until: g.Day() + OfferDays}
	if err := sound(g, &o); err != nil {
		return err
	}
	open := 0
	for _, other := range g.Offers {
		if other.From != from {
			continue
		}
		open++
		if other.To == to && other.Kind == kind {
			return Pointless
		}
	}
	if open >= MaxOffers {
		return TooMany
	}
	g.NextOffer++
	o.ID = g.NextOffer
	g.Offers = append(g.Offers, o)
	g.Tell("OFFER", map[string]int64{"kind": int64(kind)}, from, to)
	return nil
}

// sound reports whether an offer could be accepted as things stand.
func sound(g *world.Globe, o *world.Offer) error {
	stance := g.Stance(o.From, o.To)
	if stance >= world.Enemy && o.Kind != world.OfferPeace {
		return AtWar // peace comes first
	}
	switch o.Kind {
	case world.OfferTrade:
		if stance == world.TradePartner || stance == world.Ally {
			return Pointless
		}
	case world.OfferAlliance:
		if stance == world.Ally {
			return Pointless
		}
	case world.OfferPeace:
		if stance < world.Rival {
			return Pointless
		}
	default:
		lord, vassal := parties(o)
		if o.Terms.Tribute < 0 || o.Terms.Tribute > MaxTribute {
			return BadTerms
		}
		if old := g.Lord(vassal); old != nil && old.Suzerain == lord {
			if old.Until-g.Day() > RenewDays {
				return NotYetRenew
			}
			return nil
		}
		// Nobody serves two gods, and a vassal has no vassals of its own.
		if g.Lord(lord) != nil || len(vassals(g, vassal)) > 0 {
			return Bound
		}
		if len(vassals(g, lord)) >= MaxVassals {
			return TooMany
		}
	}
	return nil
}

func parties(o *world.Offer) (lord, vassal int) {
	if o.Kind == world.OfferProtection {
		return o.From, o.To
	}
	return o.To, o.From
}

func vassals(g *world.Globe, lord int) []int {
	var out []int
	for _, c := range g.Contracts {
		if c.Suzerain == lord {
			out = append(out, c.Vassal)
		}
	}
	return out
}

// Answer accepts or declines an offer made to a god. The one who made it can take
// it back by declining it.
func Answer(g *world.Globe, god int, id int64, accept bool) error {
	i := slices.IndexFunc(g.Offers, func(o world.Offer) bool { return o.ID == id })
	if i < 0 || g.Offers[i].To != god && (accept || g.Offers[i].From != god) {
		return NoOffer
	}
	o := g.Offers[i]
	if !accept {
		g.Offers = slices.Delete(g.Offers, i, i+1)
		if o.To == god {
			g.Warm(o.From, o.To, -10)
			g.Tell("OFFER_DECLINED", map[string]int64{"kind": int64(o.Kind)}, o.To, o.From)
		}
		return nil
	}
	if err := sound(g, &o); err != nil {
		return err
	}
	g.Offers = slices.Delete(g.Offers, i, i+1)
	switch o.Kind {
	case world.OfferTrade:
		set(g, o.From, o.To, world.TradePartner)
		g.Warm(o.From, o.To, 50)
		g.Tell("TRADE_PACT", nil, o.From, o.To)
	case world.OfferAlliance:
		set(g, o.From, o.To, world.Ally)
		g.Warm(o.From, o.To, 100)
		g.Tell("ALLIANCE", nil, o.From, o.To)
	case world.OfferPeace:
		before := g.Stance(o.From, o.To)
		tie := set(g, o.From, o.To, world.Neutral)
		if before == world.War {
			tie.Truce = g.Day() + TruceYears*world.DaysPerYear
		}
		g.Warm(o.From, o.To, 150)
		g.Tell("PEACE", nil, o.From, o.To)
	default:
		sign(g, &o)
	}
	return nil
}

func set(g *world.Globe, a, b int, stance world.Stance) *world.Tie {
	t := g.Tie(a, b)
	t.Stance, t.Since, t.Aggressor = stance, g.Day(), 0
	return t
}

// sign puts a contract in force. A vassal who had another suzerain leaves them for
// the new one, and is remembered for it.
func sign(g *world.Globe, o *world.Offer) {
	lord, vassal := parties(o)
	kind := "VASSAL"
	if old := g.Lord(vassal); old != nil {
		if old.Suzerain == lord {
			kind = "VASSAL_RENEWED"
			dissolve(g, vassal)
		} else {
			before := old.Suzerain
			dissolve(g, vassal)
			g.God(vassal).Shame(60)
			g.Warm(before, vassal, -300)
			g.Tell("VASSAL_TURNED", nil, vassal, before, lord)
		}
	}
	g.Contracts = append(g.Contracts, world.Contract{
		Suzerain: lord, Vassal: vassal, Terms: o.Terms,
		Since: g.Day(), Until: g.Day() + ContractYears*world.DaysPerYear,
	})
	g.Warm(lord, vassal, 100)
	g.Tell(kind, map[string]int64{"tribute": o.Terms.Tribute}, lord, vassal)
}

func dissolve(g *world.Globe, vassal int) {
	g.Contracts = slices.DeleteFunc(g.Contracts, func(c world.Contract) bool { return c.Vassal == vassal })
}

// Declare changes where a god stands with another without asking. Only a step
// away from friendship can be taken alone, or giving up a rivalry.
func Declare(g *world.Globe, from, to int, stance world.Stance) error {
	if g.God(to) == nil || from == to {
		return NoSuchGod
	}
	now := g.Stance(from, to)
	switch {
	case now == stance:
		return Pointless
	case now == world.War:
		return AtWar // only a peace both agree to ends a war
	case g.Bond(from, to) != nil && stance != world.Neutral:
		return Bound
	}
	switch stance {
	case world.Neutral:
		if now == world.Enemy {
			return AtWar // enmity too ends only by agreement
		}
	case world.Rival:
		if now == world.Enemy {
			return AtWar
		}
	case world.Enemy:
	case world.War:
		if now != world.Enemy || g.Day()-g.Tie(from, to).Since < Notice {
			return TooSoon
		}
		if divine.Sheltered(g, g.God(to)) {
			return divine.Newcomer
		}
	default:
		return divine.Unknown
	}

	// Breaking one's word is remembered by everyone.
	switch now {
	case world.TradePartner:
		g.God(from).Shame(20)
		g.Warm(from, to, -100)
	case world.Ally:
		g.God(from).Shame(80)
		g.Warm(from, to, -300)
	}
	tie := set(g, from, to, stance)
	kind := "PACT_ENDED"
	switch stance {
	case world.Rival:
		kind = "RIVALS"
		g.Warm(from, to, -100)
	case world.Enemy:
		kind = "ENEMIES"
		g.Warm(from, to, -250)
		g.God(from).Bold = true
	case world.War:
		kind = "WAR"
		tie.Aggressor = from
		g.Warm(from, to, -300)
	}
	g.Tell(kind, nil, from, to)
	if stance == world.War {
		callToArms(g, from, to)
		for _, id := range [...]int{from, to} {
			for _, w := range g.Realm(id) {
				figures.Rise(w, world.Hero, Champion, nil)
			}
		}
	}
	return nil
}

// callToArms holds everyone to what they promised when a war begins.
func callToArms(g *world.Globe, from, to int) {
	if c := g.Lord(to); c != nil && c.Terms.Defend && c.Called == 0 {
		c.Called = g.Day() + 1
		g.Tell("CALL_FOR_HELP", map[string]int64{"days": AnswerCall}, to, c.Suzerain, from)
	}
	for _, god := range g.Gods {
		if god.ID != from && god.ID != to && g.Stance(god.ID, to) == world.Ally {
			g.Warm(from, god.ID, -200)
		}
	}
	// Attacking an ally of one's suzerain or vassal breaks the peace between them.
	for _, c := range slices.Clone(g.Contracts) {
		other := 0
		switch from {
		case c.Vassal:
			other = c.Suzerain
		case c.Suzerain:
			other = c.Vassal
		}
		if other == 0 || !c.Terms.Peace || g.Stance(other, to) != world.Ally {
			continue
		}
		breach(g, &c, from)
	}
}

// breach ends a contract that one side has broken.
func breach(g *world.Globe, c *world.Contract, by int) {
	dissolve(g, c.Vassal)
	g.God(by).Shame(100)
	g.Warm(c.Suzerain, c.Vassal, -250)
	other := c.Suzerain
	if by == other {
		other = c.Vassal
	}
	g.Tell("CONTRACT_BROKEN", nil, by, other)
}

// Release ends a contract from either side. A suzerain may let a vassal go
// freely. A vassal pays for it, or rebels: that costs no faith, but makes an enemy
// and, unless trust was long gone, a bad name.
func Release(g *world.Globe, god int, vassal int, rebel bool) error {
	c := g.Lord(vassal)
	if c == nil || c.Vassal != god && c.Suzerain != god {
		return NoContract
	}
	lord := c.Suzerain
	if god == lord {
		dissolve(g, vassal)
		g.Tell("VASSAL_RELEASED", nil, lord, vassal)
		return nil
	}
	self := g.God(god)
	if rebel {
		if g.Tie(lord, vassal).Trust > -200 {
			self.Shame(100)
		}
		dissolve(g, vassal)
		set(g, lord, vassal, world.Enemy)
		g.Warm(lord, vassal, -300)
		self.Bold = true
		g.Tell("REBELLION", nil, vassal, lord)
		return nil
	}
	if self.Faith < LeaveFaith {
		return divine.NoFaith
	}
	self.Faith -= LeaveFaith
	dissolve(g, vassal)
	g.Warm(lord, vassal, -50)
	g.Tell("VASSAL_LEFT", nil, vassal, lord)
	return nil
}

// Run lets a day pass between the gods.
func Run(g *world.Globe) {
	g.Offers = slices.DeleteFunc(g.Offers, func(o world.Offer) bool { return g.Day() >= o.Until })
	for _, c := range slices.Clone(g.Contracts) {
		switch {
		case g.Day() >= c.Until:
			dissolve(g, c.Vassal)
			g.Tell("CONTRACT_ENDED", nil, c.Suzerain, c.Vassal)
		case c.Called > 0:
			heed(g, &c)
		}
	}
	if g.Day()%world.DaysPerMonth == 0 {
		for i := range g.Ties {
			t := &g.Ties[i]
			t.Trust -= t.Trust / 60
			if clash(g.God(t.A), g.God(t.B)) {
				t.Trust = max(t.Trust-Clash, -world.One)
			}
			switch t.Stance {
			case world.TradePartner:
				t.Trust = min(t.Trust+8, world.One)
			case world.Ally:
				t.Trust = min(t.Trust+14, world.One)
			}
		}
	}
	if g.Day()%world.DaysPerMonth == 0 {
		covet(g)
	}
	for _, god := range g.Gods {
		if god.Steward {
			steward(g, god)
		}
	}
}

// clash reports whether two gods are at odds by nature.
func clash(a, b *world.God) bool {
	x, y := a.Avatar.Element, b.Avatar.Element
	return x == "fire" && (y == "water" || y == "nature") || y == "fire" && (x == "water" || x == "nature")
}

// covet lets trust fade where one god's following grows on another's land, unless
// they are friends.
func covet(g *world.Globe) {
	for _, w := range g.Regions {
		if !w.Settled() || w.Ruler == 0 {
			continue
		}
		for _, f := range w.Grace.Flocks {
			if f.God != w.Ruler && f.Influence >= Coveted && g.Stance(f.God, w.Ruler) != world.Ally && g.Bond(f.God, w.Ruler) == nil {
				g.Warm(f.God, w.Ruler, -f.Influence/50)
			}
		}
	}
}

// heed checks whether a suzerain has stood by an attacked vassal, by becoming the
// attacker's enemy or by shielding one of the vassal's towns.
func heed(g *world.Globe, c *world.Contract) {
	attacked, stood := false, true
	for _, t := range g.Ties {
		if t.Stance != world.War || t.Aggressor == 0 || t.Aggressor == c.Vassal || t.A != c.Vassal && t.B != c.Vassal {
			continue
		}
		attacked = true
		stood = stood && g.Stance(c.Suzerain, t.Aggressor) >= world.Enemy
	}
	for _, w := range g.Realm(c.Vassal) {
		stood = stood || g.Day() < w.Grace.ShieldUntil
	}
	switch {
	case !attacked || stood:
		live := g.Lord(c.Vassal)
		live.Called = 0
		if attacked {
			g.Warm(c.Suzerain, c.Vassal, 150)
			g.Tell("CALL_ANSWERED", nil, c.Suzerain, c.Vassal)
		}
	case g.Day()+1-c.Called >= AnswerCall:
		breach(g, c, c.Suzerain)
	}
}
