package divine

import (
	"slices"

	"github.com/Bondebut/GodSimu/internal/population"
	"github.com/Bondebut/GodSimu/internal/religion"
	"github.com/Bondebut/GodSimu/internal/settlement"
	"github.com/Bondebut/GodSimu/internal/world"
)

// Rank is how deeply a power reaches into the world.
type Rank int

const (
	Minor Rank = iota
	Major
	Divine
)

func (r Rank) String() string { return [...]string{"minor", "major", "divine"}[r] }

// Gift is what a power costs and what it can answer.
type Gift struct {
	Rank   Rank
	Cost   int64 // power, before size, exhaustion and element
	Tires  int64 // exhaustion
	Aimed  bool  // needs a tile
	Radius int64 // tiles around it, milli-tiles
	// Faith and Knowledge are needed to learn the power. The faith is spent.
	Faith, Knowledge int64
	Element          string // gods of this element pay a quarter less
	Answers          []world.Plea
}

var Gifts = [world.PowerCount]Gift{
	world.Fertility: {Cost: 30, Tires: 60, Aimed: true, Radius: 2 * world.One, Element: "earth", Answers: []world.Plea{world.PleaFood}},
	world.Growth:    {Cost: 30, Tires: 60, Aimed: true, Radius: 2 * world.One, Element: "nature", Answers: []world.Plea{world.PleaWoods}},
	world.Hearth:    {Cost: 40, Tires: 80, Element: "fire", Answers: []world.Plea{world.PleaWarmth}},
	world.Rain: {Rank: Major, Cost: 120, Tires: 220, Faith: 300, Element: "water",
		Answers: []world.Plea{world.PleaRain, world.PleaFood}},
	world.Shield: {Rank: Major, Cost: 120, Tires: 220, Faith: 2000, Knowledge: 60, Element: "earth",
		Answers: []world.Plea{world.PleaFood, world.PleaWarmth}},
	world.Restore: {Rank: Divine, Cost: 260, Tires: 450, Faith: 8000, Knowledge: 250, Element: "nature"},
	world.Wrath:   {Rank: Divine, Cost: 260, Tires: 450, Aimed: true, Radius: world.One, Faith: 5000, Knowledge: 150, Element: "fire"},
}

const (
	RainDays   = 40
	Downpour   = 200 // what the first rain puts straight into the soil
	DryDays    = 60
	ShieldDays = 90
	HearthDays = 45

	FertileSoil = 150 // fertility given back to each tile
	GrownTrees  = 250 // share of a full wood grown at once, per thousand
	// NewHouses is the most homes a restoration raises.
	NewHouses = 10
	// StruckDown is the chance of death for someone whose home is struck, per
	// thousand.
	StruckDown = 150

	// MaxSites is how many places can be holy at once.
	MaxSites = 3
	// CounselFaith is the faith it takes to be heard by the council, and
	// CounselDays how long the words are remembered.
	CounselFaith = 300
	CounselDays  = 360
	// DecreeAuthority is the authority needed to demand one faith for all.
	DecreeAuthority = 300
)

// Refusal is why a wish could not be granted. The text is a code for the viewer.
type Refusal string

func (r Refusal) Error() string { return string(r) }

const (
	Locked      Refusal = "locked"
	Known       Refusal = "already_unlocked"
	Exhausted   Refusal = "exhausted"
	NoPower     Refusal = "not_enough_power"
	NoFaith     Refusal = "not_enough_faith"
	NoKnowledge Refusal = "not_enough_knowledge"
	NoAuthority Refusal = "not_enough_authority"
	FullPower   Refusal = "power_is_full"
	OutOfReach  Refusal = "out_of_reach"
	NoEffect    Refusal = "nothing_to_change"
	NoPeople    Refusal = "nobody_left"
	Unknown     Refusal = "unknown"
)

// Knows reports whether the god can use a power.
func Knows(g *world.God, p world.Power) bool {
	return Gifts[p].Rank == Minor || g.Unlocked[p]
}

