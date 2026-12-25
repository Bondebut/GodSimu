extends Node2D
## Draws the animals of the region on screen. For every few heads there is one that
## wanders about on land nobody uses, and the beasts of prey are never far from them.

const ART := {
	"temperate": ["deer", "deer_graze", "wolf"],
	"south": [preload("res://art/antelope.svg"), preload("res://art/antelope_graze.svg"), preload("res://art/lion.svg")],
	"north": [preload("res://art/reindeer.svg"), preload("res://art/reindeer_graze.svg"), preload("res://art/snow_wolf.svg")],
}
const SCALE := 0.62
const HEADS := 14.0 # of the herd for each one that is drawn
const MOST := 48
const MOST_BEASTS := 14
const GROUP := 4 # how many keep together
const STEP := 7.0 # pixels a second
const RUN := 60.0
const ROAM := 26.0 # pixels from the middle of the group
const STAY := 45.0 # seconds before a group moves on
const RAID := 14.0 # seconds that the beasts are among the houses
const LOW := 3 # trees that an animal can still be seen among
const SHY := 6 # tiles they keep away from the middle of the town
const LOOK := 3.0 # seconds between two looks at where there is room
const TICK := 0.2 # seconds between two pictures on a phone, to spare the battery

@onready var world: Node2D = $"../World"

var art: Array = ART.temperate
var open: PackedInt32Array = [] # tiles where animals can stand
var homes: PackedInt32Array = [] # the tile each group of the herd keeps to
var dens: PackedInt32Array = [] # the same for the beasts of prey, close to a herd
var beasts: Array[Beast] = []
var many := {false: 0, true: 0} # how many there should be, by whether they hunt
var clock := 0.0
var look := 0.0
var raiding := 0.0


class Beast:
	var hunter := false
	var group := 0
	var at := Vector2.ZERO
	var goal := Vector2.ZERO
	var rest := 0.0
	var left := false # which way it looks
	var grazing := false


func setup() -> void:
	texture_filter = CanvasItem.TEXTURE_FILTER_LINEAR_WITH_MIPMAPS
	art = ART[world.zone]
	open.clear()
	homes.clear()
	dens.clear()
	beasts.clear()
	raiding = 0
	look = 0


## Brings the number of animals up to date.
func show_frame(frame: Dictionary) -> void:
	if open.is_empty() or look <= 0:
		_find_room()
	var room := 0 if open.is_empty() else 1
	many[false] = clampi(ceili(frame.wild.herd / HEADS), 0, MOST) * room
	many[true] = clampi(int(frame.wild.pack), 0, MOST_BEASTS) * room
	for hunter: bool in many:
		var now := beasts.filter(func(b: Beast): return b.hunter == hunter)
		for beast: Beast in now.slice(many[hunter]):
			beasts.erase(beast)
		for i in range(now.size(), many[hunter]):
			_add(hunter, i / GROUP)
	queue_redraw()


func _add(hunter: bool, group: int) -> void:
	while homes.size() <= group:
		homes.append(_new_home(homes.size()))
		dens.append(_near(homes[-1]))
	var beast := Beast.new()
	beast.hunter = hunter
	beast.group = group
	beast.at = _place(beast)
	beast.goal = beast.at
	beast.rest = randf_range(0, 12)
	beast.left = randf() < 0.5
	beast.grazing = randf() < 0.5
	beasts.append(beast)


## The first groups live where people can see them, and the others further out.
func _new_home(group: int) -> int:
	var best := open[randi() % open.size()]
	for k in 60 >> group:
		var tile := open[randi() % open.size()]
		if _to_town(tile) < _to_town(best):
			best = tile
	return best


func _to_town(tile: int) -> int:
	var d := (Vector2i(tile % world.width, tile / world.width) - Vector2i(world.centre % world.width, world.centre / world.width)).abs()
	return maxi(d.x, d.y)


func _find_room() -> void:
	look = LOOK
	open.clear()
	for i in world.looks.size():
		if _free(i):
			open.append(i)
	for g in homes.size():
		if not open.is_empty() and not _free(homes[g]):
			homes[g] = _new_home(g)
			dens[g] = _near(homes[g])


