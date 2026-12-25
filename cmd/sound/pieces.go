package main

import (
	"math"
	"math/rand/v2"
)

// sounds is everything the viewer can play, by the name of its file.
var sounds = map[string]func(*rand.Rand) *clip{
	// Music.
	"morning": morning, "winter": winter, "trouble": trouble,
	// What the weather sounds like.
	"birds": birds, "wind": wind, "rain": rain,
	// The interface.
	"tap": tap, "open": open, "refused": refused,
	// News.
	"prayer": prayer, "goal": goal, "wonder": wonder, "sorrow": sorrow, "howl": howl, "built": built,
	"horn": horn, "battle": battle,
	// Miracles.
	"bloom": bloom, "hearth": hearth, "thunder": thunder, "shield": shield, "restore": restore, "wrath": wrath,
}

// tune is a phrase as pairs of a scale step and a length in beats. A step of rest
// is silent.
type tune [][2]float64

const rest = -99

// degree is the note a number of steps up a scale.
func degree(scale []float64, root float64, step int) float64 {
	n := len(scale)
	octave := int(math.Floor(float64(step) / float64(n)))
	return root + float64(octave*12) + scale[step-octave*n]
}

var (
	major = []float64{0, 2, 4, 5, 7, 9, 11}
	minor = []float64{0, 2, 3, 5, 7, 8, 10}
)

// piece lays chords, a harp and a melody over each other. Chords are scale steps,
// one for each bar of four beats.
type piece struct {
	beat   float64 // seconds
	root   float64
	scale  []float64
	chords []int
	tunes  []tune // each four bars long, in turn
}

func (p piece) length() float64 { return p.beat * 4 * float64(len(p.chords)) }

func (p piece) note(step int) float64 { return degree(p.scale, p.root, step) }

func (p piece) pads(c *clip, loud float64) {
	for bar, chord := range p.chords {
		at := float64(bar) * 4 * p.beat
		for k, step := range [...]int{0, 2, 4} {
			c.pad(at, 4*p.beat+1.6, p.note(chord+step), loud, float64(k-1)*0.5)
		}
		c.pad(at, 4*p.beat+1.2, p.note(chord)-12, loud*1.1, 0)
	}
}

func (p piece) harp(c *clip, r *rand.Rand, loud float64, pattern []int) {
	for bar, chord := range p.chords {
		for i, step := range pattern {
			if step == rest {
				continue
			}
			at := (float64(bar)*4 + float64(i)*4/float64(len(pattern))) * p.beat
			c.pluck(r, at+r.Float64()*0.012, p.note(chord+step), loud*(0.8+0.2*r.Float64()), 0.5*math.Sin(float64(i)), 2.4)
		}
	}
}

// sing plays the tunes with whatever instrument it is given.
func (p piece) sing(play func(at, d, note float64)) {
	for i, t := range p.tunes {
		at := float64(i) * 16 * p.beat
		for _, n := range t {
			if n[0] != rest {
				play(at, n[1]*p.beat, p.note(int(n[0])))
			}
			at += n[1] * p.beat
		}
	}
}

var silence = tune{{rest, 16}}

func morning(r *rand.Rand) *clip {
	ask := tune{{7, 1.5}, {8, .5}, {9, 2}, {11, 1.5}, {9, .5}, {8, 2}, {7, 1}, {8, 1}, {9, 1}, {7, 1}, {5, 3}, {rest, 1}}
	reply := tune{{7, 1.5}, {8, .5}, {9, 2}, {11, 1}, {12, 1}, {11, 2}, {9, 1}, {8, 1}, {7, 1}, {8, 1}, {7, 3}, {rest, 1}}
	turn := tune{{12, 2}, {11, 1}, {9, 1}, {11, 3}, {rest, 1}, {9, 1.5}, {8, .5}, {7, 1}, {5, 1}, {8, 3}, {rest, 1}}
	p := piece{
		beat: 60. / 76, root: 62, scale: major,
		chords: []int{0, 5, 3, 4, 0, 5, 3, 0, 5, 2, 3, 4, 0, 5, 3, 0, 0, 3, 0, 4, 3, 2, 3, 4},
		tunes:  []tune{ask, reply, turn, reply, silence, silence},
	}
	c := newClip(p.length(), true)
	p.pads(c, 0.10)
	p.harp(c, r, 0.55, []int{0, 4, 7, 9, 7, 4, 7, 4})
	p.sing(func(at, d, note float64) { c.flute(r, at, d*0.96, note, 0.17, 0.15) })
	c.room(0.55)
	c.level(0.72)
	return c
}

