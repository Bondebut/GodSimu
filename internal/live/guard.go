package live

import (
	"net"
	"sync"
	"time"
)

// What one player, or one computer, may ask of the server.
const (
	// wishRate is how many wishes a second a player can go on sending, and
	// wishBurst how many at once. Nobody taps that fast.
	wishRate  = 10
	wishBurst = 30
	// patience is how many wishes over the limit are answered before the player is
	// let go.
	patience = 200
	// mostFromOne is how many connections another computer can have open, so that
	// it cannot take every seat.
	mostFromOne = 4
	// mostWrong is how many wrong codes in a row a computer can try before it has
	// to wait for lockout.
	mostWrong = 5
	lockout   = time.Minute
)

const tooFast = "too_fast"

// allowance is what is left of a player's share of wishes.
type allowance struct {
	left float64
	last time.Time
}

func (a *allowance) take(now time.Time) bool {
	a.left = min(a.left+now.Sub(a.last).Seconds()*wishRate, wishBurst)
	a.last = now
	if a.left < 1 {
		return false
	}
	a.left--
	return true
}

// door keeps count of the other computers that come to it.
type door struct {
	sync.Mutex
	guests map[string]*guest // by address
}

type guest struct {
	open  int
	wrong int
	until time.Time // locked out
}

// open lets a computer in unless it has too many connections or is locked out.
func (d *door) open(from string, now time.Time) bool {
	d.Lock()
	defer d.Unlock()
	for name, g := range d.guests {
		if g.open == 0 && now.Sub(g.until) > lockout {
			delete(d.guests, name)
		}
	}
	g := d.guests[from]
	if g == nil {
		g = &guest{until: now}
		d.guests[from] = g
	}
	if g.open >= mostFromOne || now.Before(g.until) {
		return false
	}
	g.open++
	return true
}

func (d *door) shut(from string) {
	d.Lock()
	defer d.Unlock()
	d.guests[from].open--
}

func (d *door) wrong(from string, now time.Time) {
	d.Lock()
	defer d.Unlock()
	g := d.guests[from]
	if g == nil {
		return
	}
	g.until = now
	if g.wrong++; g.wrong >= mostWrong {
		g.wrong, g.until = 0, now.Add(lockout)
	}
}

func (d *door) right(from string) {
	d.Lock()
	defer d.Unlock()
	if g := d.guests[from]; g != nil {
		g.wrong = 0
	}
}

func origin(conn net.Conn) string {
	host, _, err := net.SplitHostPort(conn.RemoteAddr().String())
	if err != nil {
		return conn.RemoteAddr().String()
	}
	return host
}
