// Package politics follows the groups that want different things from a town: how
// much say each has, how content it is, who governs, and what the angry do.
package politics

import (
	"context"

	"github.com/Bondebut/GodSimu/internal/economy"
	"github.com/Bondebut/GodSimu/internal/figures"
	"github.com/Bondebut/GodSimu/internal/religion"
	"github.com/Bondebut/GodSimu/internal/world"
)

const (
	// What one member adds to a bloc's say. The few who keep the shops, the shrines
	// and the forges speak for many.
	CommonVoice = 400
	GuildVoice  = 2800
	TraderVoice = 8000
	ClergyVoice = 5800
	// CoinVoice is what a noble family adds for each time over it has the usual
	// person's savings.
	CoinVoice = 330
	// NobleFrom is how many times the savings of a usual family make a noble one,
	// and NoblePeople the size of town that begins to look up to them.
	NobleFrom   = 3
	NoblePeople = 200

	// RulePeople is the size below which everyone simply meets under a tree.
	RulePeople = 250
	// TakeLead is how much more say than the rulers a bloc needs, per thousand,
	// TakeMonths how long it has to keep it, and Settled the years a government
	// has before anyone tries.
	TakeLead   = 40
	TakeMonths = 36
	Settled    = 12

	// Angry is the mood at which a bloc with at least Heard of the say acts,
	// ActChance the chance per thousand each month, and Calm the days before
	// anybody acts again.
	Angry     = -300
	Heard     = 100
	ActChance = 150
	Calm      = 2 * world.DaysPerYear

	StrikeDays  = 40
	BoycottDays = 90
	// Seized is the share of the treasury handed out in a riot or taken in a coup,
	// per thousand.
	Seized = 500

	// Term is the years a republic's leader serves.
	Term = 4

	// Roused is the chance that a riot or a strike makes a name for one of those who
	// led it, per ten thousand.
	Roused = 4500
	// Content is the unrest below which a rebel finds nobody to listen, Boiling the
	// one at which people would follow them anywhere, and RestChance and WinChance
	// the chances per thousand each month that it comes to that.
	Content    = 230
	Boiling    = 420
	RestChance = 80
	WinChance  = 60

	// Passed is what it costs the mood of a bloc to have more say than the rulers
	// and no part in ruling.
	Passed = 250

	// PatronVoice is what the backing of a god adds to a bloc's say at full
	// authority, per thousand, and PatronJoy to its mood. The others mind.
	PatronVoice = 700
	PatronJoy   = 300
	PatronEnvy  = 80
	// LevyTax is what a god's word on taxes adds or takes away at full authority,
	// per thousand of trade.
	LevyTax = 100
	MostTax = 300
)

type System struct{}

func (System) Name() string    { return "politics" }
func (System) Interval() int64 { return world.DaysPerMonth * world.TicksPerDay }

func (System) Execute(_ context.Context, w *world.State) error {
	s := &w.Settlement
	if !w.Settled() {
		return nil
	}
	tax(w)
	blocs := sort(s)
	weigh(w, blocs)
	feel(w)
	contend(w)
	rebel(w)
	act(w, blocs)
	lead(w, blocs)
	return nil
}

// tax sets what the council keeps of the trade: what its policy needs, what those
// in power allow themselves, and what a god has asked for.
func tax(w *world.State) {
	s := &w.Settlement
	p := &s.Politics
	p.Tax = economy.TaxRate[s.Council.Policy] + world.Boons[p.Rule].Tax
	if w.Day() < p.LevyUntil {
		p.Tax += p.Levy * LevyTax * w.Grace.Voice(p.LevyBy, w.Ruler) / world.One
	}
	p.Tax = world.Clamp(p.Tax, 0, MostTax)
}

// belongs is the bloc each job stands with.
var belongs = [world.JobCount]world.Bloc{
	world.Builder: world.Guilds, world.Miner: world.Guilds, world.Sawyer: world.Guilds, world.Smith: world.Guilds, world.Artisan: world.Guilds,
	world.Merchant: world.Traders, world.Scholar: world.Guilds, world.Priest: world.Clergy,
	world.Soldier: world.Nobles, // whoever wears the crown feeds the guard
}