func winter(r *rand.Rand) *clip {
	far := tune{{9, 3}, {8, 1}, {7, 4}, {4, 3}, {5, 1}, {7, 4}}
	near := tune{{11, 2}, {9, 2}, {8, 3}, {7, 1}, {8, 2}, {5, 2}, {4, 4}}
	p := piece{
		beat: 60. / 60, root: 59, scale: minor,
		chords: []int{0, 5, 2, 6, 0, 3, 5, 4, 0, 5, 2, 6, 3, 5, 0, 0},
		tunes:  []tune{far, near, silence, near},
	}
	c := newClip(p.length(), true)
	p.pads(c, 0.12)
	p.harp(c, r, 0.4, []int{0, rest, 7, rest, 9, rest, 7, rest})
	p.sing(func(at, _, note float64) { c.bell(at, note+12, 0.16, -0.2, 3.2) })
	c.room(0.8)
	c.level(0.66)
	return c
}

func trouble(r *rand.Rand) *clip {
	call := tune{{4, 1.5}, {5, .5}, {4, 2}, {2, 2}, {1, 2}, {0, 1.5}, {1, .5}, {2, 2}, {1, 3}, {rest, 1}}
	p := piece{
		beat: 60. / 84, root: 57, scale: minor,
		chords: []int{0, 0, 5, 4, 0, 0, 3, 4, 5, 5, 0, 0, 3, 3, 4, 4},
		tunes:  []tune{silence, call, silence, call},
	}
	c := newClip(p.length(), true)
	p.pads(c, 0.11)
	p.harp(c, r, 0.45, []int{0, rest, 4, rest, 2, 4, rest, 4})
	p.sing(func(at, d, note float64) { c.flute(r, at, d*0.95, note, 0.15, 0.2) })
	for bar := range p.chords {
		at := float64(bar) * 4 * p.beat
		for _, hit := range [...][2]float64{{0, 1}, {1.5, .5}, {2, .75}, {3.5, .4}} {
			c.drum(r, at+hit[0]*p.beat, 62, 0.5*hit[1], 0, 0.7)
		}
	}
	c.room(0.5)
	c.level(0.72)
	return c
}

func birds(r *rand.Rand) *clip {
	c := newClip(16, true)
	for range 13 {
		at, note, pan := r.Float64()*16, 98+r.Float64()*12, r.Float64()*1.6-0.8
		loud := 0.15 + 0.35*r.Float64()
		for k := range 2 + r.IntN(4) {
			c.glide(at+float64(k)*0.13, 0.1, note+r.Float64()*3, note-2+r.Float64()*5, loud, pan)
		}
	}
	c.noise(r, 0, 16, 0.10, 0, func(t float64) (float64, float64, float64) { return 0.7 + 0.3*sine(2./16, t), 300, 1800 })
	c.room(0.6)
	c.level(0.4)
	return c
}

func wind(r *rand.Rand) *clip {
	c := newClip(16, true)
	for _, pan := range [...]float64{-0.6, 0.6} {
		c.noise(r, 0, 16, 1, pan, func(t float64) (float64, float64, float64) {
			gust := 0.5 + 0.3*sine(2./16, t+pan) + 0.2*sine(5./16, t)
			return 0.3 + gust, 150, 350 + 500*gust
		})
	}
	c.level(0.4)
	return c
}

func rain(r *rand.Rand) *clip {
	c := newClip(10, true)
	for _, pan := range [...]float64{-0.7, 0.7} {
		c.noise(r, 0, 10, 0.5, pan, func(t float64) (float64, float64, float64) { return 0.9 + 0.1*sine(0.3, t), 700, 7000 })
	}
	for range 260 {
		c.noise(r, r.Float64()*10, 0.02, 0.5*r.Float64(), r.Float64()*2-1, func(t float64) (float64, float64, float64) {
			return math.Exp(-t * 250), 1500, 6000
		})
	}
	c.level(0.4)
	return c
}

func tap(r *rand.Rand) *clip {
	c := newClip(0.12, false)
	c.pluck(r, 0, 84, 0.8, 0, 0.1)
	c.level(0.35)
	return c
}

