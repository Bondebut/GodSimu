// Command loadtest fills a world with players who never rest, over real
// connections to a real server on this computer, and reports how it copes. It
// keeps nothing: the world lives in a temporary folder.
package main

import (
	"bufio"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"math/rand/v2"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"time"

	"github.com/Bondebut/GodSimu/internal/live"
	"github.com/Bondebut/GodSimu/internal/race"
	"github.com/Bondebut/GodSimu/internal/simulation"
	"github.com/Bondebut/GodSimu/internal/world"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "loadtest:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("loadtest", flag.ContinueOnError)
	players := fs.Int("players", 5, "gods with a player; a continent has room for about 8")
	continents := fs.Int("continents", world.MaxContinents, "the size of the world")
	watchers := fs.Int("watchers", 4, "more connections that wait in the lobby")
	years := fs.Int64("years", 40, "how old the world is when the players come")
	seconds := fs.Int("seconds", 20, "how long they play")
	pace := fs.Int("pace", 30, "world days a second: 1, 5 or 30")
	rest := fs.Duration("rest", 150*time.Millisecond, "how long a player waits between wishes")
	seed := fs.Uint64("seed", 1, "world seed")
	if err := fs.Parse(args); err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "eon-loadtest-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "world.json")
	g, err := prepare(ctx, *seed, *continents, *players, *years)
	if err != nil {
		return err
	}
	if err := g.Save(path); err != nil {
		return err
	}

	in, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	w, err := live.Open(path, "")
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	served := make(chan error, 1)
	go w.Serve(ctx, in)
	go func() { served <- w.Run(ctx) }()

	until := time.Now().Add(time.Duration(*seconds) * time.Second)
	bots := make([]*bot, *players+*watchers)
	var wait sync.WaitGroup
	for i := range bots {
		b := &bot{number: i, playing: i < *players, pace: *pace, rest: *rest, refused: map[string]int{}, regions: len(g.Regions), gods: len(g.Gods)}
		bots[i] = b
		wait.Go(func() { b.err = b.play(in.Addr().String(), until) })
	}
	wait.Wait()
	var memory runtime.MemStats
	runtime.ReadMemStats(&memory)
	cancel()
	in.Close()
	if err := <-served; err != nil {
		return err
	}
	return report(bots, g, *pace, *seconds, memory.Sys)
}

func secret(i int) string { return fmt.Sprintf("loadtest player number %d", i) }

// prepare makes a world in which every player has had a god for some years.
func prepare(ctx context.Context, seed uint64, continents, players int, years int64) (*world.Globe, error) {
	g, err := world.NewWorld(seed, continents)
	if err != nil {
		return nil, err
	}
	for i := range players {
		god, err := g.Enter(world.Avatar{Name: fmt.Sprintf("Bot %d", i+1)}, race.ID(i)%race.Count)
		if err != nil {
			return nil, fmt.Errorf("player %d: %w", i+1, err)
		}
		god.Key = live.Hash(secret(i))
	}
	began := time.Now()
	if err := simulation.New().Run(ctx, g, years*world.TicksPerYear); err != nil {
		return nil, err
	}
	g.DrainEvents()
	if took := time.Since(began); years > 0 {
		fmt.Printf("simulated %d years in %.1f s: %.0f world years a minute\n", years, took.Seconds(), float64(years)/took.Minutes())
	}
	return g, nil
}

// bot is one player. It sends a wish, waits for the answer, and rests a little.
type bot struct {
	number  int
	playing bool
	pace    int
	rest    time.Duration
	regions int
	gods    int

	err           error
	frames, bytes int
	largest       int
	first, last   int64 // day
	waits         []time.Duration
	refused       map[string]int
}

