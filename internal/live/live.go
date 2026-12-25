// Package live keeps one world running and lets players act on it, each as one of
// its gods. A player only sends wishes; the world decides what comes of them.
package live

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"slices"
	"time"

	"github.com/Bondebut/GodSimu/internal/aims"
	"github.com/Bondebut/GodSimu/internal/diplomacy"
	"github.com/Bondebut/GodSimu/internal/divine"
	"github.com/Bondebut/GodSimu/internal/race"
	"github.com/Bondebut/GodSimu/internal/simulation"
	"github.com/Bondebut/GodSimu/internal/warfare"
	"github.com/Bondebut/GodSimu/internal/world"
)

// Release names this build to players and in the records it keeps.
const Release = "0.13.0-early-access"

// RealTick is the time a tick takes when the world runs at its own pace: a world
// year in 7.5 days.
const RealTick = 5 * time.Minute

// Pace is how fast the world runs. Paused and Real aside, it is the number of
// world days in a second.
type Pace int

const (
	Paused Pace = 0
	Real   Pace = -1
)

func (p Pace) valid() bool { return p == Paused || p == Real || p == 1 || p == 5 || p == 30 }

const (
	beat      = 50 * time.Millisecond
	frameGap  = 200 * time.Millisecond
	saveEvery = 30 * time.Second
	// shortestKey is the length a player's secret needs to be hard to guess.
	shortestKey = 16
	// mostNews is how many events are kept for each god between two frames, or
	// while its player is away.
	mostNews = 200
)

// Refusals that come from the seat a player has rather than from the rules of the
// world.
const (
	noWorld  divine.Refusal = "no_world"
	noGod    divine.Refusal = "no_god"
	hostOnly divine.Refusal = "host_only"
	hasGod   divine.Refusal = "already_a_god"
)

// Wish is one message from a player.
type Wish struct {
	Do      string       `json:"do"`
	Version int          `json:"version"` // join
	Key     string       `json:"key"`     // join: the secret that proves who plays a god
	Code    string       `json:"code"`    // join: from other computers
	Seed    uint64       `json:"seed"`    // create
	Others  int          `json:"others"`  // create: gods the world plays itself
	Lands   int          `json:"lands"`   // create: continents, one if left out
	Race    string       `json:"race"`    // create, enter
	Avatar  world.Avatar `json:"avatar"`
	Region  int          `json:"region"` // look, cast, counsel, decree, back, levy, inspire, rouse, recall
	Target  int          `json:"target"` // rouse: the region to march to
	Power   string       `json:"power"`  // cast, unlock
	Tile    int          `json:"tile"`
	Faith   int64        `json:"faith"`  // offer
	Policy  string       `json:"policy"` // counsel
	Bloc    string       `json:"bloc"`   // back
	Wonder  string       `json:"wonder"` // inspire
	Levy    int64        `json:"levy"`   // -1 lighter, 1 heavier
	Zealous bool         `json:"zealous"`
	Pace    Pace         `json:"pace"`

	God    int         `json:"god"`    // propose, declare, release: the other side
	Kind   string      `json:"kind"`   // propose
	Terms  world.Terms `json:"terms"`  // propose
	Offer  int64       `json:"offer"`  // answer
	Accept bool        `json:"accept"` // answer
	Stance string      `json:"stance"` // declare
	Rebel  bool        `json:"rebel"`  // release

	Text string `json:"text"` // feedback
}

// Reply is one message to a player.
type Reply struct {
	// Type is empty when there is no world yet, lobby when the player has no god
	// in it, or world, frame, done or refused.
	Type  string            `json:"type"`
	Do    string            `json:"do,omitempty"`
	Why   string            `json:"why,omitempty"`
	Scene *simulation.Scene `json:"scene,omitempty"`
	Frame *simulation.Frame `json:"frame,omitempty"`
	Pace  Pace              `json:"pace"`
	// Host tells a player on the server's own computer, who may make worlds and
	// set their pace.
	Host bool `json:"host"`
	// Names are the gods already here, for the lobby.
	Names []string `json:"names,omitempty"`
	// Since is what has changed while the player was away, on coming back.
	Since   *Absence `json:"since,omitempty"`
	Release string   `json:"release,omitempty"`
}

