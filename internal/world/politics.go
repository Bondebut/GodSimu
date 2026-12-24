package world

// Bloc is a group of people with interests of its own. Each has a way to govern,
// so the same number says who holds the government.
type Bloc int

const (
	Commons Bloc = iota // a council of elders
	Guilds              // a league of guilds
	Traders             // a republic
	Clergy              // a theocracy
	Nobles              // a monarchy
	BlocCount
)

func (b Bloc) String() string {
	return [...]string{"commons", "guilds", "traders", "clergy", "nobles"}[b]
}

// Politics is who has a say in a settlement and what they make of how it is run.
type Politics struct {
	Rule   Bloc  `json:"rule"`
	Since  int64 `json:"since"`            // day this government began
	Leader int64 `json:"leader,omitempty"` // person
	Chosen int64 `json:"chosen,omitempty"` // day the leader took office
	// Share is each bloc's part in the say, per thousand, and Mood what it thinks,
	// -One to One.
	Share [BlocCount]int64 `json:"share"`
	Mood  [BlocCount]int64 `json:"mood"`
	// Rising is the bloc strong enough to take over, and Months for how long.
	Rising Bloc  `json:"rising,omitempty"`
	Months int64 `json:"months,omitempty"`
	Unrest int64 `json:"unrest"`          // 0 to One
	Tax    int64 `json:"tax"`             // share of trade the council keeps, per thousand
	Quiet  int64 `json:"quiet,omitempty"` // day from which the angry may act again

	// Days until which the guilds or the traders have laid down their work.
	Strike  int64 `json:"strike,omitempty"`
	Boycott int64 `json:"boycott,omitempty"`

	// Backed is the bloc a god stands behind, and Levy the taxes a god has asked
	// for: -1 light, 1 heavy. Both last until a day.
	Backed      Bloc  `json:"backed,omitempty"`
	BackedBy    int   `json:"backed_by,omitempty"`
	BackedUntil int64 `json:"backed_until,omitempty"`
	Levy        int64 `json:"levy,omitempty"`
	LevyBy      int   `json:"levy_by,omitempty"`
	LevyUntil   int64 `json:"levy_until,omitempty"`
}

// Boon is what a form of government does for a town.
type Boon struct {
	// Extra work, per thousand.
	Farm, Build, Mine, Craft, Trade, Learn int64
	// Faith is extra faith, Tax what it adds to the usual tax and Hold the control
	// it lends to whoever rules the region, all per thousand.
	Faith, Tax, Hold int64
	// Favours is the policy it leans towards.
	Favours Policy
}

var Boons = [BlocCount]Boon{
	Commons: {Farm: 30, Tax: -10, Favours: FoodFirst},
	Guilds:  {Craft: 80, Mine: 50, Favours: Industry},
	Traders: {Trade: 200, Tax: -20, Favours: TradeFirst},
	Clergy:  {Learn: 100, Faith: 150, Favours: Learning},
	Nobles:  {Build: 120, Mine: 50, Tax: 30, Hold: 60, Favours: Balanced},
}

func (b *Boon) gain(j Job) int64 {
	switch j {
	case Farmer:
		return b.Farm
	case Builder:
		return b.Build
	case Miner:
		return b.Mine
	case Sawyer, Smith, Artisan:
		return b.Craft
	case Merchant:
		return b.Trade
	case Scholar:
		return b.Learn
	}
	return 0
}
