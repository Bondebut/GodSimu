package world

// Rand is a small deterministic generator (SplitMix64). The standard library
// generators are avoided so that a saved world replays identically whichever Go
// version runs it.
type Rand struct{ state uint64 }

// Stream identifies who is drawing numbers, so that a change to one system does
// not shift the numbers another system sees.
type Stream uint64

const (
	StreamTerrain Stream = iota + 1
	StreamClimate
	StreamPopulation
	StreamMigration
)

// NewRand returns the generator for one stream at one tick. It depends only on
// its arguments, so nothing about it has to be saved.
func NewRand(seed uint64, stream Stream, tick int64) *Rand {
	r := &Rand{state: seed}
	r.state = r.next() ^ uint64(stream)
	r.state = r.next() ^ uint64(tick)
	return r
}

func (r *Rand) next() uint64 {
	r.state += 0x9e3779b97f4a7c15
	z := r.state
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

// Intn returns a number in [0, n).
func (r *Rand) Intn(n int64) int64 { return int64(r.next() % uint64(n)) }

// Between returns a number in [lo, hi].
func (r *Rand) Between(lo, hi int64) int64 { return lo + r.Intn(hi-lo+1) }

// PerBillion is the unit in which Binomial takes probabilities.
const PerBillion = 1_000_000_000

// Binomial counts how many of n people an event happens to.
func (r *Rand) Binomial(n, perBillion int64) int64 {
	if perBillion <= 0 {
		return 0
	}
	var hits int64
	for i := int64(0); i < n; i++ {
		if r.Intn(PerBillion) < perBillion {
			hits++
		}
	}
	return hits
}
