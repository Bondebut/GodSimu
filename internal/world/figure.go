package world

// Calling is what a person of note is known for. Nobody appoints them: they come
// out of what a town goes through.
type Calling int

const (
	NoCalling Calling = iota
	Inventor
	Hero
	Explorer
	Magnate
	Saint
	Sage
	Rebel
	CallingCount
)

func (c Calling) String() string {
	return [...]string{"none", "inventor", "hero", "explorer", "magnate", "saint", "sage", "rebel"}[c]
}

// Figure is somebody the whole town talks about. A town has room in its heart for
// one of each calling at a time.
type Figure struct {
	Person int64 `json:"person,omitempty"` // zero for nobody
	Since  int64 `json:"since,omitempty"`  // day they became known
}

// Famous reports whether someone of a calling lives here.
func (s *Settlement) Famous(c Calling) bool { return s.Figures[c].Person != 0 }

// What people of note do for the town they live in, per thousand.
const (
	// InventorCraft, ExplorerWilds, MagnateTrade and SageLearn are the extra work
	// the workshops, the foragers, the merchants and the scholars get done.
	InventorCraft = 120
	ExplorerWilds = 100
	MagnateTrade  = 250
	SageLearn     = 250
	// SaintFaith is how much deeper people believe in the god the saint serves.
	SaintFaith = 100
	// HeroHold is the control a hero lends to whoever rules, and RebelHold what a
	// rebel takes away.
	HeroHold  = 80
	RebelHold = 120
	// RebelAnger is the unrest a rebel keeps alive, and InventorEye how much faster
	// an inventor's town learns from its own workshops.
	RebelAnger  = 180
	InventorEye = 500
)

// inspired is the extra work done in a job for having someone to look up to.
func (s *Settlement) inspired(j Job) int64 {
	switch {
	case (j == Sawyer || j == Smith || j == Artisan) && s.Famous(Inventor):
		return InventorCraft
	case j == Forager && s.Famous(Explorer):
		return ExplorerWilds
	case j == Merchant && s.Famous(Magnate):
		return MagnateTrade
	case j == Scholar && s.Famous(Sage):
		return SageLearn
	}
	return 0
}
