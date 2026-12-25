package simulation

import (
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/Bondebut/GodSimu/internal/diplomacy"
	"github.com/Bondebut/GodSimu/internal/divine"
	"github.com/Bondebut/GodSimu/internal/territory"
	"github.com/Bondebut/GodSimu/internal/warfare"
	"github.com/Bondebut/GodSimu/internal/world"
)

// atWar has one god go to war with another. Nobody is a newcomer any more.
func atWar(t *testing.T, g *world.Globe, a, b int) {
	t.Helper()
	for _, god := range g.Gods {
		god.Since = -divine.NewDays
	}
	want(t, "enmity", diplomacy.Declare(g, a, b, world.Enemy), nil)
	runGlobe(t, g, diplomacy.Notice)
	want(t, "war", diplomacy.Declare(g, a, b, world.War), nil)
	bless(g.Gods...)
}

// until runs the world for as long as it takes for something to happen in a region,
// and returns the event. What else is given is done every day.
func until(t *testing.T, g *world.Globe, w *world.State, kind string, days int64, daily ...func()) world.Event {
	t.Helper()
	g.DrainEvents()
	for range days {
		for _, do := range daily {
			do()
		}
		runGlobe(t, g, 1)
		for _, e := range g.DrainEvents() {
			if e.Type == kind && e.Region == w.Index {
				return e
			}
		}
	}
	t.Fatalf("no %s in %d days", kind, days)
	return world.Event{}
}

// disarm takes the soldiers and the weapons away from a town. Its walls stand empty.
func disarm(w *world.State) {
	s := &w.Settlement
	s.Stock[world.Weapons] = 0
	for i := range s.People.Persons {
		if n := &s.People.Persons[i]; n.Garrison() {
			n.Job, n.Skill = world.NoJob, 0
		}
	}
}

// besiege has the first town of one god march on a region, and runs the world until
// its soldiers have pitched their tents there.
func besiege(t *testing.T, g *world.Globe, god int, to *world.State) *world.Army {
	t.Helper()
	from := seat(g, god)
	want(t, "calling on the people", warfare.Rouse(g, g.God(god), from, to), nil)
	until(t, g, from, "ARMY_LEFT", 200)
	until(t, g, to, "SIEGE_BEGAN", 60)
	return g.Army(from.Index)
}

func TestNobodyIsASoldierInQuietTimes(t *testing.T) {
	t.Parallel()
	g := newGlobe(t, 1, 3)
	runGlobe(t, g, 12*world.DaysPerYear)
	for _, w := range g.Regions {
		s := &w.Settlement
		if s.Muster() != 0 || s.Soldiers() != 0 || s.Has(world.Barracks)+s.Has(world.Walls) > 0 || s.Stock[world.Weapons] != 0 {
			t.Errorf("%s has %d soldiers and %d weapons", s.Name, s.Soldiers(), s.Stock[world.Weapons])
		}
	}
	if len(g.Armies) > 0 {
		t.Error("an army marched in peace")
	}
}

