package simulation

import (
	"github.com/Bondebut/GodSimu/internal/divine"
	"github.com/Bondebut/GodSimu/internal/world"
)

// GlobeView is the whole world as one god knows it.
type GlobeView struct {
	Regions   []RegionView     `json:"regions"`
	Gods      []GodCard        `json:"gods"`
	Offers    []OfferView      `json:"offers"` // to and from you
	Contracts []world.Contract `json:"contracts"`
	Caravans  []CaravanView    `json:"caravans"`
	Armies    []ArmyView       `json:"armies"`
}

type RegionView struct {
	Name       string       `json:"name,omitempty"` // empty where nobody ever lived
	Race       string       `json:"race"`
	Tier       string       `json:"tier"`
	X          int          `json:"x"` // of the town, within the region
	Y          int          `json:"y"`
	Population int64        `json:"population"`
	FoodDays   int64        `json:"food_days"`
	Hungry     bool         `json:"hungry"`
	Drought    bool         `json:"drought"`
	Market     bool         `json:"market"`
	Free       bool         `json:"free"`
	Ruler      int          `json:"ruler"`
	Holder     int          `json:"holder"`
	Slipping   int64        `json:"slipping"` // months
	Flocks     []SwayView   `json:"flocks"`
	Earned     int64        `json:"earned"` // coins, last trading month
	Spent      int64        `json:"spent"`
	Sent       world.Stock  `json:"sent"` // whole units, over the last year
	Got        world.Stock  `json:"got"`
	Prayers    int          `json:"prayers"`
	Rule       string       `json:"rule"`
	Era        string       `json:"era"`
	Unrest     int64        `json:"unrest"`
	Sick       bool         `json:"sick"`
	Omens      []world.Omen `json:"omens,omitempty"` // only those a prophet has seen, on your own land
	Siege      *SiegeView   `json:"siege,omitempty"`
}

// SwayView is one god's hold on a region, 0 to One.
type SwayView struct {
	God       int   `json:"god"`
	Influence int64 `json:"influence"`
	Control   int64 `json:"control"`
}

type GodCard struct {
	ID         int          `json:"id"`
	Avatar     world.Avatar `json:"avatar"`
	Steward    bool         `json:"steward"`
	Away       bool         `json:"away"`
	Sheltered  int64        `json:"sheltered"` // days of protection left
	Reputation int64        `json:"reputation"`
	Towns      int          `json:"towns"`
	People     int64        `json:"people"`
	// How they stand with you.
	Stance    string `json:"stance"`
	Since     int64  `json:"since"` // days in this stance
	Trust     int64  `json:"trust"`
	Aggressor int    `json:"aggressor"`
}

type OfferView struct {
	ID    int64       `json:"id"`
	From  int         `json:"from"`
	To    int         `json:"to"`
	Kind  string      `json:"kind"`
	Terms world.Terms `json:"terms"`
	Days  int64       `json:"days"` // left to answer
}

type CaravanView struct {
	From   int   `json:"from"`
	To     int   `json:"to"`
	Good   int   `json:"good"`
	Amount int64 `json:"amount"` // whole units
	Gone   int64 `json:"gone"`   // share of the way, per thousand
}

// ViewGlobe draws up the world for one god. It changes nothing, so gods who have
// never met are shown as strangers rather than introduced.
func ViewGlobe(g *world.Globe, you *world.God) GlobeView {
	day := g.Day()
	out := GlobeView{
		Contracts: append([]world.Contract{}, g.Contracts...), Offers: []OfferView{}, Caravans: []CaravanView{}, Armies: viewArmies(g, you),
	}
	for _, w := range g.Regions {
		s := &w.Settlement
		v := RegionView{
			Name: s.Name, Race: s.Traits().Key, Tier: s.Tier.String(), X: s.X, Y: s.Y, Population: s.People.Total(),
			FoodDays: s.Stock[world.Food] / max(s.DailyNeed(), 1), Hungry: s.Hungry, Drought: w.Climate.InDrought,
			Market: s.Has(world.MarketPlace) > 0, Free: g.Free(w), Ruler: w.Ruler, Holder: w.Grace.Holder,
			Slipping: w.Grace.Slipping, Flocks: []SwayView{}, Earned: s.Abroad.Earned / world.One, Spent: s.Abroad.Spent / world.One,
			Prayers: len(w.Grace.Prayers), Rule: s.Politics.Rule.String(), Era: s.Lore.Era.String(),
			Unrest: s.Politics.Unrest, Sick: s.Sick > 0, Siege: viewSiege(g, w),
		}
		for good := range s.Abroad.Sent {
			v.Sent[good], v.Got[good] = s.Abroad.Sent[good]/world.One, s.Abroad.Got[good]/world.One
		}
		if w.Settled() {
			for _, f := range w.Grace.Flocks {
				v.Flocks = append(v.Flocks, SwayView{God: f.God, Influence: f.Influence, Control: f.Control})
			}
		}
		if w.Ruler == you.ID {
			for _, o := range w.Fate {
				if o.Foretold {
					v.Omens = append(v.Omens, world.Omen{Kind: o.Kind, Day: o.Day - day, Foretold: true})
				}
			}
		}
		out.Regions = append(out.Regions, v)
	}
	for _, god := range g.Gods {
		c := GodCard{ID: god.ID, Avatar: god.Avatar, Steward: god.Steward, Away: god.Away > 0, Reputation: god.Reputation, Stance: "you"}
		if divine.Sheltered(g, god) {
			c.Sheltered = god.Since + divine.NewDays - day
		}
		for _, w := range g.Realm(god.ID) {
			c.Towns++
			c.People += w.Settlement.People.Total()
		}
		if god != you {
			c.Stance = g.Stance(god.ID, you.ID).String()
			for _, t := range g.Ties {
				if t.A == god.ID && t.B == you.ID || t.B == god.ID && t.A == you.ID {
					c.Since, c.Trust, c.Aggressor = day-t.Since, t.Trust, t.Aggressor
				}
			}
		}
		out.Gods = append(out.Gods, c)
	}
	for _, o := range g.Offers {
		if o.From == you.ID || o.To == you.ID {
			out.Offers = append(out.Offers, OfferView{ID: o.ID, From: o.From, To: o.To, Kind: o.Kind.String(), Terms: o.Terms, Days: o.Until - day})
		}
	}
	for _, c := range g.Caravans {
		out.Caravans = append(out.Caravans, CaravanView{
			From: c.From, To: c.To, Good: int(c.Good), Amount: c.Amount / world.One,
			Gone: (day - c.Left) * world.One / max(c.Due-c.Left, 1),
		})
	}
	return out
}
