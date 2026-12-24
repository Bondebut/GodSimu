package race

// Habit is one trait of how a civilization lives.
type Habit int

const (
	Size Habit = iota
	Unity
	Learning
	Trading
	Plenty
	Devotion
	Wonder
	Wildness
	Lineage
	Mining
	Crafts
	Workshops
	HabitCount
)

func (h Habit) String() string {
	return [...]string{"size", "unity", "learning", "trading", "plenty", "devotion", "wonder", "wildness", "lineage", "mining", "crafts", "workshops"}[h]
}

const PathCount = 3

// Path is one form a people's civilization can grow into. It is reached by
// living in a certain way for years.
type Path struct {
	Key    string
	Habits [3]Habit
	// Gains on top of what the race can do, per thousand of the norm.
	Farm, Forage, Wood, Build, Mine, Craft, Trade int64
	// Faith is the extra faith believers give.
	Faith int64
}