// Absence compares a god's realm on the day its player left with today.
type Absence struct {
	Days int64          `json:"days"`
	Then world.Standing `json:"then"`
	Now  world.Standing `json:"now"`
}

// shortAway is an absence too brief to report on, in world days.
const shortAway = 2

// World is the running world. Only the goroutine in Run touches it.
type World struct {
	path   string
	code   string
	engine *simulation.Engine
	globe  *world.Globe // nil until a god has been made
	pace   Pace

	players []*player
	news    map[int][]world.Event // by god, not yet shown
	owed    float64               // ticks due but not yet run
	last    time.Time
	unsaved bool
	saved   time.Time

	inbox chan message
	seats chan struct{} // one for each open connection
	door  door
	audit *journal // every wish that would change the world, and what came of it
	notes *journal // what players think of the game
}

type message struct {
	from *player
	wish Wish
	gone bool
}

// Open continues the world saved at path, or waits for a new one to be made.
// Players from other computers have to know the code; without one they are turned
// away.
func Open(path, code string) (*World, error) {
	l := &World{
		path: path, code: code, engine: simulation.New(), pace: Real,
		news: map[int][]world.Event{}, inbox: make(chan message), seats: make(chan struct{}, mostConnections),
		door: door{guests: map[string]*guest{}}, audit: beside(path, "audit"), notes: beside(path, "feedback"),
	}
	globe, err := world.Load(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return nil, err
	default:
		l.globe = globe
		for _, god := range globe.Gods {
			l.depart(god)
		}
	}
	return l, nil
}

// Run keeps the world going until the context ends, then saves it.
func (l *World) Run(ctx context.Context) error {
	ticker := time.NewTicker(beat)
	defer ticker.Stop()
	l.last, l.saved = time.Now(), time.Now()
	for {
		select {
		case <-ctx.Done():
			return l.save()
		case m := <-l.inbox:
			l.receive(m)
		case now := <-ticker.C:
			if err := l.advance(ctx, now); err != nil {
				if ctx.Err() != nil {
					// Stopped between ticks, so the state is whole.
					return l.save()
				}
				// The state is half-updated. The last save is the truth.
				return err
			}
		}
	}
}

// advance runs the ticks that have come due and shows the outcome.
func (l *World) advance(ctx context.Context, now time.Time) error {
	passed := now.Sub(l.last)
	l.last = now
	if l.globe == nil {
		return nil
	}
	switch l.pace {
	case Paused:
		l.owed = 0
	case Real:
		l.owed += float64(passed) / float64(RealTick)
	default:
		// After a stall, carry on from here rather than race to catch up.
		l.owed += min(passed, time.Second).Seconds() * float64(l.pace) * world.TicksPerDay
	}
	if ticks := int64(l.owed); ticks > 0 {
		l.owed -= float64(ticks)
		if err := l.engine.Run(ctx, l.globe, ticks); err != nil {
			return err
		}
		l.unsaved = true
		l.collect()
		for _, p := range l.players {
			if p.god != nil && now.Sub(p.shown) >= frameGap && p.idle() {
				l.show(p)
			}
		}
	}
	if l.unsaved && now.Sub(l.saved) >= saveEvery {
		if err := l.save(); err != nil {
			log.Print("save: ", err) // the disk may recover; try again next time
			l.saved = now
		}
	}
	return nil
}

// collect sorts the latest events into what each god gets to hear.
func (l *World) collect() {
	for _, e := range l.globe.DrainEvents() {
		for _, god := range l.globe.Gods {
			if !god.Steward && l.hears(god, &e) {
				l.news[god.ID] = append(l.news[god.ID], e)
			}
		}
	}
	for id, news := range l.news {
		if n := len(news) - mostNews; n > 0 {
			l.news[id] = append([]world.Event(nil), news[n:]...)
		}
	}
}

