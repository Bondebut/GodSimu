package economy

import "github.com/Bondebut/GodSimu/internal/world"

// Ground is what a wonder needs around it besides the art and the people.
type Ground struct {
	Near  world.BuildingKind
	Woods int64 // least forest cover, percent
}

var grounds = [world.WonderCount]Ground{
	world.WorldTree - world.WorldTree:    {Near: world.Temple, Woods: 50},
	world.Lighthouse - world.WorldTree:   {Near: world.Harbour},
	world.WorldForge - world.WorldTree:   {Near: world.Smithy},
	world.GreatLibrary - world.WorldTree: {Near: world.School},
	world.SkyGarden - world.WorldTree:    {Near: world.Granary},
	world.Cathedral - world.WorldTree:    {Near: world.Temple},
}

// GroundFor is what a wonder needs around it.
func GroundFor(kind world.BuildingKind) Ground { return grounds[kind-world.WorldTree] }

// Lack is one reason why a wonder cannot be begun in a town yet.
type Lack string

const (
	LackArt       Lack = "art"
	LackPeople    Lack = "people"
	LackNear      Lack = "near"
	LackWoods     Lack = "woods"
	LackWorkshops Lack = "workshops" // to make what it is built of
)

// Lacks lists everything a town still has to have before it can begin a wonder.
func Lacks(w *world.State, kind world.BuildingKind) []Lack {
	var out []Lack
	s, plan, ground := &w.Settlement, &Blueprints[kind], GroundFor(kind)
	if !s.Knows(Calls[kind] - 1) {
		out = append(out, LackArt)
	}
	if s.People.Total() < plan.People {
		out = append(out, LackPeople)
	}
	if s.Has(ground.Near) == 0 {
		out = append(out, LackNear)
	}
	if w.ForestCover() < ground.Woods {
		out = append(out, LackWoods)
	}
	if s.Has(world.Quarry) == 0 || s.Has(world.Sawmill) == 0 || plan.Cost[world.Iron] > 0 && s.Has(world.Smelter) == 0 {
		out = append(out, LackWorkshops)
	}
	return out
}
