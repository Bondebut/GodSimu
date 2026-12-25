package live

import (
	"bufio"
	"context"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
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
	w, err := Open(path, "letmein")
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

// join greets the server as one of several players.
func join(name string) Wish {
	return Wish{Do: "join", Version: simulation.ViewerVersion, Key: "the long secret of " + name}
}

func TestPlayAWorldAndComeBack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "world.json")
	addr, stop := start(t, path)
	c := dial(t, addr)
	c.say(join("mira"))
	if r := c.until("empty"); !r.Host {
		t.Error("a player on this computer is not the host")
	}
	c.say(Wish{Do: "cast", Power: "rain"})
	if r := c.until("refused"); r.Why != "no_world" {
		t.Errorf("refused with %q", r.Why)
	}
	c.say(Wish{Do: "create", Seed: 4, Race: "elf", Avatar: world.Avatar{Name: "Mira", Element: "water"}})
	r := c.until("world")
	if r.Scene.Avatar.Name != "Mira" || r.Scene.Race != "elf" || len(r.Scene.Biomes) != r.Scene.Width*r.Scene.Height || r.Pace != 1 {
		t.Errorf("unexpected scene for %+v", r.Scene.Avatar)
	}
	home := r.Scene.Region
	c.say(Wish{Do: "pace", Pace: 30})
	var day int64
	for day < 40 {
		day = c.until("frame").Frame.Day
	}
	c.say(Wish{Do: "pace", Pace: Paused})
	c.until("done")
	c.say(Wish{Do: "cast", Region: home, Power: "growth", Tile: -1})
	if r := c.until("refused"); r.Why != "out_of_reach" {
		t.Errorf("refused with %q", r.Why)
	}
	c.say(Wish{Do: "inspire", Region: home, Wonder: "cathedral"})
	if r := c.until("refused"); r.Why != "wonder_not_ready" {
		t.Errorf("refused with %q", r.Why)
	}
	c.say(Wish{Do: "pace", Pace: 7})
	if r := c.until("refused"); r.Why != "unknown" {
		t.Errorf("refused with %q", r.Why)
	}
	for _, call := range []struct {
		wish Wish
		why  string
	}{
		{Wish{Do: "rouse", Region: home, Target: home}, "nothing_to_change"},
		{Wish{Do: "rouse", Region: home, Target: 99}, "unknown"},
		{Wish{Do: "recall", Region: home}, "no_army"},
	} {
		c.say(call.wish)
		if r := c.until("refused"); r.Why != call.why {
			t.Errorf("%+v was refused with %q", call.wish, r.Why)
		}
	}
	c.say(Wish{Do: "cast", Region: home, Power: "hearth"})
	c.until("done")
	f := c.until("frame").Frame
	if f.God.Lasting["hearth"] == 0 || len(f.Events) == 0 {
		t.Errorf("the miracle does not show: %+v", f.God)
	}
	stop()

	addr, stop = start(t, path)
	defer stop()
	c = dial(t, addr)
	c.say(join("mira"))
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
	c.say(Wish{Do: "create", Seed: 5, Race: "goblin"})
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
	c.say(Wish{Do: "join", Version: 1, Key: join("mira").Key})
	if r := c.until("refused"); r.Why != "version" {
		t.Errorf("an old viewer was refused with %q", r.Why)
	}
}

func TestASecondWindowTakesTheSeat(t *testing.T) {
	addr, stop := start(t, filepath.Join(t.TempDir(), "world.json"))
	defer stop()
	first, second := dial(t, addr), dial(t, addr)
	first.say(join("mira"))
	first.until("empty")
	second.say(join("mira"))
	second.until("empty")
	if r := first.until("refused"); r.Why != "seat_taken" {
		t.Errorf("the first window was let go with %q", r.Why)
	}
	if first.lines.Scan() {
		t.Error("the first window still hears the world")
	}
	second.say(Wish{Do: "create", Seed: 1, Race: "human"})
	second.until("world")
}

