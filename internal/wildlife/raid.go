package wildlife

import (
	"github.com/Bondebut/GodSimu/internal/figures"
	"github.com/Bondebut/GodSimu/internal/population"
	"github.com/Bondebut/GodSimu/internal/world"
)

const (
	// RaidChance is the chance in each month of winter that a full pack comes to the
	// houses, per thousand. A starving one is twice as likely to.
	RaidChance = 90
	// FullPack is how many beasts dare as much as they ever will, and LonePack the
	// fewest that dare at all, in thousandths.
	FullPack = 6000
	LonePack = 1500
	// RaidRest is the years before they come again.
	RaidRest = 3
	// Caught is the most people they take, and Dragged the share of the food in store
	// that is lost with the livestock, per thousand.
	Caught  = 2
	Dragged = 20
	// Slain is how many beasts fall for every HuntersPer people in the town, and
	// Brave the chance that whoever drove them off becomes a hero, per ten thousand.
	Slain      = 1000
	HuntersPer = 150
	Brave      = 5000
)

// raid brings hungry beasts to the houses in winter.
func raid(w *world.State, meat int64) {
	l, s := &w.Wild, &w.Settlement
	if l.Pack < LonePack || l.Raided > 0 && w.Day()-l.Raided < RaidRest*world.DaysPerYear || w.Day() < w.Grace.ShieldUntil {
		return
	}
	r := world.NewRand(w.Seed, world.StreamWild, w.Tick)
	hunger := world.One + world.Clamp(world.One-meat, 0, world.One)
	if r.Intn(world.One*world.One) >= RaidChance*world.Ramp(l.Pack, 0, FullPack)*hunger/world.One {
		return
	}
	l.Raided = w.Day()
	hero, name := s.People.Person(s.Figures[world.Hero].Person), ""
	dead := map[int64]bool{}
	slain := Slain + Slain*s.People.Total()/HuntersPer
	if hero != nil {
		name, slain = s.FullName(hero), slain*2
	} else {
		for range r.Intn(Caught + 1) {
			if n := &s.People.Persons[r.Intn(s.People.Total())]; n.Army == 0 {
				dead[n.ID] = true
			}
		}
	}
	slain = min(slain, l.Pack/2)
	l.Pack -= slain
	food := s.Stock[world.Food] * Dragged / world.One
	s.Stock[world.Food] -= food
	w.EmitNamed(name, "WOLVES", map[string]int64{"dead": int64(len(dead)), "food": food / world.One, "slain": slain / world.One})
	if len(dead) > 0 {
		s.People.Deaths += int64(len(dead))
		population.Bury(w, dead)
	}
	figures.Rise(w, world.Hero, Brave, nil)
}
