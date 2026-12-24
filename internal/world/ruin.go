package world

import "github.com/Bondebut/GodSimu/internal/race"

// End is how a town came to be empty.
type End int

const (
	Forgotten End = iota // so long ago that nobody can tell
	Dwindled
	Famine
	Sickness
	Beasts
	Frost
)

func (e End) String() string {
	return [...]string{"forgotten", "dwindled", "famine", "sickness", "beasts", "frost"}[e]
}

// Ruin is what is left of a town that nobody lives in any more.
type Ruin struct {
	Name    string  `json:"name"`
	Race    race.ID `json:"race"`
	Founded int64   `json:"founded"` // day, below zero for one older than the world's memory
	Fell    int64   `json:"fell"`
	People  int64   `json:"people"` // the most who ever lived there
	Era     Era     `json:"era"`
	// Arts is what they knew.
	Arts [ArtCount]bool `json:"arts"`
	End  End            `json:"end"`
	X    int            `json:"x"`
	Y    int            `json:"y"`
	// Found is the day someone went through it, plus one, and By the region they
	// came from.
	Found int64 `json:"found,omitempty"`
	By    int   `json:"by,omitempty"`
}

// Ancient reports whether it is older than anything people here remember.
func (r *Ruin) Ancient() bool { return r.Founded < 0 }

// Great reports whether so many people lived there that a monument to them still
// stands.
func (r *Ruin) Great() bool { return r.People >= GreatTown }

const (
	// GreatTown is the people that takes.
	GreatTown = 400
	// OldStones is the stone a new town gets out of every tile of ruins that stood
	// where its first houses go up, and Footing how far from the centre that is, in
	// milli-tiles.
	OldStones = 8 * One
	Footing   = 3 * One

	// FarFromRiver is how far from the water the ancients built, in tiles. Towns
	// today go up beside the river, so the two do not get in each other's way.
	FarFromRiver = 7
	// SecondRuin is the chance of another ancient ruin in the same region, per
	// thousand.
	SecondRuin = 350
)

// Fall leaves the empty town to the weather, and remembers what it was.
func (w *State) Fall(end End) {
	s := &w.Settlement
	s.Tier, s.Fell = Abandoned, w.Day()
	w.Ruins = append(w.Ruins, Ruin{
		Name: s.Name, Race: s.Race, Founded: s.Founded, Fell: w.Day(), People: s.Peak,
		Era: s.Lore.Era, Arts: s.Lore.Known, End: end, X: s.X, Y: s.Y,
	})
	w.EmitNamed(s.Name, "TOWN_FELL", map[string]int64{"years": w.Age(), "people": s.Peak, "end": int64(end)})
}

// Towns is how many towns of living memory have fallen in this region.
func (w *State) Towns() int {
	n := 0
	for i := range w.Ruins {
		if !w.Ruins[i].Ancient() {
			n++
		}
	}
	return n
}

// ancients are the first and the second half of the names of towns that nobody
// remembers building.
var ancients = [2][]string{
	{"Kar", "Vael", "Omb", "Thal", "Ys", "Eld", "Num", "Dra", "Zha", "Mer", "Olv", "Quor"},
	{"thane", "mere", "ith", "gard", "oth", "une", "aris", "holm"},
}

// Haunt puts the ruins of a forgotten people somewhere in the region. It leaves
// whatever people have made since alone.
func (w *State) Haunt() {
	r := NewRand(w.Seed, StreamRuins, 0)
	many := 1
	if r.Intn(1000) < SecondRuin {
		many++
	}
	for n := range many {
		x, y, ok := w.wasteland(r)
		if !ok {
			return
		}
		k := w.Index + n*MaxRegions
		ruin := Ruin{
			Name: ancients[0][k%12] + ancients[1][(k/12+k%12*3)%8], Race: race.ID(r.Intn(int64(race.Count))),
			People: r.Between(90, 900), X: x, Y: y,
		}
		ruin.Fell = -r.Between(60, 700) * DaysPerYear
		ruin.Founded = ruin.Fell - r.Between(40, 500)*DaysPerYear
		ruin.Era = Era(1 + r.Intn(2) + ruin.People/500)
		for range 2 + ruin.People/300 {
			ruin.Arts[r.Intn(int64(Theology)+1)] = true
		}
		w.Ruins = append(w.Ruins, ruin)
		w.scatter(r, x, y, 4+ruin.People/90)
	}
}

// wasteland finds dry ground away from the river that nobody has built on.
func (w *State) wasteland(r *Rand) (x, y int, ok bool) {
	const margin = 6
	for range 400 {
		x, y = int(r.Between(margin, int64(w.Width-margin))), int(r.Between(margin, int64(w.Height-margin)))
		if w.lonely(x, y) {
			return x, y, true
		}
	}
	return 0, 0, false
}

func (w *State) lonely(x, y int) bool {
	if !w.Inside(x, y) || !w.At(x, y).Biome.Dry() {
		return false
	}
	for ty := max(y-FarFromRiver, 0); ty <= min(y+FarFromRiver, w.Height-1); ty++ {
		for tx := max(x-FarFromRiver, 0); tx <= min(x+FarFromRiver, w.Width-1); tx++ {
			t := w.At(tx, ty)
			if t.Biome == Water || t.Built() || t.Field || t.Ruin || t.Sacred {
				return false
			}
		}
	}
	return true
}

// scatter turns so many tiles around a place into ruins, nearest first and with
// gaps between them.
func (w *State) scatter(r *Rand, x, y int, tiles int64) {
	w.At(x, y).Ruin = true
	for d := 1; d <= 3; d++ {
		for ty := y - d; ty <= y+d; ty++ {
			for tx := x - d; tx <= x+d; tx++ {
				if tiles <= 1 {
					return
				}
				if max(tx-x, x-tx, ty-y, y-ty) != d || !w.Inside(tx, ty) || !w.At(tx, ty).Biome.Dry() || r.Intn(1000) < 550 {
					continue
				}
				w.At(tx, ty).Ruin = true
				tiles--
			}
		}
	}
}
