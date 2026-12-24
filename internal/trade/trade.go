// Package trade moves goods between towns that are open to each other. Merchants
// buy where a thing is cheap, sell where it is dear, and take days on the road.
package trade

import (
	"cmp"
	"slices"

	"github.com/Bondebut/GodSimu/internal/divine"
	"github.com/Bondebut/GodSimu/internal/economy"
	"github.com/Bondebut/GodSimu/internal/religion"
	"github.com/Bondebut/GodSimu/internal/world"
)

const (
	// TradingDay is the day of the month on which caravans leave.
	TradingDay = 15
	// Load is the weight one merchant can send in a month, in rations of food,
	// milli-units.
	Load = 3000 * world.One
	// TilesPerDay is how far a caravan gets in a day.
	TilesPerDay = 8
	// Handling is what changing hands adds to the price, per thousand, and
	// Carriage what it costs to take one unit of weight across a tile, in
	// millionths of a coin. Bulky food travels badly, good tools travel well.
	Handling = 60
	Carriage = 250
	// Farthest is the most borders a caravan will cross.
	Farthest = 3
	// ShipLoad is how many times a merchant's load a ship takes, ShipCarriage the
	// cost of carriage at sea, and ShipTiles how far a ship gets in a day.
	ShipLoad     = 2
	ShipCarriage = 60
	ShipTiles    = 24
	// Lit is how much more ships carry to and from the lighthouse, per thousand.
	Lit = 500

	// Spare is the days of food past the next harvest that a town keeps for
	// itself.
	Spare = 60
	// Gift is the share of its spare food a town gives each month to a hungry
	// town of the same god or of an ally that cannot pay, per thousand.
	Gift = 500
	// Purse is the share of their savings families will spend on foreign goods
	// in a month, per thousand, and HungryPurse the same on food when what is in
	// sight will not last, and on anything once people go hungry.
	Purse       = 100
	HungryPurse = 400
	// Toll is the share of what a town earns abroad that its council keeps.
	Toll = 200
	// Rumour is the chance per thousand each month that a caravan's stories win
	// someone over to the god of the town it came from.
	Rumour = 2
)

// Weight is how heavy a unit is, a ration of food being one.
var Weight = world.Stock{
	world.Food: 1, world.Wood: 10, world.Stone: 12, world.Planks: 8,
	world.Ore: 10, world.Charcoal: 6, world.Iron: 10, world.Tools: 5,
	world.Wine: 4, world.Spice: 1, world.Furs: 3, world.Weapons: 5,
}

// Welcome reports whether two gods let their towns trade.
func Welcome(g *world.Globe, a, b int) bool {
	switch g.Stance(a, b) {
	case world.TradePartner, world.Ally:
		return true
	case world.Enemy, world.War:
		return false
	}
	if a == 0 || b == 0 {
		return true // a free town trades with anyone
	}
	c := g.Bond(a, b)
	return c != nil && c.Terms.Passage
}

// Open reports whether caravans can pass between two regions: both have a market and
// no army at the gate, their gods allow it, and there is a way that avoids hostile
// land.
func Open(g *world.Globe, a, b *world.State) bool {
	if a == b || !a.Settled() || !b.Settled() || a.Settlement.Besieged() || b.Settlement.Besieged() ||
		a.Settlement.Has(world.MarketPlace) == 0 || b.Settlement.Has(world.MarketPlace) == 0 || !Welcome(g, a.Ruler, b.Ruler) {
		return false
	}
	if !Within(g, a, b) {
		return false
	}
	if Overseas(g, a, b) {
		return true
	}
	// Spread out from a, one border at a time.
	seen := map[int]bool{a.Index: true}
	edge := []int{a.Index}
	for range Farthest {
		var next []int
		for _, i := range edge {
			for _, n := range g.Neighbours(i) {
				if n == b.Index {
					return true
				}
				if !seen[n] && safe(g, g.Regions[n].Ruler, a.Ruler) && safe(g, g.Regions[n].Ruler, b.Ruler) {
					seen[n] = true
					next = append(next, n)
				}
			}
		}
		edge = next
	}
	return false
}

// Within reports whether goods could get from one region to another at all: along
// the roads, or from harbour to harbour.
func Within(g *world.Globe, a, b *world.State) bool {
	if Overseas(g, a, b) {
		return a.Settlement.Has(world.Harbour) > 0 && b.Settlement.Has(world.Harbour) > 0
	}
	return g.Steps(a.Index, b.Index) <= Farthest
}

// Overseas reports whether the sea lies between two regions.
func Overseas(g *world.Globe, a, b *world.State) bool {
	return g.Continent(a.Index) != g.Continent(b.Index)
}

// journey is the days it takes from one town to another, and what a unit of weight
// costs on the way.
func journey(g *world.Globe, a, b *world.State) (days, carriage int64) {
	far := g.Apart(a, b)
	if Overseas(g, a, b) {
		return far/world.One/ShipTiles + 1, far * ShipCarriage / 1_000_000
	}
	return far/world.One/TilesPerDay + 1, far * Carriage / 1_000_000
}

