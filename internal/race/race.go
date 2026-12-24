// Package race describes the peoples of the world. A race is data only, so a new
// one is added by adding an entry here.
package race

import (
	"fmt"
	"strings"
)

type ID int

const (
	Human ID = iota
	Elf
	Dwarf
	Orc
	Lizardfolk
	Insectoid
	Count
)

// MaxAge is one more than the oldest age anyone of any race reaches.
const MaxAge = 250

// Race holds the traits of one people. Shares are per thousand of the human
// norm.
type Race struct {
	Key string

	// Adult and Elder are the ages that match 15 and 60 in a human life.
	Adult, Elder int
	// Births is how many children a couple has over a lifetime.
	Births int64

	Farm, Forage, Wood, Build, Mine, Craft, Trade, Learn int64

	// Fish is what they get out of rivers, swamps and the sea, Frail how hard
	// sickness hits them, and Fuel how much they burn to keep warm.
	Fish, Frail, Fuel int64
	// Suits is how much they would like to live in each climate, in the order of
	// world.Zone.
	Suits [3]int

	// KeepWoods is the share of the woods, per thousand, never cleared for
	// fields while food is sufficient.
	KeepWoods int64
	// LikesWoods and LikesRock weigh the land when choosing where to settle.
	LikesWoods, LikesRock int64

	Given, Family []string

	// Paths are what this people's civilization can become.
	Paths [PathCount]Path

	need, ability [MaxAge]int64
}

