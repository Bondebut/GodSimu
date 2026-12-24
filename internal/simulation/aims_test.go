package simulation

import (
	"path/filepath"
	"testing"

	"github.com/Bondebut/GodSimu/internal/aims"
	"github.com/Bondebut/GodSimu/internal/divine"
	"github.com/Bondebut/GodSimu/internal/economy"
	"github.com/Bondebut/GodSimu/internal/world"
)

// ready gives a town all it takes to begin a wonder, and a god it listens to.
func ready(t *testing.T, g *world.Globe, w *world.State, kind world.BuildingKind) {
	t.Helper()
	s := &w.Settlement
	bless(w.God)
	w.Grace.Authority = world.One
	s.Lore.Known[economy.Calls[kind]-1] = true
	raise := func(k world.BuildingKind) {
		if s.Has(k) > 0 {
			return
		}
		for i := range w.Tiles {
			t := &w.Tiles[i]
			if t.Biome == world.Grassland && !t.Built() && !t.Field && !t.Sacred {
				t.Building = k
				s.Buildings = append(s.Buildings, world.Building{Kind: k, Tile: i, Condition: world.One})
				return
			}
		}
		t.Fatalf("no room for %s", k)
	}
	for _, k := range []world.BuildingKind{world.Quarry, world.Sawmill, world.Smelter, economy.GroundFor(kind).Near} {
		raise(k)
	}
	r := world.NewRand(w.Seed, world.StreamPeople, g.Tick+99)
	for s.People.Total() < economy.Blueprints[kind].People {
		w.Settle(r, 25, 25, nil)
	}
	for good, n := range economy.Blueprints[kind].Cost {
		s.Stock[good] += n
	}
	s.Stock[world.Food] += s.DailyNeed() * world.DaysPerYear
}

func nearly(w *world.State) {
	p := &w.Settlement.Project
	p.Work = economy.Blueprints[p.Kind].Work - 1
}

func TestOnlyOneOfEachWonder(t *testing.T) {
	t.Parallel()
	g := newGlobe(t, 1, 2)
	runGlobe(t, g, 3*world.DaysPerYear)
	a, b := seat(g, 1), seat(g, 2)
	const kind = world.GreatLibrary
	want(t, "an unready town", aims.Inspire(g, g.God(1), a, kind.String()), aims.NotReady)
	ready(t, g, a, kind)
	ready(t, g, b, kind)
	want(t, "another god's town", aims.Inspire(g, g.God(1), b, kind.String()), divine.NotRuler)
	want(t, "something that is no wonder", aims.Inspire(g, g.God(1), a, "granary"), divine.Unknown)
	before := g.God(1).Faith
	want(t, "a wonder", aims.Inspire(g, g.God(1), a, kind.String()), nil)
	want(t, "the same again", aims.Inspire(g, g.God(1), a, kind.String()), aims.Same)
	want(t, "the rival", aims.Inspire(g, g.God(2), b, kind.String()), nil)
	if spent := before - g.God(1).Faith; spent != aims.VisionFaith*world.One {
		t.Errorf("a vision cost %d", spent)
	}
	for _, w := range []*world.State{a, b} {
		for range world.DaysPerYear {
			if p := w.Settlement.Project; p.Started && p.Kind == kind {
				break
			}
			runGlobe(t, g, 1)
		}
		if !w.Settlement.Project.Started || w.Settlement.Project.Kind != kind {
			t.Fatalf("nobody began: %+v", w.Settlement.Project)
		}
	}
	want(t, "changing one's mind", aims.Inspire(g, g.God(1), a, "cathedral"), aims.Begun)
	g.DrainEvents()
	nearly(a)
	site, stone := b.Settlement.Project.Tile, b.Settlement.Stock[world.Stone]
	runGlobe(t, g, 2)
	if at := g.Stands(kind); at.Day == 0 || at.Region != a.Index || at.God != 1 {
		t.Fatalf("the wonder is not in the books: %+v", at)
	}
	if b.Settlement.Project.Kind == kind || b.Tiles[site].Building == kind || b.Grace.Vision.Kind != 0 {
		t.Error("the slower town goes on building")
	}
	if b.Settlement.Stock[world.Stone] <= stone {
		t.Error("nothing was saved of the materials")
	}
	want(t, "one that stands", aims.Inspire(g, g.God(2), b, kind.String()), aims.Taken)
	if g.God(1).Deeds[world.FirstWonder] == 0 || g.God(2).Deeds[world.FirstWonder] != 0 {
		t.Error("the deed went to the wrong god")
	}

	// Once it has fallen, the place is free again.
	s := &a.Settlement
	for i := range s.Buildings {
		if s.Buildings[i].Kind == kind {
			a.Tiles[s.Buildings[i].Tile].Building = world.NoBuilding
			s.Buildings = append(s.Buildings[:i], s.Buildings[i+1:]...)
			break
		}
	}
	runGlobe(t, g, 1)
	if g.Stands(kind).Day != 0 {
		t.Error("a wonder that has fallen still counts")
	}
}