// Price is what a power costs now, milli-units. A larger people takes more to
// move, and a tired god pays up to twice as much.
func Price(w *world.State, p world.Power) int64 {
	cost := Gifts[p].Cost * (world.One + w.Settlement.People.Total()*world.One/400)
	cost = cost * (world.One + min(w.God.Exhaustion, world.One)) / world.One
	if Gifts[p].Element == w.God.Avatar.Element {
		cost = cost * 3 / 4
	}
	return cost
}

// ParsePower finds a power by its key.
func ParsePower(key string) (world.Power, error) {
	for p := range world.PowerCount {
		if p.String() == key {
			return p, nil
		}
	}
	return 0, Unknown
}

// Offer turns faith, in whole units, into power.
func Offer(w *world.State, faith int64) error {
	g := &w.God
	if faith <= 0 || faith > g.Faith/world.One {
		return NoFaith
	}
	faith = min(faith*world.One, (g.MaxPower()-g.Power)*FaithPerPower)
	if faith <= 0 {
		return FullPower
	}
	g.Faith -= faith
	g.Power += faith / FaithPerPower
	return nil
}

// Unlock learns a power.
func Unlock(w *world.State, p world.Power) error {
	g, gift := &w.God, &Gifts[p]
	switch {
	case Knows(g, p):
		return Known
	case g.Knowledge < gift.Knowledge*world.One:
		return NoKnowledge
	case g.Faith < gift.Faith*world.One:
		return NoFaith
	}
	g.Faith -= gift.Faith * world.One
	g.Unlocked[p] = true
	w.Emit("POWER_LEARNED", map[string]int64{"power": int64(p)})
	return nil
}

// Counsel asks the council to lean towards a policy for a year.
func Counsel(w *world.State, policy string) error {
	g := &w.God
	if w.Settlement.Tier == world.Abandoned {
		return NoPeople
	}
	for p := range world.PolicyCount {
		if p.String() != policy {
			continue
		}
		if g.Faith < CounselFaith*world.One {
			return NoFaith
		}
		g.Faith -= CounselFaith * world.One
		g.Counsel, g.CounselUntil = p, w.Day()+CounselDays
		w.Emit("COUNSEL", map[string]int64{"policy": int64(p), "authority": g.Authority})
		return nil
	}
	return Unknown
}

// Decree demands one faith for all, or lets everyone believe as they will.
func Decree(w *world.State, zealous bool) error {
	rel := &w.Settlement.Religion
	switch {
	case w.Settlement.Tier == world.Abandoned:
		return NoPeople
	case rel.Zealous == zealous:
		return NoEffect
	case zealous && w.God.Authority < DecreeAuthority:
		return NoAuthority
	}
	rel.Zealous = zealous
	kind := "FAITH_FREED"
	if zealous {
		kind = "ONE_FAITH"
	}
	w.Emit(kind, nil)
	return nil
}

// Cast works a miracle. The tile matters only to powers that are aimed. On a
// refusal nothing has changed.
func Cast(w *world.State, p world.Power, tile int) error {
	g, s, gift := &w.God, &w.Settlement, &Gifts[p]
	price := Price(w, p)
	switch {
	case s.Tier == world.Abandoned:
		return NoPeople
	case !Knows(g, p):
		return Locked
	case g.Exhaustion >= world.One:
		return Exhausted
	case g.Power < price:
		return NoPower
	}
	if !gift.Aimed {
		tile = s.Y*w.Width + s.X
	} else if tile < 0 || tile >= len(w.Tiles) || world.Distance(s.X, s.Y, tile%w.Width, tile/w.Width) > world.Reach {
		return OutOfReach
	}
	r := world.NewRand(w.Seed, world.StreamDivine, w.NextEvent)
	effect, err := strike(w, r, p, tile)
	if err != nil {
		return err
	}

	g.Power -= price
	g.Miracles++
	g.Wonder = min(g.Wonder+gift.Tires/2, world.One)
	g.Knowledge += learn(g, int64(gift.Rank+1)*5*world.One)
	effect["power"], effect["tile"] = int64(p), int64(tile)
	w.Emit("MIRACLE", effect)
	answered := answer(w, r, p)
	if !answered && p != world.Wrath {
		religion.Stir(s, 10*int64(gift.Rank+1))
	}
	if answered || gift.Rank == Divine {
		hallow(w, p, tile)
	}

	// Reaching too far makes nature push back.
	g.Exhaustion += gift.Tires
	if g.Exhaustion >= world.One {
		w.Climate.RainAnomaly -= 400
		w.Climate.Moisture = max(w.Climate.Moisture-150, 0)
		w.Emit("DIVINE_EXHAUSTION", map[string]int64{"days": (g.Exhaustion-world.One)/Rested + 1})
	}
	return nil
}