var races = [Count]Race{
	Human: {
		Key: "human", Adult: 15, Elder: 60, Births: 1000,
		Farm: 1000, Forage: 1000, Wood: 1000, Build: 1000, Mine: 1000, Craft: 1000, Trade: 1000, Learn: 1000,
		Fish: 1000, Frail: 1000, Fuel: 1000, Suits: [3]int{8, 2, 0},
		KeepWoods: 600, LikesWoods: 2, LikesRock: 2,
		Given:  []string{"Alden", "Bram", "Cora", "Dara", "Edwin", "Freya", "Greta", "Hugh", "Isla", "Joss", "Kendra", "Leof", "Mara", "Nell", "Osric", "Petra", "Rowan", "Sela", "Tobin", "Willa"},
		Family: []string{"Ashford", "Barley", "Cartwright", "Dunmore", "Eastwell", "Fielding", "Granger", "Hollis", "Kettering", "Langley", "Marsh", "Norwood", "Oakes", "Pryce", "Redfern", "Stroud", "Thorne", "Underhill", "Weaver", "Yarrow"},
		Paths: [PathCount]Path{
			{Key: "imperial", Habits: [3]Habit{Size, Unity, Learning}, Farm: 50, Build: 150, Mine: 50},
			{Key: "merchant", Habits: [3]Habit{Trading, Plenty, Workshops}, Craft: 80, Trade: 250},
			{Key: "arcane", Habits: [3]Habit{Devotion, Wonder, Learning}, Craft: 50, Faith: 250},
		},
	},
	Elf: {
		Key: "elf", Adult: 22, Elder: 142, Births: 850,
		Farm: 900, Forage: 1500, Wood: 1100, Build: 1000, Mine: 700, Craft: 1100, Trade: 1000, Learn: 1200,
		Fish: 1000, Frail: 900, Fuel: 1000, Suits: [3]int{8, 0, 1},
		KeepWoods: 750, LikesWoods: 5, LikesRock: 1,
		Given:  []string{"Aelin", "Belas", "Caelir", "Daeris", "Elion", "Faelar", "Galan", "Haldis", "Ilyra", "Keleth", "Liriel", "Maeve", "Naelis", "Orin", "Phaera", "Rilien", "Saelis", "Thalia", "Vaeril", "Ylva"},
		Family: []string{"Amberleaf", "Brightwater", "Dawnwhisper", "Evenglade", "Fernsong", "Greenbough", "Highbranch", "Larkspur", "Moonbrook", "Nightbloom", "Rainwillow", "Silverbark", "Starfall", "Sunmeadow", "Swiftbrook", "Thistledown", "Whitebirch", "Windrider"},
		Paths: [PathCount]Path{
			{Key: "high", Habits: [3]Habit{Devotion, Learning, Unity}, Craft: 120, Faith: 150},
			{Key: "guardian", Habits: [3]Habit{Wildness, Wonder, Plenty}, Forage: 200, Wood: 100},
			{Key: "ancient", Habits: [3]Habit{Lineage, Learning, Plenty}, Farm: 80, Build: 80, Craft: 80},
		},
	},
	Dwarf: {
		Key: "dwarf", Adult: 18, Elder: 108, Births: 850,
		Farm: 950, Forage: 800, Wood: 900, Build: 1200, Mine: 1500, Craft: 1300, Trade: 1000, Learn: 1000,
		Fish: 1000, Frail: 800, Fuel: 1000, Suits: [3]int{4, 0, 8},
		KeepWoods: 500, LikesWoods: 2, LikesRock: 6,
		Given:  []string{"Adrik", "Bruni", "Dagna", "Dorin", "Eitri", "Frida", "Gunnar", "Hilda", "Ivar", "Kelda", "Magni", "Nora", "Orsik", "Ragna", "Sigrun", "Thora", "Torbin", "Ulf", "Vigdis", "Yngrid"},
		Family: []string{"Anvilborn", "Blackdelve", "Coalbeard", "Deepforge", "Emberhand", "Flintheart", "Goldvein", "Hammerfell", "Ironfoot", "Kegstone", "Longpick", "Orebreaker", "Rockhelm", "Steelbrow", "Stonebrace", "Underpeak"},
		Paths: [PathCount]Path{
			{Key: "deep", Habits: [3]Habit{Mining, Lineage, Unity}, Mine: 250, Build: 50},
			{Key: "forge", Habits: [3]Habit{Crafts, Devotion, Wonder}, Craft: 200, Faith: 100},
			{Key: "mechanist", Habits: [3]Habit{Workshops, Learning, Size}, Farm: 80, Mine: 100, Craft: 100},
		},
	},
	Orc: {
		Key: "orc", Adult: 13, Elder: 50, Births: 1050,
		Farm: 900, Forage: 1300, Wood: 1200, Build: 1100, Mine: 1200, Craft: 900, Trade: 850, Learn: 800,
		Fish: 900, Frail: 700, Fuel: 850, Suits: [3]int{2, 8, 5},
		KeepWoods: 450, LikesWoods: 3, LikesRock: 4,
		Given:  []string{"Azka", "Bolg", "Drenna", "Garok", "Grishna", "Hruk", "Karga", "Krell", "Lurza", "Mogra", "Nargol", "Orga", "Rukh", "Shagra", "Thokk", "Ugra", "Varok", "Yazga", "Zogar", "Zura"},
		Family: []string{"Ashmaw", "Bonebreaker", "Bloodtusk", "Dustwalker", "Embermane", "Firebrand", "Gorehide", "Ironjaw", "Longstride", "Redhand", "Sandscar", "Skullsplit", "Stonefist", "Stormcaller", "Thunderhoof", "Wolfkin"},
		Paths: [PathCount]Path{
			{Key: "horde", Habits: [3]Habit{Size, Unity, Mining}, Forage: 100, Build: 100, Mine: 100},
			{Key: "shaman", Habits: [3]Habit{Devotion, Wonder, Wildness}, Forage: 80, Faith: 250},
			{Key: "warlord", Habits: [3]Habit{Crafts, Workshops, Lineage}, Mine: 100, Craft: 150},
		},
	},
	Lizardfolk: {
		Key: "lizardfolk", Adult: 14, Elder: 72, Births: 950,
		Farm: 950, Forage: 1200, Wood: 900, Build: 950, Mine: 850, Craft: 950, Trade: 1150, Learn: 1050,
		Fish: 1700, Frail: 400, Fuel: 1200, Suits: [3]int{3, 8, 0},
		KeepWoods: 600, LikesWoods: 3, LikesRock: 1,
		Given:  []string{"Assika", "Chiszek", "Essaru", "Hssarak", "Ixchi", "Kessith", "Lisska", "Mszari", "Nissu", "Ossek", "Qissa", "Rasskin", "Sethis", "Sszara", "Tessik", "Ussha", "Vassir", "Xiska", "Yssel", "Zashi"},
		Family: []string{"Blackwater", "Coldscale", "Deepmarsh", "Eelcatcher", "Fenwatcher", "Greentail", "Heronbane", "Jadecrest", "Longtongue", "Mudborn", "Palmshade", "Reedweaver", "Riverfang", "Stillpool", "Sunbasker", "Tidecaller"},
		Paths: [PathCount]Path{
			{Key: "tide", Habits: [3]Habit{Trading, Plenty, Unity}, Forage: 80, Trade: 200},
			{Key: "marsh", Habits: [3]Habit{Wildness, Lineage, Plenty}, Farm: 80, Forage: 150},
			{Key: "oracle", Habits: [3]Habit{Devotion, Wonder, Learning}, Craft: 50, Faith: 250},
		},
	},
	Insectoid: {
		Key: "insectoid", Adult: 8, Elder: 36, Births: 1000,
		Farm: 1100, Forage: 900, Wood: 1000, Build: 1250, Mine: 1150, Craft: 1000, Trade: 750, Learn: 900,
		Fish: 600, Frail: 1300, Fuel: 1100, Suits: [3]int{4, 7, 0},
		KeepWoods: 500, LikesWoods: 2, LikesRock: 3,
		Given:  []string{"Akrit", "Brrzi", "Chitra", "Drrik", "Ektis", "Ikkari", "Kikzi", "Krrsa", "Likkit", "Mizrik", "Nkrit", "Prikka", "Rrikti", "Skriva", "Tikkar", "Trrza", "Vrixi", "Xikrit", "Zirrik", "Zzaka"},
		Family: []string{"Amberwing", "Broodmound", "Clayhive", "Dewdrinker", "Duskswarm", "Glasswing", "Goldthorax", "Honeyvault", "Ironmandible", "Nectarborn", "Rootdelver", "Silkspinner", "Stonemound", "Sunhive", "Threadleg", "Waxkeeper"},
		Paths: [PathCount]Path{
			{Key: "hive", Habits: [3]Habit{Unity, Size, Plenty}, Farm: 100, Build: 100},
			{Key: "swarm", Habits: [3]Habit{Workshops, Crafts, Mining}, Mine: 120, Craft: 120},
			{Key: "chrysalis", Habits: [3]Habit{Devotion, Wonder, Learning}, Farm: 50, Faith: 250},
		},
	},
}

