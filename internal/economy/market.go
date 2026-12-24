package economy

import (
	"context"

	"github.com/Bondebut/GodSimu/internal/world"
)

const (
	// A price may fall to a quarter of its base and rise to four times it.
	PriceFloor   = 250
	PriceCeiling = 4000
	// FoodReserve is the days of food past the next harvest that count as
	// demand.
	FoodReserve = 150

	// CrowdedCraft is how much less crafted goods cost to make in a town of
	// CrowdTo people than in one of CrowdFrom, per thousand.
	CrowdedCraft = 250
	CrowdFrom    = 300
	CrowdTo      = 700

	// PerMerchant is how many people one merchant can serve.
	PerMerchant = 60
	// BuildingCoins is the monthly upkeep of a public building, milli-coins.
	BuildingCoins = 2 * world.One

	// Comforts is the share of its savings beyond a month's bill that a family
	// spends each month on its neighbours' work, per thousand. It keeps coins
	// from settling in a few purses.
	Comforts = 80

	// PublicDay is what a day of public building work is worth, and LeastDay
	// what any day of work is, milli-coins.
	PublicDay = 500
	LeastDay  = 50
	// FieldDays is the work a field takes over a year.
	FieldDays = 175
)

// BasePrice is the price in milli-coins when supply meets demand. It follows the
// work and materials that go into each good.
var BasePrice = world.Stock{
	world.Food: 100, world.Wood: 1000, world.Stone: 1200, world.Planks: 2000,
	world.Ore: 1600, world.Charcoal: 3200, world.Iron: 10_000, world.Tools: 18_000,
}

// TaxRate is the share of trade the council keeps, per thousand.
var TaxRate = [world.PolicyCount]int64{world.Balanced: 100, world.FoodFirst: 50, world.Industry: 150}

// System sets prices every day and holds a market every month.
type System struct{}

func (System) Name() string    { return "economy" }
func (System) Interval() int64 { return world.TicksPerDay }

func (System) Execute(_ context.Context, w *world.State) error {
	s := &w.Settlement
	if s.Tier == world.Abandoned {
		return nil
	}
	setPrices(w)
	if w.DayOfYear()%world.DaysPerMonth == 0 && w.Tick > 0 {
		marketDay(w)
	}
	return nil
}

// setPrices follows P = P0 x ((D + e) / (S + e)) ^ 0.5, held between the floor
// and the ceiling.
func setPrices(w *world.State) {
	s := &w.Settlement
	demand := Plan(s).Target
	demand[world.Food] = s.DailyNeed() * (w.DaysToHarvest() + FoodReserve)
	for good := range s.Market.Price {
		ratio := (demand[good] + world.One) * 1_000_000 / (s.Stock[good] + world.One)
		s.Market.Price[good] = cost(s, world.Good(good)) * world.Clamp(sqrt(ratio), PriceFloor, PriceCeiling) / world.One
	}
}

// cost is the base price here. Goods that take craft are cheaper from people with a
// gift for it, and where there are more hands than the land can use. That is what
// a crowded town has to offer for other towns' food.
func cost(s *world.Settlement, good world.Good) int64 {
	job := world.NoJob
	switch good {
	case world.Stone, world.Ore:
		job = world.Miner
	case world.Planks:
		job = world.Sawyer
	case world.Charcoal, world.Iron, world.Tools:
		job = world.Smith
	default:
		return BasePrice[good]
	}
	idle := CrowdedCraft * world.Ramp(s.People.Total(), CrowdFrom, CrowdTo) / world.One
	return BasePrice[good] * world.One / s.Talent(job) * (world.One - idle) / world.One
}

// sqrt rounds down.
func sqrt(n int64) int64 {
	if n < 2 {
		return n
	}
	x := n
	for y := (x + 1) / 2; y < x; y = (x + n/x) / 2 {
		x = y
	}
	return x
}

