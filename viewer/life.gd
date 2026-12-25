extends Node3D
## People who walk between the houses, boats on the river and birds over the land. They
## are only there to be seen, and tell nothing about the simulation but how many live here.

const Models := preload("res://models.gd")
const HEADS := 9.0 # people for each one that is drawn
const MOST := 40
const BOATS := 3
const BIRDS := 9
const STEP := 0.16 # tiles a second
const SAIL := 0.22
const NEAR := 26.0 # tiles from the eye within which people are drawn
const CLOTH: Array[Color] = [Color("b5533c"), Color("4a6f8c"), Color("c9a44a"), Color("6d8a4c"), Color("8a5a7c"), Color("d8cbb0"), Color("7a5a40")]

var world: Node3D
var shown := {} # model to its multimesh
var walkers: Array[Walker] = []
var boats: Array[Walker] = []
var streets: PackedInt32Array = []
var deep := {} # tiles with water on most sides
var people := 0
var time := 0.0
var look := 0.0


class Walker:
	var at := Vector2.ZERO
	var goal := Vector2.ZERO
	var tile := -1
	var before := -1
	var rest := 0.0
	var heading := 0.0
	var color := Color.WHITE


func setup(of: Node3D) -> void:
	world = of
	for old: Node in shown.values():
		old.queue_free()
	shown.clear()
	for part in [["person_1", MOST], ["person_2", MOST], ["boat", BOATS], ["bird", BIRDS]]:
		var some := Models.many(part[0], [])
		some.multimesh = some.multimesh.duplicate()
		some.multimesh.use_custom_data = true
		some.multimesh.use_colors = true # or they come out black
		some.multimesh.instance_count = part[1]
		for i: int in part[1]:
			some.multimesh.set_instance_color(i, Color.WHITE)
		some.multimesh.visible_instance_count = 0
		if part[0].begins_with("person"):
			some.material_override = Models.folk()
		some.custom_aabb = AABB(Vector3.ZERO, Vector3(world.width, 9, world.height))
		add_child(some)
		shown[part[0]] = some
	walkers.clear()
	boats.clear()
	deep.clear()
	for i in world.biomes.size():
		var x: int = i % world.width
		var y: int = i / world.width
		var open := 0
		for by: Vector2i in [Vector2i(1, 0), Vector2i(-1, 0), Vector2i(0, 1), Vector2i(0, -1)]:
			open += int(_wet(x + by.x, y + by.y))
		if _wet(x, y) and open >= 3:
			deep[i] = true
	look = 0


func _wet(x: int, y: int) -> bool:
	var i: int = world.land.inside(x, y)
	return i >= 0 and int(world.biomes[i]) in [0, world.SEA]


func show_people(many: int) -> void:
	people = many


func _process(delta: float) -> void:
	if shown.is_empty():
		return
	time += delta
	look -= delta
	if look <= 0:
		look = 3
		_look_around()
	var eye := get_viewport().get_camera_3d()
	var close: bool = eye != null and eye.global_position.distance_to(world.village_position()) < NEAR
	var count := {"person_1": 0, "person_2": 0}
	for i in walkers.size() if close else 0:
		var one := walkers[i]
		_go(one, STEP, delta, _next_street)
		var key := "person_%d" % (i % 2 + 1)
		var hop := absf(sin(time * 9 + i)) * 0.004 if one.rest <= 0 else 0.0
		_put(key, count[key], one, hop + maxf(world.land.height_at(one.at.x, one.at.y), 0))
		count[key] += 1
	for key: String in count:
		shown[key].multimesh.visible_instance_count = count[key]
	for i in boats.size():
		_go(boats[i], SAIL, delta, _next_water)
		_put("boat", i, boats[i], world.land.LEVEL + sin(time * 1.3 + i) * 0.006, sin(time * 0.9 + i * 2) * 0.05)
	shown.boat.multimesh.visible_instance_count = boats.size()
	var flock: MultiMesh = shown.bird.multimesh
	for i in BIRDS:
		var a := time * 0.16 + i * 0.13 + i % 3 * 0.05
		var round_ := Vector3(cos(a) * (6 + i % 4 * 0.5), 3.4 + sin(time * 0.5 + i) * 0.15, sin(a) * (7 + i % 3 * 0.6))
		var flap := sin(time * 9 + i * 1.7) * 0.8 + 0.5
		flock.set_instance_transform(i, Transform3D(Basis(Vector3.UP, -a - PI / 2) * Basis.from_scale(Vector3(0.5, 0.5 * flap, 0.5)), world.village_position() + round_))
	flock.visible_instance_count = 0 if world.month >= 9 else BIRDS


