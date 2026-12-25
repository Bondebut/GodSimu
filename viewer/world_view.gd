extends Node3D
## Shows the land of one region: its ground, and on it the trees, houses and buildings.
## What stands on it is cut into chunks, and only the ones that look different and are
## on screen are put up again, a few at a time. One tile is one unit.

const Text := preload("res://text.gd")
const Models := preload("res://models.gd")
const Land := preload("res://land.gd")
const Life := preload("res://life.gd")
const GRASS := 1
const FOREST := 2
const MOUNTAIN := 3
const SEA := 4
const DESERT := 5
const SWAMP := 6
const TUNDRA := 7

# Ground colour by month, from early spring to late winter.
const LAND_TINT: Array[Color] = [
	Color(0.93, 1.0, 0.9), Color(0.96, 1.04, 0.92), Color(1, 1.05, 0.95),
	Color(1, 1, 0.95), Color(1.05, 1, 0.88), Color(1.1, 1, 0.82),
	Color(1.14, 0.98, 0.78), Color(1.15, 0.92, 0.74), Color(1.08, 0.94, 0.86),
	Color(1, 1, 1), Color(1, 1, 1), Color(1, 1, 1),
]
# Leaves are of a colour between two, by month.
const SPRING: Array[Color] = [Color("7fbf55"), Color("f0a8c0")]
const SUMMER: Array[Color] = [Color("559450"), Color("8eb454")]
const LATE: Array[Color] = [Color("8a7f2c"), Color("b08a30")]
const AUTUMN: Array[Color] = [Color("a8481c"), Color("cf9a2c")]
const WINTER: Array[Color] = [Color("5c4a36"), Color("74604a")]
const LEAVES := [SPRING, SPRING, SUMMER, SUMMER, SUMMER, SUMMER, LATE, AUTUMN, AUTUMN, WINTER, WINTER, WINTER]
const FALLEN: Array[float] = [0.3, 0, 0, 0, 0, 0, 0, 0.1, 0.45, 0.85, 1, 0.8]
# Fields are bare, green, ripe, then stubble under snow.
const CROP_TINT: Array[Color] = [
	Color(0, 0, 0, 0), Color(0.55, 0.75, 0.35, 0.5), Color(0.5, 0.75, 0.3, 0.9),
	Color(0.55, 0.78, 0.3), Color(0.75, 0.8, 0.3), Color(0.9, 0.78, 0.3),
	Color(0.98, 0.8, 0.3), Color(0.98, 0.8, 0.3, 0.7), Color(0.9, 0.75, 0.4, 0.35),
	Color(1, 1, 1, 0.3), Color(1, 1, 1, 0.4), Color(1, 1, 1, 0.2),
]

const SNOW_BY_MONTH: Array[float] = [0.1, 0, 0, 0, 0, 0, 0, 0, 0.05, 0.45, 0.75, 0.45]

const TREES: Array[String] = ["oak_1", "oak_2", "pine_1"]
const NEAR := 15.0 # tiles from the eye within which trees are drawn in full
const FOREST_AROUND := 22 # tiles around the region where there are trees too
const HOUSES := 5 # kinds
## Where houses stand on a tile, from the back to the front, and which are built first.
const PLOTS: Array[Vector3] = [
	Vector3(-0.34, -0.34, 7), Vector3(-0.02, -0.36, 3), Vector3(-0.33, -0.01, 4), Vector3(0.31, -0.33, 8), Vector3(0.0, 0.0, 0),
	Vector3(-0.35, 0.33, 9), Vector3(0.33, 0.01, 1), Vector3(-0.01, 0.34, 2), Vector3(0.2, 0.2, 5), Vector3(0.37, 0.36, 6),
]
const GROVE: Array[Vector2] = [Vector2(-0.27, -0.25), Vector2(0.24, -0.28), Vector2(-0.02, 0.02), Vector2(-0.24, 0.27), Vector2(0.28, 0.25)]
## Who builds their own way. Whoever is not here builds as humans do.
const STYLES: Array[String] = ["elf", "dwarf", "orc", "lizardfolk", "insectoid"]
const RUINS: Array[String] = ["ruin_wall", "ruin_columns", "ruin_stones"]
const RELIC := "ruin_monument" # what a great town leaves behind
const RUIN_LOOK := 3 # tens
const CORN_LOOK := 2
const BUILDING_LOOK := 10000
const SMOKING := {"smithy": Vector3(-0.16, 0.6, -0.17), "smelter": Vector3(-0.14, 0.66, -0.1), "kiln": Vector3(-0.1, 0.56, -0.06)}
const CHUNK := 8 # tiles along each side
const CHUNKS_PER_FRAME := 4