// DayValue is what a day's work in each job is worth at today's prices, in
// milli-coins. It is what draws people from one job to another.
func DayValue(s *world.Settlement) world.Hands {
	price := &s.Market.Price
	v := world.Hands{
		world.Farmer:     price[world.Food] * s.Farm.YieldGuess / world.One / FieldDays,
		world.Forager:    price[world.Food] * ForagePerDay * 7 / 10,
		world.Woodcutter: price[world.Wood] * WoodPerDay / world.One,
		world.Builder:    PublicDay,
		world.Merchant:   PublicDay,
		world.Priest:     PublicDay,
	}
	for i := range s.Buildings {
		r := &Recipes[s.Buildings[i].Kind]
		if r.Make == 0 {
			continue
		}
		gain := price[r.Out] * r.Make
		for good, n := range r.In {
			gain -= price[good] * n
		}
		v[r.Job] = max(v[r.Job], gain/r.Work)
	}
	for job := range v {
		v[job] = max(v[job], LeastDay)
	}
	return v
}

// marketDay settles a month of trade. Families pay for what they used, and what
// is paid goes to the workers by the worth of what they did. No coin is made or
// lost. Families who cannot pay still get their share: the treasury covers what
// it can, and the village forgives the rest.
func marketDay(w *world.State) {
	s := &w.Settlement
	m := &s.Market
	p := &s.People
	account := *m
	m.Eaten, m.Burnt, m.Worn = 0, 0, 0
	m.Offered, m.Own, m.Aid = world.Hands{}, world.Hands{}, world.Hands{}
	m.Traded, m.Relief = 0, 0
	if s.Has(world.MarketPlace) == 0 || p.Total() == 0 {
		return
	}

	// Without enough merchants part of the trade is simple barter.
	var merchants int64
	for i := range p.Persons {
		if p.Persons[i].Job == world.Merchant {
			merchants++
		}
	}
	reach := min(merchants*PerMerchant*world.One/p.Total(), world.One)

	r := s.Traits()
	food := account.Eaten * m.Price[world.Food] / world.One * reach / world.One
	fuel := account.Burnt * m.Price[world.Wood] / world.One * reach / world.One
	tools := account.Worn * m.Price[world.Tools] / world.One * reach / world.One
	need, workforce := max(s.DailyNeed(), 1), max(s.Workforce(), 1)
	bills := make(map[int64]int64, len(p.Households))
	for i := range p.Persons {
		n := &p.Persons[i]
		bills[n.Home] += food*r.Need(n.Age)/need + fuel/p.Total() + tools*r.Ability(n.Age)/workforce
	}
	var pool int64
	for i := range p.Households {
		h := &p.Households[i]
		paid := min(bills[h.ID], h.Coins)
		h.Coins -= paid
		pool += paid
		extra := max(h.Coins-bills[h.ID], 0) * Comforts / world.One
		h.Coins -= extra
		pool += extra
		m.Relief += bills[h.ID] - paid
	}
	m.Traded = pool

	// The treasury pays for relief, upkeep and public works.
	spend := min(m.Treasury, min(m.Relief, m.Treasury/2)+int64(len(s.Buildings))*BuildingCoins+m.Treasury/12)
	tax := pool * TaxRate[s.Council.Policy] / world.One
	m.Treasury += tax - spend
	pool += spend - tax

	value := DayValue(s)
	var rate world.Hands
	for job := range rate {
		earned := account.Own[job]*value[job] + account.Aid[job]*value[world.Forager]
		rate[job] = earned / max(account.Offered[job], 1)
	}
	var all int64
	shares := make([]int64, len(p.Persons))
	for i := range p.Persons {
		n := &p.Persons[i]
		shares[i] = s.Labour(n) * rate[n.Job] / world.One
		all += shares[i]
	}
	left := pool
	for i := range p.Persons {
		if shares[i] == 0 {
			continue
		}
		pay := pool * shares[i] / all
		p.Household(p.Persons[i].Home).Coins += pay
		left -= pay
	}
	m.Treasury += left
}
