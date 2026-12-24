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
}

// CraftJobs are the jobs that work from recipes.
var CraftJobs = [...]world.Job{world.Miner, world.Sawyer, world.Smith}

// ToolGoal is the share of the workers the council wants to equip, per thousand.
var ToolGoal = [world.PolicyCount]int64{world.Balanced: 750, world.FoodFirst: 600, world.Industry: 1000}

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

	var tools, iron, charcoal int64
	if s.Has(world.Smithy) > 0 {
		workers := s.Workforce()
		goal := workers * ToolGoal[s.Council.Policy] / world.One
		n.Target[world.Tools] = goal + orders[world.Tools]/4
		inUse := min(s.Stock[world.Tools], workers)
		// Fill the gap over a year.
		tools = inUse*ToolWear/world.One + max(goal-inUse, 0) + orders[world.Tools]
		tools = min(tools, s.Has(world.Smithy)*Blueprints[world.Smithy].Slots*world.DaysPerYear*
			world.One/Recipes[world.Smithy].Work*world.One)
		n.Use[world.Tools] = tools
		iron = tools
		want(world.Iron, iron, 0)
	}
	if s.Has(world.Smelter) > 0 {
		charcoal = iron + tools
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
	repairs := s.Houses * HouseRepair * world.MonthsPerYear
	crafts := (planks+orders[world.Planks])*4/3 + charcoal*2 + orders[world.Wood]
	n.Use[world.Wood] = people*FuelPerHead + repairs + crafts
	n.Target[world.Wood] = people*3*world.One + repairs + crafts/4 + 3*HouseWood + project[world.Wood]
	return n
}