// sort finds where each person stands, in the order of the roll. Great wealth
// comes before a trade, but not before the shop or the shrine it came from.
func sort(s *world.Settlement) []world.Bloc {
	p := &s.People
	noble := map[int64]bool{}
	if p.Total() >= NoblePeople {
		line := usual(s) * p.Total() / int64(len(p.Households)) * NobleFrom
		for _, h := range p.Households {
			noble[h.ID] = h.Coins > line
		}
	}
	out := make([]world.Bloc, len(p.Persons))
	for i := range p.Persons {
		n := &p.Persons[i]
		out[i] = belongs[n.Job]
		if noble[n.Home] && out[i] != world.Traders && out[i] != world.Clergy {
			out[i] = world.Nobles
		}
	}
	return out
}

// usual is the average savings of one person, milli-coins.
func usual(s *world.Settlement) int64 {
	var all int64
	for _, h := range s.People.Households {
		all += h.Coins
	}
	return max(all/max(s.People.Total(), 1), 1)
}

// weigh works out how much of a say each bloc has.
func weigh(w *world.State, blocs []world.Bloc) {
	s := &w.Settlement
	var say [world.BlocCount]int64
	homes := map[int64]bool{}
	each := usual(s)
	traits := s.Traits()
	for i := range s.People.Persons {
		n := &s.People.Persons[i]
		switch b := blocs[i]; b {
		case world.Nobles:
			if !homes[n.Home] {
				homes[n.Home] = true
				say[b] += s.People.Household(n.Home).Coins / each * CoinVoice
			}
		case world.Guilds:
			say[b] += GuildVoice
		case world.Traders:
			// Those who bring in foreign coin are listened to.
			say[b] += TraderVoice + TraderVoice*world.Ramp(s.Abroad.Earned/s.People.Total(), 0, 2*world.One)/world.One
		case world.Clergy:
			// Priests speak as loudly as people believe.
			say[b] += ClergyVoice * (500 + w.Grace.Influence) / world.One
		default:
			if n.Age >= traits.Adult {
				say[b] += CommonVoice
			}
		}
	}
	p := &s.Politics
	if w.Day() < p.BackedUntil {
		say[p.Backed] += say[p.Backed] * PatronVoice / world.One * w.Grace.Voice(p.BackedBy, w.Ruler) / world.One
	}
	var all int64
	for _, n := range say {
		all += n
	}
	for b := range say {
		p.Share[b] = say[b] * world.One / max(all, 1)
	}
}

// goals is the mood each bloc is heading for, from what it cares about.
func goals(w *world.State) [world.BlocCount]int64 {
	s := &w.Settlement
	p := &s.Politics
	light := 110 - p.Tax // how far below a fair tax, per thousand
	yes := func(when bool, by int64) int64 {
		if when {
			return by
		}
		return 0
	}
	policy := s.Council.Policy
	housed := min(s.Houses*world.BedsPerHouse*world.One/max(s.People.Total(), 1), world.One)
	fed := world.Ramp(s.People.Nutrition, 800_000, 950_000)
	equipped := world.Ramp(s.ToolCover(), 550, 850)
	mood := [world.BlocCount]int64{
		world.Commons: fed*600/world.One - 580 - yes(s.Hungry, 400) - (world.One-housed)/2 + light*3 + s.Joy/5 + yes(policy == world.FoodFirst, 60) -
			s.Farm.Crowding/4 - p.Share[world.Nobles],
		world.Guilds: equipped*4/10 - 250 + light*2 + yes(policy == world.Industry, 250) - yes(policy == world.FoodFirst, 150) +
			yes(s.Has(world.Works) > 0, 100),
		world.Traders: light*6 - 50 + yes(policy == world.TradeFirst, 250) + world.Ramp(s.Abroad.Earned/max(s.People.Total(), 1), 0, 2*world.One)*3/10 +
			yes(s.Has(world.Harbour) > 0, 100) - yes(s.Has(world.MarketPlace) == 0, 200),
		world.Clergy: yes(s.Has(world.Temple) > 0, 200) - 400 + w.Grace.Influence/2 - s.Religion.Tension/2 + yes(s.Religion.Zealous, 150) +
			yes(policy == world.Learning, 150) - yes(s.Has(world.Temple) == 0, 100),
		world.Nobles: yes(s.Has(world.TownHall) > 0, 150) - 250 + s.Joy/3 - p.Unrest/3 + light*4,
	}
	backed := w.Day() < p.BackedUntil
	for b := range mood {
		switch {
		case world.Bloc(b) == p.Rule:
			mood[b] += 200
		case p.Share[b] > p.Share[p.Rule]:
			mood[b] -= Passed // they count for more and are asked for less
		}
		switch {
		case backed && world.Bloc(b) == p.Backed:
			mood[b] += PatronJoy
		case backed:
			mood[b] -= PatronEnvy
		}
		mood[b] = world.Clamp(mood[b], -world.One, world.One)
	}
	return mood
}