func open(r *rand.Rand) *clip {
	c := newClip(0.5, false)
	c.pluck(r, 0, 74, 0.7, -0.2, 0.45)
	c.pluck(r, 0.06, 81, 0.7, 0.2, 0.4)
	c.level(0.4)
	return c
}

func refused(r *rand.Rand) *clip {
	c := newClip(0.5, false)
	c.pluck(r, 0, 57, 0.9, 0, 0.3)
	c.pluck(r, 0.1, 53, 0.9, 0, 0.4)
	c.level(0.45)
	return c
}

func prayer(*rand.Rand) *clip {
	c := newClip(3, false)
	c.bell(0, 74, 0.6, -0.2, 2.4)
	c.bell(0.5, 81, 0.5, 0.2, 2.4)
	c.room(0.6)
	c.level(0.5)
	return c
}

func goal(r *rand.Rand) *clip {
	c := newClip(3, false)
	for i, note := range [...]float64{74, 78, 81, 86} {
		c.pluck(r, float64(i)*0.11, note, 0.8, float64(i)*0.3-0.4, 1.8)
		c.bell(float64(i)*0.11, note, 0.18, 0, 1.6)
	}
	c.room(0.5)
	c.level(0.6)
	return c
}

func wonder(r *rand.Rand) *clip {
	c := newClip(7, false)
	for i, chord := range [...][3]float64{{62, 66, 69}, {67, 71, 74}, {69, 73, 76}, {74, 78, 81}} {
		at := float64(i) * 0.75
		length := 1.6
		if i == 3 {
			length = 3.6
		}
		for k, note := range chord {
			c.flute(r, at, length*0.8, note, 0.3, float64(k-1)*0.5)
			c.pad(at, length, note-12, 0.35, float64(1-k)*0.5)
		}
		c.bell(at, chord[2]+12, 0.25, 0.3, 2.4)
		c.drum(r, at, 70, 0.6, 0, 0.9)
	}
	c.room(0.7)
	c.level(0.75)
	return c
}

func sorrow(r *rand.Rand) *clip {
	c := newClip(3.5, false)
	c.drum(r, 0, 52, 0.9, 0, 1.4)
	c.drum(r, 0.55, 46, 0.7, 0, 1.6)
	c.pad(0, 3, 45, 0.5, -0.3)
	c.pad(0, 3, 48, 0.4, 0.3)
	c.room(0.6)
	c.level(0.6)
	return c
}

// howl is one beast calling and two that answer from further away.
func howl(r *rand.Rand) *clip {
	c := newClip(5.5, false)
	c.noise(r, 0, 5.4, 0.12, 0, func(t float64) (float64, float64, float64) { return swell(t, 5.4, 1.5, 2.5), 200, 900 })
	for _, call := range [...]struct{ at, note, loud, pan float64 }{{0.1, 64, 0.5, -0.1}, {1.7, 67, 0.22, -0.7}, {2.1, 62, 0.2, 0.7}} {
		c.glide(call.at, 0.7, call.note-7, call.note+1, call.loud, call.pan)
		c.flute(r, call.at+0.4, 1.5, call.note+1, call.loud*0.9, call.pan)
		c.glide(call.at+1.6, 1.2, call.note+1, call.note-6, call.loud*0.8, call.pan)
	}
	c.room(0.9)
	c.level(0.55)
	return c
}

// horn calls soldiers together: a short low note and a long one above it.
func horn(r *rand.Rand) *clip {
	c := newClip(5, false)
	for _, call := range [...]struct{ at, long, note float64 }{{0.05, 0.8, 50}, {0.95, 2.6, 57}} {
		for k, loud := range [...]float64{0.5, 0.42, 0.3, 0.2, 0.12, 0.07} { // the overtones of brass
			note := call.note + 12*math.Log2(float64(k+1))
			c.glide(call.at, call.long, note-0.7, note, loud, float64(k%2)*0.3-0.15)
		}
		c.noise(r, call.at, 0.25, 0.3, 0, func(t float64) (float64, float64, float64) { return math.Exp(-t * 18), 200, 1400 })
	}
	c.room(0.9)
	c.level(0.6)
	return c
}

