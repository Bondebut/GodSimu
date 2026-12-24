// Package settlement is the villagers' own judgement: how they share out work,
// what they plant, cut and build, and how they ration what they have.
package settlement

import (
	"context"
	"sort"

	"github.com/Bondebut/GodSimu/internal/economy"
	"github.com/Bondebut/GodSimu/internal/world"
)

const (
	// Work per field, in worker-days.
	SowWork     = 60
	TendWork    = 30
	HarvestWork = 80
	ClearGrass  = 40
	ClearForest = 100

	// FieldYield is the rations from one field on good soil in a perfect year.
	FieldYield = 1900
	// UntendedYield is the share of the crop, per thousand, that survives
	// without any tending.
	UntendedYield = 700
	// SoilUse is the fertility one crop takes out of a field.
	SoilUse = 40
	// ReserveDays is the food wanted in store when the next harvest comes in.
	ReserveDays = 150
	// LeanReserve is the same under a food-first policy.
	LeanReserve = 210
	// ForTrade is the most food grown for other towns, in days of the
	// settlement's own needs.
	ForTrade = 120
	// SpoilPerYear is the share of stored food lost in a year, per thousand.
	SpoilPerYear = 100
	// MaxPlanted is the most farmland sown in one year, per thousand. The rest
	// lies fallow.
	MaxPlanted = 500
	// ConserveMore is added to the share of the woods, per thousand, that is
	// never cleared while the council protects them.
	ConserveMore = 150
	LastWoodland = 400 // what hungry villagers leave
	// ToolYield is the extra crop when every worker has a tool, per thousand.
	ToolYield = 200
	// GranaryHolds is the food one granary keeps dry, milli-rations, and
	// GranarySaves the share of its spoilage avoided, per thousand.
	GranaryHolds = 60_000 * world.One
	GranarySaves = 600

	// LeastRation is the smallest meal anyone will accept while food remains,
	// per thousand.
	LeastRation = 550

	// ForageTile is what one fully wooded tile yields per day in summer,
	// milli-rations, and GameShare the part of it that has to be hunted, per
	// thousand.
	ForageTile = 300
	GameShare  = 450
	// PerHead is the rations from one animal of the herds, and LeaveBe the herd
	// below which hunters take only half while the council protects the woods, per
	// thousand of what the land could feed.
	PerHead = 40
	LeaveBe = 350
	// FishTile is what one river tile yields per day outside winter,
	// milli-rations. Drought does not touch it.
	FishTile = 800
	// ShoreTile and MarshTile are the same for a tile of sea near the shore and
	// of swamp, BoatTile for the sea with a harbour full of boats, and HerdTile
	// for tundra.
	ShoreTile = 50
	BoatTile  = 180
	MarshTile = 80
	HerdTile  = 60

	// RotatedUse is SoilUse for those who rotate their crops, and Watered the
	// least a crop gets to drink from ditches, per thousand.
	RotatedUse = 24
	Watered    = 550
	// TowerYield is the extra crop under a mage's tower, and TowerWarmth the cold
	// it keeps out, per thousand.
	TowerYield  = 100
	TowerWarmth = 250
	// GardenYield is the extra crop below the sky garden, per thousand.
	GardenYield = 120

	// KeepStanding is the wood woodcutters leave on a tile.
	KeepStanding = 400 * world.One
	// KeepMore is what they leave while the council protects the woods.
	KeepMore = 550 * world.One
	// KeepSeed is what even freezing people leave, so that the woods come back.
	KeepSeed = 150 * world.One

	HouseWork     = 60 * world.One // milli-worker-days
	housesPerTile = 10

	well = 1_000_000 // full nutrition or warmth
)

// System runs the settlement's economy. Production comes before consumption, so
// people eat what was brought in the same tick.
type System struct{}

func (System) Name() string    { return "settlement" }
func (System) Interval() int64 { return 1 }

func (System) Execute(_ context.Context, w *world.State) error {
	s := &w.Settlement
	newDay := w.Tick%world.TicksPerDay == 0
	if newDay {
		farmCalendar(w)
	}
	if newDay && w.DayOfYear()%world.DaysPerMonth == 0 {
		loseEmptyHouse(w)
		maintain(w)
	}
	if s.Tier == world.Abandoned {
		return nil
	}
	if newDay {
		countHands(s)
	}
	work(w)
	eat(w)
	if newDay {
		burnFuel(w)
		upkeep(w)
	}
	return nil
}

