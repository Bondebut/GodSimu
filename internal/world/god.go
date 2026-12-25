package world

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Avatar is the god's own figure. Only the element and the temper change how the
// world answers; the rest is for the eye.
type Avatar struct {
	Name    string `json:"name"`
	Epithet string `json:"epithet"`
	Kin     string `json:"kin"`
	Sex     string `json:"sex"`
	Build   string `json:"build"`
	Look    string `json:"look"`
	Attire  string `json:"attire"`
	Symbol  string `json:"symbol"`
	Element string `json:"element"`
	Temper  string `json:"temper"`
}

// Choices are the values each part of an avatar can take. The first is the
// default.
var Choices = map[string][]string{
	"kin":     {"human", "elf", "dwarf", "beast", "orc", "lizardfolk", "insectoid"},
	"sex":     {"female", "male", "neither"},
	"build":   {"slender", "sturdy", "tall"},
	"look":    {"dawn", "dusk", "moonlit", "bronze"},
	"attire":  {"robe", "armour", "leaves"},
	"symbol":  {"sun", "moon", "tree", "wave", "flame", "peak"},
	"element": {"nature", "water", "fire", "earth"},
	"temper":  {"kind", "stern", "wise"},
}

const maxNameLength = 24 // letters

// Complete fills in what was left out and rejects what does not exist.
func (a *Avatar) Complete() error {
	a.Name, a.Epithet = strings.TrimSpace(a.Name), strings.TrimSpace(a.Epithet)
	if a.Name == "" {
		a.Name = "Eon"
	}
	for _, text := range []string{a.Name, a.Epithet} {
		if utf8.RuneCountInString(text) > maxNameLength {
			return fmt.Errorf("a name can have at most %d letters", maxNameLength)
		}
		if strings.ContainsFunc(text, unicode.IsControl) {
			return errors.New("a name cannot hold control characters")
		}
	}
	for part, value := range map[string]*string{
		"kin": &a.Kin, "sex": &a.Sex, "build": &a.Build, "look": &a.Look,
		"attire": &a.Attire, "symbol": &a.Symbol, "element": &a.Element, "temper": &a.Temper,
	} {
		if *value == "" {
			*value = Choices[part][0]
		}
		if !slices.Contains(Choices[part], *value) {
			return fmt.Errorf("unknown %s %q: choose %s", part, *value, strings.Join(Choices[part], ", "))
		}
	}
	return nil
}

// Tenet is the teaching a god of this element begins with.
func (a *Avatar) Tenet() Tenet {
	return map[string]Tenet{"nature": Woods, "water": Mercy, "fire": Forge, "earth": Harvest}[a.Element]
}

// Power is one way a god can touch the world.
type Power int

const (
	Fertility Power = iota
	Growth
	Hearth
	Rain
	Shield
	Restore
	Wrath
	PowerCount
)

func (p Power) String() string {
	return [...]string{"fertility", "growth", "hearth", "rain", "shield", "restore", "wrath"}[p]
}

type Plea int

const (
	PleaRain Plea = iota
	PleaFood
	PleaWarmth
	PleaWoods
	PleaHealth
	PleaSafety
	PleaCount
)

func (p Plea) String() string {
	return [...]string{"rain", "food", "warmth", "woods", "health", "safety"}[p]
}

// Prayer is a plea still waiting for an answer.
type Prayer struct {
	Plea  Plea  `json:"plea"`
	Until int64 `json:"until"` // day on which people give up
}

// God is one divine self, played by a person or by the world itself. Power, faith
// and knowledge are in milli-units; influence runs from 0 to One and reputation
// from -One to One. While the regions run side by side nobody may change a god.
type God struct {
	// ID counts from 1, so that zero can mean no god.
	ID     int    `json:"id"`
	Avatar Avatar `json:"avatar"`
	// Key is the hash of the secret that proves who plays this god. Empty for a
	// god the world plays itself.
	Key string `json:"key,omitempty"`
	// Steward marks a god the world plays.
	Steward bool  `json:"steward,omitempty"`
	Since   int64 `json:"since"` // day of arrival
	// Away is the day the player left, plus one. Zero while they are here.
	Away int64 `json:"away,omitempty"`
	// Left is how the god stood on that day.
	Left *Standing `json:"left,omitempty"`
	// Bold is set once the god has turned on another, and ends the protection
	// given to newcomers.
	Bold bool `json:"bold,omitempty"`
	// Seat is the region where the god's story began. It is never taken away.
	Seat int `json:"seat"`

	Power      int64            `json:"power"`
	Faith      int64            `json:"faith"`
	FaithDay   int64            `json:"faith_day"` // gained yesterday
	Influence  int64            `json:"influence"` // where it is strongest
	Knowledge  int64            `json:"knowledge"`
	Reputation int64            `json:"reputation"`
	Exhaustion int64            `json:"exhaustion"`
	Unlocked   [PowerCount]bool `json:"unlocked"`
	Miracles   int64            `json:"miracles"`
	Answered   int64            `json:"answered"`
	Unanswered int64            `json:"unanswered"`
	// Deeds is the day each was done, plus one. Zero means not yet.
	Deeds [DeedCount]int64 `json:"deeds"`
}