// battle is steel on steel over the tread of many feet.
func battle(r *rand.Rand) *clip {
	c := newClip(4.5, false)
	for i := range 10 {
		c.drum(r, float64(i)*0.36, 58, 0.55, 0.3*math.Sin(float64(i)), 0.5)
	}
	for range 16 {
		at, pan := 0.2+r.Float64()*3.1, r.Float64()*1.4-0.7
		c.bell(at, 90+r.Float64()*11, 0.14+0.12*r.Float64(), pan, 0.4)
		c.noise(r, at, 0.05, 0.6, pan, func(t float64) (float64, float64, float64) { return math.Exp(-t * 80), 2500, 9000 })
	}
	c.noise(r, 0, 4.2, 0.35, 0, func(t float64) (float64, float64, float64) {
		return swell(t, 4.2, 0.6, 1.8) * (0.8 + 0.2*sine(2.3, t)), 180, 900
	})
	c.room(0.5)
	c.level(0.6)
	return c
}

func built(r *rand.Rand) *clip {
	c := newClip(1.4, false)
	for i, at := range [...]float64{0, 0.22, 0.44} {
		c.drum(r, at, 240, 0.5, float64(i-1)*0.3, 0.12)
		c.bell(at, 96, 0.08, 0, 0.3)
	}
	c.pluck(r, 0.7, 74, 0.6, 0, 0.7)
	c.level(0.5)
	return c
}

func bloom(r *rand.Rand) *clip {
	c := newClip(3.5, false)
	for i := range 14 {
		c.pluck(r, float64(i)*0.07, degree([]float64{0, 2, 4, 7, 9}, 62, i), 0.5, math.Sin(float64(i)), 1.6)
	}
	c.pad(0, 3, 62, 0.25, 0)
	c.pad(0, 3, 69, 0.2, 0)
	c.room(0.7)
	c.level(0.65)
	return c
}

func hearth(r *rand.Rand) *clip {
	c := newClip(3.5, false)
	c.noise(r, 0, 3.2, 0.9, 0, func(t float64) (float64, float64, float64) { return swell(t, 3.2, 0.5, 2), 90, 500 })
	for range 40 {
		c.noise(r, 0.3+r.Float64()*2.4, 0.015, 0.8*r.Float64(), r.Float64()-0.5, func(t float64) (float64, float64, float64) {
			return math.Exp(-t * 300), 900, 5000
		})
	}
	c.pad(0, 3.3, 57, 0.3, -0.3)
	c.pad(0, 3.3, 64, 0.3, 0.3)
	c.level(0.6)
	return c
}

func thunder(r *rand.Rand) *clip {
	c := newClip(5, false)
	c.noise(r, 0, 4.8, 2, 0, func(t float64) (float64, float64, float64) {
		return smooth(t*12) * math.Exp(-t*1.1) * (0.7 + 0.3*sine(3.3, t)), 25, 90 + 700*math.Exp(-t*4)
	})
	c.noise(r, 0.8, 4.2, 0.25, 0, func(t float64) (float64, float64, float64) { return swell(t, 4.2, 1.2, 2), 800, 6500 })
	c.room(0.4)
	c.level(0.7)
	return c
}

func shield(*rand.Rand) *clip {
	c := newClip(4, false)
	for i, note := range [...]float64{62, 69, 74, 81} {
		c.glide(float64(i)*0.08, 2.6, note-5, note, 0.25, float64(i)*0.4-0.6)
		c.bell(0.5+float64(i)*0.05, note+12, 0.15, 0, 2.6)
	}
	c.room(0.8)
	c.level(0.6)
	return c
}

func restore(r *rand.Rand) *clip {
	c := newClip(5, false)
	for i, note := range [...]float64{62, 66, 69, 74, 78, 81, 86} {
		c.pad(float64(i)*0.16, 3.4, note, 0.2, float64(i%3-1)*0.6)
		c.pluck(r, float64(i)*0.16, note+12, 0.4, 0, 1.6)
	}
	c.room(0.8)
	c.level(0.68)
	return c
}

func wrath(r *rand.Rand) *clip {
	c := newClip(4.5, false)
	c.glide(0, 0.5, 90, 40, 0.4, 0)
	c.noise(r, 0.35, 4, 2.4, 0, func(t float64) (float64, float64, float64) {
		return smooth(t*60) * math.Exp(-t*1.6), 25, 120 + 4000*math.Exp(-t*7)
	})
	c.drum(r, 0.35, 42, 1.2, 0, 2)
	c.room(0.5)
	c.level(0.85)
	return c
}