## Who is where, after houses were built or people have left.
func _look_around() -> void:
	streets.clear()
	for i in world.looks.size():
		if world.looks[i] >= 100 and not int(world.biomes[i]) in [0, world.SEA, world.MOUNTAIN]:
			streets.append(i)
	var many := mini(ceili(people / HEADS), MOST) if not streets.is_empty() else 0
	walkers.resize(mini(walkers.size(), many))
	while walkers.size() < many:
		var one := Walker.new()
		one.tile = streets[randi() % streets.size()]
		one.at = _corner(one.tile)
		one.goal = one.at
		one.color = CLOTH[walkers.size() % CLOTH.size()]
		walkers.append(one)
	var home := Vector2i(world.centre % world.width, world.centre / world.width)
	while boats.size() < BOATS and deep.size() > 6 and people > 60:
		var one := Walker.new()
		var best := 9999
		for k in 30: # the nearest of a few places
			var tile: int = deep.keys()[randi() % deep.size()]
			var far := (Vector2i(tile % world.width, tile / world.width) - home).length_squared()
			if far < best:
				best = far
				one.tile = tile
		one.at = _middle(one.tile)
		one.goal = one.at
		boats.append(one)


func _go(one: Walker, pace: float, delta: float, next: Callable) -> void:
	if one.rest > 0:
		one.rest -= delta
		return
	var way := one.goal - one.at
	if way.length() <= pace * delta:
		one.at = one.goal
		next.call(one)
		return
	one.heading = lerp_angle(one.heading, atan2(-way.y, way.x), minf(delta * (1.2 if pace == SAIL else 6.0), 1))
	one.at += way.normalized() * pace * delta


func _middle(tile: int) -> Vector2:
	return Vector2(tile % world.width, tile / world.width)


## The lanes run between the tiles.
func _corner(tile: int) -> Vector2:
	return _middle(tile) + Vector2(0.5, 0.5) + Vector2(randf_range(-0.05, 0.05), randf_range(-0.05, 0.05))


func _next_street(one: Walker) -> void:
	if randf() < 0.25:
		one.rest = randf_range(1, 6)
	var ways: Array[int] = []
	for by in [1, -1, world.width, -world.width]:
		if streets.has(one.tile + by):
			ways.append(one.tile + by)
	if not streets.has(one.tile):
		one.tile = streets[randi() % streets.size()] if not streets.is_empty() else one.tile
		one.at = _corner(one.tile)
	elif not ways.is_empty():
		one.tile = ways[randi() % ways.size()]
	one.goal = _corner(one.tile)


func _next_water(one: Walker) -> void:
	var ways: Array[int] = []
	for by in [1, -1, world.width, -world.width, world.width + 1, world.width - 1, -world.width - 1, 1 - world.width]:
		if deep.has(one.tile + by) and one.tile + by != one.before:
			ways.append(one.tile + by)
	var to: int = one.before if ways.is_empty() else ways[0]
	var ahead := Vector2.from_angle(-one.heading)
	for tile in ways: # rather straight on than about
		if (_middle(tile) - one.at).normalized().dot(ahead) > (_middle(to) - one.at).normalized().dot(ahead):
			to = tile
	one.before = one.tile
	if to >= 0:
		one.tile = to
	one.goal = _middle(one.tile)


func _put(key: String, i: int, one: Walker, up: float, roll := 0.0) -> void:
	var turn := one.heading + (PI / 2 if key != "boat" else 0.0) # people look the other way than boats
	var all: MultiMesh = shown[key].multimesh
	all.set_instance_transform(i, Transform3D(Basis(Vector3.UP, turn) * Basis(Vector3.RIGHT, roll), Vector3(one.at.x, up, one.at.y)))
	all.set_instance_custom_data(i, one.color)