// farmCalendar opens and closes each stage of the farming year.
func farmCalendar(w *world.State) {
	s := &w.Settlement
	f := &s.Farm
	day := w.DayOfYear()
	switch day {
	case 0:
		s.ForageLast, s.ForageYear = s.ForageYear, 0
		planFields(w)
	case world.DaysPerSeason:
		abandonUnsown(w)
		f.TendNeed = f.Fields * TendWork * world.One
	case 2 * world.DaysPerSeason:
		ripen(w)
	case 3 * world.DaysPerSeason:
		closeHarvest(w)
	}
	if day < 2*world.DaysPerSeason && f.Fields > 0 {
		c := w.Climate
		warm := world.Ramp(c.Temperature, 3000, 14000)
		wet := world.Ramp(c.Moisture, 0, 550)
		if s.Knows(world.Irrigation) {
			wet = max(wet, Watered)
		}
		f.Growth += warm * wet / world.One
	}
}

type plot struct {
	index int
	score int64
	clear int64 // worker-days to clear it first
}

// planFields decides how much to plant from what is in store, what the woods
// gave last year and what a field has been giving, then picks the best plots.
func planFields(w *world.State) {
	s := &w.Settlement
	f := &s.Farm
	*f = world.Farm{YieldGuess: f.YieldGuess}
	if s.Tier == world.Abandoned {
		return
	}
	need, reserve := s.DailyNeed(), int64(ReserveDays)
	if s.Council.Policy == world.FoodFirst {
		reserve = LeanReserve
	}
	forage := s.ForageLast * 8 / 10
	left := max(s.Stock[world.Food]+forage/2-need*200, 0)
	wanted := need*(world.DaysPerYear+reserve)*105/100 - left - forage
	// Food from other towns is nothing to raise more children on. People who live by
	// what they buy take their land to be as full as if it had none left, and notice
	// it before the coins run out.
	bought := min(s.Abroad.Got[world.Food], left)
	own := max((wanted+bought+f.YieldGuess-1)/f.YieldGuess, 0)
	// Grow some for other towns too, on whatever land and hands are left.
	wanted += min(s.Abroad.Orders[world.Food], need*ForTrade)
	count := max((wanted+f.YieldGuess-1)/f.YieldGuess, 0)
	// Harvest is the tightest season for hands.
	count = min(count, s.Workforce()*world.DaysPerSeason*85/100/(HarvestWork*world.One))

	var woodland, wooded int64
	w.EachInReach(func(_ int, t *world.Tile, _ int64) {
		if t.Biome.Wild() {
			woodland++
			if !t.Cleared {
				wooded++
			}
		}
	})
	common := s.Traits().KeepWoods
	switch {
	case s.Hungry:
		common = LastWoodland
	case s.Council.Conserve:
		common += ConserveMore
	}
	mayClear := wooded - woodland*common/1000

	var plots []plot
	var farmland int64
	w.EachInReach(func(i int, t *world.Tile, dist int64) {
		if !t.Biome.Arable() || !t.Free() {
			return
		}
		if !t.Biome.Wild() || t.Cleared {
			farmland++
		}
		p := plot{index: i, score: t.Soil - dist*15/world.One}
		if !t.Cleared {
			p.clear = ClearGrass + (ClearForest-ClearGrass)*t.Trees/(1000*world.One)
			p.score -= p.clear * 2
		}
		plots = append(plots, p)
	})
	sort.Slice(plots, func(a, b int) bool {
		if plots[a].score != plots[b].score {
			return plots[a].score > plots[b].score
		}
		return plots[a].index < plots[b].index
	})
	count = min(count, (farmland+max(mayClear, 0))*MaxPlanted/1000)
	f.Crowding = max(own-count, 0) * world.One / max(own, 1)
	for _, p := range plots {
		if f.Fields >= count {
			break
		}
		t := &w.Tiles[p.index]
		if t.Biome.Wild() && !t.Cleared {
			if mayClear <= 0 {
				continue
			}
			mayClear--
		}
		keepTimber(s, t.Trees)
		t.Trees, t.Cleared, t.Field = 0, true, true
		f.Fields++
		f.SowNeed += (SowWork + p.clear) * world.One
	}
}

// abandonUnsown gives up the fields that were not ready by the end of spring.
func abandonUnsown(w *world.State) {
	f := &w.Settlement.Farm
	if f.Fields == 0 {
		return
	}
	sown := f.Fields * f.SowDone / f.SowNeed
	drop := f.Fields - sown
	for i := len(w.Tiles) - 1; i >= 0 && drop > 0; i-- {
		if w.Tiles[i].Field {
			w.Tiles[i].Field = false
			drop--
		}
	}
	f.Fields = sown
}

