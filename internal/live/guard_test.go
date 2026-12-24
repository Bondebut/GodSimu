package live

import (
	"context"
	"encoding/json"
	"io"
	"math/rand/v2"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Bondebut/GodSimu/internal/world"
)

func TestAFloodOfWishesIsRefused(t *testing.T) {
	addr, stop := start(t, filepath.Join(t.TempDir(), "world.json"))
	defer stop()
	calm, wild := dial(t, addr), dial(t, addr)
	calm.say(join("mira"))
	calm.until("empty")
	calm.say(Wish{Do: "create", Seed: 1, Race: "human"})
	calm.until("world")
	wild.say(join("toma"))
	wild.until("lobby")
	flood := func(n int) {
		go wild.conn.Write([]byte(strings.Repeat(`{"do":"offer"}`+"\n", n)))
	}
	flood(wishBurst + 10)
	for refused := false; !refused; {
		if !wild.lines.Scan() {
			t.Fatal("let go before being told to slow down")
		}
		refused = strings.Contains(wild.lines.Text(), tooFast)
	}
	flood(wishBurst + patience + 50)
	for wild.lines.Scan() {
		// Ends when the server lets go, or the reader's deadline fails the test.
	}
	// The other player notices nothing.
	calm.say(Wish{Do: "counsel", Policy: "food"})
	asked := time.Now()
	for {
		var r Reply
		if !calm.lines.Scan() {
			t.Fatal("the calm player was let go")
		}
		json.Unmarshal(calm.lines.Bytes(), &r)
		if r.Do == "counsel" {
			break
		}
	}
	if waited := time.Since(asked); waited > time.Second {
		t.Errorf("the answer took %v", waited)
	}
}

func TestTheDoor(t *testing.T) {
	d := door{guests: map[string]*guest{}}
	now := time.Now()
	for range mostFromOne {
		if !d.open("a", now) {
			t.Fatal("turned away too early")
		}
	}
	if d.open("a", now) {
		t.Error("one computer took more than its share")
	}
	if !d.open("b", now) {
		t.Error("another computer paid for it")
	}
	d.shut("a")
	for range mostWrong {
		d.wrong("a", now)
	}
	if d.open("a", now.Add(lockout-time.Second)) {
		t.Error("guessing went on")
	}
	if !d.open("a", now.Add(lockout)) {
		t.Error("the lockout never ends")
	}
	for range mostFromOne {
		d.shut("a")
	}
	d.shut("b")
	d.open("c", now.Add(3*lockout))
	if len(d.guests) != 1 {
		t.Errorf("%d computers remembered", len(d.guests))
	}
}