// feel moves every bloc towards its goal, and adds up the anger.
func feel(w *world.State) {
	p := &w.Settlement.Politics
	goal := goals(w)
	var anger int64
	for b := range p.Mood {
		p.Mood[b] += (goal[b] - p.Mood[b]) / 8
		anger += p.Share[b] * max(-p.Mood[b], 0) / world.One
	}
	anger *= 2
	if w.Settlement.Famous(world.Rebel) {
		anger += world.RebelAnger
	}
	p.Unrest = min(anger, world.One)
}

// contend lets a bloc take over the government once it has had the most say for
// years. Discontent hurries it.
func contend(w *world.State) {
	s := &w.Settlement
	p := &s.Politics
	if s.People.Total() < RulePeople {
		p.Months = 0
		return
	}
	best := p.Rule
	for b := range p.Share {
		if p.Share[b] > p.Share[best] {
			best = world.Bloc(b)
		}
	}
	if best == p.Rule || p.Share[best] < p.Share[p.Rule]+TakeLead {
		p.Months = max(p.Months-1, 0)
		return
	}
	if best != p.Rising {
		p.Rising, p.Months = best, 0
	}
	p.Months++
	if p.Unrest > 300 {
		p.Months++
	}
	if p.Months >= TakeMonths && w.Day()-p.Since >= Settled*world.DaysPerYear {
		take(w, best, Agreed, "")
	}
}

// rebel follows whoever speaks for the angry. Once people are content nobody
// listens to them any more, and a town that boils for long enough is theirs.
func rebel(w *world.State) {
	s := &w.Settlement
	p := &s.Politics
	f := s.Figures[world.Rebel]
	if f.Person == 0 {
		return
	}
	n := s.People.Person(f.Person)
	r := world.NewRand(w.Seed, world.StreamPolitics, -w.Tick)
	switch {
	case p.Unrest < Content && r.Intn(1000) < RestChance:
		s.Figures[world.Rebel] = world.Figure{}
		w.EmitNamed(s.FullName(n), "REBEL_RESTED", map[string]int64{"years": (w.Day() - f.Since) / world.DaysPerYear})
	case p.Unrest >= Boiling && p.Rule != world.Commons && s.People.Total() >= RulePeople && r.Intn(1000) < WinChance:
		s.Figures[world.Rebel] = world.Figure{}
		take(w, world.Commons, Overthrown, s.FullName(n))
		p.Leader, p.Chosen = f.Person, w.Day()
	}
}

// How a government came to power.
const (
	Agreed int64 = iota
	Plotted
	Overthrown
)

// take hands the government to a bloc, and names whoever led it there by force.
func take(w *world.State, to world.Bloc, how int64, leader string) {
	p := &w.Settlement.Politics
	w.EmitNamed(leader, "GOVERNMENT_CHANGED", map[string]int64{"from": int64(p.Rule), "to": int64(to), "forced": how})
	p.Mood[p.Rule] = max(p.Mood[p.Rule]-250, -world.One)
	p.Mood[to] = min(p.Mood[to]+300, world.One)
	p.Rule, p.Since, p.Months, p.Leader = to, w.Day(), 0, 0
}

