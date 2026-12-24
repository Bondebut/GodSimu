package main

import (
	"math"
	"math/rand/v2"
)

const rate = 44100

// clip is stereo sound. A looped clip is a ring: whatever rings on past its end is
// heard at its beginning, so that it can be repeated without a seam.
type clip struct {
	l, r []float64
	loop bool
}

func newClip(seconds float64, loop bool) *clip {
	n := int(seconds * rate)
	return &clip{make([]float64, n), make([]float64, n), loop}
}

// add puts one sample at a time in seconds plus a sample count. Pan runs from -1,
// left, to 1.
func (c *clip) add(at float64, i int, v, pan float64) {
	k := int(at*rate) + i
	if c.loop {
		k = (k%len(c.l) + len(c.l)) % len(c.l)
	} else if k < 0 || k >= len(c.l) {
		return
	}
	c.l[k] += v * math.Sqrt((1-pan)/2)
	c.r[k] += v * math.Sqrt((1+pan)/2)
}

// pitch is the frequency of a MIDI note.
func pitch(note float64) float64 { return 440 * math.Pow(2, (note-69)/12) }

func sine(f, t float64) float64 { return math.Sin(2 * math.Pi * f * t) }

// swell rises over a, stays, and falls over the last r of its length d.
func swell(t, d, a, r float64) float64 {
	return smooth(t/a) * smooth((d-t)/r)
}

func smooth(x float64) float64 {
	x = math.Max(0, math.Min(x, 1))
	return x * x * (3 - 2*x)
}

// pluck is a string set ringing by a burst of noise, as on a harp.
func (c *clip) pluck(r *rand.Rand, at, note, loud, pan, ring float64) {
	size := rate / pitch(note)
	line := make([]float64, int(size))
	var last float64
	for i := range line {
		last += (r.Float64()*2 - 1 - last) * 0.45 // a soft finger
		line[i] = last
	}
	n := int(ring * rate)
	keep := math.Pow(0.001, size/rate/ring)
	for i := range n {
		k := i % len(line)
		v := line[k]
		line[k] = keep * (0.5*v + 0.5*line[(k+1)%len(line)])
		c.add(at, i, v*loud*smooth(float64(n-i)/2000), pan)
	}
}

// pad is a slow warm chord note.
func (c *clip) pad(at, d, note, loud, pan float64) {
	f := pitch(note)
	for i := range int(d * rate) {
		t := float64(i) / rate
		v := sine(f*0.997, t) + sine(f*1.003, t) + 0.35*sine(2*f*1.001, t) + 0.12*sine(3*f, t)
		c.add(at, i, v*loud*0.4*swell(t, d, 1.4, 1.8), pan+0.25*sine(0.13, t))
	}
}

// flute has a little breath and a vibrato that comes in late.
func (c *clip) flute(r *rand.Rand, at, d, note, loud, pan float64) {
	f, phase, breath := pitch(note), 0.0, 0.0
	for i := range int(d * rate) {
		t := float64(i) / rate
		phase += 2 * math.Pi * f * (1 + 0.004*smooth((t-0.25)*2)*sine(5.1, t)) / rate
		breath += (r.Float64()*2 - 1 - breath) * 0.2
		v := math.Sin(phase) + 0.22*math.Sin(2*phase) + 0.06*math.Sin(3*phase) + 0.05*breath
		c.add(at, i, v*loud*swell(t, d, 0.07, 0.18), pan)
	}
}

// bell rings with partials that are not in tune with each other.
func (c *clip) bell(at, note, loud, pan, ring float64) {
	f := pitch(note)
	for i := range int(ring * rate) {
		t := float64(i) / rate
		var v float64
		for k, part := range [...]float64{1, 2.01, 2.76, 5.4} {
			v += sine(f*part, t) * math.Exp(-t*(3+2.5*float64(k))/ring*1.6) / float64(k+1)
		}
		c.add(at, i, v*loud*smooth(t*400)*smooth((ring-t)*20), pan)
	}
}

// drum is a skin whose pitch drops as it settles.
func (c *clip) drum(r *rand.Rand, at, f, loud, pan, ring float64) {
	var phase, skin float64
	for i := range int(ring * rate) {
		t := float64(i) / rate
		phase += 2 * math.Pi * f * (1 + 1.2*math.Exp(-t*35)) / rate
		skin += (r.Float64()*2 - 1 - skin) * 0.25
		v := math.Sin(phase)*math.Exp(-t*5/ring) + 0.5*skin*math.Exp(-t*60)
		c.add(at, i, v*loud*smooth((ring-t)*20), pan)
	}
}

// noise is a rush of air between two frequencies. Shape gives its loudness over
// its length, and may move the band.
func (c *clip) noise(r *rand.Rand, at, d, loud, pan float64, shape func(t float64) (gain, low, high float64)) {
	n := int(d * rate)
	raw := make([]float64, n)
	for i := range raw {
		raw[i] = r.Float64()*2 - 1
	}
	var a, b, below float64
	rounds := 1
	if c.loop {
		rounds = 2 // the first round only sets the filters ringing
	}
	for round := range rounds {
		for i, x := range raw {
			gain, low, high := shape(float64(i) / rate)
			k := 1 - math.Exp(-2*math.Pi*high/rate)
			a += (x - a) * k
			b += (a - b) * k
			below += (b - below) * (1 - math.Exp(-2*math.Pi*low/rate))
			if round == rounds-1 {
				c.add(at, i, (b-below)*gain*loud, pan)
			}
		}
	}
}

// glide is a tone that moves from one note to another.
func (c *clip) glide(at, d, from, to, loud, pan float64) {
	var phase float64
	for i := range int(d * rate) {
		t := float64(i) / rate
		phase += 2 * math.Pi * pitch(from+(to-from)*smooth(t/d)) / rate
		c.add(at, i, (math.Sin(phase)+0.3*math.Sin(2*phase))*loud*swell(t, d, d*0.2, d*0.6), pan)
	}
}

// room adds the echo of a large hall.
func (c *clip) room(wet float64) {
	for side, line := range [2][]float64{c.l, c.r} {
		dry := append([]float64(nil), line...)
		out := make([]float64, len(dry))
		rounds := 1
		if c.loop {
			rounds = 2
		}
		for k, size := range [...]int{1557, 1617, 1491, 1422, 1277, 1356} {
			buf, tail := make([]float64, size*2+side*46+k), 0.0
			at := 0
			for round := range rounds {
				for i, x := range dry {
					v := buf[at]
					tail += (v - tail) * 0.55
					buf[at] = x + tail*0.84
					at = (at + 1) % len(buf)
					if round == rounds-1 {
						out[i] += v / 6
					}
				}
			}
		}
		for _, size := range [...]int{556, 441, 341} {
			buf, at := make([]float64, size+side*23), 0
			for round := range rounds {
				for i := range out {
					v := buf[at]
					x := out[i]
					buf[at] = x + v*0.5
					at = (at + 1) % len(buf)
					if round == rounds-1 {
						out[i] = v - x*0.5
					}
				}
			}
		}
		for i := range line {
			line[i] = dry[i] + out[i]*wet
		}
	}
}

// level brings the loudest moment to a peak below 1.
func (c *clip) level(peak float64) {
	var most float64
	for i := range c.l {
		most = math.Max(most, math.Max(math.Abs(c.l[i]), math.Abs(c.r[i])))
	}
	for i := range c.l {
		c.l[i] *= peak / most
		c.r[i] *= peak / most
	}
}
