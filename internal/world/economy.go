package world

import (
	"fmt"

	"github.com/Bondebut/GodSimu/internal/race"
)

// Good is something kept in the village store, in milli-units.
type Good int

const (
	Food Good = iota // a unit is a ration, which feeds an adult for a day
	Wood
	Stone
	Planks
	Ore
	Charcoal
	Iron
	Tools
	Wine
	Spice
	Furs
	Weapons
	GoodCount
)

func (g Good) String() string {
	return [...]string{"food", "wood", "stone", "planks", "ore", "charcoal", "iron", "tools", "wine", "spice", "furs", "weapons"}[g]
}

type Stock [GoodCount]int64

// Luxuries are what people enjoy but can do without. Each comes from one climate
// alone, so the only way to have them all is to trade.
var Luxuries = [ZoneCount]Good{Temperate: Wine, South: Spice, North: Furs}

type Job int

const (
	NoJob Job = iota
	Farmer
	Forager
	Woodcutter
	Builder
	Miner
	Sawyer
	Smith
	Merchant
	Priest
	Artisan
	Scholar
	Soldier
	JobCount
)

func (j Job) String() string {
	return [...]string{"none", "farmer", "forager", "woodcutter", "builder", "miner", "sawyer", "smith", "merchant", "priest", "artisan", "scholar", "soldier"}[j]
}

// Hands is an amount of work for each job, in milli-worker-days.
type Hands [JobCount]int64

func (h *Hands) Total() int64 {
	var n int64
	for _, v := range h {
		n += v
	}
	return n
}

const (
	// MaxSkill is the years after which a worker stops improving.
	MaxSkill = 10
	// VeinGain is the extra work miners get done on a rich vein, per thousand.
	VeinGain = 300
	// SkillGain is the extra work done for each year of skill, per thousand.
	SkillGain = 20
)

// Talent is how good this people is at a job, by race, by what their civilization
// has become and by whom they look up to, per thousand.
func (s *Settlement) Talent(j Job) int64 {
	t := s.gift(j)
	t = t * (One + s.Lore.gain(j) + Boons[s.Politics.Rule].gain(j) + s.inspired(j)) / One
	if j == Miner && s.Vein {
		t = t * (One + VeinGain) / One
	}
	return t
}

// gift is what this people brings to a job before anything it has learnt.
func (s *Settlement) gift(j Job) int64 {
	r, way := s.Traits(), s.Way()
	if way == nil {
		way = &race.Path{}
	}
	switch j {
	case Farmer:
		return r.Farm + way.Farm
	case Forager:
		return r.Forage + way.Forage
	case Woodcutter:
		return r.Wood + way.Wood
	case Builder:
		return r.Build + way.Build
	case Miner:
		return r.Mine + way.Mine
	case Sawyer, Smith, Artisan:
		return r.Craft + way.Craft
	case Merchant:
		return r.Trade + way.Trade
	case Scholar:
		return r.Learn
	}
	return One
}

type BuildingKind uint8

const (
	NoBuilding BuildingKind = iota
	Sawmill
	Quarry
	Granary
	MarketPlace
	Mine
	Kiln
	Smelter
	Smithy
	TownHall
	Temple
	School
	Harbour
	Vineyard
	SpiceGarden
	FurLodge
	Works
	Tower
	Monument
	// These are the wonders of the world. Each can stand in one place only.
	WorldTree
	Lighthouse
	WorldForge
	GreatLibrary
	SkyGarden
	Cathedral
	// People put these up only when they fear for their town.
	Barracks
	Walls
	BuildingCount
)

func (k BuildingKind) String() string {
	return [...]string{"none", "sawmill", "quarry", "granary", "market", "mine", "kiln", "smelter", "smithy", "town_hall", "temple",
		"school", "harbour", "vineyard", "spice_garden", "fur_lodge", "works", "tower", "monument",
		"world_tree", "lighthouse", "world_forge", "great_library", "sky_garden", "cathedral",
		"barracks", "walls"}[k]
}

