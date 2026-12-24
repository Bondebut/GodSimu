package simulation

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Bondebut/GodSimu/internal/diplomacy"
	"github.com/Bondebut/GodSimu/internal/divine"
	"github.com/Bondebut/GodSimu/internal/race"
	"github.com/Bondebut/GodSimu/internal/territory"
	"github.com/Bondebut/GodSimu/internal/trade"
	"github.com/Bondebut/GodSimu/internal/warfare"
	"github.com/Bondebut/GodSimu/internal/world"
)

// newGlobe is a continent with some gods played by nobody.
func newGlobe(t *testing.T, seed uint64, gods int) *world.Globe {
	t.Helper()
	g, err := world.NewGlobe(seed, world.Cols, world.Rows)
	if err != nil {
		t.Fatal(err)
	}
	for range gods {
		if _, err := g.Enter(world.Avatar{}, race.Human); err != nil {
			t.Fatal(err)
		}
	}
	return g
}

func runGlobe(t *testing.T, g *world.Globe, days int64) {
	t.Helper()
	if err := New().Run(t.Context(), g, days*world.TicksPerDay); err != nil {
		t.Fatal(err)
	}
}

func befriend(t *testing.T, g *world.Globe, a, b int, kind world.OfferKind, terms world.Terms) {
	t.Helper()
	if err := diplomacy.Propose(g, a, b, kind, terms); err != nil {
		t.Fatalf("propose %s: %v", kind, err)
	}
	if err := diplomacy.Answer(g, b, g.NextOffer, true); err != nil {
		t.Fatalf("accept %s: %v", kind, err)
	}
}

// TestTradeEasesHunger runs the same worlds with closed and open borders. Luck can
// still go either way in one of them, but hardly in more, and never by and large.
func TestTradeEasesHunger(t *testing.T) {
	t.Parallel()
	const seeds, years = 8, 45
	var days, dead [2][seeds]int64
	t.Run("worlds", func(t *testing.T) {
		for open := range 2 {
			for seed := range seeds {
				t.Run("", func(t *testing.T) {
					t.Parallel()
					g := newGlobe(t, uint64(seed+1), 4)
					for a := 1; open == 1 && a <= 4; a++ {
						for b := a + 1; b <= 4; b++ {
							befriend(t, g, a, b, world.OfferTrade, world.Terms{})
							befriend(t, g, a, b, world.OfferAlliance, world.Terms{})
						}
					}
					for range years * world.DaysPerYear / 5 {
						runGlobe(t, g, 5)
						for _, w := range g.Regions {
							if w.Settlement.Hungry {
								days[open][seed] += 5
							}
						}
					}
					for _, w := range g.Regions {
						dead[open][seed] += w.Settlement.People.Starved
					}
				})
			}
		}
	})
	var hungry, starved [2]int64
	worse := 0
	for seed := range seeds {
		for open := range 2 {
			hungry[open] += days[open][seed]
			starved[open] += dead[open][seed]
		}
		if days[1][seed] > days[0][seed] {
			worse++
		}
	}
	t.Logf("closed borders and allies: %v hungry days, %v dead from want", days, dead)
	if hungry[1]*5 > hungry[0]*4 || starved[1] >= starved[0] || worse > 1 {
		t.Errorf("trade did not ease hunger enough: %v hungry days, %v dead, %d worlds were worse off", hungry, starved, worse)
	}
}

func seat(g *world.Globe, god int) *world.State { return g.Regions[g.God(god).Seat] }

func bless(gods ...*world.God) {
	for _, god := range gods {
		god.Power, god.Faith, god.Knowledge, god.Exhaustion = 100_000*world.One, 100_000*world.One, 1000*world.One, 0
		for p := range god.Unlocked {
			god.Unlocked[p] = true
		}
	}
}

func want(t *testing.T, what string, got, expected error) {
	t.Helper()
	if !errors.Is(got, expected) {
		t.Errorf("%s: got %v, want %v", what, got, expected)
	}
}

