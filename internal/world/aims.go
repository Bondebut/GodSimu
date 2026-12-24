package world

// Deed is something a god can be proud of. Each is done once, by every god for
// itself, and none of them has to be done in order.
type Deed int

const (
	FirstMiracle Deed = iota
	FirstAnswer
	FirstVillage
	NewPower
	FirstMarket
	FirstTemple
	Flock200
	FirstPact
	FiveArts
	FirstTown
	SecondTown
	FoundPath
	NewAge
	People1500
	FirstWonder
	GodlyAge
	DeedCount
)

func (d Deed) String() string {
	return [...]string{"miracle", "answer", "village", "power", "market", "temple", "flock", "pact", "arts", "town", "colony", "path", "age", "realm", "wonder", "divine"}[d]
}

// Feat is something the whole world does together.
type Feat int

const (
	Peopled   Feat = iota // people everywhere
	Connected             // towns that trade with each other
	Learned               // every art known somewhere
	Peaceful              // years without a war
	Adorned               // wonders standing
	FeatCount
)

func (f Feat) String() string {
	return [...]string{"peopled", "connected", "learned", "peaceful", "adorned"}[f]
}

// Done is when a feat was achieved and who had the largest part in it.
type Done struct {
	Day int64 `json:"day"` // plus one, zero while it has not been
	Led int   `json:"led,omitempty"`
}

// Wonder says where a wonder stands. There is only ever one of each.
type Wonder struct {
	Region int   `json:"region"`
	God    int   `json:"god,omitempty"` // whose people built it
	Day    int64 `json:"day"`           // plus one, zero while it does not stand
}

// WonderCount is how many different wonders there are.
const WonderCount = int(BuildingCount - WorldTree)

// Wonder reports whether a building is one of the wonders of the world.
func (k BuildingKind) Wonder() bool { return k >= WorldTree && k < BuildingCount }

// Wonders lists every kind of wonder.
func Wonders() []BuildingKind {
	var out []BuildingKind
	for k := WorldTree; k < BuildingCount; k++ {
		out = append(out, k)
	}
	return out
}

// Stands is the record of one wonder.
func (g *Globe) Stands(k BuildingKind) *Wonder { return &g.Wonders[k-WorldTree] }

// Vision is a wonder that people have been inspired to build.
type Vision struct {
	Kind BuildingKind `json:"kind,omitempty"`
	By   int          `json:"by,omitempty"`
	// Until is the day the dream fades if no stone has been laid.
	Until int64 `json:"until,omitempty"`
}
