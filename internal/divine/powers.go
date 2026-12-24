package divine

import (
	"slices"

	"github.com/Bondebut/GodSimu/internal/economy"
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
		Answers: []world.Plea{world.PleaFood, world.PleaWarmth, world.PleaHealth, world.PleaSafety}},
	world.Restore: {Rank: Divine, Cost: 260, Tires: 450, Faith: 8000, Knowledge: 250, Element: "nature",
		Answers: []world.Plea{world.PleaHealth}},
	// Wrath is an answer only where it falls on those who besiege the town.
	world.Wrath: {Rank: Divine, Cost: 260, Tires: 450, Aimed: true, Radius: world.One, Faith: 5000, Knowledge: 150, Element: "fire",
		Answers: []world.Plea{world.PleaSafety}},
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
	// RestoredWonder is the part of the work on a wonder that a restoration does,
	// one in so many.
	RestoredWonder = 5
	// StruckDown is the chance of death for someone whose home is struck, per
	// thousand.
	StruckDown = 150
	// CampStruck is the chance of death for a soldier in a camp that is struck, and
	// Terror the heart it costs the others, per thousand. CampRadius is how close to
	// their tents, in milli-tiles, a blow has to fall for that.
	CampStruck = 200
	Terror     = 250
	CampRadius = 2 * world.One

	// MaxSites is how many places can be holy at once.
	MaxSites = 3
	// CounselFaith is the faith it takes to be heard by the council, and
	// CounselDays how long the words are remembered.
	CounselFaith = 300
	CounselDays  = 360
	// DecreeAuthority is the authority needed to demand one faith for all.
	DecreeAuthority = 300

	// Abroad is the price of a miracle on another god's land, per thousand, and
	// Arm how many borders away a god can still reach.
	Abroad = 1500
	Arm    = 2
	// StrikeRest is the days a region is left alone after another god's wrath.
	StrikeRest = 90
	// NewDays is how long a newcomer is safe from other gods, and AwayDays how
	// long after leaving a player's towns can no longer be struck.
	NewDays  = 2 * world.DaysPerYear
	AwayDays = 2
	// Intrusion is the trust lost by a miracle nobody asked for on another god's
	// land, and Kindness the trust an ally wins with one.
	Intrusion = 40
	Kindness  = 60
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

	NotRuler  Refusal = "not_your_land"
	TooFar    Refusal = "too_far"
	NotAtWar  Refusal = "not_at_war"
	Newcomer  Refusal = "newcomer_protected"
	Sleeping  Refusal = "away_protected"
	JustSmote Refusal = "struck_recently"
)

// Knows reports whether the god can use a power.
func Knows(g *world.God, p world.Power) bool {
	return Gifts[p].Rank == Minor || g.Unlocked[p]
}

