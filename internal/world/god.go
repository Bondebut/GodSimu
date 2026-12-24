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
	"kin":     {"human", "elf", "dwarf", "beast"},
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
	PleaCount
)

func (p Plea) String() string { return [...]string{"rain", "food", "warmth", "woods"}[p] }

// Prayer is a plea still waiting for an answer.
type Prayer struct {
	Plea  Plea  `json:"plea"`
	Until int64 `json:"until"` // day on which people give up
}

// God is the player's divine self. Power, faith and knowledge are in milli-units;
// the other attributes run from 0 to One, and reputation from -One to One.
type God struct {
	Avatar     Avatar `json:"avatar"`
	Power      int64  `json:"power"`
	Faith      int64  `json:"faith"`
	FaithDay   int64  `json:"faith_day"` // gained yesterday
	Influence  int64  `json:"influence"`
	Knowledge  int64  `json:"knowledge"`
	Authority  int64  `json:"authority"`
	Reputation int64  `json:"reputation"`
	Exhaustion int64  `json:"exhaustion"`
	Wonder     int64  `json:"wonder"` // memory of miracles, 0 to One

	Unlocked [PowerCount]bool `json:"unlocked"`
	// Days on which lasting miracles end, and the drought that follows called
	// rain.
	RainUntil   int64 `json:"rain_until"`
	DryUntil    int64 `json:"dry_until"`
	ShieldUntil int64 `json:"shield_until"`
	HearthUntil int64 `json:"hearth_until"`

	Prayers []Prayer         `json:"prayers,omitempty"`
	Quiet   [PleaCount]int64 `json:"quiet"` // day from which each plea may be raised again
	// Counsel is the policy the god has asked the council for, until a day.
	Counsel      Policy `json:"counsel"`
	CounselUntil int64  `json:"counsel_until"`

	Miracles   int64 `json:"miracles"`
	Answered   int64 `json:"answered"`
	Unanswered int64 `json:"unanswered"`
}

// MaxPower is how much power the god can hold. It grows with influence.
func (g *God) MaxPower() int64 { return (500 + g.Influence/2) * One }