// strike does the thing itself.
func strike(w *world.State, r *world.Rand, p world.Power, tile int) (map[string]int64, error) {
	g, s := &w.God, &w.Settlement
	day := w.Day()
	switch p {
	case world.Fertility:
		var gained int64
		around(w, tile, Gifts[p].Radius, func(t *world.Tile) {
			better := min(t.Soil+FertileSoil, t.SoilMax)
			if t.Biome != world.Mountain {
				gained += better - t.Soil
				t.Soil = better
			}
		})
		if gained == 0 {
			return nil, NoEffect
		}
		return map[string]int64{"soil": gained}, nil
	case world.Growth:
		var gained int64
		around(w, tile, Gifts[p].Radius, func(t *world.Tile) {
			if t.Biome != world.Forest || t.Field || t.Built() {
				return
			}
			fuller := min(t.Trees+t.TreeCap()*GrownTrees/world.One, t.TreeCap())
			gained += fuller - t.Trees
			t.Trees, t.Cleared = fuller, false
		})
		if gained == 0 {
			return nil, NoEffect
		}
		return map[string]int64{"wood": gained / world.One}, nil
	case world.Hearth:
		if day < g.HearthUntil {
			return nil, NoEffect
		}
		g.HearthUntil = day + HearthDays
		s.People.Warmth = max(s.People.Warmth, 900_000)
		return map[string]int64{"days": HearthDays}, nil
	case world.Rain:
		if day < g.RainUntil {
			return nil, NoEffect
		}
		g.RainUntil, g.DryUntil = day+RainDays, day+RainDays+DryDays
		w.Climate.Moisture = min(w.Climate.Moisture+Downpour, world.One)
		return map[string]int64{"days": RainDays}, nil
	case world.Shield:
		if day < g.ShieldUntil {
			return nil, NoEffect
		}
		g.ShieldUntil = day + ShieldDays
		return map[string]int64{"days": ShieldDays}, nil
	case world.Restore:
		return restore(w)
	case world.Wrath:
		return wrath(w, r, tile), nil
	}
	return nil, Unknown
}

// around visits the tiles near one tile.
func around(w *world.State, tile int, radius int64, visit func(*world.Tile)) {
	x, y, n := tile%w.Width, tile/w.Width, int(radius/world.One)
	for ty := max(y-n, 0); ty <= min(y+n, w.Height-1); ty++ {
		for tx := max(x-n, 0); tx <= min(x+n, w.Width-1); tx++ {
			if world.Distance(x, y, tx, ty) <= radius {
				visit(w.At(tx, ty))
			}
		}
	}
}

// restore makes every building sound, finishes the one going up and gives homes
// to those without.
func restore(w *world.State) (map[string]int64, error) {
	s := &w.Settlement
	var mended, houses int64
	for i := range s.Buildings {
		if b := &s.Buildings[i]; b.Condition < world.One {
			b.Condition = world.One
			mended++
		}
	}
	for houses < NewHouses && s.Houses*world.BedsPerHouse < s.People.Total() && settlement.RaiseHouse(w) {
		houses++
	}
	if s.Project.Started {
		settlement.FinishProject(w)
		mended++
	}
	if mended+houses == 0 {
		return nil, NoEffect
	}
	return map[string]int64{"buildings": mended, "houses": houses}, nil
}

