package simulation

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Bondebut/GodSimu/internal/figures"
	"github.com/Bondebut/GodSimu/internal/learning"
	"github.com/Bondebut/GodSimu/internal/population"
	"github.com/Bondebut/GodSimu/internal/wildlife"
	"github.com/Bondebut/GodSimu/internal/world"
)

const month = world.DaysPerMonth * world.TicksPerDay

// fallen counts the towns that have come to an end.
func fallen(g *world.Globe) (n int) {
	for _, w := range g.Regions {
		n += eventCount(w, "TOWN_FELL")
	}
	return n
}

// TestTheFoodChainRisesAndFalls watches land that nobody lives on: herds grow until
// the grass gives out and the beasts catch up with them, and then it starts again.
func TestTheFoodChainRisesAndFalls(t *testing.T) {
	t.Parallel()
	g, err := world.NewWorld(5, 1)
	if err != nil {
		t.Fatal(err)
	}
	w := g.Regions[5]
	var herd, pack, grass []int64
	for range 40 {
		runGlobe(t, g, world.DaysPerYear)
		herd = append(herd, w.Wild.Crowd())
		pack = append(pack, w.Wild.Pack)
		grass = append(grass, w.Wild.Grass)
	}
	most, least := 0, 0
	for i := range herd {
		if herd[i] > herd[most] {
			most = i
		}
		if herd[i] < herd[least] {
			least = i
		}
	}
	if herd[least] < 150 || herd[most] > 1500 {
		t.Errorf("the herds ran wild: %v", herd)
	}
	if herd[most] < herd[least]*3/2 {
		t.Errorf("nothing ever changes: %v", herd)
	}
	if grass[most] >= grass[least] {
		t.Errorf("the more animals the more grass: %d at the most, %d at the least", grass[most], grass[least])
	}
	fat, lean := pack[0], pack[0]
	for _, n := range pack {
		fat, lean = max(fat, n), min(lean, n)
	}
	if lean == 0 || fat < lean*2 {
		t.Errorf("the beasts do not follow the herds: %v", pack)
	}
	t.Log(herd, pack)
}

// TestHuntersCompeteWithTheBeasts compares a region with a town in it and without:
// whatever people bring home, the beasts of prey go without.
func TestHuntersCompeteWithTheBeasts(t *testing.T) {
	t.Parallel()
	// Counted once a month, from the sixteenth year to the thirty-fifth.
	average := func(w *world.State) (herd, pack int64) {
		const months = 20 * world.MonthsPerYear
		runYears(t, w, 15)
		for range months {
			runTicks(t, w, month)
			herd, pack = herd+w.Wild.Herd, pack+w.Wild.Pack
		}
		return herd / months, pack / months
	}
	var herd, pack [2]int64
	for seed := uint64(1); seed <= 3; seed++ {
		w := newWorld(t, seed)
		empty, err := world.NewGlobe(seed, 1, 1)
		if err != nil {
			t.Fatal(err)
		}
		for i, w := range []*world.State{only(empty), w} {
			h, p := average(w)
			herd[i], pack[i] = herd[i]+h, pack[i]+p
		}
		if w.Wild.Bag == 0 {
			t.Error("the hunters came home with nothing")
		}
	}
	if herd[1] >= herd[0] || pack[1] > pack[0]*85/100 {
		t.Errorf("herds of %d without people and %d with them, packs of %d and %d", herd[0], herd[1], pack[0], pack[1])
	}
}

// TestHuntingCanGoTooFar empties the land, then leaves it alone.
func TestHuntingCanGoTooFar(t *testing.T) {
	t.Parallel()
	w := newWorld(t, 1)
	bag := w.Wild.Plenty()
	for range 8 * world.MonthsPerYear {
		w.Wild.Hunted += w.Wild.Herd / 12
		runTicks(t, w, month)
	}
	if eventCount(w, "HERDS_GONE") != 1 || w.Wild.Plenty() > bag/2 {
		t.Errorf("people were told %d times, and hunters still find %d", eventCount(w, "HERDS_GONE"), w.Wild.Plenty())
	}
	runYears(t, w, 15)
	if eventCount(w, "HERDS_BACK") == 0 {
		t.Errorf("fifteen years later there are %d animals for every thousand the land feeds", w.Wild.Crowd())
	}
}