// Price is what a power costs a god in a region now, milli-units. A larger people
// takes more to move, a tired god pays up to twice as much, and so does one who
// works on land ruled by another.
func Price(god *world.God, w *world.State, p world.Power) int64 {
	cost := Gifts[p].Cost * (world.One + w.Settlement.People.Total()*world.One/400)
	cost = cost * (world.One + min(god.Exhaustion, world.One)) / world.One
	if Gifts[p].Element == god.Avatar.Element {
		cost = cost * 3 / 4
	}
	if w.Ruler != god.ID {
		cost = cost * Abroad / world.One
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
func Offer(g *world.God, faith int64) error {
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
func Unlock(globe *world.Globe, g *world.God, p world.Power) error {
	gift := &Gifts[p]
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
	globe.Regions[g.Seat].Emit("POWER_LEARNED", map[string]int64{"power": int64(p)})
	return nil
}

// Counsel asks a region's council to lean towards a policy for a year. Any god
// people there would follow can speak to it.
func Counsel(g *world.God, w *world.State, policy string) error {
	for p := range world.PolicyCount {
		if p.String() != policy {
			continue
		}
		voice, err := audible(g, w)
		if err != nil {
			return err
		}
		g.Faith -= CounselFaith * world.One
		w.Grace.Counsel, w.Grace.CounselBy, w.Grace.CounselUntil = p, g.ID, w.Day()+CounselDays
		w.Emit("COUNSEL", map[string]int64{"policy": int64(p), "authority": voice, "god": int64(g.ID)})
		return nil
	}
	return Unknown
}

// audible is how far a god's word carries in a region's own affairs. It refuses a
// god nobody there would listen to, or one who cannot pay for being heard.
func audible(g *world.God, w *world.State) (int64, error) {
	voice := w.Grace.Voice(g.ID, w.Ruler)
	switch {
	case w.Settlement.Tier == world.Abandoned:
		return 0, NoPeople
	case w.Ruler != g.ID && voice == 0:
		return 0, NotRuler
	case g.Faith < CounselFaith*world.One:
		return 0, NoFaith
	}
	return voice, nil
}

// Back puts a god's word behind one of the groups that want to govern a town, for
// a year.
func Back(g *world.God, w *world.State, bloc string) error {
	for b := range world.BlocCount {
		if b.String() != bloc {
			continue
		}
		voice, err := audible(g, w)
		if err != nil {
			return err
		}
		g.Faith -= CounselFaith * world.One
		p := &w.Settlement.Politics
		p.Backed, p.BackedBy, p.BackedUntil = b, g.ID, w.Day()+CounselDays
		w.Emit("BACKED", map[string]int64{"bloc": int64(b), "authority": voice, "god": int64(g.ID)})
		return nil
	}
	return Unknown
}

// Levy asks a council for lighter taxes with -1 or heavier ones with 1, for a year.
func Levy(g *world.God, w *world.State, by int64) error {
	if by != -1 && by != 1 {
		return Unknown
	}
	voice, err := audible(g, w)
	if err != nil {
		return err
	}
	g.Faith -= CounselFaith * world.One
	p := &w.Settlement.Politics
	p.Levy, p.LevyBy, p.LevyUntil = by, g.ID, w.Day()+CounselDays
	w.Emit("LEVY", map[string]int64{"by": by, "authority": voice, "god": int64(g.ID)})
	return nil
}

// Decree demands one faith for all, or lets everyone believe as they will.
func Decree(g *world.God, w *world.State, zealous bool) error {
	rel := &w.Settlement.Religion
	switch {
	case w.Ruler != g.ID:
		return NotRuler
	case w.Settlement.Tier == world.Abandoned:
		return NoPeople
	case rel.Zealous == zealous:
		return NoEffect
	case zealous && w.Grace.Authority < DecreeAuthority:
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

// Sheltered reports whether a god is still under the protection of a newcomer.
func Sheltered(globe *world.Globe, g *world.God) bool {
	return !g.Bold && globe.Day()-g.Since < NewDays
}

// may reports why a god cannot use a power on a region, if so.
func may(globe *world.Globe, g *world.God, w *world.State, p world.Power) error {
	if w.Ruler == g.ID {
		return nil
	}
	near := false
	for _, own := range globe.Realm(g.ID) {
		near = near || globe.Steps(own.Index, w.Index) <= Arm
	}
	if !near {
		return TooFar
	}
	if w.Ruler != 0 && Sheltered(globe, w.God) {
		return Newcomer
	}
	if p != world.Wrath {
		return nil
	}
	switch {
	case globe.Stance(g.ID, w.Ruler) != world.War || w.Ruler == 0:
		return NotAtWar
	case w.Day() < w.Grace.StruckUntil:
		return JustSmote
	case Asleep(globe, w.Ruler, g.ID):
		return Sleeping
	}
	return nil
}

// Asleep reports whether a god has been away for so long that their towns are
// spared the worst of a war with another. Whoever began it cannot hide from it.
func Asleep(globe *world.Globe, god, foe int) bool {
	g := globe.God(god)
	return g != nil && g.Away > 0 && globe.Day()-g.Away+1 >= AwayDays && globe.Tie(foe, god).Aggressor != god
}

// friends reports whether a god is welcome to work miracles on another's land.
func friends(globe *world.Globe, a, b int) bool {
	return globe.Stance(a, b) == world.Ally || globe.Bond(a, b) != nil
}

// Cast works a god's miracle on a region. The tile matters only to powers that
// are aimed. On a refusal nothing has changed.
func Cast(globe *world.Globe, g *world.God, w *world.State, p world.Power, tile int) error {
	s, gift := &w.Settlement, &Gifts[p]
	price := Price(g, w, p)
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
	if err := may(globe, g, w, p); err != nil {
		return err
	}
	if !gift.Aimed {
		tile = s.Y*w.Width + s.X
	} else if tile < 0 || tile >= len(w.Tiles) || world.Distance(s.X, s.Y, tile%w.Width, tile/w.Width) > world.Reach {
		return OutOfReach
	}
	r := world.NewRand(w.Seed, world.StreamDivine, w.NextEvent)
	effect, err := strike(g, w, r, p, tile)
	if err != nil {
		return err
	}

	camp := p == world.Wrath && encamped(w, tile)
	if camp {
		effect["fallen"], effect["by"] = scorch(globe, w, r), int64(s.Siege.By)
	}

	g.Power -= price
	g.Miracles++
	w.Grace.Wonder = min(w.Grace.Wonder+gift.Tires/2, world.One)
	g.Knowledge += learn(g, int64(gift.Rank+1)*5*world.One)
	effect["power"], effect["tile"], effect["god"] = int64(p), int64(tile), int64(g.ID)
	w.Emit("MIRACLE", effect)
	answered := (p != world.Wrath || camp) && answer(g, w, r, p)
	if !answered && p != world.Wrath {
		religion.Stir(s, g.ID, 10*int64(gift.Rank+1))
	}
	if w.Ruler != g.ID && w.Ruler != 0 && p != world.Wrath {
		if friends(globe, g.ID, w.Ruler) {
			globe.Warm(g.ID, w.Ruler, Kindness)
		} else {
			globe.Warm(g.ID, w.Ruler, -Intrusion)
		}
	}
	if answered || gift.Rank == Divine && (p != world.Wrath || w.Ruler == g.ID) {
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
func strike(god *world.God, w *world.State, r *world.Rand, p world.Power, tile int) (map[string]int64, error) {
	g, s := &w.Grace, &w.Settlement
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
			if !t.Biome.Wild() || t.Field || t.Built() {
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
		s.Sick /= 2
		return map[string]int64{"days": ShieldDays}, nil
	case world.Restore:
		return restore(w)
	case world.Wrath:
		if w.Ruler != god.ID {
			g.StruckUntil = day + StrikeRest
			if day < g.ShieldUntil {
				g.ShieldUntil = 0 // the shield takes the blow and is gone
				return map[string]int64{"shielded": 1}, nil
			}
		}
		return wrath(god, w, r, tile), nil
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
	if p := &s.Project; p.Started {
		// A wonder is too great to be finished in a day.
		whole := economy.Blueprints[p.Kind].Work
		if p.Work += whole / RestoredWonder; !p.Kind.Wonder() || p.Work >= whole {
			settlement.FinishProject(w)
		}
		mended++
	}
	cured := s.Sick
	s.Sick = 0
	if mended+houses+cured == 0 {
		return nil, NoEffect
	}
	return map[string]int64{"buildings": mended, "houses": houses}, nil
}

// encamped reports whether a blow at a tile falls on the soldiers who lie before a
// town.
func encamped(w *world.State, tile int) bool {
	at := w.Settlement.Siege.Tile
	return w.Settlement.Besieged() && world.Distance(tile%w.Width, tile/w.Width, at%w.Width, at/w.Width) <= CampRadius
}

// scorch lets a blow fall on the camp before a town, and returns how many died in it.
func scorch(globe *world.Globe, w *world.State, r *world.Rand) int64 {
	var fallen int64
	for i := range globe.Armies {
		a := &globe.Armies[i]
		if !a.Camped || a.To != w.Index || a.God != w.Settlement.Siege.By {
			continue
		}
		dead := population.Slay(globe.Regions[a.Home], r, a.Has, (a.Men*CampStruck+world.One-1)/world.One)
		a.Men -= dead
		a.Morale = max(a.Morale-Terror, 0)
		fallen += dead
	}
	return fallen
}

// wrath lays a small area waste.
func wrath(g *world.God, w *world.State, r *world.Rand, tile int) map[string]int64 {
	s := &w.Settlement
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
		if r.Intn(total*world.One) < atHome*StruckDown && p.Persons[i].Army == 0 {
			dead[p.Persons[i].ID] = true
		}
	}
	if len(dead) > 0 {
		p.Deaths += int64(len(dead))
		population.Bury(w, dead)
	}

	if w.Ruler == g.ID && houses == 0 && buildings == 0 && encamped(w, tile) {
		// Nobody thinks less of a god who keeps the soldiers from the door.
		religion.Stir(s, g.ID, 60)
		return map[string]int64{"houses": 0, "buildings": 0, "dead": int64(len(dead))}
	}
	blame := int64(300)
	switch g.Avatar.Temper {
	case "kind":
		blame = 400
	case "stern":
		blame = 150
	}
	g.Shame(blame)
	s.Religion.Dread = min(s.Religion.Dread+500, world.One)
	out := map[string]int64{"houses": houses, "buildings": buildings, "dead": int64(len(dead))}
	if w.Ruler == g.ID {
		// Fear fills the temple for a while; the bad name lasts longer.
		religion.Stir(s, 0, 80)
		out["converts"] = religion.Win(w, r, 100, g)
	} else {
		religion.Stir(s, w.Ruler, -60) // where was their own god?
	}
	return out
}

// answer settles the prayers this power answers.
func answer(g *world.God, w *world.State, r *world.Rand, p world.Power) bool {
	s, grace := &w.Settlement, &w.Grace
	answered := false
	grace.Prayers = slices.DeleteFunc(grace.Prayers, func(prayer world.Prayer) bool {
		if !slices.Contains(Gifts[p].Answers, prayer.Plea) {
			return false
		}
		answered = true
		g.Answered++
		grace.Quiet[prayer.Plea] = w.Day() + PrayerRest
		g.Shame(-60)
		joy := int64(100)
		if g.Avatar.Temper == "kind" {
			joy = 125
		}
		religion.Stir(s, g.ID, joy)
		w.Emit("PRAYER_ANSWERED", map[string]int64{
			"plea": int64(prayer.Plea), "converts": religion.Win(w, r, 150, g), "god": int64(g.ID),
		})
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
		if !t.Biome.Dry() || t.Field || !t.Free() {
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