func TestADreamFades(t *testing.T) {
	t.Parallel()
	g := newGlobe(t, 2, 1)
	runGlobe(t, g, 2*world.DaysPerYear)
	w := seat(g, 1)
	ready(t, g, w, world.SkyGarden)
	want(t, "a wonder", aims.Inspire(g, g.God(1), w, "sky_garden"), nil)
	w.Settlement.Stock[world.Stone] = 0
	w.Grace.Vision.Until = g.Day() + 1
	runGlobe(t, g, 3)
	if w.Grace.Vision.Kind != 0 || w.Settlement.Project.Kind.Wonder() {
		t.Errorf("still dreaming: %+v, %+v", w.Grace.Vision, w.Settlement.Project)
	}
}

func TestRestoringAWonderOnlyHelps(t *testing.T) {
	t.Parallel()
	g := newGlobe(t, 1, 1)
	runGlobe(t, g, 2*world.DaysPerYear)
	w := seat(g, 1)
	ready(t, g, w, world.Cathedral)
	want(t, "a wonder", aims.Inspire(g, g.God(1), w, "cathedral"), nil)
	for !w.Settlement.Project.Started || w.Settlement.Project.Kind != world.Cathedral {
		runGlobe(t, g, 1)
	}
	bless(w.God)
	before := w.Settlement.Project.Work
	want(t, "restore", divine.Cast(g, w.God, w, world.Restore, 0), nil)
	if p := w.Settlement.Project; !p.Started || p.Work != before+economy.Blueprints[world.Cathedral].Work/divine.RestoredWonder {
		t.Errorf("a miracle took the work from %d to %+v", before, p)
	}
}

func TestDeedsAreRewardedOnce(t *testing.T) {
	t.Parallel()
	g := newGlobe(t, 1, 2)
	runGlobe(t, g, 5)
	god := g.God(1)
	if err := divine.Cast(g, god, seat(g, 1), world.Hearth, 0); err != nil {
		t.Fatal(err)
	}
	g.DrainEvents()
	faith := god.Faith
	aims.Run(g)
	if gained := god.Faith - faith; gained != aims.Rewards[world.FirstMiracle]*world.One {
		t.Errorf("a first miracle was worth %d", gained)
	}
	aims.Run(g)
	deeds := 0
	for _, e := range g.DrainEvents() {
		if e.Type == "DEED" {
			deeds++
		}
	}
	if deeds != 1 || god.Deeds[world.FirstMiracle] != g.Day()+1 {
		t.Errorf("%d deeds told, done on day %d", deeds, god.Deeds[world.FirstMiracle])
	}
}

func TestFeatsBelongToEveryone(t *testing.T) {
	t.Parallel()
	g := newGlobe(t, 1, 3)
	for a := range world.ArtCount {
		seat(g, 1+int(a)%2).Settlement.Lore.Known[a] = true
	}
	aims.Run(g)
	if done := g.Feats[world.Learned]; done.Day == 0 || done.Led != 1 {
		t.Fatalf("every art is known, but: %+v", done)
	}
	if a, c := g.God(1).Faith, g.God(3).Faith; c < aims.FeatFaith*world.One || a < 2*aims.FeatFaith*world.One {
		t.Errorf("rewards of %d and %d", a, c)
	}
	if told(g, "FEAT") != 1 {
		t.Error("nobody was told")
	}
}

// TestAnOldWorldIsNotShoweredWithGifts loads a world from before there were deeds.
func TestAnOldWorldIsNotShoweredWithGifts(t *testing.T) {
	t.Parallel()
	g := newGlobe(t, 1, 2)
	runGlobe(t, g, 6*world.DaysPerYear)
	for _, god := range g.Gods {
		god.Deeds = [world.DeedCount]int64{}
	}
	g.Rules = 6
	path := filepath.Join(t.TempDir(), "old.json")
	if err := g.Save(path); err != nil {
		t.Fatal(err)
	}
	old, err := world.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	faith := old.God(1).Faith
	aims.Run(old)
	if old.God(1).Faith != faith || len(old.DrainEvents()) > 0 {
		t.Error("old deeds were rewarded")
	}
	if old.God(1).Deeds[world.FirstVillage] == 0 || old.Unread {
		t.Error("old deeds were not noted")
	}
}