var width := 0
var height := 0
var biomes: Array = []
var looks := PackedInt32Array()
var month := 0
var drought := false
var centre := 0
var zone := "temperate"
var style := "" # of STYLES, for the people who live here
var camp := -1 # where soldiers have cut down the trees for their tents
var relics := {} # tiles in the middle of the ruins of a great town
var land := Land.new()
var around := Node3D.new() # the forest beyond the region
var life := Life.new()

var across := 0 # chunks
var chunks: Array[Node3D] = []
var stale := PackedByteArray() # by chunk
var waiting := false # whether any chunk is stale


func _ready() -> void:
	add_child(land)
	add_child(around)
	add_child(life)


func setup(scene: Dictionary) -> void:
	width = int(scene.width)
	height = int(scene.height)
	biomes = scene.biomes
	zone = Text.zone(int(scene.region), scene)
	style = scene.race if scene.race in STYLES else ""
	centre = int(scene.centre_y) * width + int(scene.centre_x)
	looks.resize(width * height)
	looks.fill(0)
	relics = {}
	camp = -1
	across = ceili(width / float(CHUNK))
	var count := across * ceili(height / float(CHUNK))
	while chunks.size() < count:
		var chunk := Node3D.new()
		chunk.position = Vector3(chunks.size() % across, 0, chunks.size() / across) * CHUNK
		add_child(chunk)
		chunks.append(chunk)
	stale.resize(count)
	land.setup(self, scene)
	_plant_around()
	life.setup(self)
	_show_season()
	_refresh()


func _refresh() -> void:
	stale.fill(1)
	waiting = true


## Applies a frame's changed tiles: index, look, index, look...
func apply(changes: Array) -> void:
	var dug := false # whether a mountain has changed shape
	for i in range(0, changes.size(), 2):
		var tile := int(changes[i])
		var look := int(changes[i + 1])
		if int(biomes[tile]) == MOUNTAIN and (looks[tile] >= 100) != (look >= 100):
			dug = true
		if looks[tile] == look:
			continue
		looks[tile] = look
		land.show_tile(tile)
		_spoil(tile)
	if dug:
		land.raise()
		_refresh()


func _spoil(tile: int) -> void:
	stale[tile / width / CHUNK * across + tile % width / CHUNK] = 1
	waiting = true


## Marks the middle of every ruin on this land that was a great town once.
func show_relics(tiles: Dictionary) -> void:
	for tile: int in tiles.keys() + relics.keys():
		if tiles.has(tile) != relics.has(tile):
			_spoil(tile)
	relics = tiles


## Clears the ground where a camp stands, and lets the trees be seen again after it.
func clear_camp(tile: int) -> void:
	if tile == camp:
		return
	for middle: int in [camp, tile]:
		if middle >= 0:
			for y in range(-2, 3):
				for x in range(-2, 3):
					var near := land.inside(middle % width + x, middle / width + y)
					if near >= 0:
						_spoil(near)
	camp = tile


func show_month(new_month: int, in_drought: bool) -> void:
	if month != new_month or drought != in_drought:
		month = new_month
		drought = in_drought
		_show_season()


func _process(_delta: float) -> void:
	if not waiting:
		return
	var eye := get_viewport().get_camera_3d()
	var order: Array = []
	for i in stale.size():
		if stale[i] != 0:
			order.append(i)
	waiting = not order.is_empty()
	if eye != null: # the nearest first
		var here := eye.global_position
		order.sort_custom(func(a: int, b: int): return here.distance_squared_to(chunks[a].position) < here.distance_squared_to(chunks[b].position))
	for i: int in order.slice(0, CHUNKS_PER_FRAME):
		stale[i] = 0
		_build(i)


func tile_position(index: int) -> Vector3:
	var x := index % width
	var y := index / width
	return Vector3(x, land.height_at(x, y), y)


## The tile where a line from the eye meets the land, or -1.
func tile_along(from: Vector3, way: Vector3) -> int:
	var at := from
	for k in 600:
		at = from + way * k * 0.2
		if at.y < land.height_at(at.x, at.z):
			return land.inside(roundi(at.x), roundi(at.z))
	return -1


func is_ruin(tile: int) -> bool:
	return looks[tile] / 10 == RUIN_LOOK


func village_position() -> Vector3:
	return tile_position(centre)