// Standing sums up a god's realm on one day, in whole units.
type Standing struct {
	Towns      int   `json:"towns"`
	People     int64 `json:"people"`
	Faith      int64 `json:"faith"`
	Reputation int64 `json:"reputation"`
	Herds      int64 `json:"herds"` // animals grazing on their land
}

// Standing is how the god does today.
func (g *Globe) Standing(god *God) Standing {
	out := Standing{Faith: god.Faith / One, Reputation: god.Reputation}
	for _, w := range g.Realm(god.ID) {
		out.Towns++
		out.People += w.Settlement.People.Total()
		out.Herds += w.Wild.Herd / One
	}
	return out
}

// MaxPower is how much power the god can hold. It grows with influence.
func (g *God) MaxPower() int64 { return (500 + g.Influence/2) * One }

// Shame changes the god's good name, within its bounds.
func (g *God) Shame(by int64) { g.Reputation = Clamp(g.Reputation-by, -One, One) }

// Grace is what the gods have done to one region and how it stands with them.
type Grace struct {
	Wonder int64 `json:"wonder"` // memory of miracles, 0 to One
	// Days on which lasting miracles end, and the drought that follows called
	// rain.
	RainUntil   int64 `json:"rain_until"`
	DryUntil    int64 `json:"dry_until"`
	ShieldUntil int64 `json:"shield_until"`
	HearthUntil int64 `json:"hearth_until"`
	// StruckUntil is the day from which another god may strike here again.
	StruckUntil int64 `json:"struck_until"`

	Prayers []Prayer         `json:"prayers,omitempty"`
	Quiet   [PleaCount]int64 `json:"quiet"` // day from which each plea may be raised again
	// Counsel is the policy a god has asked the council for, until a day.
	Counsel      Policy `json:"counsel"`
	CounselBy    int    `json:"counsel_by,omitempty"`
	CounselUntil int64  `json:"counsel_until"`
	// Vision is the wonder the ruler has inspired people to build.
	Vision Vision `json:"vision"`

	// Influence and Authority are the ruler's here, 0 to One.
	Influence int64 `json:"influence"`
	Authority int64 `json:"authority"`
	// Flocks is every god with followers here, by rising ID.
	Flocks []Flock `json:"flocks,omitempty"`
	// Holder is the god with the most control, whoever rules in name, and
	// Slipping the months the ruler has not been the holder.
	Holder   int   `json:"holder,omitempty"`
	Slipping int64 `json:"slipping,omitempty"`

	// What the region owes its ruler's account. The gods collect it once a day,
	// when no region is running.
	Renown     int64 `json:"renown,omitempty"`
	Unanswered int64 `json:"unanswered,omitempty"`
}

// Flock is one god's following in one region.
type Flock struct {
	God       int   `json:"god"`
	People    int64 `json:"people"`
	Devotion  int64 `json:"devotion"`  // of everyone together
	Influence int64 `json:"influence"` // how far people live by this god, 0 to One
	Control   int64 `json:"control"`   // how far they would obey, 0 to One
}

// Flock returns a god's following here. It is empty if there is none.
func (g *Grace) Flock(god int) Flock {
	for _, f := range g.Flocks {
		if f.God == god {
			return f
		}
	}
	return Flock{God: god}
}

// Voice is how far the council listens to a god, 0 to One. A ruler speaks through
// priests and temple; anyone else only through those who would follow them.
func (g *Grace) Voice(god, ruler int) int64 {
	if god == ruler {
		return g.Authority
	}
	return g.Flock(god).Control
}