// hears reports whether news reaches a god: what happens on their own land or where
// they are looking, and what the whole world talks about. Offers stay between the
// two they concern.
func (l *World) hears(god *world.God, e *world.Event) bool {
	switch e.Type {
	case "OFFER", "OFFER_DECLINED":
		return slices.Contains(e.Gods, god.ID)
	case "LAND_CHANGED_HANDS", "UPRISING", "VISION", "TOWN_FELL", "TOWN_TAKEN":
		return true
	case "SIEGE_BEGAN", "SIEGE_LIFTED", "TOWN_FREED", "BATTLE", "MIRACLE":
		// Whoever has soldiers there hears of it too.
		if e.Payload["by"] == int64(god.ID) || e.Payload["god"] == int64(god.ID) {
			return true
		}
	case "ARMY_LEFT":
		if l.globe.Regions[e.Payload["to"]].Ruler == god.ID {
			return true // it is coming to them
		}
	case "DEED":
		return e.Payload["god"] == int64(god.ID)
	}
	if e.Region < 0 || l.globe.Regions[e.Region].Ruler == god.ID {
		return true
	}
	return slices.ContainsFunc(l.players, func(p *player) bool { return p.god == god && p.region == e.Region })
}

// show sends a frame of what the player is looking at.
func (l *World) show(p *player) {
	frame := p.lens.Frame(l.globe, p.god, p.region, l.news[p.god.ID])
	delete(l.news, p.god.ID)
	p.shown = time.Now()
	p.send(Reply{Type: "frame", Frame: &frame, Pace: l.pace, Host: p.host})
}

func (l *World) save() error {
	if l.globe == nil || !l.unsaved {
		return nil
	}
	if err := l.globe.Save(l.path); err != nil {
		return err
	}
	l.unsaved, l.saved = false, time.Now()
	return nil
}

func (l *World) receive(m message) {
	p := m.from
	if m.gone {
		l.leave(p)
		return
	}
	if m.wish.Do == "join" {
		l.join(p, m.wish)
		return
	}
	if !slices.Contains(l.players, p) {
		p.close() // someone else has taken the seat
		return
	}
	err := l.grant(p, m.wish)
	l.record(p, m.wish, err)
	if err != nil {
		p.send(Reply{Type: "refused", Do: m.wish.Do, Why: err.Error(), Pace: l.pace, Host: p.host})
		return
	}
	p.send(Reply{Type: "done", Do: m.wish.Do, Pace: l.pace, Host: p.host})
	if l.globe != nil {
		l.collect()
	}
	switch m.wish.Do {
	case "create":
		for _, other := range l.players {
			other.god = nil
			l.introduce(other)
		}
	case "enter", "look":
		l.introduce(p)
	case "feedback":
	default:
		// The answer to a wish is worth waiting for, so it does not depend on idle,
		// and the others learn of it at once even in a world that stands still.
		for _, other := range l.players {
			if other.god != nil && (other == p || other.idle()) {
				l.show(other)
			}
		}
	}
}

// join gives a player their seat. Whoever had it before, from another window or a
// connection that has died unnoticed, has to go.
func (l *World) join(p *player, wish Wish) {
	turnAway := func(why string) {
		p.send(Reply{Type: "refused", Do: "join", Why: why})
		p.finish()
	}
	switch {
	case wish.Version != simulation.ViewerVersion:
		turnAway("version")
		return
	case len(wish.Key) < shortestKey:
		turnAway("bad_key")
		return
	}
	key := Hash(wish.Key)
	for _, other := range slices.Clone(l.players) {
		if other != p && other.key == key {
			// Told why, the other window does not fight for the seat.
			other.send(Reply{Type: "refused", Do: "join", Why: "seat_taken"})
			other.finish()
			l.leave(other)
		}
	}
	p.key = key
	if !slices.Contains(l.players, p) {
		l.players = append(l.players, p)
	}
	l.introduce(p)
	l.record(p, wish, nil)
}

