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
	GoodCount
)

func (g Good) String() string {
	return [...]string{"food", "wood", "stone", "planks", "ore", "charcoal", "iron", "tools"}[g]
}

type Stock [GoodCount]int64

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
	JobCount
)

func (j Job) String() string {
	return [...]string{"none", "farmer", "forager", "woodcutter", "builder", "miner", "sawyer", "smith", "merchant", "priest"}[j]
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

// Talent is how good this people is at a job, by race and by what their
// civilization has become, per thousand.
func (s *Settlement) Talent(j Job) int64 {
	r, way := s.Traits(), s.Way()
	if way == nil {
		way = &race.Path{}
	}
	if j == Miner && s.Vein {
		return (r.Mine + way.Mine) * (One + VeinGain) / One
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
	case Sawyer, Smith:
		return r.Craft + way.Craft
	case Merchant:
		return r.Trade + way.Trade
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
	BuildingCount
)

func (k BuildingKind) String() string {
	return [...]string{"none", "sawmill", "quarry", "granary", "market", "mine", "kiln", "smelter", "smithy", "town_hall", "temple"}[k]
}

type Building struct {
	Kind      BuildingKind `json:"kind"`
	Tile      int          `json:"tile"`
	Condition int64        `json:"condition"` // One is as new; at 0 it falls down
}

// Efficiency is the share of its full output a building manages.
func (b *Building) Efficiency() int64 { return One/2 + b.Condition/2 }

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
	PolicyCount
)

func (p Policy) String() string { return [...]string{"balanced", "food", "industry"}[p] }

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
	return fmt.Errorf("unknown policy %q: choose balanced, food, industry or auto", policy)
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