func told(g *world.Globe, kind string) (n int) {
	for _, e := range g.Events {
		if e.Type == kind {
			n++
		}
	}
	return n
}

func save(t *testing.T, g *world.Globe) string {
	t.Helper()
	data, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TestWorkersDoNotChangeTheWorld compares one worker with many, and a run without
// a break with one that was saved and loaded half way.
func TestWorkersDoNotChangeTheWorld(t *testing.T) {
	start := func() *world.Globe {
		g := newGlobe(t, 11, 5)
		for _, god := range g.Gods {
			god.Steward = true
		}
		return g
	}
	const days = 20 * world.DaysPerYear
	many := start()
	runGlobe(t, many, days)

	before := runtime.GOMAXPROCS(1)
	one := start()
	runGlobe(t, one, days/2+7)
	runtime.GOMAXPROCS(before)
	path := filepath.Join(t.TempDir(), "world.json")
	if err := one.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := world.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	runGlobe(t, loaded, days-days/2-7)
	if save(t, many) != save(t, loaded) {
		t.Error("the same world came out differently")
	}
	if len(many.Caravans) == 0 && len(many.Ties) == 0 {
		t.Error("the gods never met, so this proves little")
	}
}

func TestWorldFillsUp(t *testing.T) {
	t.Parallel()
	g := newGlobe(t, 3, 0)
	seats := map[int]bool{}
	for {
		god, err := g.Enter(world.Avatar{}, race.Elf)
		if err != nil {
			want(t, "a full world", err, world.WorldFull)
			break
		}
		if seats[god.Seat] {
			t.Fatalf("region %d was given twice", god.Seat)
		}
		seats[god.Seat] = true
	}
	if len(seats) < 6 {
		t.Errorf("only %d gods fit", len(seats))
	}
	runGlobe(t, g, 60)
}

func TestTradeMovesGoodsAndCoins(t *testing.T) {
	t.Parallel()
	g := newGlobe(t, 1, 2)
	runGlobe(t, g, 15*world.DaysPerYear)
	a, b := seat(g, 1), seat(g, 2)
	for _, w := range []*world.State{a, b} {
		for w.Settlement.Has(world.MarketPlace) == 0 {
			runGlobe(t, g, world.DaysPerYear)
		}
	}
	coins := func() (n int64) {
		for _, w := range g.Regions {
			n += w.Settlement.Market.Treasury
			for _, h := range w.Settlement.People.Households {
				n += h.Coins
			}
		}
		return n
	}
	if trade.Open(g, a, b) {
		t.Error("strangers trade without a pact")
	}
	befriend(t, g, 1, 2, world.OfferTrade, world.Terms{})
	if !trade.Open(g, a, b) {
		t.Fatal("partners cannot trade")
	}
	// Plenty in one, want in the other.
	a.Settlement.Stock[world.Food], a.Settlement.Hungry = 500_000*world.One, false
	b.Settlement.Stock[world.Food], b.Settlement.Hungry = 1000*world.One, true
	b.Settlement.Market.Treasury += 5000 * world.One
	b.Settlement.Market.CoinsIn += 5000 * world.One
	a.Settlement.Market.Price[world.Food], b.Settlement.Market.Price[world.Food] = 30, 400
	total, had := coins(), a.Settlement.Stock[world.Food]
	g.Tick = (g.Day()/world.DaysPerMonth*world.DaysPerMonth + trade.TradingDay) * world.TicksPerDay
	trade.Run(g)
	if coins() != total {
		t.Errorf("trade turned %d coins into %d", total, coins())
	}
	var sent int64
	for _, c := range g.Caravans {
		if c.Good == world.Food && c.To == b.Index {
			sent += c.Amount
		}
	}
	if sent == 0 || a.Settlement.Stock[world.Food] != had-sent || a.Settlement.Abroad.Earned == 0 {
		t.Fatalf("%d food on the road", sent/world.One)
	}
	g.Tick += 60 * world.TicksPerDay
	trade.Run(g)
	if got := b.Settlement.Stock[world.Food] - 1000*world.One; got != sent {
		t.Errorf("%d of %d arrived", got, sent)
	}

	// An enemy closes the road, and gives nothing away.
	want(t, "enmity", diplomacy.Declare(g, 1, 2, world.Enemy), nil)
	if trade.Open(g, a, b) {
		t.Error("enemies trade")
	}
}

func TestAlliesShareFood(t *testing.T) {
	t.Parallel()
	for _, kind := range []world.OfferKind{world.OfferTrade, world.OfferAlliance} {
		g := newGlobe(t, 1, 2)
		a, b := seat(g, 1), seat(g, 2)
		for a.Settlement.Has(world.MarketPlace) == 0 || b.Settlement.Has(world.MarketPlace) == 0 {
			runGlobe(t, g, world.DaysPerYear)
		}
		befriend(t, g, 1, 2, kind, world.Terms{})
		a.Settlement.Stock[world.Food], a.Settlement.Hungry = 500_000*world.One, false
		b.Settlement.Stock[world.Food], b.Settlement.Hungry = 0, true
		// Not a coin to pay with.
		m := &b.Settlement.Market
		m.CoinsOut += m.Treasury
		m.Treasury = 0
		for i := range b.Settlement.People.Households {
			m.CoinsOut += b.Settlement.People.Households[i].Coins
			b.Settlement.People.Households[i].Coins = 0
		}
		g.Caravans = nil
		g.Tick = (g.Day()/world.DaysPerMonth*world.DaysPerMonth + trade.TradingDay) * world.TicksPerDay
		trade.Run(g)
		got := false
		for _, c := range g.Caravans {
			got = got || c.Good == world.Food && c.To == b.Index
		}
		if got != (kind == world.OfferAlliance) {
			t.Errorf("after an offer of %s, food was sent to the poor: %v", kind, got)
		}
	}
}

func TestDistantGodsAnswerPrayersAndWinFollowers(t *testing.T) {
	t.Parallel()
	g := newGlobe(t, 1, 2)
	runGlobe(t, g, 3*world.DaysPerYear)
	guest, w := g.God(1), seat(g, 2)
	bless(guest)
	w.Grace.Prayers = []world.Prayer{{Plea: world.PleaFood, Until: w.Day() + 30}}
	trust := g.Tie(1, 2).Trust
	want(t, "rain abroad", divine.Cast(g, guest, w, world.Rain, 0), nil)
	if guest.Answered != 1 || len(w.Grace.Prayers) != 0 {
		t.Error("the prayer was not answered")
	}
	if g.Tie(1, 2).Trust >= trust {
		t.Error("the ruler does not mind a stranger's miracles")
	}
	runGlobe(t, g, 1)
	if w.Grace.Flock(1).People == 0 {
		t.Error("nobody turned to the god who answered")
	}
	if w.Ruler != 2 || w.Grace.Flock(2).Control <= w.Grace.Flock(1).Control {
		t.Error("one miracle took the land")
	}
	want(t, "a decree on another's land", divine.Decree(guest, w, true), divine.NotRuler)
}

// TestLandFollowsWhoIsObeyed gives a colony's people to another god.
func TestLandFollowsWhoIsObeyed(t *testing.T) {
	t.Parallel()
	g := newGlobe(t, 1, 4)
	runGlobe(t, g, 3*world.DaysPerYear)
	for _, god := range g.Gods {
		god.Bold = true
	}
	convert := func(w *world.State, patron int) {
		for i := range w.Settlement.People.Persons {
			p := &w.Settlement.People.Persons[i]
			if p.Patron != 0 {
				p.Patron, p.Devotion = patron, world.One
			}
		}
	}
	home, colony := seat(g, 2), seat(g, 4)
	g.Crown(colony, 3)
	months := func(n int64) {
		for range n * world.DaysPerMonth {
			convert(colony, 2)
			convert(home, 1)
			runGlobe(t, g, 1)
		}
	}
	months(territory.SlipMonths - 6)
	if colony.Ruler != 3 || colony.Grace.Holder != 2 || colony.Grace.Slipping == 0 {
		t.Fatalf("ruled by %d, held by %d, slipping %d months", colony.Ruler, colony.Grace.Holder, colony.Grace.Slipping)
	}
	months(12)
	if colony.Ruler != 2 || colony.God.ID != 2 {
		t.Errorf("the colony is still ruled by %d", colony.Ruler)
	}
	if home.Ruler != 2 {
		t.Error("a god lost the town their story began in")
	}
}

// TestFullTownsLetPeopleGoBeforeHunger is the balance target for a continent that
// has filled up: people look for land elsewhere while there is still food, and
// hunger is left to bad years.
func TestFullTownsLetPeopleGoBeforeHunger(t *testing.T) {
	t.Parallel()
	var seekers, hungry, days [3]int
	t.Run("worlds", func(t *testing.T) {
		for i := range seekers {
			t.Run("", func(t *testing.T) {
				t.Parallel()
				g := newGlobe(t, uint64(i+1), 4)
				runGlobe(t, g, 20*world.DaysPerYear)
				for range 25 * world.DaysPerYear / 5 {
					runGlobe(t, g, 5)
					for _, e := range g.DrainEvents() {
						if e.Type == "LAND_SEEKERS" {
							seekers[i]++
						}
					}
					for _, w := range g.Regions {
						if w.Settlement.People.Total() > 0 {
							days[i]++
							if w.Settlement.Hungry {
								hungry[i]++
							}
						}
					}
				}
			})
		}
	})
	t.Logf("%v of %v samples hungry, %v times families left for land", hungry, days, seekers)
	if seekers[0]+seekers[1]+seekers[2] == 0 {
		t.Error("nobody left a full town for land")
	}
	if h, d := hungry[0]+hungry[1]+hungry[2], days[0]+days[1]+days[2]; h*100 > d*3 {
		t.Errorf("towns were hungry in %d samples of %d", h, d)
	}
}

func TestCrowdedTownsFoundColonies(t *testing.T) {
	t.Parallel()
	g := newGlobe(t, 2, 1)
	for range 45 {
		runGlobe(t, g, world.DaysPerYear)
		if n := told(g, "COLONY"); n > 0 {
			if realm := g.Realm(1); len(realm) < 2 {
				t.Fatalf("%d colonies, %d towns", n, len(realm))
			}
			runGlobe(t, g, 3*world.DaysPerYear)
			// Not every colony makes it, but none goes without a trace.
			if len(g.Realm(1)) < 2 && fallen(g) == 0 {
				t.Error("the colony was gone in three years")
			}
			return
		}
	}
	t.Error("nobody left home in 45 years")
}

func TestWrathNeedsAWarAndRespectsProtection(t *testing.T) {
	t.Parallel()
	g := newGlobe(t, 1, 2)
	runGlobe(t, g, 30)
	a, w := g.God(1), seat(g, 2)
	bless(g.Gods...)
	heart := w.Settlement.Y*w.Width + w.Settlement.X
	strike := func() error {
		a.Exhaustion = 0
		return divine.Cast(g, a, w, world.Wrath, heart)
	}
	want(t, "striking a newcomer", strike(), divine.Newcomer)
	g.God(2).Since = -divine.NewDays
	want(t, "striking in peace", strike(), divine.NotAtWar)
	want(t, "war at once", diplomacy.Declare(g, 1, 2, world.War), diplomacy.TooSoon)
	want(t, "enmity", diplomacy.Declare(g, 1, 2, world.Enemy), nil)
	want(t, "striking an enemy", strike(), divine.NotAtWar)
	runGlobe(t, g, diplomacy.Notice)
	want(t, "war", diplomacy.Declare(g, 1, 2, world.War), nil)

	g.God(2).Away = g.Day() + 1 - divine.AwayDays // left two days ago
	want(t, "striking someone who is away", strike(), divine.Sleeping)
	g.God(2).Away = 0
	bless(g.Gods...)
	want(t, "a shield", divine.Cast(g, g.God(2), w, world.Shield, 0), nil)
	people, houses := w.Settlement.People.Total(), w.Settlement.Houses
	want(t, "striking a shield", strike(), nil)
	if w.Settlement.People.Total() != people || w.Settlement.Houses != houses || w.Grace.ShieldUntil > w.Day() {
		t.Error("the shield did not take the blow")
	}
	want(t, "striking again", strike(), divine.JustSmote)
	runGlobe(t, g, divine.StrikeRest)
	want(t, "striking an open town", strike(), nil)
	if w.Settlement.Houses >= houses {
		t.Error("the blow did nothing")
	}
	// Whoever began the war cannot hide by leaving.
	a.Away = 1
	a.Bold = true
	bless(g.Gods...)
	home := seat(g, 1)
	want(t, "striking back", divine.Cast(g, g.God(2), home, world.Wrath, home.Settlement.Y*home.Width+home.Settlement.X), nil)

	want(t, "leaving a war alone", diplomacy.Declare(g, 1, 2, world.Neutral), diplomacy.AtWar)
	befriend(t, g, 2, 1, world.OfferPeace, world.Terms{})
	if g.Stance(1, 2) != world.Neutral {
		t.Error("peace was not made")
	}
}

func TestContractsBind(t *testing.T) {
	t.Parallel()
	g := newGlobe(t, 1, 4)
	runGlobe(t, g, 30)
	terms := world.Terms{Tribute: 100, Defend: true, Passage: true, Peace: true}
	want(t, "greed", diplomacy.Propose(g, 1, 2, world.OfferProtection, world.Terms{Tribute: diplomacy.MaxTribute + 1}), diplomacy.BadTerms)
	befriend(t, g, 1, 2, world.OfferProtection, terms)
	if c := g.Lord(2); c == nil || c.Suzerain != 1 || c.Terms != terms {
		t.Fatalf("no contract: %+v", c)
	}
	want(t, "a vassal's vassal", diplomacy.Propose(g, 2, 3, world.OfferProtection, terms), diplomacy.Bound)
	want(t, "serving one's vassal", diplomacy.Propose(g, 1, 2, world.OfferService, terms), diplomacy.Bound)
	want(t, "renewing at once", diplomacy.Propose(g, 2, 1, world.OfferService, terms), diplomacy.NotYetRenew)
	want(t, "turning on one's vassal", diplomacy.Declare(g, 1, 2, world.Enemy), diplomacy.Bound)
	if !trade.Welcome(g, 1, 2) {
		t.Error("the contract promised passage")
	}

	// The vassal is attacked and the suzerain does nothing.
	for _, god := range g.Gods {
		god.Since = -divine.NewDays
	}
	want(t, "enmity", diplomacy.Declare(g, 3, 2, world.Enemy), nil)
	runGlobe(t, g, diplomacy.Notice)
	want(t, "war", diplomacy.Declare(g, 3, 2, world.War), nil)
	if told(g, "CALL_FOR_HELP") != 1 {
		t.Error("nobody called for help")
	}
	name := g.God(1).Reputation
	runGlobe(t, g, diplomacy.AnswerCall+1)
	if g.Lord(2) != nil || g.God(1).Reputation >= name || told(g, "CONTRACT_BROKEN") != 1 {
		t.Error("a broken promise had no price")
	}

	// This time the suzerain stands by them.
	befriend(t, g, 2, 4, world.OfferService, terms)
	befriend(t, g, 2, 3, world.OfferPeace, world.Terms{})
	want(t, "enmity", diplomacy.Declare(g, 3, 2, world.Enemy), nil)
	runGlobe(t, g, diplomacy.Notice)
	want(t, "war", diplomacy.Declare(g, 3, 2, world.War), nil)
	want(t, "standing by a vassal", diplomacy.Declare(g, 4, 3, world.Enemy), nil)
	runGlobe(t, g, diplomacy.AnswerCall+1)
	if g.Lord(2) == nil || told(g, "CALL_ANSWERED") != 1 {
		t.Error("the promise was kept and not honoured")
	}

	// Turning to another suzerain, paying to leave, rebelling and running out.
	befriend(t, g, 1, 2, world.OfferProtection, terms)
	if c := g.Lord(2); c.Suzerain != 1 || told(g, "VASSAL_TURNED") != 1 {
		t.Error("the vassal did not change sides")
	}
	g.God(2).Faith = 0
	want(t, "leaving without faith", diplomacy.Release(g, 2, 2, false), divine.NoFaith)
	want(t, "a stranger ending it", diplomacy.Release(g, 3, 2, false), diplomacy.NoContract)
	bless(g.God(2))
	want(t, "leaving", diplomacy.Release(g, 2, 2, false), nil)
	befriend(t, g, 1, 2, world.OfferProtection, terms)
	want(t, "rebelling", diplomacy.Release(g, 2, 2, true), nil)
	if g.Stance(1, 2) != world.Enemy {
		t.Error("a rebel is no enemy")
	}
	befriend(t, g, 1, 4, world.OfferProtection, terms)
	g.Contracts[0].Until = g.Day() + 5
	befriend(t, g, 4, 1, world.OfferService, terms)
	if told(g, "VASSAL_RENEWED") != 1 {
		t.Error("the contract was not renewed")
	}
	g.Contracts[0].Until = g.Day() + 5
	runGlobe(t, g, 6)
	if g.Lord(4) != nil || told(g, "CONTRACT_ENDED") != 1 {
		t.Error("the contract outlived its term")
	}
}

func TestOffersWaitForTheOtherSide(t *testing.T) {
	t.Parallel()
	g := newGlobe(t, 1, 3)
	want(t, "an offer to nobody", diplomacy.Propose(g, 1, 9, world.OfferTrade, world.Terms{}), diplomacy.NoSuchGod)
	want(t, "an offer to oneself", diplomacy.Propose(g, 1, 1, world.OfferTrade, world.Terms{}), diplomacy.NoSuchGod)
	want(t, "an offer", diplomacy.Propose(g, 1, 2, world.OfferTrade, world.Terms{}), nil)
	want(t, "the same offer", diplomacy.Propose(g, 1, 2, world.OfferTrade, world.Terms{}), diplomacy.Pointless)
	want(t, "accepting one's own", diplomacy.Answer(g, 1, 1, true), diplomacy.NoOffer)
	want(t, "accepting another's", diplomacy.Answer(g, 3, 1, true), diplomacy.NoOffer)
	want(t, "taking it back", diplomacy.Answer(g, 1, 1, false), nil)
	want(t, "accepting what is gone", diplomacy.Answer(g, 2, 1, true), diplomacy.NoOffer)
	want(t, "peace without a quarrel", diplomacy.Propose(g, 1, 2, world.OfferPeace, world.Terms{}), diplomacy.Pointless)
	want(t, "an offer", diplomacy.Propose(g, 1, 2, world.OfferTrade, world.Terms{}), nil)
	runGlobe(t, g, diplomacy.OfferDays+1)
	if len(g.Offers) != 0 {
		t.Error("the offer never lapsed")
	}
}

// TestAnythingGodsDoToEachOtherIsSound has gods do what they like at random. The
// engine checks the world as it goes.
func TestAnythingGodsDoToEachOtherIsSound(t *testing.T) {
	t.Parallel()
	for seed := uint64(1); seed <= 3; seed++ {
		t.Run("", func(t *testing.T) {
			t.Parallel()
			g := newGlobe(t, seed, 5)
			for _, god := range g.Gods {
				god.Bold = true
			}
			r := world.NewRand(seed, 99, 0)
			pick := func(n int) int { return int(r.Intn(int64(n))) }
			worked := map[string]int{}
			note := func(what string, err error) {
				if err == nil {
					worked[what]++
				}
			}
			for range 20 * world.DaysPerYear / 3 {
				runGlobe(t, g, 3)
				bless(g.Gods...)
				from, to := 1+pick(5), pick(7) // some of them do not exist
				w := g.Regions[pick(len(g.Regions))]
				switch pick(10) {
				case 8, 9:
					// Whom they march on is left to chance, and so is whether they may.
					for _, home := range g.Regions {
						if home.Settled() && home.Ruler != 0 && pick(4) > 0 {
							note("rouse", warfare.Rouse(g, home.God, home, w))
						} else if home.Ruler != 0 && pick(4) == 0 {
							note("recall", warfare.Recall(g, home.God, home))
						}
					}
				case 0, 1:
					terms := world.Terms{Tribute: int64(pick(400)), Defend: pick(2) == 0, Passage: pick(2) == 0, Peace: pick(2) == 0}
					note("offer", diplomacy.Propose(g, from, to, world.OfferKind(pick(6)), terms))
				case 2, 3:
					if len(g.Offers) > 0 {
						o := g.Offers[pick(len(g.Offers))]
						note("answer", diplomacy.Answer(g, o.To, o.ID, pick(4) > 0))
					}
				case 4:
					stance := world.Stance(pick(7))
					if g.Stance(from, to) == world.Enemy {
						stance = world.War
					}
					note("declare "+world.Stance(min(int(stance), 5)).String(), diplomacy.Declare(g, from, to, stance))
				case 5:
					if len(g.Contracts) > 0 && pick(3) == 0 {
						c := g.Contracts[pick(len(g.Contracts))]
						note("release", diplomacy.Release(g, []int{c.Suzerain, c.Vassal}[pick(2)], c.Vassal, pick(2) == 0))
					}
				default:
					tile := (w.Settlement.Y+pick(9)-4)*w.Width + w.Settlement.X + pick(9) - 4
					note("miracle", divine.Cast(g, g.God(from), w, world.Power(pick(int(world.PowerCount))), tile))
					note("counsel", divine.Counsel(g.God(from), w, world.Policy(pick(int(world.PolicyCount))).String()))
					note("back", divine.Back(g.God(from), w, world.Bloc(pick(int(world.BlocCount))).String()))
					note("levy", divine.Levy(g.God(from), w, int64(pick(3)-1)))
				}
			}
			for _, what := range []string{"offer", "answer", "declare enemy", "declare war", "release", "miracle", "counsel", "back", "levy", "rouse", "recall"} {
				if worked[what] == 0 {
					t.Errorf("%s never worked", what)
				}
			}
			t.Log(worked)
		})
	}
}

func TestFateBringsEventsAndProphetsSeeThem(t *testing.T) {
	t.Parallel()
	seen := map[string]int{}
	g := newGlobe(t, 5, 5)
	for _, god := range g.Gods {
		god.Steward = true
	}
	for range 50 {
		runGlobe(t, g, world.DaysPerYear)
		for _, e := range g.DrainEvents() {
			seen[e.Type]++
		}
	}
	for _, kind := range []string{"FLOOD", "BLIGHT", "RUINS_FOUND", "PROPHECY", "TRADE_PACT"} {
		if seen[kind] == 0 {
			t.Errorf("no %s in 50 years", kind)
		}
	}
	t.Log(seen)
}
