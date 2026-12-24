package live

import (
	"bufio"
	"context"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Bondebut/GodSimu/internal/simulation"
	"github.com/Bondebut/GodSimu/internal/world"
)

type client struct {
	t     *testing.T
	conn  net.Conn
	lines *bufio.Scanner
}

// start serves the world at path until the returned function is called.
func start(t *testing.T, path string) (addr string, stop func()) {
	t.Helper()
	in, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	w, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go w.Serve(ctx, in)
	go func() { done <- w.Run(ctx) }()
	return in.Addr().String(), func() {
		cancel()
		in.Close()
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
}

func dial(t *testing.T, addr string) *client {
	t.Helper()
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	conn.SetDeadline(time.Now().Add(20 * time.Second))
	lines := bufio.NewScanner(conn)
	lines.Buffer(nil, 4<<20)
	return &client{t, conn, lines}
}

func (c *client) say(w Wish) {
	c.t.Helper()
	data, _ := json.Marshal(w)
	if _, err := c.conn.Write(append(data, '\n')); err != nil {
		c.t.Fatal(err)
	}
}

// until reads past other messages to one of the given type.
func (c *client) until(kind string) Reply {
	c.t.Helper()
	for c.lines.Scan() {
		var r Reply
		if err := json.Unmarshal(c.lines.Bytes(), &r); err != nil {
			c.t.Fatal(err)
		}
		if r.Type == kind {
			return r
		}
	}
	c.t.Fatalf("the connection ended before %q: %v", kind, c.lines.Err())
	return Reply{}
}

func TestPlayAWorldAndComeBack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "world.json")
	addr, stop := start(t, path)
	c := dial(t, addr)
	c.say(Wish{Do: "join", Version: simulation.ViewerVersion})
	c.until("empty")
	c.say(Wish{Do: "cast", Power: "rain"})
	if r := c.until("refused"); r.Why != "no_world" {
		t.Errorf("refused with %q", r.Why)
	}
	c.say(Wish{Do: "create", Seed: 4, Race: "elf", Avatar: world.Avatar{Name: "Mira", Element: "water"}})
	r := c.until("world")
	if r.Scene.Avatar.Name != "Mira" || r.Scene.Race != "elf" || len(r.Scene.Biomes) != r.Scene.Width*r.Scene.Height || r.Pace != 1 {
		t.Errorf("unexpected scene for %+v", r.Scene.Avatar)
	}
	c.say(Wish{Do: "pace", Pace: 30})
	var day int64
	for day < 40 {
		day = c.until("frame").Frame.Day
	}
	c.say(Wish{Do: "pace", Pace: Paused})
	c.until("done")
	c.say(Wish{Do: "cast", Power: "growth", Tile: -1})
	if r := c.until("refused"); r.Why != "out_of_reach" {
		t.Errorf("refused with %q", r.Why)
	}
	c.say(Wish{Do: "pace", Pace: 7})
	if r := c.until("refused"); r.Why != "unknown" {
		t.Errorf("refused with %q", r.Why)
	}
	c.say(Wish{Do: "cast", Power: "hearth"})
	c.until("done")
	f := c.until("frame").Frame
	if f.God.Lasting["hearth"] == 0 || len(f.Events) == 0 {
		t.Errorf("the miracle does not show: %+v", f.God)
	}
	stop()

	addr, stop = start(t, path)
	defer stop()
	c = dial(t, addr)
	c.say(Wish{Do: "join", Version: simulation.ViewerVersion})
	if r := c.until("world"); r.Frame.Day != f.Day || r.Frame.God.Lasting["hearth"] == 0 || r.Pace != Real {
		t.Errorf("came back on day %d at pace %d, left on day %d", r.Frame.Day, r.Pace, f.Day)
	}
	// A new world leaves the old one beside it.
	c.say(Wish{Do: "create", Seed: 5, Race: "human"})
	c.until("world")
	old, err := world.Load(path + ".old")
	if err != nil || old.Seed != 4 {
		t.Errorf("the old world is lost: %v", err)
	}
	c.say(Wish{Do: "create", Seed: 5, Race: "orc"})
	c.until("refused")
}

func TestStrangersAreTurnedAway(t *testing.T) {
	addr, stop := start(t, filepath.Join(t.TempDir(), "world.json"))
	defer stop()
	for _, line := range []string{"POST / HTTP/1.1\r\n\r\n{\"do\":\"join\"}\n", `{"do":"create","race":"human"}` + "\n"} {
		c := dial(t, addr)
		c.conn.Write([]byte(line))
		if c.lines.Scan() {
			t.Errorf("%q was answered with %s", line, c.lines.Text())
		}
	}
	c := dial(t, addr)
	c.say(Wish{Do: "join", Version: 1})
	if r := c.until("refused"); r.Why != "version" {
		t.Errorf("an old viewer was refused with %q", r.Why)
	}
}

func TestSecondPlayerTakesTheSeat(t *testing.T) {
	addr, stop := start(t, filepath.Join(t.TempDir(), "world.json"))
	defer stop()
	first, second := dial(t, addr), dial(t, addr)
	first.say(Wish{Do: "join", Version: simulation.ViewerVersion})
	first.until("empty")
	second.say(Wish{Do: "join", Version: simulation.ViewerVersion})
	second.until("empty")
	if first.lines.Scan() {
		t.Error("the first player still hears the world")
	}
	second.say(Wish{Do: "create", Seed: 1, Race: "human"})
	second.until("world")
}

func TestDamagedSaveIsNotReplaced(t *testing.T) {
	path := filepath.Join(t.TempDir(), "world.json")
	if err := os.WriteFile(path, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(path); err == nil {
		t.Fatal("a damaged save was accepted")
	}
	if data, _ := os.ReadFile(path); string(data) != "{" {
		t.Error("the damaged save was changed")
	}
}
