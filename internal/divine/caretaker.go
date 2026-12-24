package divine

import "github.com/Bondebut/GodSimu/internal/world"

// Care has a region's ruler act as an attentive god would, where no player does: it
// answers prayers with the first power that can, learns new ones and otherwise
// keeps still.
func Care(globe *world.Globe, w *world.State) {
	g := w.God
	if !w.Settled() || w.Ruler == 0 {
		return
	}
	for _, p := range [...]world.Power{world.Rain, world.Shield, world.Restore} {
		if !Knows(g, p) && Unlock(globe, g, p) == nil {
			break
		}
	}
	for _, prayer := range w.Grace.Prayers {
		if help(globe, w, prayer.Plea) {
			return // the prayers have changed
		}
	}
	for i := range w.Settlement.Buildings {
		if w.Settlement.Buildings[i].Condition < world.One/2 {
			grant(globe, w, world.Restore, 0)
			return
		}
	}
}

func help(globe *world.Globe, w *world.State, plea world.Plea) bool {
	for p := range world.PowerCount {
		for _, answers := range Gifts[p].Answers {
			if answers == plea && grant(globe, w, p, target(w, p)) {
				return true
			}
		}
	}
	return false
}

// grant offers up the faith a power needs, then casts it.
func grant(globe *world.Globe, w *world.State, p world.Power, tile int) bool {
	g := w.God
	if !Knows(g, p) || g.Exhaustion+Gifts[p].Tires >= world.One {
		return false
	}
	if short := Price(g, w, p) - g.Power; short > 0 {
		faith := short*FaithPerPower/world.One + 1
		if faith > g.Faith/world.One || Price(g, w, p) > g.MaxPower() || Offer(g, faith) != nil {
			return false
		}
	}
	return Cast(globe, g, w, p, tile) == nil
}

// target is the ground that has the most to gain.
func target(w *world.State, p world.Power) int {
	best, most := -1, int64(-1)
	w.EachInReach(func(i int, t *world.Tile, _ int64) {
		var lack int64
		switch p {
		case world.Fertility:
			if t.Field || t.Cleared {
				lack = t.SoilMax - t.Soil
			}
		case world.Growth:
			if t.Biome == world.Forest && !t.Field && !t.Built() {
				lack = t.TreeCap() - t.Trees
			}
		}
		if lack > most {
			best, most = i, lack
		}
	})
	return best
}