func TestAnimalsRoamButDoNotSwim(t *testing.T) {
	t.Parallel()
	g, err := world.NewWorld(1, 2)
	if err != nil {
		t.Fatal(err)
	}
	herds := func(continent int) (n int64) {
		for i, w := range g.Regions {
			if g.Continent(i) == continent {
				n += w.Wild.Herd
			}
		}
		return n
	}
	for i, w := range g.Regions {
		if g.Continent(i) == 0 {
			w.Wild.Herd = 0
		}
	}
	g.Regions[0].Wild.Herd = 500 * world.One
	here, there := herds(0), herds(1)
	wildlife.Roam(g)
	if herds(0) != here || herds(1) != there {
		t.Error("animals were lost on the way or went over the sea")
	}
	if g.Regions[1].Wild.Herd == 0 || g.Regions[g.Cols].Wild.Herd == 0 {
		t.Error("the empty land next door stayed empty")
	}
	if g.Regions[2].Wild.Herd != 0 {
		t.Error("they went two regions in a day")
	}
}

// TestHungryBeastsComeInWinter also checks what keeps them away.
func TestHungryBeastsComeInWinter(t *testing.T) {
	t.Parallel()
	winters := func(prepare func(w *world.State)) *world.State {
		w := newWorld(t, 2)
		runYears(t, w, 8)
		w.DrainEvents()
		for range 12 * world.MonthsPerYear {
			w.Wild.Pack, w.Wild.Herd, w.Wild.Raided = 9*world.One, w.Wild.Range/5, 0
			prepare(w)
			runTicks(t, w, month)
		}
		return w
	}
	w := winters(func(w *world.State) { w.Settlement.Figures[world.Hero] = world.Figure{} })
	var dead int64
	for _, e := range w.Events {
		if e.Type == "WOLVES" {
			dead += e.Payload["dead"]
			if season := world.Season(e.Tick / world.TicksPerDay % world.DaysPerYear / world.DaysPerSeason); season != world.Winter {
				t.Errorf("they came in %s", season)
			}
		}
	}
	if eventCount(w, "WOLVES") < 3 || dead == 0 {
		t.Errorf("starving beasts came %d times in twelve winters and took %d people", eventCount(w, "WOLVES"), dead)
	}
	if eventCount(w, "FIGURE_ROSE") == 0 {
		t.Error("nobody made a name driving them off")
	}

	w = winters(func(w *world.State) {
		if s := &w.Settlement; !s.Famous(world.Hero) {
			figures.Rise(w, world.Hero, figures.Certain, nil)
		}
	})
	for _, e := range w.Events {
		if e.Type == "WOLVES" && (e.Payload["dead"] > 0 || e.Name == "") {
			t.Errorf("a hero was there and it still went badly: %+v", e)
		}
	}
	w = winters(func(w *world.State) { w.Grace.ShieldUntil = w.Day() + world.DaysPerYear })
	if eventCount(w, "WOLVES") > 0 {
		t.Error("they got past a god's shield")
	}
}

// TestPeopleOfNote follows a small world and checks that every calling comes up by
// itself, that those who have it are alive and at home, and that no town is full of
// them.
func TestPeopleOfNote(t *testing.T) {
	t.Parallel()
	rose, died := map[world.Calling]int{}, 0
	for seed := uint64(1); seed <= 2; seed++ {
		g := newGlobe(t, seed, 6)
		for range 40 * world.MonthsPerYear {
			runGlobe(t, g, world.DaysPerMonth)
			for _, e := range g.DrainEvents() {
				if strings.HasPrefix(e.Type, "FIGURE_") && e.Name == "" {
					t.Errorf("somebody without a name: %+v", e)
				}
				switch e.Type {
				case "FIGURE_ROSE":
					rose[world.Calling(e.Payload["calling"])]++
				case "FIGURE_DIED":
					died++
				}
			}
			for _, w := range g.Regions {
				alive := 0
				for c, f := range w.Settlement.Figures {
					if f.Person == 0 {
						continue
					}
					if c != int(world.Hero) && c != int(world.Rebel) {
						alive++
					}
					if w.Settlement.People.Person(f.Person) == nil {
						t.Fatalf("the %s of %s is not there", world.Calling(c), w.Settlement.Name)
					}
				}
				if alive > figures.Most+1 {
					t.Errorf("%d people of note in %s", alive, w.Settlement.Name)
				}
			}
		}
	}
	for c := world.NoCalling + 1; c < world.CallingCount; c++ {
		if rose[c] == 0 {
			t.Errorf("no %s in forty years", c)
		}
	}
	if died == 0 {
		t.Error("they live for ever")
	}
	t.Log(rose, died)
}

