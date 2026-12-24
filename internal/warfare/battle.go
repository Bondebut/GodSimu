package warfare

import (
	"github.com/Bondebut/GodSimu/internal/figures"
	"github.com/Bondebut/GodSimu/internal/population"
	"github.com/Bondebut/GodSimu/internal/religion"
	"github.com/Bondebut/GodSimu/internal/world"
)

const (
	// Rounds is how often two sides close with each other before the weaker gives way,
	// Bloody how many fall in each when the other side is a match, and Chance how far
	// luck can tip it either way, the last two per thousand.
	Rounds = 6
	Bloody = 60
	Chance = 150
	// Broken is the heart below which soldiers run or go home, and Dismay what a round
	// against a match costs them besides the sight of those who fell, per thousand.
	Broken = 250
	Dismay = 40
	// Pursued is how many more of those who run are caught, and Dropped the share of
	// their weapons that is left on the field, per thousand.
	Pursued = 100
	Dropped = 300
	// Glory is the chance that a battle makes a hero of one of those who won it, per
	// ten thousand.
	Glory = 2500
)

// band is one body of soldiers in a battle: an army, or those who came out of the
// town.
type band struct {
	from *world.State
	army *world.Army // nil for the soldiers of the town
	Host
	lost int64
}

func (b *band) has(n *world.Person) bool {
	if b.army == nil {
		return n.Garrison()
	}
	return b.army.Has(n)
}

type bands []band

// whole is a side taken together.
func (bs bands) whole() Host {
	if len(bs) == 1 {
		return bs[0].Host
	}
	var h Host
	for i := range bs {
		b := &bs[i]
		h.Men += b.Men
		h.Drill += b.Drill * b.Men
		h.Arms += b.Arms * b.Men
		h.Craft += b.Craft * b.Men
		h.Morale += b.Morale * b.Men
		h.Lead = max(h.Lead, b.Lead)
		h.Ground = b.Ground
	}
	n := max(h.Men, 1)
	h.Drill, h.Arms, h.Craft, h.Morale = h.Drill/n, h.Arms/n, h.Craft/n, h.Morale/n
	return h
}

func (bs bands) might() int64 {
	var n int64
	for i := range bs {
		n += bs[i].Might()
	}
	return n
}

// take has a side go through a round against one that is worth so much of it.
func (bs bands) take(r *world.Rand, against int64) {
	for i := range bs {
		b := &bs[i]
		if b.Men == 0 {
			continue
		}
		before := b.Men
		fell := min(share(r, b.Men, Bloody*against/world.One, world.One), b.Men)
		b.Men -= fell
		b.lost += fell
		b.Morale = max(b.Morale-fell*2*world.One/before-Dismay*against/world.One, 0)
	}
}

// battle is fought in the open between those who lie before a town or hold it and
// those who come for them: an army sent to help, the town's own soldiers or both.
// It reports whether the besiegers kept the field.
func battle(g *world.Globe, w *world.State, camp []*world.Army, help *world.Army) bool {
	r := world.NewRand(w.Seed, world.StreamWar, -w.Tick)
	var ours, theirs bands
	for _, a := range camp {
		ours = append(ours, band{from: g.Regions[a.Home], army: a, Host: Of(g, a)})
	}
	if help != nil {
		theirs = append(theirs, band{from: g.Regions[help.Home], army: help, Host: Of(g, help)})
	}
	if w.Settlement.Besieged() {
		if out := Guard(w); out.Men > 0 {
			theirs = append(theirs, band{from: w, Host: out})
		}
	}
	first, second := ours.whole(), theirs.whole()
	luck := func(n int64) int64 { return n * r.Between(world.One-Chance, world.One+Chance) / world.One }
	for range Rounds {
		a, b := max(luck(ours.might()), 1), max(luck(theirs.might()), 1)
		ours.take(r, min(b*world.One/a, 3*world.One))
		theirs.take(r, min(a*world.One/b, 3*world.One))
		if now, then := ours.whole(), theirs.whole(); now.Morale < Broken || then.Morale < Broken || now.Men == 0 || then.Men == 0 {
			break
		}
	}
	mine, other := ours.whole(), theirs.whole()
	stood, held := mine.Men > 0 && mine.Morale >= Broken, other.Men > 0 && other.Morale >= Broken
	kept := stood && !held || stood == held && ours.might() >= theirs.might()

	winners, losers := theirs, ours
	why := reason(&second, &first)
	if kept {
		winners, losers = ours, theirs
		why = reason(&first, &second)
	}
	var dropped int64
	for i := range losers {
		b := &losers[i]
		caught := min(share(r, b.Men, Pursued, world.One), b.Men)
		b.Men -= caught
		b.lost += caught
		dropped += b.settle(r, -100)
		religion.Stir(&b.from.Settlement, b.from.Ruler, -Shaken/4)
	}
	for i := range winners {
		b := &winners[i]
		b.settle(r, 150)
		religion.Stir(&b.from.Settlement, b.from.Ruler, Shaken/4)
		if i == 0 {
			b.arm(dropped)
		}
	}
	god := w.Ruler
	if help != nil {
		god = help.God
	}
	w.Emit("BATTLE", map[string]int64{
		"by": int64(w.Settlement.Siege.By), "god": int64(god), "kept": truth(kept), "why": why,
		"men": first.Men, "foes": second.Men, "lost": ours.dead(), "killed": theirs.dead(),
	})
	for i := range winners {
		b := &winners[i]
		if figures.Rise(b.from, world.Hero, Glory, b.has) {
			break
		}
	}
	return kept
}

func (bs bands) dead() int64 {
	var n int64
	for i := range bs {
		n += bs[i].lost
	}
	return n
}

// settle buries those who fell and counts up what is left. It returns the weapons
// that were left lying.
func (b *band) settle(r *world.Rand, heart int64) int64 {
	population.Slay(b.from, r, b.has, b.lost)
	store := &b.from.Settlement.Stock[world.Weapons]
	if b.army != nil {
		b.army.Men -= b.lost
		b.army.Morale = world.Clamp(b.Morale+heart, 0, world.One)
		store = &b.army.Weapons
	}
	before := b.Men + b.lost
	left := *store * (b.lost * world.One / max(before, 1)) / world.One
	if heart < 0 {
		left = max(left, *store*Dropped/world.One)
	}
	*store -= left
	return left
}

// arm hands out weapons picked up from the field.
func (b *band) arm(weapons int64) {
	if b.army == nil {
		b.from.Settlement.Stock[world.Weapons] += weapons
		return
	}
	b.army.Weapons += weapons
}