func TestTwoPlayersShareAWorld(t *testing.T) {
	path := filepath.Join(t.TempDir(), "world.json")
	addr, stop := start(t, path)
	mira, toma := dial(t, addr), dial(t, addr)
	mira.say(join("mira"))
	mira.until("empty")
	toma.say(join("toma"))
	toma.until("empty")

	mira.say(Wish{Do: "create", Seed: 1, Race: "human", Avatar: world.Avatar{Name: "Mira"}, Others: 1})
	mira.until("world")
	mira.say(Wish{Do: "pace", Pace: Paused})
	mira.until("done")
	if r := toma.until("lobby"); len(r.Names) != 2 || r.Names[0] != "Mira" {
		t.Errorf("the lobby shows %v", r.Names)
	}
	toma.say(Wish{Do: "propose", God: 1, Kind: "trade"})
	if r := toma.until("refused"); r.Why != "no_god" {
		t.Errorf("refused with %q", r.Why)
	}
	toma.say(Wish{Do: "enter", Race: "elf", Avatar: world.Avatar{Name: "Toma"}})
	r := toma.until("world")
	if r.Scene.You != 3 || r.Scene.Avatar.Name != "Toma" || len(r.Frame.Globe.Gods) != 3 {
		t.Fatalf("Toma came in as god %d of %d", r.Scene.You, len(r.Frame.Globe.Gods))
	}
	home := r.Scene.Region
	toma.say(Wish{Do: "enter", Race: "elf"})
	if r := toma.until("refused"); r.Why != "already_a_god" {
		t.Errorf("refused with %q", r.Why)
	}

	// An offer goes from one screen to the other and back.
	toma.say(Wish{Do: "propose", God: 1, Kind: "trade"})
	toma.until("done")
	var offer int64
	for offer == 0 {
		for _, o := range mira.until("frame").Frame.Globe.Offers {
			offer = o.ID
		}
	}
	mira.say(Wish{Do: "answer", Offer: offer, Accept: true})
	mira.until("done")
	for {
		if toma.until("frame").Frame.Globe.Gods[0].Stance == "trade" {
			break
		}
	}

	// Looking at another land, and doing there what only its ruler may do.
	mira.say(Wish{Do: "look", Region: home})
	if r := mira.until("world"); r.Scene.Region != home || r.Scene.Race != "elf" || r.Scene.You != 1 {
		t.Errorf("looking at region %d showed region %d", home, r.Scene.Region)
	}
	mira.say(Wish{Do: "decree", Region: home, Zealous: true})
	if r := mira.until("refused"); r.Why != "not_your_land" {
		t.Errorf("refused with %q", r.Why)
	}
	mira.say(Wish{Do: "look", Region: 99})
	mira.until("refused")

	// Toma leaves and Mira sees it. Nobody else learns the secret.
	toma.conn.Close()
	mira.say(Wish{Do: "pace", Pace: 5})
	for {
		mira.until("frame")
		if data := mira.lines.Text(); strings.Contains(data, Hash(join("toma").Key)) || strings.Contains(data, Hash(join("mira").Key)) {
			t.Fatal("a key was sent out")
		}
		var r Reply
		json.Unmarshal(mira.lines.Bytes(), &r)
		if r.Frame.Globe.Gods[2].Away {
			break
		}
	}
	stop()

	addr, stop = start(t, path)
	defer stop()
	toma = dial(t, addr)
	toma.say(join("toma"))
	if r := toma.until("world"); r.Scene.You != 3 || r.Frame.Globe.Gods[2].Away || !r.Frame.Globe.Gods[0].Away {
		t.Errorf("Toma came back as god %d", r.Scene.You)
	}
}