func _show_season() -> void:
	var tint := LAND_TINT[month]
	if drought:
		tint *= Color(1.15, 0.92, 0.7)
	land.show_season(tint, CROP_TINT[month])
	Models.show_season(tint, CROP_TINT[month])
	RenderingServer.global_shader_parameter_set("snow", _snow())
	var warm := zone == "south" # where leaves neither turn nor fall
	for k in 2:
		var leaf: Color = SUMMER[k] if warm else LEAVES[month][k]
		RenderingServer.global_shader_parameter_set(["leaf_one", "leaf_two"][k], leaf.srgb_to_linear())
	RenderingServer.global_shader_parameter_set("leaf_fallen", 0.0 if warm else FALLEN[month])


## The south hardly sees any, and the north has more of it.
func _snow() -> float:
	match zone:
		"south": return SNOW_BY_MONTH[month] * 0.15
		"north": return minf(SNOW_BY_MONTH[month] * 1.25, 0.95)
	return SNOW_BY_MONTH[month]


## Puts up everything that stands in a chunk.
func _build(chunk: int) -> void:
	var node := chunks[chunk]
	for old in node.get_children():
		node.remove_child(old)
		old.queue_free()
	var places := {} # model to where it stands
	var x := chunk % across * CHUNK
	var y := chunk / across * CHUNK
	for row in range(y, mini(y + CHUNK, height)):
		for column in range(x, mini(x + CHUNK, width)):
			_fill(node, row * width + column, places)
	for key: String in places:
		var some: Array[Transform3D] = []
		some.assign(places[key])
		if key in TREES:
			_plant(node, key, some)
		elif key == "corn" or key.begins_with("meadow"):
			var low := Models.many(key, some)
			low.visibility_range_end = NEAR * (1.6 if key == "corn" else 1.1) * (0.5 if OS.has_feature("mobile") else 1.0)
			low.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
			node.add_child(low)
		else:
			node.add_child(Models.many(key, some))


## Trees in full close by, and simpler ones further off.
func _plant(node: Node3D, key: String, places: Array[Transform3D]) -> void:
	var near := Models.many(key, places)
	near.visibility_range_end = NEAR * (0.5 if OS.has_feature("mobile") else 1.0)
	node.add_child(near)
	var far := Models.many(key + "_far", places)
	far.visibility_range_begin = near.visibility_range_end
	node.add_child(far)


func _stand(places: Dictionary, key: String, node: Node3D, x: float, y: float, turn := 0.0, size := 1.0) -> void:
	var at := Vector3(x, land.height_at(x, y), y) - node.position
	if not places.has(key):
		places[key] = []
	places[key].append(Transform3D(Basis(Vector3.UP, turn).scaled(Vector3.ONE * size), at))


## What a building looks like among the people who live here.
func model_of(key: String) -> String:
	return style + "_" + key if style != "" and Models.has(style + "_" + key) else key


func _fill(node: Node3D, i: int, places: Dictionary) -> void:
	var x := i % width
	var y := i / width
	var look := looks[i]
	if look >= BUILDING_LOOK:
		var key: String = Text.BUILDING_BY_NUMBER[look / BUILDING_LOOK]
		_stand(places, model_of(key), node, x, y)
		if SMOKING.has(key):
			var smoke := _smoke()
			smoke.position = Vector3(x, land.height_at(x, y), y) - node.position + SMOKING[key]
			node.add_child(smoke)
		return
	if look >= 100:
		for n in PLOTS.size():
			var plot := PLOTS[n]
			if plot.z >= look / 100:
				continue
			var h := hash(i * 16 + n)
			_stand(places, model_of("house_%d" % (h / 49 % HOUSES + 1)), node, x + plot.x + (h % 7 - 3) * 0.012, y + plot.y + (h / 7 % 7 - 3) * 0.012, (h / 343 % 5 - 2) * 0.09, 1.12)
		return
	if int(biomes[i]) in [0, SEA, MOUNTAIN]:
		return
	var trees := look % 10
	var hashed := hash(i)
	if look / 10 == CORN_LOOK and _dry(x, y):
		_stand(places, "corn", node, x, y)
	elif look < 10 and int(biomes[i]) == GRASS and hashed / 11 % 10 < 7:
		_stand(places, "meadow_%d" % (hashed / 110 % 4 + 1), node, x, y, hashed / 7 % 4 * PI / 2)
	if is_ruin(i):
		if relics.has(i):
			_stand(places, RELIC, node, x, y)
			return
		_stand(places, RUINS[hashed % RUINS.size()], node, x, y, hashed / 7 % 4 * PI / 2)
		trees = mini(trees, 2)
	if camp >= 0 and (Vector2i(x, y) - Vector2i(camp % width, camp / width)).length() < 2.5:
		return
	_grow(places, node, i, x, y, trees)


