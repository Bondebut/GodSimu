package population

import (
	"slices"

	"github.com/Bondebut/GodSimu/internal/figures"
	"github.com/Bondebut/GodSimu/internal/world"
)

const (
	// WeddingChance is the chance each month that a single person who has
	// someone to marry does so, per thousand.
	WeddingChance = 150
	MarryFrom     = 18 // human years
	MarryUntil    = 50
	// AgeGap is the widest difference in human years between bride and groom.
	AgeGap = 12
	// Estranged is the tension from which people marry only within their school.
	Estranged = 500
)

// weddings pairs off single people. Close kin and housemates do not marry.
func weddings(w *world.State) {
	s := &w.Settlement
	p, traits := &s.People, s.Traits()
	r := world.NewRand(w.Seed, world.StreamMarriage, w.Tick)
	single := func(n *world.Person) bool {
		age := traits.HumanAge(n.Age)
		return n.Spouse == 0 && n.Army == 0 && age >= MarryFrom && age <= MarryUntil
	}
	var men []int64
	for i := range p.Persons {
		if n := &p.Persons[i]; n.Sex == world.Male && single(n) {
			men = append(men, n.ID)
		}
	}
	for i := range p.Persons {
		bride := &p.Persons[i]
		if bride.Sex != world.Female || !single(bride) || r.Intn(1000) >= WeddingChance {
			continue
		}
		pick, closest := -1, AgeGap+1
		for k, id := range men {
			groom := p.Person(id)
			gap := traits.HumanAge(bride.Age) - traits.HumanAge(groom.Age)
			if gap = max(gap, -gap); gap < closest && groom.Home != bride.Home && !kin(bride, groom) &&
				(bride.Creed == groom.Creed || s.Religion.Tension < Estranged) {
				pick, closest = k, gap
			}
		}
		if pick < 0 {
			continue
		}
		marry(s, bride, p.Person(men[pick]))
		men = slices.Delete(men, pick, pick+1)
	}
}

func kin(a, b *world.Person) bool {
	return a.Mother != 0 && a.Mother == b.Mother || a.Father != 0 && a.Father == b.Father ||
		a.ID == b.Mother || a.ID == b.Father || b.ID == a.Mother || b.ID == a.Father
}

// marry founds a new household under the groom's name. Each of them brings a
// fair share of their old purse, and their own young children.
func marry(s *world.Settlement, bride, groom *world.Person) {
	p := &s.People
	name := p.Household(groom.Home).Name
	home := p.AddHousehold(name, 0)
	for _, n := range [...]*world.Person{bride, groom} {
		old := n.Home
		var members, moving int64
		for i := range p.Persons {
			m := &p.Persons[i]
			if m.Home != old {
				continue
			}
			members++
			if m == n || (m.Mother == n.ID || m.Father == n.ID) && m.Age < s.Traits().Adult {
				m.Home = home
				moving++
			}
		}
		purse := p.Household(old)
		dowry := purse.Coins * moving / members
		purse.Coins -= dowry
		p.Household(home).Coins += dowry
	}
	bride.Spouse, groom.Spouse = groom.ID, bride.ID
	p.Marriages++
	closeEmpty(s)
}

// closeEmpty drops households with nobody left. Whatever coins they still hold
// go to the treasury.
func closeEmpty(s *world.Settlement) {
	p := &s.People
	living := make(map[int64]bool, len(p.Households))
	for i := range p.Persons {
		living[p.Persons[i].Home] = true
	}
	p.Households = slices.DeleteFunc(p.Households, func(h world.Household) bool {
		if living[h.ID] {
			return false
		}
		s.Market.Treasury += h.Coins
		return true
	})
}

// Slay lets so many of those meant fall to the sword, and returns how many did.
func Slay(w *world.State, r *world.Rand, who func(*world.Person) bool, many int64) int64 {
	if many <= 0 {
		return 0
	}
	p := &w.Settlement.People
	var at []int64
	for i := range p.Persons {
		if who(&p.Persons[i]) {
			at = append(at, p.Persons[i].ID)
		}
	}
	many = min(many, int64(len(at)))
	dead := map[int64]bool{}
	for i := range many {
		k := i + r.Intn(int64(len(at))-i)
		at[i], at[k] = at[k], at[i]
		dead[at[i]] = true
	}
	if many > 0 {
		p.Deaths += many
		p.Slain += many
		Bury(w, dead)
	}
	return many
}

// Bury removes the dead, passes on what they owned and finds a home for the
// orphans.
func Bury(w *world.State, dead map[int64]bool) {
	figures.Mourn(w, dead)
	s := &w.Settlement
	p := &s.People
	// The children of the dead, wherever they live now, are the heirs of a
	// household that ends with them.
	heirs := map[int64][]int64{}
	home := map[int64]int64{}
	for id := range dead {
		home[id] = p.Person(id).Home
	}
	for i := range p.Persons {
		n := &p.Persons[i]
		if dead[n.ID] {
			continue
		}
		for _, parent := range [...]int64{n.Father, n.Mother} {
			if h := home[parent]; dead[parent] && h != n.Home && !slices.Contains(heirs[h], n.Home) {
				heirs[h] = append(heirs[h], n.Home)
			}
		}
	}
	p.Remove(func(n *world.Person) bool { return dead[n.ID] })

	adults, members := map[int64]bool{}, map[int64]bool{}
	for i := range p.Persons {
		n := &p.Persons[i]
		members[n.Home] = true
		if n.Age >= s.Traits().Adult {
			adults[n.Home] = true
		}
	}
	for i := range p.Households {
		h := &p.Households[i]
		if to := heirs[h.ID]; !members[h.ID] && len(to) > 0 {
			share := h.Coins / int64(len(to))
			for _, id := range to {
				p.Household(id).Coins += share
				h.Coins -= share
			}
		}
	}
	// Orphans go to a grown brother or sister, or else to the best-off family.
	for i := range p.Persons {
		n := &p.Persons[i]
		if adults[n.Home] || len(adults) == 0 {
			continue
		}
		takeIn := int64(0)
		for k := range p.Persons {
			if m := &p.Persons[k]; adults[m.Home] && kin(n, m) {
				takeIn = m.Home
				break
			}
		}
		if takeIn == 0 {
			var most int64 = -1
			for _, h := range p.Households {
				if adults[h.ID] && h.Coins > most {
					takeIn, most = h.ID, h.Coins
				}
			}
		}
		old := p.Household(n.Home)
		p.Household(takeIn).Coins += old.Coins
		old.Coins = 0
		n.Home = takeIn
	}
	closeEmpty(s)
}