// TestNewsOfWarReachesBothSides asks who gets to hear what, when none of them is
// looking.
func TestNewsOfWarReachesBothSides(t *testing.T) {
	g, err := world.NewWorld(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if _, err := g.Enter(world.Avatar{}, 0); err != nil {
			t.Fatal(err)
		}
	}
	l := &World{globe: g}
	home, target := g.God(1).Seat, g.God(2).Seat
	for _, c := range []struct {
		e    world.Event
		want [3]bool
	}{
		{world.Event{Type: "ARMY_LEFT", Region: home, Payload: map[string]int64{"to": int64(target), "god": 1}}, [3]bool{true, true, false}},
		{world.Event{Type: "SIEGE_BEGAN", Region: target, Payload: map[string]int64{"by": 1}}, [3]bool{true, true, false}},
		{world.Event{Type: "BATTLE", Region: target, Payload: map[string]int64{"by": 1, "god": 3}}, [3]bool{true, true, true}},
		{world.Event{Type: "TOWN_TAKEN", Region: target, Payload: map[string]int64{"by": 1}}, [3]bool{true, true, true}},
		{world.Event{Type: "ARMY_HOME", Region: home, Payload: map[string]int64{"from": int64(target)}}, [3]bool{true, false, false}},
		{world.Event{Type: "BUILDING_DONE", Region: target, Payload: map[string]int64{"by": 1}}, [3]bool{false, true, false}},
	} {
		for i, god := range g.Gods {
			if got := l.hears(god, &c.e); got != c.want[i] {
				t.Errorf("god %d hears of %s: %v", god.ID, c.e.Type, got)
			}
		}
	}
}

// afar makes a connection look as if it came from another computer.
type afar struct{ net.Listener }

type farConn struct{ net.Conn }

func (a afar) Accept() (net.Conn, error) {
	conn, err := a.Listener.Accept()
	if err != nil {
		return nil, err
	}
	return farConn{conn}, nil
}

func (farConn) RemoteAddr() net.Addr { return &net.TCPAddr{IP: net.IPv4(192, 168, 1, 7), Port: 5} }

func TestPlayersFromOtherComputersNeedTheCode(t *testing.T) {
	in, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	w, err := Open(filepath.Join(t.TempDir(), "world.json"), "letmein")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go w.Serve(ctx, afar{in})
	go func() { done <- w.Run(ctx) }()
	defer func() { cancel(); in.Close(); <-done }()

	for _, code := range []string{"", "letmeout"} {
		c := dial(t, in.Addr().String())
		wish := join("mira")
		wish.Code = code
		c.say(wish)
		if r := c.until("refused"); r.Why != "bad_code" {
			t.Errorf("code %q was refused with %q", code, r.Why)
		}
		if c.lines.Scan() {
			t.Errorf("code %q was let in", code)
		}
	}
	c := dial(t, in.Addr().String())
	wish := join("mira")
	wish.Code = "letmein"
	c.say(wish)
	if r := c.until("empty"); r.Host {
		t.Error("a guest was taken for the host")
	}
	c.say(Wish{Do: "create", Seed: 1, Race: "human"})
	if r := c.until("refused"); r.Why != "host_only" {
		t.Errorf("refused with %q", r.Why)
	}
}

func TestOnlySoManyConnections(t *testing.T) {
	addr, stop := start(t, filepath.Join(t.TempDir(), "world.json"))
	defer stop()
	for i := range mostConnections {
		c := dial(t, addr)
		c.say(join(strings.Repeat("x", i)))
		c.until("empty")
	}
	if c := dial(t, addr); c.lines.Scan() {
		t.Error("one too many was let in")
	}
}

func TestDamagedSaveIsNotReplaced(t *testing.T) {
	path := filepath.Join(t.TempDir(), "world.json")
	if err := os.WriteFile(path, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(path, ""); err == nil {
		t.Fatal("a damaged save was accepted")
	}
	if data, _ := os.ReadFile(path); string(data) != "{" {
		t.Error("the damaged save was changed")
	}
}
