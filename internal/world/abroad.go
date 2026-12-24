package world

// Abroad is what a settlement knows of the world beyond its own land.
type Abroad struct {
	// Orders is how much of each good other towns would take in a year, as far as
	// recent trade shows. People plan their work by it.
	Orders Stock `json:"orders"`
	// Sent and Got are the goods of the last twelve months, fading as they age.
	Sent Stock `json:"sent"`
	Got  Stock `json:"got"`
	// Earned and Spent are the coins of the last trading month.
	Earned int64 `json:"earned"`
	Spent  int64 `json:"spent"`
	// Colony is the day from which people may leave to found another town.
	Colony int64 `json:"colony,omitempty"`
	// Leaving are families on the road, waiting to learn where they will end up.
	Leaving []Family `json:"leaving,omitempty"`
}

// Family is a household on the move with all it owns. The IDs of its members
// mean something only among themselves.
type Family struct {
	Name    int      `json:"name"`
	Coins   int64    `json:"coins"`
	Members []Person `json:"members"`
}

// OmenKind is a kind of event that is settled before anyone can see it coming.
type OmenKind int

const (
	Flood OmenKind = iota
	Blight
	Vein
	Ruins
	Storm
	Quake
	Wildfire
	Plague
	Bitter // a winter colder than any in memory
	Wellspring
	Refugees
	OmenCount
)

func (k OmenKind) String() string {
	return [...]string{"flood", "blight", "vein", "ruins", "storm", "quake", "wildfire", "plague", "bitter", "wellspring", "refugees"}[k]
}

// Omen is an event waiting for its day.
type Omen struct {
	Kind     OmenKind `json:"kind"`
	Day      int64    `json:"day"`
	Strength int64    `json:"strength"` // per thousand
	Foretold bool     `json:"foretold,omitempty"`
}
