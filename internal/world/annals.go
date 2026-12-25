package world

import (
	"slices"
	"strconv"
)

// Entry is one line in the history of a town or of the world.
type Entry struct {
	ID      int64            `json:"i"`
	Day     int64            `json:"d"`
	Kind    string           `json:"k"`
	Name    string           `json:"n,omitempty"`
	Payload map[string]int64 `json:"p,omitempty"`
	Gods    []int            `json:"g,omitempty"`
	// Region is where it happened, plus one, in the history of the world. A town
	// knows where it is.
	Region int `json:"r,omitempty"`
}

// Annals is a history, oldest line first.
type Annals struct {
	Entries []Entry `json:"entries,omitempty"`
	// Written is how many lines there have ever been. The last one has that ID.
	Written int64 `json:"written,omitempty"`
	// Told are the firsts that are over, by kind and sort. What was reached before
	// anyone kept a history counts too.
	Told map[string]bool `json:"told,omitempty"`
}

// Pages is how many lines a history has room for. Once it is full, the oldest of
// those that matter least is forgotten for every new one.
const Pages = 160

// weights is how much each kind of news matters to those who come after, in the
// town it happened in. What is not listed is not written down.
var weights = map[string]int{
	"SETTLEMENT_FOUNDED": 3, "TOWN_FELL": 3, "TIER_CHANGED": 3, "ERA_BEGAN": 3, "CIVILIZATION_EVOLVED": 3,
	"RUINS_FOUND": 3, "UPRISING": 3, "LAND_CHANGED_HANDS": 3,
	"DISCOVERY": 2, "SCHISM": 2, "GOVERNMENT_CHANGED": 2, "PLAGUE_ENDED": 2, "VEIN_FOUND": 2, "WELLSPRING": 2,
	"BUILDING_DONE": 2, "FIGURE_ROSE": 2, "FIGURE_DIED": 2, "STRIFE": 2, "PLOT": 2,
	"HARVEST": 1, "MIRACLE": 1, "NEW_LEADER": 1, "FIGURE_LEFT": 1, "FIGURE_CAME": 1, "RIOT": 1, "STRIKE": 1,
	"FOOD_SHORTAGE": 1, "FLOOD": 1, "STORM": 1, "QUAKE": 1, "WILDFIRE": 1, "BITTER_WINTER": 1, "WOLVES": 1,
	"HERDS_GONE": 1, "HERDS_BACK": 1,
	"TOWN_TAKEN": 3, "TOWN_FREED": 3, "SIEGE_BEGAN": 2, "SIEGE_LIFTED": 2, "BATTLE": 2, "ARMY_LOST": 2, "ARMY_LEFT": 1, "ARMY_HOME": 1,
}

// renown is the same for the history of the world.
var renown = map[string]int{
	"FEAT": 3, "WONDER_DONE": 3, "WONDER_FELL": 3, "WAR": 3, "TOWN_FELL": 3, "ERA_BEGAN": 3, "TIER_CHANGED": 3,
	"GOD_ARRIVED": 2, "COLONY": 2, "PEACE": 2, "ALLIANCE": 2, "VASSAL": 2, "VASSAL_TURNED": 2, "REBELLION": 2,
	"DISCOVERY": 2, "UPRISING": 2, "LAND_CHANGED_HANDS": 2, "TOWN_TAKEN": 3, "TOWN_FREED": 2, "SIEGE_BEGAN": 1, "BATTLE": 1,
	"RUINS_FOUND": 1, "GOVERNMENT_CHANGED": 1,
	"TRADE_PACT": 1, "ENEMIES": 1, "CONTRACT_BROKEN": 1, "VASSAL_LEFT": 1, "ECLIPSE": 1, "COMET": 1,
}

// firsts are the kinds of news of which only the first of its sort is remembered,
// by the part of the payload that tells one sort from another. A town keeps its own
// firsts, and the world remembers who was first of all.
var firsts = map[string]string{
	"HARVEST": "", "BUILDING_DONE": "building", "MIRACLE": "power", "TIER_CHANGED": "to", "ERA_BEGAN": "era", "DISCOVERY": "art",
}

// write adds a line if it is worth one.
func (a *Annals) write(e Entry, weights map[string]int) {
	weight := weights[e.Kind]
	if weight == 0 || e.Kind == "TIER_CHANGED" && e.Payload["to"] < e.Payload["from"] {
		return // nobody boasts of having been bigger
	}
	if key, once := firsts[e.Kind]; once && a.over(e.Kind, e.Payload[key]) {
		return
	}
	if e.Kind == "SETTLEMENT_FOUNDED" {
		a.Told = nil // a new town has everything before it
	}
	if len(a.Entries) >= Pages {
		drop := 0
		for i := range a.Entries {
			if weights[a.Entries[i].Kind] < weights[a.Entries[drop].Kind] {
				drop = i
			}
		}
		if weight < weights[a.Entries[drop].Kind] {
			return
		}
		a.Entries = slices.Delete(a.Entries, drop, drop+1)
	}
	a.Written++
	e.ID = a.Written
	a.Entries = append(a.Entries, e)
}

// over marks a first as past, and reports whether it was already.
func (a *Annals) over(kind string, sort int64) bool {
	key := kind + " " + strconv.FormatInt(sort, 10)
	if a.Told[key] {
		return true
	}
	if a.Told == nil {
		a.Told = map[string]bool{}
	}
	a.Told[key] = true
	return false
}

// After lists the lines written since the one with a given ID.
func (a *Annals) After(id int64) []Entry {
	i := len(a.Entries)
	for i > 0 && a.Entries[i-1].ID > id {
		i--
	}
	return a.Entries[i:]
}

// Record writes a line in the history of the region without telling anyone.
func (w *State) Record(day int64, name, kind string, payload map[string]int64) {
	w.Annals.write(Entry{Day: day, Kind: kind, Name: name, Payload: payload}, weights)
}

// Chronicle takes up into the history of the world what the towns have written down
// since the last time, if the world has reason to remember it.
func (g *Globe) Chronicle() {
	if g.Read == nil {
		g.Read = make([]int64, len(g.Regions))
	}
	for i, w := range g.Regions {
		for _, e := range w.Annals.After(g.Read[i]) {
			e.Region = i + 1
			g.Annals.write(e, renown)
		}
		g.Read[i] = w.Annals.Written
	}
}