func TestPeopleOfNoteHelpTheirTown(t *testing.T) {
	t.Parallel()
	w := newWorld(t, 3)
	runYears(t, w, 12)
	s := &w.Settlement
	s.Figures = [world.CallingCount]world.Figure{}
	for _, c := range []struct {
		who world.Calling
		job world.Job
	}{{world.Inventor, world.Smith}, {world.Explorer, world.Forager}, {world.Magnate, world.Merchant}, {world.Sage, world.Scholar}} {
		before := s.Talent(c.job)
		if !figures.Rise(w, c.who, figures.Certain, func(*world.Person) bool { return true }) {
			t.Fatalf("no %s", c.who)
		}
		if s.Talent(c.job) <= before {
			t.Errorf("a famous %s changes nothing", c.who)
		}
		s.Figures[c.who] = world.Figure{}
	}
}

// TestFameTravelsAndEnds moves a hero to another town and then buries them.
func TestFameTravelsAndEnds(t *testing.T) {
	t.Parallel()
	g := newGlobe(t, 3, 2)
	runGlobe(t, g, world.DaysPerYear)
	from, to := g.Realm(1)[0], g.Realm(2)[0]
	for _, w := range []*world.State{from, to} {
		w.Settlement.Figures = [world.CallingCount]world.Figure{}
	}
	if !figures.Rise(from, world.Hero, figures.Certain, nil) {
		t.Fatal("no hero")
	}
	hero := from.Settlement.People.Person(from.Settlement.Figures[world.Hero].Person)
	name := from.Settlement.FullName(hero)
	population.Leave(from, map[int64]bool{hero.Home: true})
	families := from.Settlement.Abroad.Leaving
	from.Settlement.Abroad.Leaving = nil
	population.Arrive(to, families)
	if from.Settlement.Famous(world.Hero) || !to.Settlement.Famous(world.Hero) {
		t.Fatal("the hero's name stayed behind")
	}
	id := to.Settlement.Figures[world.Hero].Person
	if got := to.Settlement.FullName(to.Settlement.People.Person(id)); got != name {
		t.Errorf("%s arrived as %s", name, got)
	}
	population.Bury(to, map[int64]bool{id: true})
	if to.Settlement.Famous(world.Hero) || eventCount(to, "FIGURE_DIED") != 1 {
		t.Error("nobody mourned")
	}
	last := to.Annals.Entries[len(to.Annals.Entries)-1]
	if last.Kind != "FIGURE_DIED" || last.Name != name {
		t.Errorf("history says %+v", last)
	}
}

// TestARebelCanTakeATown keeps a town angry, and another content.
func TestARebelCanTakeATown(t *testing.T) {
	t.Parallel()
	follow := func(mood int64) *world.State {
		w := newWorld(t, 3)
		runYears(t, w, 30)
		s := &w.Settlement
		s.Politics.Rule, s.Politics.Since = world.Guilds, w.Day()
		s.Figures[world.Rebel] = world.Figure{}
		if !figures.Rise(w, world.Rebel, figures.Certain, nil) {
			t.Fatal("no rebel")
		}
		w.DrainEvents()
		for range 8 * world.MonthsPerYear {
			s.Politics.Quiet = w.Day() + world.DaysPerYear // nobody else acts
			for b := range s.Politics.Mood {
				s.Politics.Mood[b] = mood
			}
			runTicks(t, w, month)
			if !s.Famous(world.Rebel) {
				break
			}
		}
		return w
	}
	angry := follow(-900)
	if p := &angry.Settlement.Politics; p.Rule != world.Commons || angry.Settlement.People.Person(p.Leader) == nil {
		t.Errorf("a furious town with a rebel in it is still under the %s", p.Rule)
	}
	if last(t, angry, "GOVERNMENT_CHANGED")["forced"] != 2 {
		t.Error("the change of government was not the rebel's doing")
	}
	calm := follow(500)
	if calm.Settlement.Politics.Rule != world.Guilds || eventCount(calm, "REBEL_RESTED") == 0 {
		t.Error("a contented town followed a rebel")
	}
}

