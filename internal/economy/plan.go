// Package economy turns raw goods into useful ones, prices them, and settles
// accounts between families on market day.
package economy

import "github.com/Bondebut/GodSimu/internal/world"

const (
	// WoodPerDay is the wood a worker cuts next to the village, milli-units.
	WoodPerDay = 500
	// ForagePerDay is the rations a worker finds in a day in untouched woods.
	ForagePerDay = 3

	HouseWood   = 40 * world.One
	HousePlanks = 22 * world.One // enough for a house in place of HouseWood
	// HouseRepair is the wood each house needs per month, milli-units.
	HouseRepair = 80
	// UpkeepPlanks and UpkeepStone keep one public building sound for a month.
	UpkeepPlanks = world.One
	UpkeepStone  = world.One

	// ToolWear is the share of the tools in use that wear out in a year, per
	// thousand.
	ToolWear = 400
	// FuelPerHead is the wood a person burns in a year, and WinterFuel what
	// workshops must leave for the hearths, milli-units.
	FuelPerHead = 3300
	WinterFuel  = 1500

	// BetterTools is ToolWear once people know their metals.
	BetterTools = 300
	// LuxuryPerHead is how much of each luxury a person would enjoy in a year,
	// milli-units.
	LuxuryPerHead = 800
)

// Blueprint is what a building takes to put up and who works there.
type Blueprint struct {
	Cost  world.Stock
	Work  int64 // milli-worker-days
	Slots int64 // workers it has room for
	// People is the size of settlement that begins to want one.
	People int64
}

var Blueprints = [world.BuildingCount]Blueprint{
	world.Sawmill:     {Cost: goods(60, 0, 0), Work: 150 * world.One, Slots: 10, People: 70},
	world.Quarry:      {Cost: goods(40, 0, 0), Work: 100 * world.One, Slots: 10, People: 80},
	world.Granary:     {Cost: goods(0, 30, 60), Work: 200 * world.One, People: 100},
	world.MarketPlace: {Cost: goods(0, 40, 60), Work: 200 * world.One, People: 120},
	world.Mine:        {Cost: goods(40, 20, 20), Work: 200 * world.One, Slots: 12, People: 150},
	world.Kiln:        {Cost: goods(0, 30, 0), Work: 80 * world.One, Slots: 6, People: 150},
	world.Smelter:     {Cost: goods(0, 60, 20), Work: 200 * world.One, Slots: 6, People: 150},
	world.Smithy:      {Cost: goods(0, 40, 30), Work: 150 * world.One, Slots: 8, People: 150},
	world.TownHall:    {Cost: goods(0, 120, 120), Work: 500 * world.One, People: 300},
	world.Temple:      {Cost: goods(0, 60, 60), Work: 300 * world.One, People: 140},
	world.School:      {Cost: goods(0, 60, 80), Work: 350 * world.One, Slots: 10, People: 220},
	world.Harbour:     {Cost: goods(60, 60, 80), Work: 400 * world.One, People: 180},
	world.Vineyard:    {Cost: goods(0, 20, 30), Work: 120 * world.One, Slots: 12, People: 170},
	world.SpiceGarden: {Cost: goods(0, 20, 30), Work: 120 * world.One, Slots: 12, People: 170},
	world.FurLodge:    {Cost: goods(0, 20, 30), Work: 120 * world.One, Slots: 12, People: 170},
	world.Works:       {Cost: iron(goods(0, 150, 120), 25), Work: 700 * world.One, People: 330},
	world.Tower:       {Cost: iron(goods(0, 180, 80), 10), Work: 700 * world.One, People: 330},
	world.Monument:    {Cost: iron(goods(0, 500, 200), 20), Work: 3000 * world.One, People: 420},

	world.WorldTree:    {Cost: goods(200, 250, 200), Work: 40_000 * world.One, People: 350},
	world.Lighthouse:   {Cost: goods(0, 450, 200), Work: 40_000 * world.One, People: 400},
	world.WorldForge:   {Cost: iron(goods(0, 400, 150), 40), Work: 40_000 * world.One, People: 450},
	world.GreatLibrary: {Cost: goods(0, 350, 350), Work: 40_000 * world.One, People: 400},
	world.SkyGarden:    {Cost: goods(0, 450, 250), Work: 40_000 * world.One, People: 450},
	world.Cathedral:    {Cost: goods(0, 500, 250), Work: 40_000 * world.One, People: 450},

	world.Barracks: {Cost: goods(30, 30, 40), Work: 200 * world.One, Slots: 6, People: 130},
	world.Walls:    {Cost: goods(40, 260, 20), Work: 900 * world.One, People: 180},
}

// Calls is the art a building takes, plus one. Zero means anyone can put it up.
var Calls = [world.BuildingCount]world.Art{
	world.School: world.Letters + 1, world.Harbour: world.Seafaring + 1, world.Works: world.Machinery + 1,
	world.Tower: world.Arcana + 1, world.Monument: world.Engineering + 1,
	world.WorldTree: world.Forestry + 1, world.Lighthouse: world.Seafaring + 1, world.WorldForge: world.Metallurgy + 1,
	world.GreatLibrary: world.Letters + 1, world.SkyGarden: world.Irrigation + 1, world.Cathedral: world.Theology + 1,
}

// Estates make the luxury of their climate.
var Estates = [world.ZoneCount]world.BuildingKind{
	world.Temperate: world.Vineyard, world.South: world.SpiceGarden, world.North: world.FurLodge,
}

func iron(cost world.Stock, n int64) world.Stock {
	cost[world.Iron] = n * world.One
	return cost
}

func goods(wood, stone, planks int64) world.Stock {
	return world.Stock{world.Wood: wood * world.One, world.Stone: stone * world.One, world.Planks: planks * world.One}
}

