package world

// Wild is the animal life of a region: the grass, the herds that live on it and
// the beasts that live on the herds. Animals are counted in thousandths.
type Wild struct {
	// Range is how many grazing animals the land could feed if it were green all
	// over, and Grass how much of that green stands, 0 to One.
	Range int64 `json:"range"`
	Grass int64 `json:"grass"`
	Herd  int64 `json:"herd"`
	Pack  int64 `json:"pack"`
	// Hunted is what people have taken since the last count, and Bag what they took
	// over the last twelve months, fading as it ages.
	Hunted int64 `json:"hunted,omitempty"`
	Bag    int64 `json:"bag,omitempty"`
	// Scarce, Teeming and Bare are set while there is hardly an animal left, while
	// there are too many, and while the pasture is eaten down to the roots, so that
	// each is told of once.
	Scarce  bool `json:"scarce,omitempty"`
	Teeming bool `json:"teeming,omitempty"`
	Bare    bool `json:"bare,omitempty"`
	// Raided is the day the beasts last came to the houses.
	Raided int64 `json:"raided,omitempty"`
}

const (
	// A new world starts with FewestHerd to MostHerd animals and FewestPack to
	// MostPack beasts of prey for every thousand head the land could feed, so that
	// good and bad years do not come to every region at once. UsualGrass is the
	// pasture they leave standing.
	FewestHerd = 450
	MostHerd   = 800
	FewestPack = 4
	MostPack   = 18
	UsualGrass = 600
	// HuntedHerd is the herd that gives hunters their usual bag, and BestHunt the
	// most they can bring home when there are more, both per thousand.
	HuntedHerd = 520
	BestHunt   = 1500
)

// Grazing is how many animals the tile feeds when it is green, in thousandths.
// Woods shelter fewer than open grass does, and fewer still once they are felled.
func (t *Tile) Grazing() int64 {
	if t.Built() || t.Field {
		return 0
	}
	switch t.Biome {
	case Grassland:
		return 400
	case Forest:
		return 80 + 170*t.Trees/t.TreeCap()
	case Swamp:
		return 150
	case Tundra:
		return 180
	case Mountain:
		return 50
	case Desert:
		return 20
	}
	return 0
}

// Survey works out how many animals the land can feed as it is now.
func (w *State) Survey() {
	w.Wild.Range = 0
	for i := range w.Tiles {
		w.Wild.Range += w.Tiles[i].Grazing()
	}
}

// Rewild fills the land with as many animals as live where nobody hunts them.
func (w *State) Rewild() {
	r := NewRand(w.Seed, StreamWild, -1)
	w.Wild = Wild{Grass: UsualGrass}
	w.Survey()
	w.Wild.Herd = w.Wild.Range * r.Between(FewestHerd, MostHerd) / One
	w.Wild.Pack = w.Wild.Range * r.Between(FewestPack, MostPack) / One
}

// Crowd is how many animals graze for every one the land could feed, One being
// all it can take.
func (l *Wild) Crowd() int64 { return l.Herd * One / max(l.Range, One) }

// Plenty is how much of their usual bag hunters bring home, One being all of it.
// The last animals are the hardest to find.
func (l *Wild) Plenty() int64 {
	found := l.Crowd() * One / HuntedHerd
	return min(found*min(found, One)/One, BestHunt)
}