// TestHistoryKeepsWhatMatters fills a history far past its last page.
func TestHistoryKeepsWhatMatters(t *testing.T) {
	t.Parallel()
	w := newWorld(t, 1)
	for i := range int64(3) {
		w.Emit("HARVEST", map[string]int64{"fields": i})
	}
	for i := range int64(4 * world.Pages) {
		w.EmitNamed("Someone", "FLOOD", map[string]int64{"houses": i})
		if i%20 == 0 {
			w.EmitNamed("Someone", "SCHISM", map[string]int64{"to": i})
		}
	}
	w.Emit("FAMILIES_ARRIVED", nil)
	w.Emit("HARVEST", nil) // the first is forgotten by now, but it was not this one
	var founded, harvests, floods, schisms int
	for i, e := range w.Annals.Entries {
		switch e.Kind {
		case "SETTLEMENT_FOUNDED":
			founded++
		case "HARVEST":
			harvests++
		case "FLOOD":
			floods++
		case "SCHISM":
			schisms++
		default:
			t.Errorf("%s is not worth a line", e.Kind)
		}
		if i > 0 && e.ID <= w.Annals.Entries[i-1].ID {
			t.Fatal("history is out of order")
		}
	}
	if len(w.Annals.Entries) != world.Pages || founded != 1 || schisms != 4*world.Pages/20 || harvests > 0 || floods == 0 {
		t.Errorf("%d lines: %d foundings, %d harvests, %d floods, %d schisms", len(w.Annals.Entries), founded, harvests, floods, schisms)
	}
	if new := w.Annals.After(w.Annals.Written - 2); len(new) != 2 {
		t.Errorf("%d new lines, want 2", len(new))
	}
}

// TestTheWorldRemembersWhoWasFirst has two towns come by the same art, each in its
// own way.
func TestTheWorldRemembersWhoWasFirst(t *testing.T) {
	t.Parallel()
	g := newGlobe(t, 2, 4)
	first, second := g.Regions[g.God(2).Seat], g.Regions[g.God(1).Seat]
	learning.Teach(first, world.Masonry, learning.Deciphered)
	g.Chronicle()
	learning.Teach(second, world.Masonry, learning.HeardOf)
	g.Chronicle()
	var by []int
	for _, e := range g.Annals.Entries {
		if e.Kind == "DISCOVERY" {
			by = append(by, e.Region-1)
		}
	}
	if len(by) != 1 || by[0] != first.Index {
		t.Errorf("the world remembers discoveries in regions %v, want %d", by, first.Index)
	}
}