func TestWishesAreRecordedWithoutSecrets(t *testing.T) {
	path := filepath.Join(t.TempDir(), "world.json")
	addr, stop := start(t, path)
	c := dial(t, addr)
	greeting := join("mira")
	greeting.Code = "a code to keep"
	c.say(greeting)
	c.until("empty")
	c.say(Wish{Do: "create", Seed: 1, Race: "human"})
	home := c.until("world").Scene.Region
	c.say(Wish{Do: "cast", Region: home, Power: "wrath"})
	c.until("refused")
	c.say(Wish{Do: "feedback", Text: "  ฝนตกช้าไป\nมาก "})
	c.until("done")
	c.say(Wish{Do: "feedback", Text: strings.Repeat("ก", longestNote+1)})
	c.until("refused")
	stop()

	data, err := os.ReadFile(filepath.Join(filepath.Dir(path), "world-audit.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	var got []entry
	for line := range strings.Lines(string(data)) {
		var e entry
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			t.Fatal(err)
		}
		got = append(got, e)
	}
	if len(got) != 5 || got[1].Do != "create" || got[2].God != 1 || got[2].With["power"] != "wrath" || got[2].Why == "" {
		t.Errorf("the audit reads %+v", got)
	}
	for _, secret := range []string{greeting.Key, Hash(greeting.Key), greeting.Code} {
		if strings.Contains(string(data), secret) {
			t.Error("the audit holds a secret")
		}
	}
	data, err = os.ReadFile(filepath.Join(filepath.Dir(path), "world-feedback.jsonl"))
	var n note
	if err != nil || json.Unmarshal(data, &n) != nil || n.Text != "ฝนตกช้าไป\nมาก" || n.Seed != 1 || n.Realm.Towns != 1 {
		t.Errorf("the feedback reads %s (%v)", data, err)
	}
}

func TestComingBackTellsWhatChanged(t *testing.T) {
	path := filepath.Join(t.TempDir(), "world.json")
	addr, stop := start(t, path)
	mira, toma := dial(t, addr), dial(t, addr)
	mira.say(join("mira"))
	mira.until("empty")
	mira.say(Wish{Do: "create", Seed: 1, Race: "human"})
	if r := mira.until("world"); r.Since != nil {
		t.Error("a new god has been away")
	}
	toma.say(join("toma"))
	toma.until("lobby")
	toma.say(Wish{Do: "enter", Race: "elf"})
	toma.until("world")
	toma.conn.Close()
	mira.say(Wish{Do: "pace", Pace: 30})
	for mira.until("frame").Frame.Day < 70 {
	}
	toma = dial(t, addr)
	toma.say(join("toma"))
	r := toma.until("world")
	if r.Since == nil || r.Since.Days < 50 || r.Since.Then.Towns != 1 || r.Since.Now.People == 0 {
		t.Errorf("Toma was told %+v", r.Since)
	}
	stop()
}

// TestNoiseDoesNotStopTheWorld throws broken, wrong and extreme wishes at a world
// with another player in it.
func TestNoiseDoesNotStopTheWorld(t *testing.T) {
	in, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	w, err := Open(filepath.Join(t.TempDir(), "world.json"), "")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go w.Serve(ctx, in)
	go func() { done <- w.Run(ctx) }()
	c := dial(t, in.Addr().String())
	c.say(join("mira"))
	c.until("empty")
	c.say(Wish{Do: "create", Seed: 1, Race: "human", Others: 2})
	c.until("world")

	r := rand.New(rand.NewPCG(1, 2))
	numbers := []int{-1 << 62, -1, 0, 1, 2, 3, 5, 11, 12, 4095, 4096, 1 << 62}
	words := []string{"", "rain", "wrath", "food", "ally", "protect", "serve", "war", "enemy", "elf", "guilds", "\x00", "🜂"}
	number := func() int { return numbers[r.IntN(len(numbers))] }
	word := func() string { return words[r.IntN(len(words))] }
	kinds := []string{"look", "cast", "unlock", "offer", "counsel", "decree", "back", "levy", "propose", "answer", "declare", "release", "enter", "pace", "", "nothing"}
	near, far := net.Pipe()
	go io.Copy(io.Discard, far)
	p := &player{conn: near, out: make(chan []byte, 1000), gone: make(chan struct{}), host: true}
	go p.write()
	finished := make(chan struct{})
	// Straight to the world, past the limit on wishes.
	go func() {
		defer close(finished)
		w.inbox <- message{from: p, wish: Wish{Do: "join", Version: join("").Version, Key: strings.Repeat("n", shortestKey)}}
		w.inbox <- message{from: p, wish: Wish{Do: "enter", Race: "elf"}}
		for range 3000 {
			w.inbox <- message{from: p, wish: Wish{
				Do: kinds[r.IntN(len(kinds))], Seed: r.Uint64(), Others: number(), Race: word(), Region: number(), Power: word(), Tile: number(),
				Faith: int64(number()), Policy: word(), Pace: Pace(number()), God: number(), Kind: word(), Offer: int64(number()),
				Bloc: word(), Levy: int64(number()), Lands: number(),
				Accept: r.IntN(2) == 0, Stance: word(), Rebel: r.IntN(2) == 0, Terms: world.Terms{Tribute: int64(number())},
			}}
		}
	}()
	select {
	case err := <-done:
		t.Fatalf("the world stopped: %v", err)
	case <-finished:
	}
	select {
	case <-p.gone:
		t.Error("the noisy player was let go, so this proves little")
	default:
	}
	c.say(Wish{Do: "pace", Pace: 30})
	c.until("done")
	cancel()
	in.Close()
	if err := <-done; err != nil {
		t.Error(err)
	}
}