func (b *bot) play(addr string, until time.Time) error {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return err
	}
	defer conn.Close()
	conn.SetDeadline(until.Add(5 * time.Second))
	say := func(w live.Wish) error {
		data, err := json.Marshal(w)
		if err != nil {
			return err
		}
		_, err = conn.Write(append(data, '\n'))
		return err
	}
	if err := say(live.Wish{Do: "join", Version: simulation.ViewerVersion, Key: secret(b.number)}); err != nil {
		return err
	}
	r := rand.New(rand.NewPCG(uint64(b.number), 1))
	lines := bufio.NewScanner(conn)
	lines.Buffer(nil, 8<<20)
	var asked time.Time
	doing := ""
	ask := func(w live.Wish) error {
		doing, asked = w.Do, time.Now()
		return say(w)
	}
	began := false
	for time.Now().Before(until) {
		if !b.playing && began {
			// Someone in the lobby has nothing to hear.
			time.Sleep(time.Until(until))
			return nil
		}
		if !lines.Scan() {
			return fmt.Errorf("let go: %w", cmp.Or(lines.Err(), errors.New("the connection ended")))
		}
		b.bytes += len(lines.Bytes())
		b.largest = max(b.largest, len(lines.Bytes()))
		var reply live.Reply
		if err := json.Unmarshal(lines.Bytes(), &reply); err != nil {
			return err
		}
		if reply.Frame != nil {
			b.frames++
			b.last = reply.Frame.Day
		}
		if !began {
			began = true
			if reply.Frame != nil {
				b.first = b.last
			}
			if b.playing {
				if err := ask(live.Wish{Do: "pace", Pace: live.Pace(b.pace)}); err != nil {
					return err
				}
			}
			continue
		}
		if doing != "" && reply.Do == doing {
			b.waits = append(b.waits, time.Since(asked))
			if reply.Type == "refused" {
				b.refused[reply.Why]++
			}
			doing = ""
		}
		if doing == "" && time.Since(asked) > b.rest {
			if err := ask(b.wish(r)); err != nil {
				return err
			}
		}
	}
	return nil
}

func (b *bot) wish(r *rand.Rand) live.Wish {
	region, god := r.IntN(b.regions), r.IntN(b.gods)+1
	switch r.IntN(10) {
	case 0, 1:
		return live.Wish{Do: "look", Region: region}
	case 2:
		return live.Wish{Do: "cast", Region: region, Power: world.Power(r.IntN(int(world.PowerCount))).String(), Tile: r.IntN(world.MapSize * world.MapSize)}
	case 3:
		return live.Wish{Do: "offer", Faith: 100}
	case 4:
		return live.Wish{Do: "counsel", Region: region, Policy: "food"}
	case 5:
		return live.Wish{Do: "back", Region: region, Bloc: world.Bloc(r.IntN(int(world.BlocCount))).String()}
	case 6:
		return live.Wish{Do: "levy", Region: region, Levy: int64(r.IntN(2))*2 - 1}
	case 7:
		return live.Wish{Do: "propose", God: god, Kind: world.OfferKind(r.IntN(3)).String()}
	case 8:
		return live.Wish{Do: "rouse", Region: region, Target: r.IntN(b.regions)}
	}
	return live.Wish{Do: "declare", God: god, Stance: "neutral"}
}

func report(bots []*bot, g *world.Globe, pace, seconds int, memory uint64) error {
	var waits []time.Duration
	var frames, bytes, largest, playing int
	var days float64
	refused := map[string]int{}
	var failed error
	for _, b := range bots {
		if b.err != nil {
			failed = errors.Join(failed, fmt.Errorf("player %d: %w", b.number+1, b.err))
		}
		if !b.playing {
			continue
		}
		playing++
		waits = append(waits, b.waits...)
		frames += b.frames
		bytes += b.bytes
		largest = max(largest, b.largest)
		days = max(days, float64(b.last-b.first))
		for why, n := range b.refused {
			refused[why] += n
		}
	}
	if len(waits) == 0 {
		return cmp.Or(failed, errors.New("no wish was answered"))
	}
	slices.Sort(waits)
	at := func(share float64) string {
		return waits[int(share*float64(len(waits)-1))].Round(100 * time.Microsecond).String()
	}
	var towns, people int64
	for _, w := range g.Regions {
		if w.Settled() {
			towns++
			people += w.Settlement.People.Total()
		}
	}
	each := float64(playing * seconds)
	fmt.Printf("%d towns with %d people, %d players and %d more connections, %d s\n", towns, people, playing, len(bots)-playing, seconds)
	fmt.Printf("world days a second   %.1f of %d asked for\n", days/float64(seconds), pace)
	fmt.Printf("answers to a wish     %d, half within %s, 95%% within %s, 99%% within %s, worst %s\n", len(waits), at(0.5), at(0.95), at(0.99), at(1))
	fmt.Printf("to each player        %.1f frames and %.0f KB a second, largest message %d KB\n", float64(frames)/each, float64(bytes)/each/1024, largest/1024)
	fmt.Printf("memory                %d MB with the players\n", memory>>20)
	fmt.Printf("refused by the rules  %v\n", refused)
	return failed
}