// Hash is what the world keeps of a player's secret.
func Hash(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

// introduce shows a player where they are: their god's world, or the door to it.
func (l *World) introduce(p *player) {
	p.lens = nil
	if l.globe == nil {
		p.send(Reply{Type: "empty", Pace: l.pace, Host: p.host, Release: Release})
		return
	}
	var since *Absence
	if p.god == nil {
		p.god = l.find(p)
		if p.god != nil {
			p.region = p.god.Seat
			if days := l.globe.Day() + 1 - p.god.Away; p.god.Away > 0 && p.god.Left != nil && days >= shortAway {
				since = &Absence{Days: days, Then: *p.god.Left, Now: l.globe.Standing(p.god)}
			}
			p.god.Away, p.god.Left = 0, nil
			l.unsaved = true
		}
	}
	if p.god == nil {
		reply := Reply{Type: "lobby", Pace: l.pace, Host: p.host, Release: Release}
		for _, god := range l.globe.Gods {
			reply.Names = append(reply.Names, god.Avatar.Name)
		}
		p.send(reply)
		return
	}
	l.collect()
	p.lens = simulation.NewLens(l.globe.Regions[p.region])
	scene, frame := simulation.NewScene(l.globe, p.god, p.region), p.lens.Frame(l.globe, p.god, p.region, l.news[p.god.ID])
	delete(l.news, p.god.ID)
	p.shown = time.Now()
	p.send(Reply{Type: "world", Scene: &scene, Frame: &frame, Pace: l.pace, Host: p.host, Since: since, Release: Release})
}

// find looks for the god a player's key belongs to. A world made by the simulation
// command has a god nobody has claimed, who goes to the host.
func (l *World) find(p *player) *world.God {
	for _, god := range l.globe.Gods {
		if god.Key == p.key {
			return god
		}
	}
	for _, god := range l.globe.Gods {
		if p.host && god.Key == "" && !god.Steward {
			god.Key = p.key
			return god
		}
	}
	return nil
}

// leave slows the world to its own pace when nobody is left who could, so that a
// player who closes the game does not come back to a world centuries older.
func (l *World) leave(p *player) {
	i := slices.Index(l.players, p)
	if i < 0 {
		return
	}
	l.players = slices.Delete(l.players, i, i+1)
	if p.god != nil {
		l.depart(p.god)
	}
	hosted := slices.ContainsFunc(l.players, func(p *player) bool { return p.host })
	if !hosted && (l.pace != Paused || len(l.players) > 0) {
		l.pace = Real
	}
	if err := l.save(); err != nil {
		log.Print("save: ", err)
	}
}

// depart notes the day a player left their god alone.
func (l *World) depart(god *world.God) {
	if !god.Steward && god.Away == 0 {
		left := l.globe.Standing(god)
		god.Away, god.Left = l.globe.Day()+1, &left
		l.unsaved = true
	}
}

func (l *World) grant(p *player, wish Wish) error {
	switch wish.Do {
	case "create", "pace":
		if !p.host {
			return hostOnly
		}
	}
	if wish.Do == "create" {
		return l.create(p, wish)
	}
	if wish.Do == "feedback" {
		return l.hear(p, wish.Text)
	}
	if l.globe == nil {
		return noWorld
	}
	if wish.Do == "pace" {
		if !wish.Pace.valid() {
			return divine.Unknown
		}
		l.pace, l.owed = wish.Pace, 0
		return nil
	}
	if wish.Do == "enter" {
		return l.enter(p, wish)
	}
	if p.god == nil {
		return noGod
	}
	err := l.wish(p, wish)
	if err == nil && wish.Do != "look" {
		l.unsaved = true
	}
	return err
}

func (l *World) wish(p *player, wish Wish) error {
	g, god := l.globe, p.god
	switch wish.Do {
	case "look", "cast", "counsel", "decree", "back", "levy", "inspire", "rouse", "recall":
		if wish.Region < 0 || wish.Region >= len(g.Regions) {
			return divine.Unknown
		}
		w := g.Regions[wish.Region]
		switch wish.Do {
		case "look":
			p.region = wish.Region
			return nil
		case "counsel":
			return divine.Counsel(god, w, wish.Policy)
		case "decree":
			return divine.Decree(god, w, wish.Zealous)
		case "back":
			return divine.Back(god, w, wish.Bloc)
		case "levy":
			return divine.Levy(god, w, wish.Levy)
		case "inspire":
			return aims.Inspire(g, god, w, wish.Wonder)
		case "rouse":
			if wish.Target < 0 || wish.Target >= len(g.Regions) {
				return divine.Unknown
			}
			return warfare.Rouse(g, god, w, g.Regions[wish.Target])
		case "recall":
			return warfare.Recall(g, god, w)
		}
		power, err := divine.ParsePower(wish.Power)
		if err != nil {
			return err
		}
		return divine.Cast(g, god, w, power, wish.Tile)
	case "unlock":
		power, err := divine.ParsePower(wish.Power)
		if err != nil {
			return err
		}
		return divine.Unlock(g, god, power)
	case "offer":
		return divine.Offer(god, wish.Faith)
	case "propose":
		for kind := range world.OfferCount {
			if kind.String() == wish.Kind {
				return diplomacy.Propose(g, god.ID, wish.God, kind, wish.Terms)
			}
		}
	case "answer":
		return diplomacy.Answer(g, god.ID, wish.Offer, wish.Accept)
	case "declare":
		for stance := range world.StanceCount {
			if stance.String() == wish.Stance {
				return diplomacy.Declare(g, god.ID, wish.God, stance)
			}
		}
	case "release":
		c := g.Bond(god.ID, wish.God)
		if c == nil {
			return diplomacy.NoContract
		}
		return diplomacy.Release(g, god.ID, c.Vassal, wish.Rebel)
	}
	return divine.Unknown
}

// enter brings a player's new god into the world, or gives one whose people are
// all gone another beginning.
func (l *World) enter(p *player, wish Wish) error {
	people, err := race.Parse(wish.Race)
	if err != nil {
		return err
	}
	if p.god != nil {
		if len(l.globe.Realm(p.god.ID)) > 0 {
			return hasGod
		}
		err = l.globe.Again(p.god, people)
	} else {
		p.god, err = l.globe.Enter(wish.Avatar, people)
	}
	if err != nil {
		return err
	}
	p.god.Key, p.region, l.unsaved = p.key, p.god.Seat, true
	return nil
}

// create begins a new world. An older one is kept beside it under the name .old.
func (l *World) create(p *player, wish Wish) error {
	people, err := race.Parse(wish.Race)
	if err != nil {
		return err
	}
	if wish.Others < 0 || wish.Others > world.MaxStewards {
		return divine.Unknown
	}
	globe, err := world.NewWorld(wish.Seed, cmp.Or(wish.Lands, 1))
	if err != nil {
		return divine.Unknown
	}
	god, err := globe.Enter(wish.Avatar, people)
	if err != nil {
		return err
	}
	god.Key = p.key
	for range wish.Others {
		if _, err := globe.Host(); err != nil {
			return err
		}
	}
	if l.globe != nil {
		if err := l.save(); err != nil {
			return fmt.Errorf("keep the old world: %w", err)
		}
		if err := os.Rename(l.path, l.path+".old"); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("keep the old world: %w", err)
		}
	}
	l.globe, l.news, l.owed, l.pace, l.unsaved = globe, map[int][]world.Event{}, 0, 1, true
	if err := l.save(); err != nil {
		log.Print("save: ", err) // the new world is running; saving is tried again later
	}
	return nil
}

func encode(r Reply) ([]byte, error) {
	data, err := json.Marshal(r)
	return append(data, '\n'), err
}