func safe(g *world.Globe, land, traveller int) bool {
	return land == 0 || g.Stance(land, traveller) < world.Enemy
}

// lane is one good that is worth carrying from one town to another.
type lane struct {
	from, to *world.State
	good     world.Good
	days     int64
	price    int64 // milli-coins a unit
	gain     int64 // price there against cost here, per thousand
}

// Run brings in the caravans that are due, and sends out new ones once a month.
func Run(g *world.Globe) {
	arrive(g)
	if g.Day()%world.DaysPerMonth == TradingDay {
		send(g)
	}
}

func arrive(g *world.Globe) {
	food := make([]int64, len(g.Regions))
	g.Caravans = slices.DeleteFunc(g.Caravans, func(c world.Caravan) bool {
		if g.Day() < c.Due || g.Regions[c.To].Settlement.Besieged() {
			return false // nobody gets through to a town under siege
		}
		// If the town has died, the goods are lost on the road.
		if w := g.Regions[c.To]; w.Settled() {
			w.Settlement.Stock[c.Good] += c.Amount
			if c.Good == world.Food {
				food[c.To] += c.Amount
			}
		}
		return true
	})
	for i, n := range food {
		if w := g.Regions[i]; n > 0 && w.Settlement.Hungry {
			w.Emit("FOOD_CAME", map[string]int64{"food": n / world.One})
		}
	}
}

func send(g *world.Globe) {
	carry := make([]int64, len(g.Regions)) // what the merchants can still take
	orders := make([]world.Stock, len(g.Regions))
	for i, w := range g.Regions {
		a := &w.Settlement.Abroad
		a.Earned, a.Spent = 0, 0
		for good := range a.Sent {
			a.Sent[good] -= a.Sent[good] / 12
			a.Got[good] -= a.Got[good] / 12
		}
		for k := range w.Settlement.People.Persons {
			if w.Settlement.People.Persons[k].Job == world.Merchant {
				carry[i] += Load
			}
		}
		carry[i] = carry[i] * w.Settlement.Talent(world.Merchant) / world.One
		if w.Settlement.Has(world.Harbour) > 0 {
			carry[i] *= ShipLoad
			carry[i] += carry[i] * Lit * w.Settlement.Strength(world.Lighthouse) / world.One / world.One
		}
		if g.Day() < w.Settlement.Politics.Boycott {
			carry[i] = 0
		}
	}
	for _, l := range lanes(g) {
		ship(g, l, carry, orders)
	}
	relieve(g, carry)
	gossip(g)
	// A year's orders follow the last year of asking.
	for i, w := range g.Regions {
		for good := range orders[i] {
			o := &w.Settlement.Abroad.Orders[good]
			*o += orders[i][good] - *o/12
		}
	}
}

// lanes lists every trade worth making, best first.
func lanes(g *world.Globe) []lane {
	var out []lane
	for _, a := range g.Regions {
		for _, b := range g.Regions {
			if !Open(g, a, b) {
				continue
			}
			days, carriage := journey(g, a, b)
			for good := range world.GoodCount {
				here := a.Settlement.Market.Price[good]*(world.One+Handling)/world.One + Weight[good]*carriage
				there := b.Settlement.Market.Price[good]
				if there <= here {
					continue
				}
				out = append(out, lane{
					from: a, to: b, good: good, days: days,
					price: (here + there) / 2, gain: there * world.One / here,
				})
			}
		}
	}
	slices.SortStableFunc(out, func(a, b lane) int { return cmp.Compare(b.gain, a.gain) })
	return out
}

func ship(g *world.Globe, l lane, carry []int64, orders []world.Stock) {
	buyer := &l.to.Settlement
	asked := min(lack(l.to, l.good), funds(l.to, l.good)*world.One/l.price)
	if asked <= 0 {
		return
	}
	orders[l.from.Index][l.good] += asked
	room := (carry[l.from.Index] + carry[l.to.Index]) / Weight[l.good]
	amount := min(asked, spare(l.from, l.good), room)
	if amount < world.One {
		return
	}
	load(g, l, amount, carry)
	earn(g, l.from, spend(buyer, amount*l.price/world.One))
	if god := l.from.God; god.ID != 0 && god.ID != l.to.Ruler && !divine.Sheltered(g, l.to.God) {
		r := world.NewRand(l.to.Seed, world.StreamTrade, g.Tick*world.MaxRegions+int64(l.from.Index))
		religion.Win(l.to, r, Rumour, god)
	}
}

// load puts goods on the road with the merchants of both towns.
func load(g *world.Globe, l lane, amount int64, carry []int64) {
	heavy := amount * Weight[l.good]
	own := min(heavy, carry[l.from.Index])
	carry[l.from.Index] -= own
	carry[l.to.Index] -= heavy - own

	l.from.Settlement.Stock[l.good] -= amount
	l.from.Settlement.Abroad.Sent[l.good] += amount
	l.to.Settlement.Abroad.Got[l.good] += amount
	g.Caravans = append(g.Caravans, world.Caravan{
		From: l.from.Index, To: l.to.Index, Good: l.good, Amount: amount, Left: g.Day(), Due: g.Day() + l.days,
	})
}