// wrath lays a small area waste.
func wrath(w *world.State, r *world.Rand, tile int) map[string]int64 {
	g, s := &w.God, &w.Settlement
	var houses, buildings int64
	around(w, tile, Gifts[world.Wrath].Radius, func(t *world.Tile) {
		t.Trees = 0
		t.Soil = max(t.Soil-200, 0)
		houses += t.Houses
		t.Houses = 0
		if t.Building != world.NoBuilding {
			buildings++
			t.Building = world.NoBuilding
		}
	})
	s.Houses -= houses
	s.Buildings = slices.DeleteFunc(s.Buildings, func(b world.Building) bool {
		return w.Tiles[b.Tile].Building == world.NoBuilding
	})
	if s.Project.Started && w.Tiles[s.Project.Tile].Building == world.NoBuilding {
		s.Project = world.Project{}
	}
	// Those at home are struck at random.
	p := &s.People
	atHome := min(houses*world.BedsPerHouse, p.Total())
	total := p.Total()
	dead := map[int64]bool{}
	for i := range p.Persons {
		if r.Intn(total*world.One) < atHome*StruckDown {
			dead[p.Persons[i].ID] = true
		}
	}
	if len(dead) > 0 {
		p.Deaths += int64(len(dead))
		population.Bury(s, dead)
	}

	blame := int64(300)
	switch g.Avatar.Temper {
	case "kind":
		blame = 400
	case "stern":
		blame = 150
	}
	g.Reputation = max(g.Reputation-blame, -world.One)
	s.Religion.Dread = min(s.Religion.Dread+500, world.One)
	// Fear fills the temple for a while; the bad name lasts longer.
	religion.Stir(s, 80)
	feared := religion.Win(s, r, 100)
	return map[string]int64{"houses": houses, "buildings": buildings, "dead": int64(len(dead)), "converts": feared}
}

// answer settles the prayers this power answers.
func answer(w *world.State, r *world.Rand, p world.Power) bool {
	g, s := &w.God, &w.Settlement
	answered := false
	g.Prayers = slices.DeleteFunc(g.Prayers, func(prayer world.Prayer) bool {
		if !slices.Contains(Gifts[p].Answers, prayer.Plea) {
			return false
		}
		answered = true
		g.Answered++
		g.Quiet[prayer.Plea] = w.Day() + PrayerRest
		g.Reputation = min(g.Reputation+60, world.One)
		joy := int64(100)
		if g.Avatar.Temper == "kind" {
			joy = 125
		}
		religion.Stir(s, joy)
		w.Emit("PRAYER_ANSWERED", map[string]int64{"plea": int64(prayer.Plea), "converts": religion.Win(s, r, 150)})
		return true
	})
	return answered
}

// hallow makes the nearest free ground to a miracle holy.
func hallow(w *world.State, p world.Power, tile int) {
	s := &w.Settlement
	rel := &s.Religion
	if len(rel.Sites) >= MaxSites {
		return
	}
	site, best := -1, int64(0)
	w.EachInReach(func(i int, t *world.Tile, _ int64) {
		if t.Biome == world.Water || t.Biome == world.Mountain || t.Field || t.Sacred || t.Built() {
			return
		}
		d := world.Distance(tile%w.Width, tile/w.Width, i%w.Width, i/w.Width)
		if site < 0 || d < best {
			site, best = i, d
		}
	})
	if site < 0 {
		return
	}
	w.Tiles[site].Sacred = true
	rel.Sites = append(rel.Sites, world.Site{Tile: site, Power: p, Day: w.Day()})
	w.Emit("HOLY_GROUND", map[string]int64{"tile": int64(site), "power": int64(p)})
}