// TestAnArmyIsMadeOfPeople follows a campaign from the first word to the way home:
// those who go are missed at home, and what they carry comes out of the stores.
func TestAnArmyIsMadeOfPeople(t *testing.T) {
	t.Parallel()
	g := newGlobe(t, 1, 2)
	runGlobe(t, g, 12*world.DaysPerYear)
	from, to := seat(g, 1), seat(g, 2)
	s := &from.Settlement
	god := g.God(1)
	want(t, "calling in peace", warfare.Rouse(g, god, from, to), divine.NotAtWar)
	atWar(t, g, 1, 2)
	want(t, "calling on another's people", warfare.Rouse(g, god, to, from), divine.NotRuler)
	want(t, "calling an army that is not there", warfare.Recall(g, god, from), warfare.NoArmy)

	faith := god.Faith
	want(t, "calling on the people", warfare.Rouse(g, god, from, to), nil)
	if god.Faith != faith-divine.CounselFaith*world.One {
		t.Errorf("the word cost %d faith", (faith-god.Faith)/world.One)
	}
	left := until(t, g, from, "ARMY_LEFT", 200)
	a := g.Army(from.Index)
	if a == nil || a.Men != left.Payload["men"] || a.Men < warfare.Band || s.People.Out != a.Men {
		t.Fatalf("%+v left, %d are away and the news says %d", a, s.People.Out, left.Payload["men"])
	}
	if a.Food < a.Men*warfare.Ration*warfare.Packed || a.Weapons == 0 || a.Morale < warfare.Broken {
		t.Errorf("they left with %d food, %d weapons and %d morale", a.Food, a.Weapons, a.Morale)
	}
	if s.Soldiers() == 0 {
		t.Error("nobody stayed to watch the gate")
	}
	var home int64
	for i := range s.People.Persons {
		if n := &s.People.Persons[i]; a.Has(n) {
			if s.Labour(n) != 0 {
				t.Error("a soldier works at home and abroad at once")
			}
		} else {
			home++
		}
	}
	if home+a.Men != s.People.Total() {
		t.Errorf("%d at home and %d away make %d", home, a.Men, s.People.Total())
	}
	want(t, "calling again", warfare.Rouse(g, god, from, to), warfare.Gone)

	until(t, g, to, "SIEGE_BEGAN", 60)
	if q := &to.Settlement.Siege; q.By != 1 || q.Men != a.Men || q.Fallen != 0 {
		t.Errorf("%+v", q)
	}
	want(t, "calling them back", warfare.Recall(g, god, from), nil)
	if to.Settlement.Siege.By != 0 {
		t.Error("the town is still besieged when they have all left")
	}
	want(t, "calling them back twice", warfare.Recall(g, god, from), warfare.NoArmy)
	back := until(t, g, from, "ARMY_HOME", 60)
	if g.Army(from.Index) != nil || s.People.Out != 0 || s.Soldiers() < back.Payload["men"] {
		t.Errorf("%d are still away, %d of %d are at home", s.People.Out, s.Soldiers(), back.Payload["men"])
	}
	want(t, "calling on them again", warfare.Rouse(g, god, from, to), warfare.Spared)
}

// grant gives a region and the faith of all who live there to a god.
func grant(g *world.Globe, w *world.State, god int) {
	g.Crown(w, god)
	for i := range w.Settlement.People.Persons {
		if n := &w.Settlement.People.Persons[i]; n.Patron != 0 {
			n.Patron = god
		}
	}
}

// colony has the second of three gods lay siege to a town of the third that is not
// the seat of any.
func colony(t *testing.T) (*world.Globe, *world.State) {
	t.Helper()
	g := newGlobe(t, 1, 4)
	runGlobe(t, g, 8*world.DaysPerYear)
	w := seat(g, 4)
	grant(g, w, 3)
	atWar(t, g, 2, 3)
	besiege(t, g, 2, w)
	return g, w
}

// TestATownCanChangeHandsByForce takes an open town that nobody comes to help.
func TestATownCanChangeHandsByForce(t *testing.T) {
	t.Parallel()
	g, w := colony(t)
	s := &w.Settlement
	coins, people := s.Market.Treasury, s.People.Total()
	alone := func() {
		disarm(w)
		disarm(seat(g, 3))
	}
	taken := until(t, g, w, "TOWN_TAKEN", 90, alone)
	if taken.Payload["held"] != 1 || !s.Held() || s.Muster() != 0 {
		t.Fatalf("taken: %v, %+v", taken.Payload, s.Siege)
	}
	if s.Market.Treasury > coins || s.People.Total() < people*9/10 {
		t.Errorf("%d of %d people are left", s.People.Total(), people)
	}
	fell := g.Day()
	changed := until(t, g, w, "LAND_CHANGED_HANDS", 2*territory.SlipMonths*world.DaysPerMonth, alone)
	if w.Ruler != 2 || changed.Payload["force"] != 1 || changed.Payload["to"] != 2 {
		t.Fatalf("%v, the ruler is %d: %+v", changed.Payload, w.Ruler, w.Grace.Flocks)
	}
	if months := (g.Day() - fell) / world.DaysPerMonth; months < territory.SlipMonths/territory.HeldPace-1 {
		t.Errorf("the town gave in after %d months", months)
	}
	runGlobe(t, g, 60)
	if g.Army(seat(g, 2).Index) != nil || s.Siege.By != 0 {
		t.Error("the soldiers did not go home from a land that is theirs")
	}
}