// ripen works out what stands in the fields when autumn starts.
func ripen(w *world.State) {
	f := &w.Settlement.Farm
	if f.Fields == 0 {
		return
	}
	use := int64(SoilUse)
	if w.Settlement.Knows(world.Rotation) {
		use = RotatedUse
	}
	magic := world.One + (TowerYield*w.Settlement.Strength(world.Tower)+GardenYield*w.Settlement.Strength(world.SkyGarden))/world.One
	growth := f.Growth / (2 * world.DaysPerSeason)
	care := UntendedYield + (world.One-UntendedYield)*f.TendDone/f.TendNeed
	tools := world.One + ToolYield*w.Settlement.ToolCover()/world.One // iron ploughs cut deeper
	for i := range w.Tiles {
		if t := &w.Tiles[i]; t.Field {
			f.Crop += FieldYield * t.Soil * growth / world.One * care / world.One * tools / world.One * magic / world.One
			t.Soil = max(t.Soil-use, 0)
		}
	}
	f.HarvestNeed = f.Fields * HarvestWork * world.One
}

func closeHarvest(w *world.State) {
	f := &w.Settlement.Farm
	if f.Fields == 0 {
		return
	}
	perField := f.Gathered / f.Fields
	w.Emit("HARVEST", map[string]int64{
		"fields": f.Fields, "food": f.Gathered / world.One,
		"per_field": perField / world.One, "store": w.Settlement.Stock[world.Food] / world.One,
	})
	// Expectations follow the last few years, and never fall to nothing.
	f.YieldGuess = max((f.YieldGuess*3+perField)/4, 300*world.One)
	for i := range w.Tiles {
		w.Tiles[i].Field = false
	}
}

// farmDemand asks for enough hands to finish the season's work a little early.
func farmDemand(w *world.State) int64 {
	f := &w.Settlement.Farm
	var todo int64
	switch w.Season() {
	case world.Spring:
		todo = f.SowNeed - f.SowDone
	case world.Summer:
		todo = f.TendNeed - f.TendDone
	case world.Autumn:
		todo = f.HarvestNeed - f.HarvestDone
	}
	ticksLeft := int64(world.DaysPerSeason*world.TicksPerDay) - w.Tick%(world.DaysPerSeason*world.TicksPerDay)
	return min(todo, todo*13/10/ticksLeft+1)
}

func farm(w *world.State, labour int64) {
	s := &w.Settlement
	f := &s.Farm
	switch w.Season() {
	case world.Spring:
		f.SowDone += labour
	case world.Summer:
		f.TendDone += labour
	case world.Autumn:
		if labour == 0 {
			return
		}
		f.HarvestDone += labour
		gathered := f.Crop * f.HarvestDone / f.HarvestNeed
		s.Stock[world.Food] += gathered - f.Gathered
		f.Gathered = gathered
	}
}

// foraging returns how rich the woods and river in reach are now, the labour that
// would strip them of everything they offer this tick, and how much of the food
// found is meat, per thousand.
func foraging(w *world.State) (richness, labour, meat int64) {
	var trees, best, fish int64
	shore := ShoreTile + (BoatTile-ShoreTile)*w.Settlement.Strength(world.Harbour)/world.One
	w.EachInReach(func(_ int, t *world.Tile, _ int64) {
		if t.Biome.Wild() {
			trees += t.Trees
			best += t.TreeCap()
		}
		switch t.Biome {
		case world.Water:
			fish += FishTile
		case world.Sea:
			fish += shore
		case world.Swamp:
			fish += MarshTile
		case world.Tundra:
			fish += HerdTile
		}
	})
	season := [...]int64{700, 1000, 1000, 300}[w.Season()]
	woods := trees / (1000 * world.One) * ForageTile * season / world.One
	game := woods * GameShare / world.One * w.Wild.Plenty() / world.One
	if w.Settlement.Council.Conserve && w.Wild.Crowd() < LeaveBe {
		game /= 2
	}
	woods += game - woods*GameShare/world.One
	fish = fish * min(season*2, world.One) / world.One * w.Settlement.Traits().Fish / world.One
	offered := (woods + fish) / world.TicksPerDay
	// A worker's haul follows how full the woods are; the river is reliable.
	full := woods + fish
	if full == 0 {
		return 0, 0, 0
	}
	density := trees * world.One / max(best, 1) * season / world.One
	richness = max((woods*density+fish*world.One)/full, 1)
	meat = game * density * world.One / max(woods*density+fish*world.One, 1)
	return richness, offered * world.One / (economy.ForagePerDay * richness), meat
}

// keepTimber stores wood from cleared land up to the target. The rest is burnt
// where it fell.
func keepTimber(s *world.Settlement, felled int64) {
	lack := economy.Plan(s).Target[world.Wood] - s.Stock[world.Wood]
	s.Stock[world.Wood] += world.Clamp(lack, 0, felled)
}

func woodDemand(s *world.Settlement) int64 {
	lack := economy.Plan(s).Target[world.Wood] - s.Stock[world.Wood]
	if lack <= 0 {
		return 0
	}
	// Aim to close the gap in about two months.
	return lack*world.One/economy.WoodPerDay/(60*world.TicksPerDay) + 1
}