// act lets one angry bloc do what is in its power.
func act(w *world.State, blocs []world.Bloc) {
	s := &w.Settlement
	p := &s.Politics
	if w.Day() < p.Quiet || s.People.Total() < world.One/10 {
		return
	}
	r := world.NewRand(w.Seed, world.StreamPolitics, w.Tick)
	worst := world.Bloc(-1)
	for b := range p.Mood {
		if p.Mood[b] <= Angry && p.Share[b] >= Heard && (worst < 0 || p.Mood[b] < p.Mood[worst]) {
			worst = world.Bloc(b)
		}
	}
	if worst < 0 || r.Intn(1000) >= ActChance {
		return
	}
	p.Quiet = w.Day() + Calm
	p.Mood[worst] += 300 // it helps to have done something
	switch worst {
	case world.Commons:
		w.Emit("RIOT", map[string]int64{"coins": share(s, blocs, world.Commons) / world.One})
		figures.Rise(w, world.Rebel, Roused, nil)
	case world.Guilds:
		p.Strike = w.Day() + StrikeDays
		w.Emit("STRIKE", map[string]int64{"days": StrikeDays})
		figures.Rise(w, world.Rebel, Roused, nil)
	case world.Traders:
		p.Boycott = w.Day() + BoycottDays
		w.Emit("BOYCOTT", map[string]int64{"days": BoycottDays})
	case world.Clergy:
		religion.Stir(s, w.Ruler, -80)
		w.Grace.Renown -= 40
		w.Emit("DENOUNCED", nil)
	case world.Nobles:
		coins := share(s, blocs, world.Nobles) / world.One
		if p.Rule != world.Nobles && s.People.Total() >= RulePeople {
			take(w, world.Nobles, Plotted, "")
		}
		w.Emit("PLOT", map[string]int64{"coins": coins})
	}
}

// share hands part of the treasury to the families of a bloc, alike to each, and
// returns how much that was.
func share(s *world.Settlement, blocs []world.Bloc, to world.Bloc) int64 {
	homes := map[int64]bool{}
	for i := range s.People.Persons {
		if blocs[i] == to {
			homes[s.People.Persons[i].Home] = true
		}
	}
	if len(homes) == 0 {
		return 0
	}
	part := s.Market.Treasury * Seized / world.One / int64(len(homes))
	for i := range s.People.Households {
		if h := &s.People.Households[i]; homes[h.ID] {
			h.Coins += part
			s.Market.Treasury -= part
		}
	}
	return part * int64(len(homes))
}

// lead sees that somebody is in charge. A crown passes to a child, a republic
// votes, the faithful follow their prophet, guilds the best hand among them, and
// commoners their eldest.
func lead(w *world.State, blocs []world.Bloc) {
	s := &w.Settlement
	p := &s.Politics
	if s.Tier < world.Village {
		p.Leader = 0
		return
	}
	now := s.People.Person(p.Leader)
	if now != nil && !(p.Rule == world.Traders && w.Day()-p.Chosen >= Term*world.DaysPerYear) {
		return
	}
	adult := s.Traits().Adult
	var pick *world.Person
	var best int64 = -1
	heir := int64(0)
	for i := range s.People.Persons {
		n := &s.People.Persons[i]
		if n.Age < adult {
			continue
		}
		var worth int64
		switch p.Rule {
		case world.Commons:
			worth = int64(n.Age)
		case world.Guilds:
			worth = n.Skill*world.One + int64(n.Age)
		case world.Traders:
			worth = s.People.Household(n.Home).Coins/world.One + n.Skill*50
			if n.ID == p.Leader {
				worth /= 2 // people like a change
			}
		case world.Clergy:
			worth = n.Devotion
			if n.ID == s.Religion.Leader {
				worth += 10 * world.One
			}
		case world.Nobles:
			worth = s.People.Household(n.Home).Coins/world.One + int64(n.Age)
			if p.Leader != 0 && (n.Mother == p.Leader || n.Father == p.Leader) {
				worth += 1_000_000 // blood comes first, the eldest above all
			}
		}
		if blocs[i] != p.Rule {
			worth /= 4
		}
		if worth > best {
			pick, best = n, worth
			heir = 0
			if p.Rule == world.Nobles && best >= 100_000 {
				heir = 1
			}
		}
	}
	if pick == nil {
		return
	}
	again := pick.ID == p.Leader
	p.Leader, p.Chosen = pick.ID, w.Day()
	// Elders come and go; the names of kings are remembered.
	if !again && p.Rule != world.Commons {
		w.EmitNamed(s.FullName(pick), "NEW_LEADER", map[string]int64{"rule": int64(p.Rule), "heir": heir})
	}
}