// TestTownsHelpEachOther lets the other town of the same god do as it likes.
func TestTownsHelpEachOther(t *testing.T) {
	t.Parallel()
	g, w := colony(t)
	home := seat(g, 3)
	left := until(t, g, home, "ARMY_LEFT", 200, func() { disarm(w) })
	if left.Payload["help"] != 1 || left.Payload["to"] != int64(w.Index) {
		t.Fatalf("%v", left.Payload)
	}
	fought := until(t, g, w, "BATTLE", 60, func() { disarm(w) })
	if fought.Payload["by"] != 2 || fought.Payload["god"] != 3 || fought.Payload["lost"]+fought.Payload["killed"] == 0 {
		t.Errorf("%v", fought.Payload)
	}
	runGlobe(t, g, 60)
	if fought.Payload["kept"] == 0 && w.Settlement.Siege.By != 0 {
		t.Error("the besiegers lost and are still there")
	}
}

// TestTheTownWhereAStoryBeganCannotBeTaken lets the seat of a god fall.
func TestTheTownWhereAStoryBeganCannotBeTaken(t *testing.T) {
	t.Parallel()
	g := newGlobe(t, 1, 2)
	runGlobe(t, g, 12*world.DaysPerYear)
	atWar(t, g, 1, 2)
	to := seat(g, 2)
	from := &seat(g, 1).Settlement
	a := besiege(t, g, 1, to)
	taken := until(t, g, to, "TOWN_TAKEN", 90, func() { disarm(to) })
	if taken.Payload["held"] != 0 || to.Settlement.Siege.By != 0 {
		t.Errorf("the seat of a god was held: %v", taken.Payload)
	}
	if !a.Back || a.Coins != taken.Payload["coins"]*world.One+a.Coins%world.One || a.Coins+a.Loot[world.Tools]+a.Loot[world.Food] == 0 {
		t.Errorf("%+v", a)
	}
	before, coins := from.Market.CoinsIn, a.Coins
	until(t, g, seat(g, 1), "ARMY_HOME", 60)
	if from.Market.CoinsIn < before+coins {
		t.Error("what they took did not come home")
	}
	want(t, "coming back at once", warfare.Rouse(g, g.God(1), seat(g, 1), to), warfare.Spared)
}

// siege has one god besiege the seat of another, both of whom stand alone.
func siege(t *testing.T) (*world.Globe, *world.State, *world.Army) {
	t.Helper()
	g := newGlobe(t, 1, 2)
	runGlobe(t, g, 12*world.DaysPerYear)
	atWar(t, g, 1, 2)
	a := besiege(t, g, 1, seat(g, 2))
	return g, seat(g, 2), a
}

func TestPeaceSendsSoldiersHome(t *testing.T) {
	t.Parallel()
	g, to, a := siege(t)
	befriend(t, g, 1, 2, world.OfferPeace, world.Terms{})
	runGlobe(t, g, 2)
	if to.Settlement.Siege.By != 0 || !a.Back {
		t.Fatalf("%+v before the town, %+v", to.Settlement.Siege, a)
	}
	until(t, g, seat(g, 1), "ARMY_HOME", 60)
	runGlobe(t, g, 2*world.DaysPerYear)
	for _, w := range g.Regions {
		if n := w.Settlement.Soldiers(); n > 0 {
			t.Errorf("%s still has %d soldiers", w.Settlement.Name, n)
		}
	}
}

// TestSoldiersWithoutFoodGoHome empties their packs and the stores behind them.
func TestSoldiersWithoutFoodGoHome(t *testing.T) {
	t.Parallel()
	g, to, a := siege(t)
	from := seat(g, 1)
	before := a.Morale
	lifted := until(t, g, to, "SIEGE_LIFTED", 60, func() {
		a.Food = 0
		from.Settlement.Stock[world.Food] = min(from.Settlement.Stock[world.Food], 30*from.Settlement.DailyNeed())
		disarm(to)
	})
	if lifted.Payload["why"] != warfare.Starved || a.Morale >= before {
		t.Errorf("%v, morale %d after %d", lifted.Payload, a.Morale, before)
	}
}

