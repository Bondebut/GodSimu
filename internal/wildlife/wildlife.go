// Package wildlife follows the food chain that nobody looks after: grass feeds the
// herds, herds feed the beasts of prey, and people take their share of both.
package wildlife

import (
	"context"

	"github.com/Bondebut/GodSimu/internal/world"
)

const (
	// Regrowth is the share of the missing grass that comes back in a warm, wet
	// month, and Grazed what as many animals as the land can feed eat in a month,
	// per thousand.
	Regrowth = 380
	Grazed   = 130
	// ThinGrass is the pasture below which animals starve, and FullGrass the one at
	// which they have all they want, per thousand.
	ThinGrass = 60
	FullGrass = 500
	// Snow is the share of the pasture that a month of hard frost hides, per
	// thousand.
	Snow = 600

	// Born is the herd's young in each month of spring, Aged what dies of old age in
	// any month and Starved what dies in a month with nothing to eat, per thousand.
	// One spring is up to Luck better or worse than another.
	Born    = 140
	Aged    = 9
	Starved = 160
	Luck    = 500

	// Appetite is the animals one beast of prey brings down in a month where there
	// are plenty, in thousandths. Hidden is the part of the herd that it never finds,
	// per thousand of the range, and HalfPrey what there has to be on top of that
	// for it to catch half as many. Need is what it takes to live.
	Appetite = 2000
	Hidden   = 150
	HalfPrey = 300
	Need     = 1000
	// Whelped, Lost and Famished are the same as Born, Aged and Starved for them.
	// MostPack is the most there is room for, per thousand of the range.
	Whelped  = 400
	Lost     = 35
	Famished = 220
	MostPack = 50

	// RemnantHerd and RemnantPack are the few that always find a corner to hide in,
	// per thousand of the range.
	RemnantHerd = 30
	RemnantPack = 1

	// Roaming and Prowling are the share of the herd and of the pack that would leave
	// a full land for an empty one next door in a month, per thousand.
	Roaming  = 80
	Prowling = 120

	// Few, Enough, Many and Fewer are the crowding at which people notice that the
	// animals are all but gone, that they are back, that there are too many, and that
	// it is over, per thousand. Eaten and Green are the same for the pasture.
	Few    = 330
	Enough = 480
	Many   = 900
	Fewer  = 650
	Eaten  = 320
	Green  = 560
)

type System struct{}

func (System) Name() string    { return "wildlife" }
func (System) Interval() int64 { return world.DaysPerMonth * world.TicksPerDay }

func (System) Execute(_ context.Context, w *world.State) error {
	w.Survey()
	if w.Wild.Range == 0 {
		return nil
	}
	graze(w)
	meat := breed(w)
	if w.Settled() {
		notice(w)
		if w.Season() == world.Winter {
			raid(w, meat)
		}
	}
	return nil
}

// graze lets the grass grow with the weather and the herds eat it.
func graze(w *world.State) {
	l := &w.Wild
	warm := world.Ramp(w.Climate.Temperature, 2000, 12000)
	wet := min(w.Climate.Moisture*world.One/600, world.One)
	grown := (world.One - l.Grass) * Regrowth / world.One * warm / world.One * wet / world.One
	// The last of it is hard to find.
	eaten := l.Crowd() * Grazed / world.One * world.Ramp(l.Grass, 0, FullGrass) / world.One
	l.Grass = world.Clamp(l.Grass+grown-eaten, 0, world.One)
}

// breed settles a month of births and deaths among the herds and the beasts. It
// returns how well the beasts have eaten, One being just enough to live on.
func breed(w *world.State) int64 {
	l := &w.Wild
	fed := world.Ramp(l.Grass, ThinGrass, FullGrass)
	fed -= fed * Snow / world.One * world.Ramp(-w.Climate.Temperature, 0, 8000) / world.One

	open := max(l.Crowd()-Hidden, 0)
	prey := open * world.One / (open + HalfPrey)
	killed := l.Pack * Appetite / world.One * prey / world.One
	meat := Appetite * prey / world.One * world.One / Need // One is just enough

	herd := l.Herd - l.Herd*Aged/world.One - l.Herd*Starved/world.One*(world.One-fed)/world.One*(world.One-fed)/world.One
	pack := l.Pack - l.Pack*Lost/world.One - l.Pack*Famished/world.One*world.Clamp(world.One-meat, 0, world.One)/world.One
	if w.Season() == world.Spring {
		year := world.NewRand(w.Seed, world.StreamWild, w.Year()).Between(world.One-Luck, world.One+Luck)
		herd += l.Herd * Born / world.One * fed / world.One * year / world.One
		room := max(world.One-l.Pack*world.One/max(l.Range*MostPack/world.One, 1), 0)
		pack += l.Pack * Whelped / world.One * world.Ramp(meat, 800, 1400) / world.One * room / world.One
	}
	l.Bag += l.Hunted - l.Bag/world.MonthsPerYear
	l.Herd = max(herd-killed-l.Hunted, l.Range*RemnantHerd/world.One)
	l.Pack = max(pack, l.Range*RemnantPack/world.One)
	l.Hunted = 0
	return meat
}

// notice tells people of what they can see for themselves: herds that have grown
// too large, or have gone, and pasture eaten bare.
func notice(w *world.State) {
	l := &w.Wild
	crowd := l.Crowd()
	turn := func(flag *bool, when, over bool, kind string) {
		switch {
		case !*flag && when:
			*flag = true
			if kind != "" {
				w.Emit(kind, map[string]int64{"heads": l.Herd / world.One, "hunted": l.Bag / world.One})
			}
		case *flag && over:
			*flag = false
		}
	}
	turn(&l.Teeming, crowd >= Many, crowd < Fewer, "HERDS_TEEMING")
	turn(&l.Bare, l.Grass < Eaten && w.Season() != world.Winter, l.Grass > Green, "PASTURE_BARE")
	gone := l.Scarce
	turn(&l.Scarce, crowd < Few, crowd >= Enough, "HERDS_GONE")
	if gone && !l.Scarce {
		w.Emit("HERDS_BACK", map[string]int64{"heads": l.Herd / world.One})
	}
}

// Roam lets animals cross into the next region once a month, towards emptier land.
// The sea keeps them apart.
func Roam(g *world.Globe) {
	if g.Day()%world.DaysPerMonth != 0 {
		return
	}
	herds, packs := make([]int64, len(g.Regions)), make([]int64, len(g.Regions))
	for i, w := range g.Regions {
		for _, k := range g.Neighbours(i) {
			to := g.Regions[k]
			if w.Wild.Range == 0 || to.Wild.Range == 0 {
				continue
			}
			herd := w.Wild.Herd * Roaming / world.One * pull(crowded(&w.Wild), crowded(&to.Wild)) / world.One
			pack := w.Wild.Pack * Prowling / world.One * pull(hungry(&w.Wild), hungry(&to.Wild)) / world.One
			herds[i], herds[k] = herds[i]-herd, herds[k]+herd
			packs[i], packs[k] = packs[i]-pack, packs[k]+pack
		}
	}
	for i, w := range g.Regions {
		w.Wild.Herd += herds[i]
		w.Wild.Pack += packs[i]
	}
}

func pull(here, there int64) int64 { return world.Clamp(here-there, 0, world.One) }

// crowded is how little room and grass a herd has.
func crowded(l *world.Wild) int64 { return l.Crowd() + (world.One-l.Grass)/2 }

// hungry is how many beasts there are to every hundred head of the herd.
func hungry(l *world.Wild) int64 { return l.Pack * 100 / max(l.Herd/world.One, 1) / 2 }