// relieve sends food for nothing to hungry towns that their friends can spare
// it for. It asks no order of the giver, so nobody farms more to give it away.
func relieve(g *world.Globe, carry []int64) {
	for _, to := range g.Regions {
		if !to.Settled() || !to.Settlement.Hungry {
			continue
		}
		for _, from := range g.Regions {
			if g.Stance(from.Ruler, to.Ruler) != world.Ally || !Open(g, from, to) {
				continue
			}
			days, _ := journey(g, from, to)
			l := lane{from: from, to: to, good: world.Food, days: days}
			amount := min(lack(to, world.Food), spare(from, world.Food)*Gift/world.One,
				(carry[from.Index]+carry[to.Index])/Weight[world.Food])
			if amount >= world.One {
				load(g, l, amount, carry)
			}
		}
	}
}

// keepDays is how long the food in store has to last a town that is counting on
// nobody else.
func keepDays(w *world.State) int64 {
	if w.Season() == world.Autumn {
		return 3*world.DaysPerYear/2 - w.DayOfYear() + Spare
	}
	return w.DaysToHarvest() + Spare
}

// spare is what a town can sell without going short.
func spare(w *world.State, good world.Good) int64 {
	s := &w.Settlement
	if good != world.Food {
		return s.Stock[good] - economy.Home(s).Target[good]
	}
	if lasts, wait := w.FoodOutlook(); lasts < wait+Spare || s.Hungry {
		return 0
	}
	return s.Stock[good] - s.DailyNeed()*keepDays(w)
}

// lack is what a town would like to buy.
func lack(w *world.State, good world.Good) int64 {
	s := &w.Settlement
	coming := s.Stock[good]
	if good == world.Food {
		return s.DailyNeed()*(keepDays(w)+economy.FoodReserve-Spare) - coming
	}
	return economy.Home(s).Target[good] - coming
}

// purse is the share of their savings that families will spend on a good from
// elsewhere, per thousand. They do not wait for empty plates to buy food: by then the
// other towns would have none left to sell.
func purse(w *world.State, good world.Good) int64 {
	lasts, wait := w.FoodOutlook()
	if w.Settlement.Hungry || good == world.Food && lasts < wait {
		return HungryPurse
	}
	return Purse
}

// funds is what a town can still spend abroad this month, on one good.
func funds(w *world.State, good world.Good) int64 {
	s, share := &w.Settlement, purse(w, good)
	n := s.Market.Treasury / 2
	for _, h := range s.People.Households {
		n += h.Coins * share / world.One
	}
	return max(n-s.Abroad.Spent, 0)
}

// spend takes coins from the treasury and from every family by its means, and
// returns what was raised.
func spend(s *world.Settlement, bill int64) int64 {
	paid := min(bill, s.Market.Treasury/2)
	s.Market.Treasury -= paid
	var savings int64
	for _, h := range s.People.Households {
		savings += h.Coins
	}
	if rest := min(bill-paid, savings); rest > 0 {
		for i := range s.People.Households {
			h := &s.People.Households[i]
			part := h.Coins * rest / savings
			h.Coins -= part
			paid += part
		}
	}
	s.Market.CoinsOut += paid
	s.Abroad.Spent += paid
	return paid
}

// earn shares out what a town was paid. A suzerain takes the tribute first, the
// council its toll, and every family gets a part by its number of hands.
func earn(g *world.Globe, w *world.State, coins int64) {
	if c := g.Lord(w.Ruler); c != nil && w.Ruler != 0 {
		if seat := g.Regions[g.God(c.Suzerain).Seat]; seat.Settled() {
			tribute := coins * c.Terms.Tribute / world.One
			seat.Settlement.Market.Treasury += tribute
			seat.Settlement.Market.CoinsIn += tribute
			coins -= tribute
		}
	}
	s := &w.Settlement
	s.Market.CoinsIn += coins
	s.Abroad.Earned += coins
	left := coins - coins*Toll/world.One
	toll := coins - left
	p, hands := &s.People, max(s.Workforce(), 1)
	pool := left
	for i := range p.Persons {
		if p.Persons[i].Army != 0 {
			continue
		}
		part := pool * s.Traits().Ability(p.Persons[i].Age) / hands
		p.Household(p.Persons[i].Home).Coins += part
		left -= part
	}
	s.Market.Treasury += toll + left
}

// gossip lets people hear of the arts that the towns they trade with know. What
// has been heard of is easier to work out.
func gossip(g *world.Globe) {
	for _, a := range g.Regions {
		for _, b := range g.Regions {
			if !Open(g, a, b) {
				continue
			}
			for art, known := range b.Settlement.Lore.Known {
				if known {
					a.Settlement.Lore.Heard[art] = true
				}
			}
		}
	}
}