// TestAFallenTownIsFoundAgain follows a town to its end, and then the next one in
// its place until they dig up the first.
func TestAFallenTownIsFoundAgain(t *testing.T) {
	t.Parallel()
	w := newWorld(t, 4)
	g, s := globeOf(w), &w.Settlement
	runYears(t, w, 20)
	w.Ruins = nil // the ancients can wait
	stones := func() (n int) {
		for i := range w.Tiles {
			if w.Tiles[i].Ruin {
				n++
			}
		}
		return n
	}
	name, knew, before := s.Name, s.Lore.Known, stones()
	people := population.Forsake(w, world.Famine)
	if people == 0 || w.Settled() || fallen(g) != 1 {
		t.Fatalf("%d people left and the town still stands", people)
	}
	if r := w.Ruins[0]; r.Name != name || r.People < people || r.End != world.Famine || r.Arts != knew || r.Ancient() {
		t.Errorf("what is remembered: %+v", r)
	}
	want(t, "settling among the dead", g.Again(w.God, s.Race), world.WorldFull)
	runYears(t, w, world.RuinYears)
	left := stones()
	if left <= before {
		t.Error("nothing is left of the houses")
	}

	want(t, "starting over", g.Again(w.God, s.Race), nil)
	if s.Name != "New "+name {
		t.Errorf("the town in place of %s is called %s", name, s.Name)
	}
	if n := stones(); n == 0 || n >= left || s.Stock[world.Stone] != int64(left-n)*world.OldStones {
		t.Errorf("%d tiles of ruins, then %d, and %d stone", left, n, s.Stock[world.Stone])
	}
	strike(t, w, world.Ruins, 0)
	found := false
	for _, e := range w.Events {
		found = found || e.Type == "RUINS_FOUND" && e.Name == name
	}
	if !found || w.Ruins[0].Found == 0 {
		t.Error("nobody found the old town")
	}
	learnt := 0
	for a, known := range s.Lore.Known {
		if known {
			learnt++
			if !knew[a] {
				t.Errorf("they learnt %s from people who did not know it", world.Art(a))
			}
		}
	}
	if learnt != 1 {
		t.Errorf("they learnt %d arts from the ruins", learnt)
	}
	population.Forsake(w, world.Frost)
	runYears(t, w, world.RuinYears)
	want(t, "starting over again", g.Again(w.God, s.Race), nil)
	if s.Name != name+" III" {
		t.Errorf("the third town is called %s", s.Name)
	}
}

// TestRuinsTeachWhatTheirPeopleKnew lets a young town come upon the ancients.
func TestRuinsTeachWhatTheirPeopleKnew(t *testing.T) {
	t.Parallel()
	w := newWorld(t, 2)
	runYears(t, w, 2)
	s := &w.Settlement
	if len(w.Ruins) == 0 || !w.Ruins[0].Ancient() {
		t.Fatalf("no trace of the ancients: %+v", w.Ruins)
	}
	w.Ruins = w.Ruins[:1]
	w.Ruins[0].Arts = [world.ArtCount]bool{world.Masonry: true, world.Machinery: true}
	s.Lore.Known, s.Lore.Heard = [world.ArtCount]bool{}, [world.ArtCount]bool{}
	tools := s.Stock[world.Tools]
	strike(t, w, world.Ruins, 0)
	if last(t, w, "RUINS_FOUND"); w.Ruins[0].Found == 0 || w.Ruins[0].By != w.Index {
		t.Errorf("nobody remembers who found it: %+v", w.Ruins[0])
	}
	if !s.Knows(world.Masonry) || s.Knows(world.Machinery) || !s.Lore.Heard[world.Machinery] {
		t.Errorf("they learnt %v and heard of %v", s.Lore.Known, s.Lore.Heard)
	}
	if last(t, w, "DISCOVERY")["heard"] != learning.Deciphered {
		t.Error("nobody says that they read it in the ruins")
	}
	if s.Stock[world.Tools] <= tools {
		t.Error("they came home with empty hands")
	}
	w.DrainEvents()
	strike(t, w, world.Ruins, 0)
	if eventCount(w, "RUINS_FOUND") > 0 {
		t.Error("the same ruins were found twice")
	}
}

// TestStarvingColoniesGiveUp takes the food from a young colony month after month,
// and from the town it came from.
func TestStarvingColoniesGiveUp(t *testing.T) {
	t.Parallel()
	g := newGlobe(t, 2, 1)
	for range 45 {
		if len(g.Realm(1)) > 1 {
			break
		}
		runGlobe(t, g, world.DaysPerYear)
	}
	if len(g.Realm(1)) < 2 {
		t.Fatal("nobody left home in 45 years")
	}
	home, colony := seat(g, 1), g.Realm(1)[0]
	if colony == home {
		colony = g.Realm(1)[1]
	}
	name := colony.Settlement.Name
	g.DrainEvents()
	for range 4 * world.MonthsPerYear {
		home.Settlement.Stock[world.Food], colony.Settlement.Stock[world.Food] = 0, 0
		runGlobe(t, g, world.DaysPerMonth)
	}
	if colony.Settled() || eventCount(colony, "TOWN_FELL") != 1 {
		t.Errorf("%d people hold on in %s", colony.Settlement.People.Total(), name)
	}
	if !home.Settled() {
		t.Error("a god's first town was given up")
	}
	told := 0
	for _, e := range g.Annals.Entries {
		if e.Kind == "TOWN_FELL" && e.Name == name && e.Region == colony.Index+1 {
			told++
		}
	}
	if told != 1 {
		t.Errorf("the world remembers the end of %s %d times", name, told)
	}
}