// TestSoldiersRunHomeWhenTheyAreNeeded has an enemy come to the town they left.
func TestSoldiersRunHomeWhenTheyAreNeeded(t *testing.T) {
	t.Parallel()
	g, w := colony(t)
	from, foe := seat(g, 2), seat(g, 3)
	if lacks := warfare.Lacks(g, w, from); !slices.Contains(lacks, warfare.LackPeace) {
		t.Errorf("a town would march with an enemy at its gate: %v", lacks)
	}
	want(t, "calling on the people", warfare.Rouse(g, g.God(3), foe, from), nil)
	hold := func(w *world.State) func() {
		return func() {
			disarm(w) // it neither falls nor drives them away
			w.Settlement.Siege.Worn = 100
		}
	}
	until(t, g, from, "SIEGE_BEGAN", 100, hold(w))
	runGlobe(t, g, 1)
	if a := g.Army(from.Index); a == nil || !a.Back || w.Settlement.Siege.By != 0 {
		t.Fatalf("%+v lies before another town while its own is besieged", a)
	}
	fought := until(t, g, from, "BATTLE", 60, hold(from))
	if fought.Payload["by"] != 3 || fought.Payload["god"] != 2 {
		t.Errorf("%v", fought.Payload)
	}
	runGlobe(t, g, 2)
	if g.Army(from.Index) != nil || from.Settlement.People.Out != 0 {
		t.Error("they are home and not home")
	}
}

// TestWarSparesNewcomersAndTheAway is what keeps a game that never stops fair to
// people who have to sleep.
func TestWarSparesNewcomersAndTheAway(t *testing.T) {
	t.Parallel()
	g, w := colony(t)
	god := g.God(3)
	god.Since = g.Day()
	want(t, "marching on a newcomer", warfare.Business(g, 2, w), divine.Newcomer)
	god.Since = -divine.NewDays
	want(t, "marching on anyone else", warfare.Business(g, 2, w), nil)

	push := int64(world.One)
	here := warfare.Gain(g, w, push)
	god.Away = g.Day() - divine.AwayDays + 1
	if away := warfare.Gain(g, w, push); away >= here || away < 0 {
		t.Errorf("a day wears the town down by %d while its god is away and %d otherwise", away, here)
	}
	coins := w.Settlement.Market.Treasury
	taken := until(t, g, w, "TOWN_TAKEN", 200, func() {
		god.Away = g.Day() - divine.AwayDays + 1
		disarm(w)
		disarm(seat(g, 3))
	})
	if taken.Payload["held"] != 0 || w.Settlement.Siege.By != 0 {
		t.Errorf("a town was held while its god was away: %v", taken.Payload)
	}
	if most := coins*warfare.SackedCoins/world.One/2 + 1000; taken.Payload["coins"]*world.One > most {
		t.Errorf("%d of %d coins were taken", taken.Payload["coins"], coins/world.One)
	}
	// Whoever began the war cannot hide from it.
	g.God(2).Away = g.Day() - divine.AwayDays + 1
	if divine.Asleep(g, 2, 3) {
		t.Error("a god went to war and is safe from it while away")
	}
}

func TestWrathFallsOnACamp(t *testing.T) {
	t.Parallel()
	g, to, a := siege(t)
	god := g.God(2)
	name, men, morale := god.Reputation, a.Men, a.Morale
	runGlobe(t, g, 1)
	if len(to.Grace.Prayers) == 0 || to.Grace.Prayers[len(to.Grace.Prayers)-1].Plea != world.PleaSafety {
		t.Errorf("nobody prays for help: %+v", to.Grace.Prayers)
	}
	want(t, "striking the camp", divine.Cast(g, god, to, world.Wrath, to.Settlement.Siege.Tile), nil)
	if a.Men >= men || a.Men == 0 || a.Morale >= morale {
		t.Errorf("%d of %d are left with %d of %d heart", a.Men, men, a.Morale, morale)
	}
	if god.Reputation < name {
		t.Error("a god lost their good name by keeping soldiers from the door")
	}
	if told(g, "PRAYER_ANSWERED") == 0 && eventCount(to, "PRAYER_ANSWERED") == 0 {
		t.Error("the prayer was not answered")
	}
	runGlobe(t, g, 1)
}

