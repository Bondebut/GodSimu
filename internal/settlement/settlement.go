// Package settlement is the villagers' own judgement: how they share out work,
// what they plant, cut and build, and how they ration what they have.
package settlement

import (
	"context"
	"sort"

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
	// SpoilPerYear is the share of stored food lost in a year, per thousand.
	SpoilPerYear = 100
	// MaxPlanted is the most farmland sown in one year, per thousand. The rest
	// lies fallow.
	MaxPlanted = 500
	// CommonWood is the share of the woods, per thousand, that villagers will
	// not clear for fields unless they are hungry.
	CommonWood   = 600
	LastWoodland = 300 // what they leave even then

	// LeastRation is the smallest meal anyone will accept while food remains,
	// per thousand.
	LeastRation = 550

	// ForagePerDay is the rations a worker finds in a day in untouched woods.
	ForagePerDay = 3
	// ForageTile is what one fully wooded tile yields per day in summer,
	// milli-rations.
	ForageTile = 300
	// FishTile is what one river tile yields per day outside winter,
	// milli-rations. Drought does not touch it.
	FishTile = 800

	// WoodPerDay is the wood a worker cuts next to the village, milli-units.
	WoodPerDay = 500
	// KeepStanding is the wood woodcutters leave on a tile, unless freezing.
	KeepStanding = 250 * world.One

	HouseWood = 40 * world.One // milli-units
	HouseWork = 60 * world.One // milli-worker-days
	// HouseRepair is the wood each house needs per month, milli-units.
	HouseRepair   = 80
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
	}
	if s.Tier == world.Abandoned {
		return nil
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
	need := s.DailyNeed()
	forage := s.ForageLast * 8 / 10
	left := max(s.Food+forage/2-need*200, 0)
	wanted := need*(world.DaysPerYear+ReserveDays)*105/100 - left - forage
	count := max((wanted+f.YieldGuess-1)/f.YieldGuess, 0)
	// Harvest is the tightest season for hands.
	count = min(count, s.Workforce()*world.DaysPerSeason*85/100/(HarvestWork*world.One))

	var woodland, wooded int64
	eachTileInReach(w, func(_ int, t *world.Tile, _ int64) {
		if t.Biome == world.Forest {
			woodland++
			if !t.Cleared {
				wooded++
			}
		}
	})
	common := int64(CommonWood)
	if s.Hungry {
		common = LastWoodland
	}
	mayClear := wooded - woodland*common/1000

	var plots []plot
	var farmland int64
	eachTileInReach(w, func(i int, t *world.Tile, dist int64) {
		if t.Biome != world.Grassland && t.Biome != world.Forest || t.Houses > 0 {
			return
		}
		if t.Biome == world.Grassland || t.Cleared {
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
	for _, p := range plots {
		if f.Fields >= count {
			break
		}
		t := &w.Tiles[p.index]
		if t.Biome == world.Forest && !t.Cleared {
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
	growth := f.Growth / (2 * world.DaysPerSeason)
	care := UntendedYield + (world.One-UntendedYield)*f.TendDone/f.TendNeed
	for i := range w.Tiles {
		if t := &w.Tiles[i]; t.Field {
			f.Crop += FieldYield * t.Soil * growth / world.One * care / world.One
			t.Soil = max(t.Soil-SoilUse, 0)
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
		"per_field": perField / world.One, "store": w.Settlement.Food / world.One,
	})
	// Expectations follow the last few years, and never fall to nothing.
	f.YieldGuess = max((f.YieldGuess*3+perField)/4, 300*world.One)
	for i := range w.Tiles {
		w.Tiles[i].Field = false
	}
}

// work shares out one tick of labour.
func work(w *world.State) {
	s := &w.Settlement
	total := s.Workforce() / world.TicksPerDay
	left := total
	take := func(want, share int64) int64 {
		got := world.Clamp(min(want, total*share/world.One), 0, left)
		left -= got
		return got
	}
	l := world.Labour{}
	wild, canFind := foraging(w)
	hungry := s.Food < s.DailyNeed()*30

	// Hungry people look for food first, except that the harvest is food.
	if hungry && w.Season() != world.Autumn {
		l.Forage = take(canFind, 600)
	}
	l.Farm = take(farmDemand(w), 850)
	l.Wood = take(woodDemand(w), 400)
	l.Build = take(buildDemand(s), 300)
	l.Forage += take(canFind-l.Forage, world.One)
	l.Idle = left
	s.Labour = l

	farm(w, l.Farm)
	if canFind > 0 {
		found := l.Forage * ForagePerDay * wild / world.One
		s.Food += found
		s.ForageYear += found
	}
	cutWood(w, l.Wood)
	build(w, l.Build)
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
		s.Food += gathered - f.Gathered
		f.Gathered = gathered
	}
}

// foraging returns how rich the woods and river in reach are now, and the labour
// that would strip them of everything they offer this tick.
func foraging(w *world.State) (richness, labour int64) {
	var trees, best, fish int64
	eachTileInReach(w, func(_ int, t *world.Tile, _ int64) {
		switch t.Biome {
		case world.Forest:
			trees += t.Trees
			best += t.TreeCap()
		case world.Water:
			fish += FishTile
		}
	})
	season := [...]int64{700, 1000, 1000, 300}[w.Season()]
	game := trees / (1000 * world.One) * ForageTile * season / world.One
	fish = fish * min(season*2, world.One) / world.One
	offered := (game + fish) / world.TicksPerDay
	// A worker's haul follows how full the woods are; the river is reliable.
	full := game + fish
	if full == 0 {
		return 0, 0
	}
	density := trees * world.One / max(best, 1) * season / world.One
	richness = max((game*density+fish*world.One)/full, 1)
	return richness, offered * world.One / (ForagePerDay * richness)
}

// woodTarget is the store the settlement wants: fuel for a year, repairs, and
// timber for the next houses.
func woodTarget(s *world.Settlement) int64 {
	return s.People.Total()*3*world.One + s.Houses*HouseRepair*world.MonthsPerYear + 3*HouseWood
}

// keepTimber stores wood from cleared land up to the target. The rest is burnt
// where it fell.
func keepTimber(s *world.Settlement, felled int64) {
	s.Wood += world.Clamp(woodTarget(s)-s.Wood, 0, felled)
}

func woodDemand(w *world.State) int64 {
	s := &w.Settlement
	lack := woodTarget(s) - s.Wood
	if lack <= 0 {
		return 0
	}
	// Aim to close the gap in about two months.
	return lack*world.One/WoodPerDay/(60*world.TicksPerDay) + 1
}

// cutWood fells the nearest trees, so the edge of the forest moves away from the
// village.
func cutWood(w *world.State, labour int64) {
	if labour <= 0 {
		return
	}
	s := &w.Settlement
	keep := int64(KeepStanding)
	if s.People.Warmth < well/2 {
		keep = 0
	}
	nearest, best := -1, int64(0)
	eachTileInReach(w, func(i int, t *world.Tile, dist int64) {
		if t.Biome != world.Forest || t.Trees <= keep {
			return
		}
		if nearest < 0 || dist < best {
			nearest, best = i, dist
		}
	})
	if nearest < 0 {
		return
	}
	t := &w.Tiles[nearest]
	// Every tile of walking costs 3% of the day.
	cut := labour * WoodPerDay / world.One * (world.One - best*30/world.One) / world.One
	cut = min(cut, t.Trees-keep)
	t.Trees -= cut
	s.Wood += cut
}

// buildDemand keeps a little spare room for growing families.
func buildDemand(s *world.Settlement) int64 {
	n := s.People.Total()
	if s.Houses*world.BedsPerHouse >= n+n/20+world.BedsPerHouse {
		return 0
	}
	if s.HouseWork == 0 && s.Wood < HouseWood {
		return 0
	}
	return HouseWork - s.HouseWork
}

func build(w *world.State, labour int64) {
	if labour <= 0 {
		return
	}
	s := &w.Settlement
	if s.HouseWork == 0 {
		s.Wood -= HouseWood
	}
	s.HouseWork += labour
	if s.HouseWork < HouseWork {
		return
	}
	s.HouseWork = 0
	site, best := -1, int64(0)
	eachTileInReach(w, func(i int, t *world.Tile, dist int64) {
		if t.Biome == world.Water || t.Biome == world.Mountain || t.Field || t.Houses >= housesPerTile {
			return
		}
		if site < 0 || dist < best {
			site, best = i, dist
		}
	})
	if site < 0 {
		return
	}
	t := &w.Tiles[site]
	keepTimber(s, t.Trees)
	t.Trees = 0
	t.Houses++
	s.Houses++
}

// eat feeds everyone for one tick, on short rations when the store looks thin.
func eat(w *world.State) {
	s := &w.Settlement
	need := s.DailyNeed() / world.TicksPerDay
	if need == 0 {
		return
	}
	meal := min(need*ration(w)/world.One, s.Food)
	s.Food -= meal
	p := &s.People
	p.Nutrition += (meal*well/need - p.Nutrition) / (30 * world.TicksPerDay)

	// Report a shortage once, and its end only when it is clearly over.
	switch {
	case !s.Hungry && p.Nutrition < 850_000:
		s.Hungry = true
		w.Emit("FOOD_SHORTAGE", map[string]int64{"food": s.Food / world.One, "daily_need": s.DailyNeed() / world.One})
	case s.Hungry && p.Nutrition > 920_000:
		s.Hungry = false
		w.Emit("FOOD_SHORTAGE_ENDED", map[string]int64{"population": p.Total()})
	}
}

// ration is the share of a full meal handed out. Villagers see a lean year
// coming, and spread what they have over the days it has to last.
func ration(w *world.State) int64 {
	s := &w.Settlement
	f := &s.Farm
	food, wait := s.Food, w.DaysToHarvest()
	switch w.Season() {
	case world.Summer:
		// The standing crop shows what autumn will bring. If it is failing, the
		// store has to stretch across next year too.
		grown := min(f.Growth/(w.DayOfYear()+1), world.One)
		food += f.Fields * f.YieldGuess * grown / world.One
		wait += world.DaysPerYear
	case world.Autumn:
		food += f.Crop - f.Gathered
		wait = 3*world.DaysPerYear/2 - w.DayOfYear()
	}
	// Count on the wild finding a fifth of what is eaten.
	last := food / max(s.DailyNeed(), 1) * 5 / 4
	if last >= wait {
		return world.One
	}
	return max(last*world.One/wait, LeastRation)
}

func burnFuel(w *world.State) {
	s := &w.Settlement
	p := &s.People
	cold := world.One - world.Ramp(w.Climate.Temperature, 0, 15*world.One)
	need := p.Total() * (3 + 17*cold/world.One)
	if need == 0 {
		return
	}
	burnt := min(need, s.Wood)
	s.Wood -= burnt
	// Cooking alone is not what keeps people warm.
	comfort := world.One - cold*(need-burnt)/need
	p.Warmth += (comfort*1000 - p.Warmth) / 10
}

func upkeep(w *world.State) {
	s := &w.Settlement
	s.Food -= s.Food * SpoilPerYear / 1000 / world.DaysPerYear
	if w.DayOfYear()%world.DaysPerMonth == 0 {
		s.Wood = max(s.Wood-s.Houses*HouseRepair, 0)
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
	eachTileInReach(w, func(i int, t *world.Tile, dist int64) {
		if t.Houses > 0 && dist > far {
			edge, far = i, dist
		}
	})
	w.Tiles[edge].Houses--
	s.Houses--
}

// eachTileInReach visits the land the villagers can walk to, in a fixed order.
func eachTileInReach(w *world.State, visit func(i int, t *world.Tile, dist int64)) {
	s := &w.Settlement
	const r = world.Reach / world.One
	for y := max(s.Y-r, 0); y <= min(s.Y+r, w.Height-1); y++ {
		for x := max(s.X-r, 0); x <= min(s.X+r, w.Width-1); x++ {
			if d := world.Distance(s.X, s.Y, x, y); d <= world.Reach {
				visit(y*w.Width+x, w.At(x, y), d)
			}
		}
	}
}
