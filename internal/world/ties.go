package world

// Stance is where two gods stand with each other.
type Stance int

const (
	Neutral Stance = iota
	TradePartner
	Ally
	Rival
	Enemy
	War
	StanceCount
)

func (s Stance) String() string {
	return [...]string{"neutral", "trade", "ally", "rival", "enemy", "war"}[s]
}

// Tie is what lies between two gods. A is the lower ID.
type Tie struct {
	A      int    `json:"a"`
	B      int    `json:"b"`
	Stance Stance `json:"stance"`
	Since  int64  `json:"since"` // day the stance began
	Trust  int64  `json:"trust"` // -One to One
	// Aggressor is who declared the war.
	Aggressor int `json:"aggressor,omitempty"`
	// Truce is the day until which two who have fought leave each other be.
	Truce int64 `json:"truce,omitempty"`
}

// Tie returns what lies between two different gods, beginning it if they have
// never met. The pointer is good until another tie begins.
func (g *Globe) Tie(a, b int) *Tie {
	if a > b {
		a, b = b, a
	}
	for i := range g.Ties {
		if t := &g.Ties[i]; t.A == a && t.B == b {
			return t
		}
	}
	g.Ties = append(g.Ties, Tie{A: a, B: b, Since: g.Day()})
	return &g.Ties[len(g.Ties)-1]
}

// Stance is where two gods stand. Every god is its own ally.
func (g *Globe) Stance(a, b int) Stance {
	if a == b {
		return Ally
	}
	if a > b {
		a, b = b, a
	}
	for i := range g.Ties {
		if t := &g.Ties[i]; t.A == a && t.B == b {
			return t.Stance
		}
	}
	return Neutral
}

// Warm changes the trust between two gods.
func (g *Globe) Warm(a, b int, by int64) {
	if a == b || a == 0 || b == 0 {
		return
	}
	t := g.Tie(a, b)
	t.Trust = Clamp(t.Trust+by, -One, One)
}

// Terms are what a suzerain and a vassal promise each other.
type Terms struct {
	// Tribute is the share of what the vassal's towns earn abroad that goes to
	// the suzerain, per thousand.
	Tribute int64 `json:"tribute"`
	// Defend binds the suzerain to stand by the vassal when it is attacked.
	Defend bool `json:"defend"`
	// Passage opens each one's roads and markets to the other.
	Passage bool `json:"passage"`
	// Peace binds both not to attack the other's allies.
	Peace bool `json:"peace"`
}

// Contract is a vassalage in force.
type Contract struct {
	Suzerain int   `json:"suzerain"`
	Vassal   int   `json:"vassal"`
	Terms    Terms `json:"terms"`
	Since    int64 `json:"since"`
	Until    int64 `json:"until"` // day
	// Called is the day the vassal was attacked and the suzerain owed help, plus
	// one. Zero means no call is open.
	Called int64 `json:"called,omitempty"`
}

// Lord returns the contract a god serves under, or nil.
func (g *Globe) Lord(vassal int) *Contract {
	for i := range g.Contracts {
		if g.Contracts[i].Vassal == vassal {
			return &g.Contracts[i]
		}
	}
	return nil
}

// Bond returns the contract between two gods, whichever is the vassal, or nil.
func (g *Globe) Bond(a, b int) *Contract {
	for i := range g.Contracts {
		if c := &g.Contracts[i]; c.Suzerain == a && c.Vassal == b || c.Suzerain == b && c.Vassal == a {
			return c
		}
	}
	return nil
}

// OfferKind is what one god can ask of another.
type OfferKind int

const (
	OfferTrade OfferKind = iota
	OfferAlliance
	OfferPeace
	OfferProtection // the sender would be the suzerain
	OfferService    // the sender would be the vassal
	OfferCount
)

func (k OfferKind) String() string {
	return [...]string{"trade", "ally", "peace", "protect", "serve"}[k]
}

// Offer waits for an answer.
type Offer struct {
	ID    int64     `json:"id"`
	From  int       `json:"from"`
	To    int       `json:"to"`
	Kind  OfferKind `json:"kind"`
	Terms Terms     `json:"terms"`
	Until int64     `json:"until"` // day
}

// Caravan carries one good between two towns. It was paid for on departure.
type Caravan struct {
	From   int   `json:"from"` // region
	To     int   `json:"to"`
	Good   Good  `json:"good"`
	Amount int64 `json:"amount"`
	Left   int64 `json:"left"` // day
	Due    int64 `json:"due"`  // day
}
