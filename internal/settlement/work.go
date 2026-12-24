package settlement

import (
	"github.com/Bondebut/GodSimu/internal/economy"
	"github.com/Bondebut/GodSimu/internal/world"
)

// ToolGain is the extra work done by someone with a tool, per thousand.
const ToolGain = 250

// The extra work done with the machines of a sound works, per thousand.
const (
	WorksCraft = 250
	WorksMine  = 200
	WorksFarm  = 80
)

// The extra work done beside a wonder, per thousand.
const (
	TreeGift  = 200
	ForgeGift = 200
)

// CutOff is the share of the usual work outside the houses that can still be done
// while an army lies before the town, per thousand.
const CutOff = 400

// countHands adds up what each occupation can do today.
func countHands(s *world.Settlement) {
	s.Hands = world.Hands{}
	for i := range s.People.Persons {
		n := &s.People.Persons[i]
		s.Hands[n.Job] += s.Labour(n)
	}
	boost := world.One + ToolGain*s.ToolCover()/world.One
	for job := range s.Hands {
		s.Hands[job] = s.Hands[job] * boost / world.One
	}
	gift := func(k world.BuildingKind, gain int64, jobs ...world.Job) {
		for _, job := range jobs {
			s.Hands[job] = s.Hands[job] * (world.One + gain*s.Strength(k)/world.One) / world.One
		}
	}
	gift(world.WorldTree, TreeGift, world.Forager, world.Woodcutter)
	gift(world.WorldForge, ForgeGift, world.Miner, world.Smith, world.Sawyer, world.Artisan)
	if sound := s.Strength(world.Works); sound > 0 {
		for _, m := range [...]struct {
			job  world.Job
			gain int64
		}{{world.Farmer, WorksFarm}, {world.Miner, WorksMine}, {world.Sawyer, WorksCraft}, {world.Smith, WorksCraft}, {world.Artisan, WorksCraft}} {
			s.Hands[m.job] = s.Hands[m.job] * (world.One + m.gain*sound/world.One) / world.One
		}
	}
}

// crew tracks one tick's labour. People work at their own job first. Needs that
// cannot wait may call others away, and whoever has nothing to do lends a hand.
type crew struct {
	free, own, aid world.Hands
}

// call takes up to want from everyone but the given job, evenly.
func (c *crew) call(except world.Job, want int64) int64 {
	others := c.free.Total() - c.free[except]
	if want <= 0 || others == 0 {
		return 0
	}
	want = min(want, others)
	var got int64
	for job := range c.free {
		if world.Job(job) == except {
			continue
		}
		n := c.free[job] * want / others
		c.free[job] -= n
		c.aid[job] += n
		got += n
	}
	return got
}

// do has a job's own workers meet as much of the demand as they can.
func (c *crew) do(job world.Job, want int64) int64 {
	n := world.Clamp(want, 0, c.free[job])
	c.free[job] -= n
	c.own[job] += n
	return n
}

// work shares out one tick of labour.
func work(w *world.State) {
	s := &w.Settlement
	c := crew{free: s.Hands}
	for job := range c.free {
		c.free[job] /= world.TicksPerDay
	}
	offered := c.free
	total := offered.Total()
	wild, canFind, meat := foraging(w)
	fields, timber := farmDemand(w), woodDemand(s)
	if s.Besieged() {
		// Nobody leaves the walls, and the land beyond the nearest houses is lost.
		c.do(world.Soldier, c.free[world.Soldier])
		canFind, fields, timber = canFind*CutOff/world.One, fields*CutOff/world.One, timber*CutOff/world.One
	}

	forage := c.do(world.Forager, canFind)
	// Hungry people look for food first, except that the harvest is food.
	if s.Stock[world.Food] < s.DailyNeed()*30 && w.Season() != world.Autumn {
		forage += c.call(world.Forager, min(canFind, total*600/world.One)-forage)
	}
	farmed := c.do(world.Farmer, fields)
	farmed += c.call(world.Farmer, min(fields, total*850/world.One)-farmed)
	farm(w, farmed)

	cut := c.do(world.Woodcutter, timber)
	houses, public := houseDemand(s), projectDemand(s)
	built := c.do(world.Builder, houses+public)
	for _, job := range economy.CraftJobs {
		if w.Day() < s.Politics.Strike {
			break // the workshops stand idle, and the hands find other work
		}
		used := economy.Produce(s, job, c.free[job])
		c.do(job, used)
	}
	if s.Has(world.MarketPlace) > 0 {
		c.do(world.Merchant, c.free[world.Merchant])
	}

	c.do(world.Priest, c.free[world.Priest])
	c.do(world.Scholar, c.free[world.Scholar])
	c.do(world.Soldier, c.free[world.Soldier])

	// Everyone left over helps out, but no job takes all hands.
	cut += c.call(world.NoJob, min(timber, total*400/world.One)-cut)
	built += c.call(world.NoJob, min(houses+public, total*300/world.One)-built)
	forage += c.call(world.NoJob, canFind-forage)

	cutWood(w, cut)
	// Homes and public works share the builders when both are wanted.
	home := min(built, houses)
	if public > 0 {
		home = min(home, max(built/2, built-public))
	}
	buildHouse(w, home)
	buildProject(w, built-home)
	if canFind > 0 {
		found := forage * economy.ForagePerDay * wild / world.One
		s.Stock[world.Food] += found
		s.ForageYear += found
		w.Wild.Hunted += found * meat / world.One / PerHead
	}

	m := &s.Market
	for job := range offered {
		m.Offered[job] += offered[job]
		m.Own[job] += c.own[job]
		m.Aid[job] += c.aid[job]
	}
}