// Recipe is one batch of work in a workshop. Amounts are milli-units.
type Recipe struct {
	Job  world.Job
	In   world.Stock
	Out  world.Good
	Make int64
	Work int64 // milli-worker-days
}

var Recipes = [world.BuildingCount]Recipe{
	world.Quarry:  {Job: world.Miner, Out: world.Stone, Make: 1000, Work: 2000},
	world.Mine:    {Job: world.Miner, Out: world.Ore, Make: 1000, Work: 3000},
	world.Sawmill: {Job: world.Sawyer, In: world.Stock{world.Wood: 4000}, Out: world.Planks, Make: 3000, Work: 2000},
	world.Kiln:    {Job: world.Smith, In: world.Stock{world.Wood: 2000}, Out: world.Charcoal, Make: 1000, Work: 2000},
	world.Smelter: {Job: world.Smith, In: world.Stock{world.Ore: 2000, world.Charcoal: 1000}, Out: world.Iron, Make: 1000, Work: 6000},
	world.Smithy:  {Job: world.Smith, In: world.Stock{world.Iron: 1000, world.Charcoal: 1000}, Out: world.Tools, Make: 1000, Work: 10000},

	world.Vineyard:    {Job: world.Artisan, Out: world.Wine, Make: 1000, Work: 4000},
	world.SpiceGarden: {Job: world.Artisan, Out: world.Spice, Make: 1000, Work: 4000},
	world.FurLodge:    {Job: world.Artisan, Out: world.Furs, Make: 1000, Work: 4000},

	world.Barracks: {Job: world.Smith, In: world.Stock{world.Iron: 1000, world.Charcoal: 1000}, Out: world.Weapons, Make: 1000, Work: 8000},
}

// CraftJobs are the jobs that work from recipes.
var CraftJobs = [...]world.Job{world.Miner, world.Sawyer, world.Smith, world.Artisan}

// ToolGoal is the share of the workers the council wants to equip, per thousand.
var ToolGoal = [world.PolicyCount]int64{world.Balanced: 750, world.FoodFirst: 600, world.Industry: 1000, world.TradeFirst: 750, world.Learning: 750}

// Needs is what the settlement expects to use in a year and wants in store.
type Needs struct{ Use, Target world.Stock }

// Plan works back from the finished goods wanted to the raw ones they need.
// Goods that cannot be used yet have no target. What other towns are likely to
// order counts as well.
func Plan(s *world.Settlement) Needs { return plan(s, &s.Abroad.Orders) }

// Home is the plan for the settlement's own needs alone.
func Home(s *world.Settlement) Needs { return plan(s, &world.Stock{}) }

func plan(s *world.Settlement, orders *world.Stock) Needs {
	var n Needs
	people := s.People.Total()
	buildings := int64(len(s.Buildings))
	want := func(good world.Good, use, spare int64) {
		n.Use[good] = use + orders[good]
		n.Target[good] = use/4 + spare + orders[good]/4
	}
	var project world.Stock
	if !s.Project.Started {
		project = Blueprints[s.Project.Kind].Cost
	}

	// One weapon for every soldier at home. A town that cannot make its own would buy
	// them.
	arms := max(s.Muster()-s.People.Out, 0) * world.One
	want(world.Weapons, 0, arms)

	var tools, iron, charcoal, forged int64
	if s.Has(world.Barracks) > 0 {
		forged = max(arms-s.Stock[world.Weapons], 0) + orders[world.Weapons]
	}
	if s.Has(world.Smithy) > 0 {
		workers := s.Workforce()
		goal := workers * ToolGoal[s.Council.Policy] / world.One
		n.Target[world.Tools] = goal + orders[world.Tools]/4
		inUse := min(s.Stock[world.Tools], workers)
		// Fill the gap over a year.
		tools = inUse*wear(s)/world.One + max(goal-inUse, 0) + orders[world.Tools]
		tools = min(tools, s.Has(world.Smithy)*Blueprints[world.Smithy].Slots*world.DaysPerYear*
			world.One/Recipes[world.Smithy].Work*world.One)
		n.Use[world.Tools] = tools
	}
	if s.Has(world.Smithy)+s.Has(world.Barracks) > 0 {
		iron = tools + forged
		want(world.Iron, iron, project[world.Iron])
	}
	if s.Has(world.Smelter) > 0 {
		charcoal = iron + tools + forged
		want(world.Ore, iron*2, 0)
		want(world.Charcoal, charcoal, 0)
	}

	var planks int64
	if s.Has(world.Sawmill) > 0 {
		// A twentieth of the houses are added or replaced in a year.
		planks = s.Houses*HousePlanks/20 + buildings*UpkeepPlanks*world.MonthsPerYear
		want(world.Planks, planks, 2*HousePlanks+project[world.Planks])
	}
	if s.Has(world.Quarry) > 0 {
		want(world.Stone, buildings*UpkeepStone*world.MonthsPerYear, 10*world.One+project[world.Stone])
	}
	if s.Has(world.MarketPlace) > 0 {
		for _, good := range world.Luxuries {
			want(good, people*LuxuryPerHead, 0)
		}
	}
	repairs := s.Houses * HouseRepair * world.MonthsPerYear
	crafts := (planks+orders[world.Planks])*4/3 + charcoal*2 + orders[world.Wood]
	n.Use[world.Wood] = people*FuelPerHead + repairs + crafts
	n.Target[world.Wood] = people*3*world.One + repairs + crafts/4 + 3*HouseWood + project[world.Wood]
	return n
}

// wear is the share of the tools in use that wear out in a year, per thousand.
func wear(s *world.Settlement) int64 {
	if s.Knows(world.Metallurgy) {
		return BetterTools
	}
	return ToolWear
}
