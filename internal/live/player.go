package live

import (
	"bufio"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log"
	"net"
	"sync"
	"time"

	"github.com/Bondebut/GodSimu/internal/simulation"
	"github.com/Bondebut/GodSimu/internal/world"
)

const (
	longestWish  = 8 << 10
	writeTimeout = 10 * time.Second
	joinTimeout  = 5 * time.Second
	// mostConnections is how many can be open at once.
	mostConnections = 16
	// wrongCode is how long someone with a wrong code waits for the answer, which
	// makes guessing hopeless.
	wrongCode = time.Second
)

// player is one connection. Messages in both directions are one JSON object per
// line.
type player struct {
	conn net.Conn
	out  chan []byte
	once sync.Once
	gone chan struct{}
	host bool   // on this computer
	from string // address

	// The rest belongs to the goroutine in World.Run.
	key    string     // hashed
	god    *world.God // nil in the lobby
	region int        // on screen
	lens   *simulation.Lens
	shown  time.Time
}

// Serve lets players in until the listener closes.
func (l *World) Serve(ctx context.Context, in net.Listener) error {
	for {
		conn, err := in.Accept()
		if errors.Is(err, net.ErrClosed) {
			return nil
		}
		if err != nil {
			return err
		}
		select {
		case l.seats <- struct{}{}:
		default:
			conn.Close() // full
			continue
		}
		p := &player{conn: conn, out: make(chan []byte, 4*wishBurst), gone: make(chan struct{}), host: local(conn), from: origin(conn)}
		if !p.host && !l.door.open(p.from, time.Now()) {
			conn.Close()
			<-l.seats
			continue
		}
		go p.write()
		go func() {
			defer func() {
				if !p.host {
					l.door.shut(p.from)
				}
				<-l.seats
			}()
			l.listen(ctx, p)
		}()
	}
}

func local(conn net.Conn) bool {
	addr, ok := conn.RemoteAddr().(*net.TCPAddr)
	return ok && addr.IP.IsLoopback()
}

// welcome checks the code of a player from another computer.
func (l *World) welcome(p *player, code string) bool {
	return p.host || l.code != "" && subtle.ConstantTimeCompare([]byte(code), []byte(l.code)) == 1
}

// listen passes on what one player says. The first line has to be a proper
// greeting: that turns away anything else that finds the port, such as a web page
// posting to it.
func (l *World) listen(ctx context.Context, p *player) {
	defer p.close()
	tell := func(m message) bool {
		select {
		case l.inbox <- m:
			return true
		case <-ctx.Done():
			return false
		}
	}
	lines := bufio.NewScanner(p.conn)
	lines.Buffer(nil, longestWish)
	p.conn.SetReadDeadline(time.Now().Add(joinTimeout))
	joined := false
	pace := allowance{left: wishBurst, last: time.Now()}
	dropped := 0
	for lines.Scan() {
		var wish Wish
		if err := json.Unmarshal(lines.Bytes(), &wish); err != nil || !joined && wish.Do != "join" {
			break
		}
		if !joined {
			if !l.welcome(p, wish.Code) {
				l.door.wrong(p.from, time.Now())
				time.Sleep(wrongCode)
				p.send(Reply{Type: "refused", Do: "join", Why: "bad_code"})
				p.finish()
				<-p.gone
				return
			}
			joined = true
			l.door.right(p.from)
			p.conn.SetReadDeadline(time.Time{})
		}
		if !pace.take(time.Now()) {
			if dropped++; dropped > patience {
				break
			}
			p.send(Reply{Type: "refused", Do: wish.Do, Why: tooFast, Host: p.host})
			continue
		}
		if !tell(message{from: p, wish: wish}) {
			return
		}
	}
	if joined {
		tell(message{from: p, gone: true})
	}
}

func (p *player) write() {
	defer p.conn.Close()
	for {
		select {
		case line := <-p.out:
			if line == nil {
				p.close()
				return
			}
			p.conn.SetWriteDeadline(time.Now().Add(writeTimeout))
			if _, err := p.conn.Write(line); err != nil {
				p.close()
				return
			}
		case <-p.gone:
			return
		}
	}
}

func (p *player) idle() bool { return len(p.out) == 0 }

// send never blocks the world. A player too slow to follow is let go.
func (p *player) send(r Reply) {
	line, err := encode(r)
	if err != nil {
		log.Print("encode: ", err)
		p.close()
		return
	}
	select {
	case p.out <- line:
	default:
		p.close()
	}
}

// finish closes the connection once everything sent so far is written.
func (p *player) finish() {
	select {
	case p.out <- nil:
	default:
		p.close()
	}
}

func (p *player) close() {
	p.once.Do(func() {
		close(p.gone)
		p.conn.Close()
	})
}
