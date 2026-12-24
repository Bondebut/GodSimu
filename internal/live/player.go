package live

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net"
	"sync"
	"time"
)

const (
	longestWish  = 16 << 10
	writeTimeout = 10 * time.Second
	joinTimeout  = 5 * time.Second
)

// player is one connection. Messages in both directions are one JSON object per
// line.
type player struct {
	conn net.Conn
	out  chan []byte
	once sync.Once
	gone chan struct{}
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
		p := &player{conn: conn, out: make(chan []byte, 32), gone: make(chan struct{})}
		go p.write()
		go l.listen(ctx, p)
	}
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
	for lines.Scan() {
		var wish Wish
		if err := json.Unmarshal(lines.Bytes(), &wish); err != nil || !joined && wish.Do != "join" {
			break
		}
		if !joined {
			joined = true
			p.conn.SetReadDeadline(time.Time{})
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
