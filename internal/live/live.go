// Package live keeps one world running and lets one player act on it as its god.
// The player only sends wishes; the world decides what comes of them.
package live

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"time"

	"github.com/Bondebut/GodSimu/internal/divine"
	"github.com/Bondebut/GodSimu/internal/race"
	"github.com/Bondebut/GodSimu/internal/simulation"
	"github.com/Bondebut/GodSimu/internal/world"
)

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
	frameGap  = 100 * time.Millisecond
	saveEvery = 30 * time.Second
)

// Wish is one message from the player.
type Wish struct {
	Do      string       `json:"do"`
	Version int          `json:"version"` // join
	Seed    uint64       `json:"seed"`    // create
	Race    string       `json:"race"`
	Avatar  world.Avatar `json:"avatar"`
	Power   string       `json:"power"` // cast, unlock
	Tile    int          `json:"tile"`
	Faith   int64        `json:"faith"`  // offer
	Policy  string       `json:"policy"` // counsel
	Zealous bool         `json:"zealous"`
	Pace    Pace         `json:"pace"`
}

// Reply is one message to the player.
type Reply struct {
	Type  string            `json:"type"` // empty, world, frame, done or refused
	Do    string            `json:"do,omitempty"`
	Why   string            `json:"why,omitempty"`
	Scene *simulation.Scene `json:"scene,omitempty"`
	Frame *simulation.Frame `json:"frame,omitempty"`
	Pace  Pace              `json:"pace"`
}

// World is the running world. Only the goroutine in Run touches it.
type World struct {
	path   string
	engine *simulation.Engine
	state  *world.State // nil until a god has been made
	pace   Pace

	player  *player
	lens    *simulation.Lens
	events  []world.Event
	shown   time.Time
	owed    float64 // ticks due but not yet run
	last    time.Time
	unsaved bool
	saved   time.Time

	inbox chan message
}

type message struct {
	from *player
	wish Wish
	gone bool
}

// Open continues the world saved at path, or waits for a new one to be made.
func Open(path string) (*World, error) {
	l := &World{path: path, engine: simulation.New(), pace: Real, inbox: make(chan message)}
	state, err := world.Load(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return nil, err
	default:
		l.state = state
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
	if l.state == nil {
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
		if err := l.engine.Run(ctx, l.state, ticks); err != nil {
			return err
		}
		l.unsaved = true
		l.collect()
		if now.Sub(l.shown) >= frameGap {
			l.show(now)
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

// collect keeps the latest events for the player. With nobody watching only the
// newest matter.
func (l *World) collect() {
	const most = 200
	l.events = append(l.events, l.state.DrainEvents()...)
	if n := len(l.events) - most; n > 0 {
		l.events = append([]world.Event(nil), l.events[n:]...)
	}
}

// show sends a frame unless the player is still busy with earlier ones.
func (l *World) show(now time.Time) {
	if l.player == nil || l.lens == nil || !l.player.idle() {
		return
	}
	frame := l.lens.Frame(l.state, l.events)
	l.events, l.shown = nil, now
	l.player.send(Reply{Type: "frame", Frame: &frame, Pace: l.pace})
}

func (l *World) save() error {
	if l.state == nil || !l.unsaved {
		return nil
	}
	if err := l.state.Save(l.path); err != nil {
		return err
	}
	l.unsaved, l.saved = false, time.Now()
	return nil
}

func (l *World) receive(m message) {
	if m.gone {
		if m.from == l.player {
			l.leave()
		}
		return
	}
	if m.wish.Do == "join" {
		l.join(m.from, m.wish.Version)
		return
	}
	if m.from != l.player {
		m.from.close() // someone else has taken the seat
		return
	}
	if err := l.grant(m.wish); err != nil {
		m.from.send(Reply{Type: "refused", Do: m.wish.Do, Why: err.Error(), Pace: l.pace})
		return
	}
	m.from.send(Reply{Type: "done", Do: m.wish.Do, Pace: l.pace})
	if m.wish.Do == "create" {
		l.introduce()
		return
	}
	l.collect()
	// The answer to a wish is worth waiting for, so it does not depend on idle.
	frame := l.lens.Frame(l.state, l.events)
	l.events, l.shown = nil, time.Now()
	m.from.send(Reply{Type: "frame", Frame: &frame, Pace: l.pace})
}

func (l *World) join(p *player, version int) {
	if version != simulation.ViewerVersion {
		p.send(Reply{Type: "refused", Do: "join", Why: "version"})
		p.finish()
		return
	}
	if l.player != nil && l.player != p {
		l.player.close()
	}
	l.player = p
	l.introduce()
}

// introduce shows the whole world to a player who has just come in.
func (l *World) introduce() {
	l.lens = nil
	if l.state == nil {
		l.player.send(Reply{Type: "empty"})
		return
	}
	l.lens = simulation.NewLens(l.state)
	l.collect()
	scene, frame := simulation.NewScene(l.state), l.lens.Frame(l.state, l.events)
	l.events, l.shown = nil, time.Now()
	l.player.send(Reply{Type: "world", Scene: &scene, Frame: &frame, Pace: l.pace})
}

// leave slows the world to its own pace when nobody watches, so that a player
// who closes the game does not come back to a world centuries older.
func (l *World) leave() {
	l.player, l.lens = nil, nil
	if l.pace != Paused {
		l.pace = Real
	}
	if err := l.save(); err != nil {
		log.Print("save: ", err)
	}
}

func (l *World) grant(wish Wish) error {
	if wish.Do == "create" {
		return l.create(wish)
	}
	if l.state == nil {
		return errors.New("no_world")
	}
	if wish.Do == "pace" {
		if !wish.Pace.valid() {
			return divine.Unknown
		}
		l.pace, l.owed = wish.Pace, 0
		return nil
	}
	err := l.wish(wish)
	if err == nil {
		l.unsaved = true
	}
	return err
}

func (l *World) wish(wish Wish) error {
	switch wish.Do {
	case "cast", "unlock":
		p, err := divine.ParsePower(wish.Power)
		if err != nil {
			return err
		}
		if wish.Do == "unlock" {
			return divine.Unlock(l.state, p)
		}
		return divine.Cast(l.state, p, wish.Tile)
	case "offer":
		return divine.Offer(l.state, wish.Faith)
	case "counsel":
		return divine.Counsel(l.state, wish.Policy)
	case "decree":
		return divine.Decree(l.state, wish.Zealous)
	}
	return divine.Unknown
}

// create begins a new world. An older one is kept beside it under the name .old.
func (l *World) create(wish Wish) error {
	id, err := race.Parse(wish.Race)
	if err != nil {
		return err
	}
	state, err := world.New(wish.Seed, id, wish.Avatar)
	if err != nil {
		return err
	}
	if l.state != nil {
		if err := l.save(); err != nil {
			return fmt.Errorf("keep the old world: %w", err)
		}
		if err := os.Rename(l.path, l.path+".old"); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("keep the old world: %w", err)
		}
	}
	l.state, l.events, l.owed, l.pace, l.unsaved = state, nil, 0, 1, true
	if err := l.save(); err != nil {
		log.Print("save: ", err) // the new world is running; saving is tried again later
	}
	return nil
}

func encode(r Reply) ([]byte, error) {
	data, err := json.Marshal(r)
	return append(data, '\n'), err
}