## Whether no corner of a tile lies in the river.
func _dry(x: int, y: int) -> bool:
	for by: Vector2 in [Vector2(-0.45, -0.45), Vector2(0.45, -0.45), Vector2(-0.45, 0.45), Vector2(0.45, 0.45)]:
		if land.height_at(x + by.x, y + by.y) < -0.03:
			return false
	return true


func _grow(places: Dictionary, node: Node3D, seed_: int, x: int, y: int, trees: int) -> void:
	if trees == 0:
		return
	var hashed := hash(seed_)
	var count := (trees + 1) / 2
	for n in GROVE.size():
		if (n * 3 + hashed) % GROVE.size() >= count:
			continue
		var h := hash(seed_ * 16 + n)
		var size := (0.8 + 0.05 * trees) * (0.8 + (h / 289 % 9) * 0.05)
		var key := "pine_1" if h / 2023 % 4 == 0 else TREES[h / 8092 % 2]
		_stand(places, key, node, x + GROVE[n].x + (h % 17 - 8) * 0.022, y + GROVE[n].y + (h / 17 % 17 - 8) * 0.022, h % 63 * 0.1, size)


## The forest beyond the region, which never changes.
func _plant_around() -> void:
	for old in around.get_children():
		old.queue_free()
	var far := FOREST_AROUND / 2 if OS.has_feature("mobile") else FOREST_AROUND
	for top in range(-far, height + far, CHUNK * 2):
		for left in range(-far, width + far, CHUNK * 2):
			var node := Node3D.new()
			node.position = Vector3(left, 0, top)
			var places := {}
			for y in range(top, mini(top + CHUNK * 2, height + far)):
				for x in range(left, mini(left + CHUNK * 2, width + far)):
					var kind: int = land.kinds[(y + Land.MARGIN) * land.across + x + Land.MARGIN]
					if land.inside(x, y) < 0 and kind in [GRASS, FOREST]:
						_grow(places, node, (y + 999) * 9999 + x, x, y, 6 if kind == FOREST else hash(y * 999 + x) % 2)
			if places.is_empty():
				node.free()
				continue
			for key: String in places:
				var some: Array[Transform3D] = []
				some.assign(places[key])
				var trees := Models.many(key + "_far", some)
				trees.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
				node.add_child(trees)
			around.add_child(node)


func _smoke() -> CPUParticles3D:
	var smoke := CPUParticles3D.new()
	smoke.amount = 10
	smoke.lifetime = 4
	smoke.preprocess = 4
	smoke.direction = Vector3(0.3, 1, 0.1)
	smoke.spread = 8
	smoke.gravity = Vector3(0.03, 0, 0.01)
	smoke.initial_velocity_min = 0.1
	smoke.initial_velocity_max = 0.15
	smoke.scale_amount_min = 0.8
	smoke.scale_amount_max = 1.2
	var grow := Curve.new()
	grow.add_point(Vector2(0, 0.3))
	grow.add_point(Vector2(1, 1))
	smoke.scale_amount_curve = grow
	var fade := Gradient.new()
	fade.colors = PackedColorArray([Color(0.75, 0.74, 0.72, 0.0), Color(0.75, 0.74, 0.72, 0.42), Color(0.85, 0.85, 0.85, 0.0)])
	fade.offsets = PackedFloat32Array([0, 0.12, 1])
	smoke.color_ramp = fade
	smoke.mesh = Puff.quad()
	smoke.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	smoke.visibility_range_end = 26
	return smoke


## A soft round spot that always faces the eye.
class Puff:
	static var made: QuadMesh

	static func quad() -> QuadMesh:
		if made == null:
			made = QuadMesh.new()
			made.size = Vector2(0.26, 0.26)
			var look := StandardMaterial3D.new()
			var soft := GradientTexture2D.new()
			soft.fill = GradientTexture2D.FILL_RADIAL
			soft.fill_from = Vector2(0.5, 0.5)
			soft.fill_to = Vector2(1.0, 0.5)
			soft.gradient = Gradient.new()
			soft.gradient.colors = PackedColorArray([Color.WHITE, Color(1, 1, 1, 0)])
			look.albedo_texture = soft
			look.transparency = BaseMaterial3D.TRANSPARENCY_ALPHA
			look.billboard_mode = BaseMaterial3D.BILLBOARD_PARTICLES
			look.vertex_color_use_as_albedo = true
			made.material = look
		return made