// cutWood fells the nearest stand that can fill the tick's work, so the edge of
// the forest moves away from the village. When every stand is thin it takes the
// fullest.
func cutWood(w *world.State, labour int64) {
	if labour <= 0 {
		return
	}
	s := &w.Settlement
	keep := int64(KeepStanding)
	if s.Council.Conserve {
		keep = KeepMore
	}
	if s.People.Warmth < well/2 {
		keep = KeepSeed
	}
	haul := labour * economy.WoodPerDay / world.One
	pick, best, spare := -1, int64(0), int64(0)
	w.EachInReach(func(i int, t *world.Tile, dist int64) {
		if !t.Biome.Wild() || t.Sacred || t.Trees <= keep {
			return
		}
		has := min(t.Trees-keep, haul)
		if has > spare || has == spare && dist < best {
			pick, best, spare = i, dist, has
		}
	})
	if pick < 0 {
		return
	}
	// Every tile of walking costs 3% of the day.
	cut := min(haul*(world.One-best*30/world.One)/world.One, spare)
	w.Tiles[pick].Trees -= cut
	s.Stock[world.Wood] += cut
}

// eat feeds everyone for one tick, on short rations when the store looks thin.
func eat(w *world.State) {
	s := &w.Settlement
	need := s.DailyNeed() / world.TicksPerDay
	if need == 0 {
		return
	}
	meal := min(need*ration(w)/world.One, s.Stock[world.Food])
	s.Stock[world.Food] -= meal
	s.Market.Eaten += meal
	p := &s.People
	p.Nutrition += (meal*well/need - p.Nutrition) / (30 * world.TicksPerDay)

	// Report a shortage once, and its end only when it is clearly over.
	switch {
	case !s.Hungry && p.Nutrition < 850_000:
		s.Hungry = true
		w.Emit("FOOD_SHORTAGE", map[string]int64{"food": s.Stock[world.Food] / world.One, "daily_need": s.DailyNeed() / world.One})
	case s.Hungry && p.Nutrition > 920_000:
		s.Hungry = false
		w.Emit("FOOD_SHORTAGE_ENDED", map[string]int64{"population": p.Total()})
	}
}

// ration is the share of a full meal handed out. Villagers see a lean year
// coming, and spread what they have over the days it has to last.
func ration(w *world.State) int64 {
	lasts, wait := w.FoodOutlook()
	// Count on the wild finding a fifth of what is eaten.
	last := lasts * 5 / 4
	if last >= wait {
		return world.One
	}
	return max(last*world.One/wait, LeastRation)
}

func burnFuel(w *world.State) {
	s := &w.Settlement
	p := &s.People
	cold := world.One - world.Ramp(w.Climate.Temperature, 0, 15*world.One)
	if w.Day() < w.Grace.HearthUntil {
		cold /= 3 // the hearths burn without wood
	}
	cold = cold * s.Traits().Fuel / world.One * (world.One - TowerWarmth*s.Strength(world.Tower)/world.One) / world.One
	need := p.Total() * (3 + 17*cold/world.One)
	if need == 0 {
		return
	}
	burnt := min(need, s.Stock[world.Wood])
	s.Stock[world.Wood] -= burnt
	s.Market.Burnt += burnt
	// Cooking alone is not what keeps people warm.
	comfort := world.One - cold*(need-burnt)/need
	p.Warmth += (comfort*1000 - p.Warmth) / 10
}

func upkeep(w *world.State) {
	s := &w.Settlement
	dry := min(s.Stock[world.Food], s.Has(world.Granary)*GranaryHolds)
	open := s.Stock[world.Food] - dry*GranarySaves/world.One
	s.Stock[world.Food] -= open * SpoilPerYear / 1000 / world.DaysPerYear
	economy.WearTools(s)
	if w.DayOfYear()%world.DaysPerMonth == 0 {
		s.Stock[world.Wood] = max(s.Stock[world.Wood]-s.Houses*economy.HouseRepair, 0)
	}
}

// loseEmptyHouse lets one house a month fall down when many stand empty,
// starting at the edge of the village.
func loseEmptyHouse(w *world.State) {
	s := &w.Settlement
	n := s.People.Total()
	if s.Houses*world.BedsPerHouse <= n*3/2+2*world.BedsPerHouse && (n > 0 || s.Houses == 0) {
		return
	}
	edge, far := -1, int64(-1)
	w.EachInReach(func(i int, t *world.Tile, dist int64) {
		if t.Houses > 0 && dist > far {
			edge, far = i, dist
		}
	})
	t := &w.Tiles[edge]
	t.Houses--
	s.Houses--
	if t.Houses == 0 && s.Tier == world.Abandoned {
		t.Ruin = true
	}
}