type Building struct {
	Kind      BuildingKind `json:"kind"`
	Tile      int          `json:"tile"`
	Condition int64        `json:"condition"` // One is as new; at 0 it falls down
}

// Efficiency is the share of its full output a building manages.
func (b *Building) Efficiency() int64 { return One/2 + b.Condition/2 }

const (
	// EasyOre is the ore a mine gives up before the digging gets harder, and
	// DeepOre how much has come out when it is as hard as it gets, milli-units.
	EasyOre = 3000 * One
	DeepOre = 15_000 * One
	// DeepLoss is the share of a miner's work lost at that depth, per thousand.
	DeepLoss = 450
)

// Yield is the share of its full output a workshop manages here.
func (s *Settlement) Yield(b *Building) int64 {
	y := b.Efficiency()
	if b.Kind == Mine {
		y = y * (One - DeepLoss*Ramp(s.Dug, EasyOre, DeepOre)/One) / One
	}
	return y
}

// Strength is how well the best building of a kind works, or zero without one.
func (s *Settlement) Strength(k BuildingKind) int64 {
	var best int64
	for i := range s.Buildings {
		if s.Buildings[i].Kind == k {
			best = max(best, s.Buildings[i].Efficiency())
		}
	}
	return best
}

// Has counts the standing buildings of a kind.
func (s *Settlement) Has(k BuildingKind) int64 {
	var n int64
	for i := range s.Buildings {
		if s.Buildings[i].Kind == k {
			n++
		}
	}
	return n
}

// Project is the public building going up. Its materials are taken from the
// store in one go when work starts.
type Project struct {
	Kind    BuildingKind `json:"kind"`
	Started bool         `json:"started"`
	Tile    int          `json:"tile"`
	Work    int64        `json:"work"`
}

type Policy int

const (
	Balanced Policy = iota
	FoodFirst
	Industry
	TradeFirst
	Learning
	PolicyCount
)

func (p Policy) String() string {
	return [...]string{"balanced", "food", "industry", "trade", "learning"}[p]
}

// Council is the village's own government. It reviews its policy every month.
type Council struct {
	Policy Policy `json:"policy"`
	// Fixed is set when a player has chosen the policy.
	Fixed    bool  `json:"fixed"`
	Conserve bool  `json:"conserve"` // protect the woods
	Closed   bool  `json:"closed"`   // no new settlers for now
	Since    int64 `json:"since"`    // day the policy began
	// Wanted is how many workers the council would like in each job.
	Wanted Hands `json:"wanted"` // heads, not work
}

// Hold fixes the policy on a player's wish, or gives the choice back with "auto".
func (c *Council) Hold(policy string, day int64) error {
	if policy == "auto" {
		c.Fixed = false
		return nil
	}
	for p := range PolicyCount {
		if p.String() == policy {
			c.Policy, c.Fixed, c.Since = p, true, day
			return nil
		}
	}
	return fmt.Errorf("unknown policy %q: choose balanced, food, industry, trade, learning or auto", policy)
}

// Market holds prices and the month's account. Coins are milli-coins.
type Market struct {
	Price    Stock `json:"price"` // milli-coins per unit
	Treasury int64 `json:"treasury"`
	CoinsIn  int64 `json:"coins_in"` // brought by settlers
	CoinsOut int64 `json:"coins_out"`

	// What has been used and worked since the last market day.
	Eaten   int64 `json:"eaten"`
	Burnt   int64 `json:"burnt"`
	Worn    int64 `json:"worn"`
	Offered Hands `json:"offered"`
	Own     Hands `json:"own"` // work done in one's own job
	Aid     Hands `json:"aid"` // work done helping elsewhere

	Traded int64 `json:"traded"` // coins that changed hands on the last market day
	Relief int64 `json:"relief"` // value handed to those who could not pay then
}