## Whether an animal can stand on a tile and be seen there. Nothing tall may be right
## in front, because animals are drawn over the land.
func _free(i: int) -> bool:
	if world.looks[i] > LOW or int(world.biomes[i]) in [0, world.SEA, world.MOUNTAIN] or _to_town(i) < SHY:
		return false
	var front: int = i + world.width + 1
	return i % world.width == world.width - 1 or front >= world.looks.size() or (world.looks[front] <= LOW and int(world.biomes[front]) != world.MOUNTAIN)


## The beasts of prey come into the town on screen.
func raid() -> void:
	raiding = RAID
	for beast in beasts:
		if beast.hunter:
			beast.rest = 0
			beast.goal = _place(beast)


## Somewhere for an animal to go next: near the rest of its group, or among the
## houses during a raid.
func _place(beast: Beast) -> Vector2:
	if beast.hunter and raiding > 0:
		return world.village_position() + _any(90)
	var middle: Vector2 = world.tile_position(dens[beast.group] if beast.hunter else homes[beast.group])
	for k in 6:
		var spot := middle + _any(ROAM)
		var tile: int = world.tile_at(spot)
		if tile >= 0 and _free(tile):
			return spot
	return middle


## A point at random in a circle as wide as that, seen from the side.
func _any(radius: float) -> Vector2:
	return Vector2.from_angle(randf() * TAU) * Vector2(1, 0.5) * sqrt(randf()) * radius


## Open land close to a tile, or the tile itself.
func _near(tile: int) -> int:
	for k in 16:
		var to := Vector2i(tile % int(world.width) + randi_range(-3, 3), tile / int(world.width) + randi_range(-3, 3))
		var i: int = to.y * world.width + to.x
		if i != tile and to.x >= 0 and to.y >= 0 and to.x < world.width and to.y < world.height and _free(i):
			return i
	return tile


func _process(delta: float) -> void:
	if beasts.is_empty():
		return
	clock += delta
	look -= delta
	if OS.low_processor_usage_mode and clock < TICK:
		return
	raiding = maxf(raiding - clock, 0)
	if randf() < clock * homes.size() / STAY:
		var group := randi() % homes.size()
		homes[group] = _near(homes[group])
		dens[group] = _near(homes[group])
	for beast in beasts:
		_walk(beast, clock)
	clock = 0
	queue_redraw()


func _walk(beast: Beast, time: float) -> void:
	if beast.rest > 0:
		beast.rest -= time
		if beast.rest <= 0:
			beast.goal = _place(beast)
		return
	var hurry := beast.hunter and raiding > 0
	var way := beast.goal - beast.at
	var step := (RUN if hurry else STEP) * time
	beast.grazing = false
	if way.length() > step:
		beast.left = way.x < 0
		beast.at += way.normalized() * step
		return
	beast.at = beast.goal
	beast.grazing = randf() < 0.7
	beast.rest = randf_range(0.4, 1.5) if hurry else randf_range(5, 16)


func _draw() -> void:
	beasts.sort_custom(func(a: Beast, b: Beast): return a.at.y < b.at.y)
	for beast in beasts:
		var kind = art[2] if beast.hunter else art[1] if beast.grazing else art[0]
		if kind is String: # rendered from a model
			var own: Array = world.real[kind]
			var big: Vector2 = own[0].get_size() / world.SHARP
			var foot: Vector2 = own[1] / world.SHARP
			if beast.left:
				draw_texture_rect(own[0], Rect2(beast.at - Vector2(big.x - foot.x, foot.y), Vector2(-big.x, big.y)), false)
			else:
				draw_texture_rect(own[0], Rect2(beast.at - foot, big), false)
			continue
		var picture: Texture2D = kind
		var size := picture.get_size() * SCALE
		# A negative width turns it around.
		draw_texture_rect(picture, Rect2(beast.at - Vector2(size.x / 2, size.y - 1), Vector2(-size.x if beast.left else size.x, size.y)), false)