func init() {
	for id := range races {
		r := &races[id]
		for age := range MaxAge {
			r.need[age], r.ability[age] = 1000, 1000
			switch h := r.HumanAge(age); {
			case h < 5:
				r.need[age], r.ability[age] = 400, 0
			case h < 10:
				r.need[age], r.ability[age] = 700, 0
			case h < 15:
				r.need[age], r.ability[age] = 700, 500
			case h >= 70:
				r.need[age], r.ability[age] = 800, 0
			case h >= 60:
				r.need[age], r.ability[age] = 800, 500
			}
		}
	}
}

func Get(id ID) *Race { return &races[id] }

func Parse(key string) (ID, error) {
	for id := range races {
		if races[id].Key == key {
			return ID(id), nil
		}
	}
	return 0, fmt.Errorf("unknown race %q: choose %s", key, strings.Join(Keys(), ", "))
}

// Keys lists every race by its key.
func Keys() []string {
	var out []string
	for id := range races {
		out = append(out, races[id].Key)
	}
	return out
}

// HumanAge is the age of a human at the same stage of life.
func (r *Race) HumanAge(age int) int {
	if age < r.Adult {
		return age * 15 / r.Adult
	}
	return 15 + (age-r.Adult)*45/(r.Elder-r.Adult)
}

// Pace is how many human years pass in a year of this race at that age, per
// thousand. Chances per year are scaled by it, so that a long life is not also a
// more dangerous or a more fertile one.
func (r *Race) Pace(age int) int64 {
	if age < r.Adult {
		return 15 * 1000 / int64(r.Adult)
	}
	return 45 * 1000 / int64(r.Elder-r.Adult)
}

// Need is the food eaten in a day, milli-rations.
func (r *Race) Need(age int) int64 { return r.need[age] }

// Ability is the work done in a day, milli-worker-days.
func (r *Race) Ability(age int) int64 { return r.ability[age] }
