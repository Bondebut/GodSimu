package world

// Practice is a side of life in which people gain experience by doing.
type Practice int

const (
	Tilling Practice = iota
	Wilds
	Raising
	Making
	Dealing
	Praying
	Study
	PracticeCount
)

// Art is something a civilization has learnt. Nobody chooses the next one: it
// comes to those who have done enough of the work it grows out of.
type Art int

const (
	Rotation Art = iota
	Irrigation
	Medicine
	Forestry
	Masonry
	Letters
	Coinage
	Seafaring
	Metallurgy
	Machinery
	Theology
	Arcana
	Engineering
	ArtCount
)

func (a Art) String() string {
	return [...]string{"rotation", "irrigation", "medicine", "forestry", "masonry", "letters", "coinage", "seafaring", "metallurgy", "machinery", "theology", "arcana", "engineering"}[a]
}

// Era is how far a civilization has come. Industry and magic are two roads, and
// neither leads through the other.
type Era int

const (
	Dawn Era = iota
	Tribal
	Kingdom
	Industrial
	Arcane
	Godly
	EraCount
)

func (e Era) String() string {
	return [...]string{"dawn", "tribal", "kingdom", "industrial", "arcane", "divine"}[e]
}

// Lore is what a settlement knows.
type Lore struct {
	Known [ArtCount]bool `json:"known"`
	// Done is the experience gathered in each practice, in thousandths of a year
	// of one person's work.
	Done [PracticeCount]int64 `json:"done"`
	// Heard marks what other towns people trade with already know.
	Heard [ArtCount]bool `json:"heard"`
	Era   Era            `json:"era"`
}

// Knows reports whether an art is known here.
func (s *Settlement) Knows(a Art) bool { return s.Lore.Known[a] }

// Count is how many arts are known.
func (l *Lore) Count() int {
	n := 0
	for _, known := range l.Known {
		if known {
			n++
		}
	}
	return n
}

// gain is the extra work an art lets people do in a job, per thousand.
func (l *Lore) gain(j Job) int64 {
	var n int64
	add := func(a Art, by int64) {
		if l.Known[a] {
			n += by
		}
	}
	switch j {
	case Woodcutter, Forager:
		add(Forestry, 100)
	case Builder:
		add(Masonry, 200)
	case Merchant:
		add(Coinage, 300)
	case Miner:
		add(Engineering, 200)
	case Smith, Sawyer, Artisan:
		add(Metallurgy, 100)
	}
	return n
}