// TestAWarIsTheSameHoweverItIsRun compares one worker with many, and a war without a
// break with one that was saved and loaded in the middle of it.
func TestAWarIsTheSameHoweverItIsRun(t *testing.T) {
	start := func() *world.Globe {
		g := newGlobe(t, 2, 4)
		runGlobe(t, g, 8*world.DaysPerYear)
		atWar(t, g, 2, 3)
		atWar(t, g, 1, 4)
		for _, god := range g.Gods {
			god.Steward = true
		}
		return g
	}
	const before, after = 100, 260
	many := start()
	runGlobe(t, many, before+after)

	workers := runtime.GOMAXPROCS(1)
	one := start()
	runGlobe(t, one, before)
	runtime.GOMAXPROCS(workers)
	if len(one.Armies) == 0 {
		t.Error("nobody marched, so this proves little")
	}
	path := filepath.Join(t.TempDir(), "world.json")
	if err := one.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := world.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	runGlobe(t, loaded, after)
	if save(t, many) != save(t, loaded) {
		t.Error("the same war came out differently")
	}
}

// TestWhatAGodSeesOfAWar compares what the two sides are shown.
func TestWhatAGodSeesOfAWar(t *testing.T) {
	t.Parallel()
	g := newGlobe(t, 1, 2)
	runGlobe(t, g, 12*world.DaysPerYear)
	from, to := seat(g, 1), seat(g, 2)
	god := g.God(1)
	if v := viewWar(g, god, from); v.Threat != "quiet" || len(v.Targets) != 0 || v.Guard == nil || v.Call != nil {
		t.Errorf("in peace: %+v", v)
	}
	atWar(t, g, 1, 2)
	want(t, "calling on the people", warfare.Rouse(g, god, from, to), nil)
	runGlobe(t, g, 1)
	v := viewWar(g, god, from)
	if v.Threat != "embroiled" || v.Call == nil || v.Call.To != to.Index || len(v.Call.Lacks) == 0 {
		t.Errorf("after the call: %+v", v)
	}
	if len(v.Targets) != 1 || v.Targets[0].Region != to.Index || v.Targets[0].Odds == 0 || v.Targets[0].Men == 0 || v.Targets[0].Why != "" {
		t.Errorf("they could go to %+v", v.Targets)
	}
	if v := viewWar(g, god, to); v.Guard != nil || v.Call != nil || v.Weapons != 0 || v.Soldiers%5 != 0 {
		t.Errorf("a god knows all about an enemy's soldiers: %+v", v)
	}
	until(t, g, from, "ARMY_LEFT", 200)
	runGlobe(t, g, 3)
	mine, theirs := viewArmies(g, god), viewArmies(g, g.God(2))
	if len(mine) != 1 || mine[0].Captain == "" || mine[0].Morale == 0 || mine[0].FoodDays == 0 || mine[0].Gone == 0 || mine[0].Days == 0 {
		t.Errorf("your own army: %+v", mine)
	}
	if len(theirs) != 1 || theirs[0].Men != mine[0].Men || theirs[0].Captain != "" || theirs[0].Morale+theirs[0].FoodDays+theirs[0].Arms != 0 {
		t.Errorf("the other's army: %+v", theirs)
	}
	until(t, g, to, "SIEGE_BEGAN", 60)
	runGlobe(t, g, 5)
	q := ViewGlobe(g, god).Regions[to.Index].Siege
	if q == nil || q.By != 1 || q.Men == 0 || q.Held || q.Tile == to.Settlement.Y*to.Width+to.Settlement.X {
		t.Errorf("the siege: %+v", q)
	}
	if ViewGlobe(g, god).Regions[from.Index].Siege != nil {
		t.Error("a town is besieged by its own soldiers")
	}
}
