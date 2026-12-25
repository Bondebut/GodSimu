extends Node3D
## Draws the animals of the region on screen. For every few heads there is one that
## wanders about on land nobody uses, and the beasts of prey are never far from them.

const Models := preload("res://models.gd")
const KINDS := { # standing, grazing, hunting
	"temperate": ["deer", "deer_graze", "wolf"],
	"south": ["antelope", "antelope_graze", "lion"],
	"north": ["reindeer", "reindeer_graze", "snow_wolf"],
}
const HEADS := 14.0 # of the herd for each one that is drawn
const MOST := 48
const MOST_BEASTS := 14
const GROUP := 4 # how many keep together
const STEP := 0.15 # tiles a second
const RUN := 1.4
const ROAM := 0.7 # tiles from the middle of the group
const STAY := 45.0 # seconds before a group moves on
const RAID := 14.0 # seconds that the beasts are among the houses
const LOW := 3 # trees that an animal can still be seen among
const SHY := 6 # tiles they keep away from the middle of the town
const LOOK := 3.0 # seconds between two looks at where there is room
const FORWARD := PI / 4 # which way the models look

@onready var world: Node3D = $"../World"

var kinds: Array = KINDS.temperate
var shown: Array[MultiMeshInstance3D] = [] # one for each kind
var open: PackedInt32Array = [] # tiles where animals can stand
var homes: PackedInt32Array = [] # the tile each group of the herd keeps to
var dens: PackedInt32Array = [] # the same for the beasts of prey, close to a herd
var beasts: Array[Beast] = []
var many := {false: 0, true: 0} # how many there should be, by whether they hunt
var look := 0.0
var raiding := 0.0


class Beast:
	var hunter := false
	var group := 0
	var at := Vector2.ZERO
	var goal := Vector2.ZERO
	var rest := 0.0
	var heading := 0.0
	var stride := 0.0 # how far its legs have come
	var pace := 0.0 # 1 while it walks
	var grazing := false


func setup() -> void:
	kinds = KINDS[world.zone]
	for old in shown:
		old.queue_free()
	shown.clear()
	for key: String in kinds:
		var some := Models.many(key, [])
		some.multimesh = some.multimesh.duplicate()
		some.multimesh.instance_count = 0
		some.multimesh.use_colors = true
		some.multimesh.use_custom_data = true
		some.multimesh.instance_count = MOST
		some.multimesh.visible_instance_count = 0
		some.material_override = Models.dyed(Color.WHITE, false, true)
		some.custom_aabb = AABB(Vector3.ZERO, Vector3(world.width, 9, world.height))
		some.visibility_range_end = 0
		add_child(some)
		shown.append(some)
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
	beast.heading = randf() * TAU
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


## Whether an animal can stand on a tile and be seen there.
func _free(i: int) -> bool:
	return world.looks[i] <= LOW and not int(world.biomes[i]) in [0, world.SEA, world.MOUNTAIN] and _to_town(i) >= SHY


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
		return Vector2(world.centre % world.width, world.centre / world.width) + _any(2.2)
	var home := dens[beast.group] if beast.hunter else homes[beast.group]
	var middle := Vector2(home % world.width, home / world.width)
	for k in 6:
		var spot := middle + _any(ROAM)
		var tile: int = world.land.inside(roundi(spot.x), roundi(spot.y))
		if tile >= 0 and _free(tile):
			return spot
	return middle


## A point at random in a circle as wide as that.
func _any(radius: float) -> Vector2:
	return Vector2.from_angle(randf() * TAU) * sqrt(randf()) * radius


## Open land close to a tile, or the tile itself.
func _near(tile: int) -> int:
	for k in 16:
		var to := Vector2i(tile % int(world.width) + randi_range(-3, 3), tile / int(world.width) + randi_range(-3, 3))
		var i: int = to.y * world.width + to.x
		if i != tile and to.x >= 0 and to.y >= 0 and to.x < world.width and to.y < world.height and _free(i):
			return i
	return tile


func _process(delta: float) -> void:
	if shown.is_empty():
		return
	look -= delta
	raiding = maxf(raiding - delta, 0)
	if not homes.is_empty() and randf() < delta * homes.size() / STAY:
		var group := randi() % homes.size()
		homes[group] = _near(homes[group])
		dens[group] = _near(homes[group])
	var count := [0, 0, 0]
	for beast in beasts:
		_walk(beast, delta)
		var kind := 2 if beast.hunter else 1 if beast.grazing else 0
		if count[kind] >= MOST:
			continue
		var all := shown[kind].multimesh
		var at := Vector3(beast.at.x, world.land.height_at(beast.at.x, beast.at.y), beast.at.y)
		all.set_instance_transform(count[kind], Transform3D(Basis(Vector3.UP, beast.heading - FORWARD), at))
		all.set_instance_color(count[kind], Color.WHITE)
		all.set_instance_custom_data(count[kind], Color(beast.stride, beast.pace, 0, 0))
		count[kind] += 1
	for kind in 3:
		shown[kind].multimesh.visible_instance_count = count[kind]


func _walk(beast: Beast, time: float) -> void:
	var hurry := beast.hunter and raiding > 0
	var way := beast.goal - beast.at
	var step := (RUN if hurry else STEP) * time
	var going := beast.rest <= 0 and way.length() > step
	beast.pace = move_toward(beast.pace, 1.0 if going else 0.0, time * 4)
	if beast.rest > 0:
		beast.rest -= time
		if beast.rest <= 0:
			beast.goal = _place(beast)
		return
	beast.grazing = false
	if going:
		beast.heading = lerp_angle(beast.heading, atan2(-way.y, way.x), minf(time * 5, 1))
		beast.at += way.normalized() * step
		beast.stride += step * 55
		return
	beast.at = beast.goal
	beast.grazing = randf() < 0.7
	beast.rest = randf_range(0.4, 1.5) if hurry else randf_range(5, 16)