// TestFramesTellTheStoryOnce rebuilds both histories from what a viewer is sent.
func TestFramesTellTheStoryOnce(t *testing.T) {
	t.Parallel()
	g := newGlobe(t, 2, 4)
	god := g.God(1)
	w := g.Regions[god.Seat]
	rec := NewRecorder(g, god)
	for range 10 * world.MonthsPerYear {
		runGlobe(t, g, world.DaysPerMonth)
		rec.Frame(g, g.DrainEvents())
	}
	var town, all []world.Entry
	lists := 0
	for _, f := range rec.replay.Frames {
		town, all = append(town, f.Annals...), append(all, f.Chronicle...)
		if f.Ruins != nil {
			lists++
		}
	}
	if mustJSON(t, town) != mustJSON(t, w.Annals.Entries) || mustJSON(t, all) != mustJSON(t, g.Annals.Entries) {
		t.Errorf("%d lines sent of %d, and %d of %d", len(town), len(w.Annals.Entries), len(all), len(g.Annals.Entries))
	}
	if lists == 0 || lists > 20 {
		t.Errorf("the ruins were sent %d times", lists)
	}
	for _, r := range viewRuins(g) {
		if !r.Known && (r.Name != "" || r.Race != "") {
			t.Errorf("the viewer is told of what nobody has seen: %+v", r)
		}
	}
}

// TestAWorldBeforeHistoryGetsOne loads a save from before there were animals, ruins
// and annals.
func TestAWorldBeforeHistoryGetsOne(t *testing.T) {
	t.Parallel()
	g := newGlobe(t, 3, 3)
	runGlobe(t, g, 6*world.DaysPerYear)
	path := filepath.Join(t.TempDir(), "old.json")
	g.God(1).Left = &world.Standing{Towns: 1}
	var save map[string]any
	if err := json.Unmarshal([]byte(mustJSON(t, g)), &save); err != nil {
		t.Fatal(err)
	}
	save["rules_version"] = 7
	delete(save, "annals")
	delete(save, "read")
	for _, r := range save["regions"].([]any) {
		region := r.(map[string]any)
		for _, key := range []string{"wild", "ruins", "annals"} {
			delete(region, key)
		}
		s := region["settlement"].(map[string]any)
		delete(s, "peak")
		delete(s, "figures")
		for _, tile := range region["tiles"].([]any) {
			delete(tile.(map[string]any), "u")
		}
	}
	if err := os.WriteFile(path, []byte(mustJSON(t, save)), 0o600); err != nil {
		t.Fatal(err)
	}
	old, err := world.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	for i, w := range old.Regions {
		if w.Wild.Herd == 0 || w.Wild.Pack == 0 || len(w.Ruins) == 0 {
			t.Errorf("region %d has %d animals and %d ruins", i, w.Wild.Herd, len(w.Ruins))
		}
		if w.Settled() && (len(w.Annals.Entries) != 1 || w.Annals.Entries[0].Day != w.Settlement.Founded) {
			t.Errorf("the history of %s begins with %+v", w.Settlement.Name, w.Annals.Entries)
		}
	}
	if god := old.God(1); god.Left.Herds == 0 || god.Left.Herds != old.Standing(god).Herds {
		t.Errorf("the god left %d animals behind and finds %d", god.Left.Herds, old.Standing(god).Herds)
	}
	runGlobe(t, old, 2*world.DaysPerYear)
	for _, w := range old.Regions {
		for _, e := range w.Annals.Entries {
			if e.Kind == "HARVEST" || e.Kind == "MIRACLE" {
				t.Errorf("after eight years %s boasts of its first %s", w.Settlement.Name, e.Kind)
			}
		}
	}
}
