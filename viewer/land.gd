extends Node3D
## The ground of a region and of what lies around it, as one height field that a shader
## covers, and the water in it. One tile is one unit, and tile (0, 0) lies at the origin.

const SURFACES := {
	"grass": preload("res://surfaces/grass.png"), "leaves": preload("res://surfaces/forest.png"),
	"rock": preload("res://surfaces/rock.png"), "soil": preload("res://surfaces/soil.png"),
	"sand": preload("res://surfaces/sand.png"), "cobble": preload("res://surfaces/cobble.png"),
	"noise": preload("res://surfaces/noise.png"),
}
const MARGIN := 48 # tiles that are shown on every side of the region
const FINE := 3 # corners to a tile
const PATCH := 16 # tiles along each side of what is drawn at once
const LEVEL := -0.07 # of the water
const COARSE := 4 # tiles to a cell of the map of the world
const HILLS := 0.55

var world: Node3D
var across := 0 # tiles, margins included
var wide := 0 # corners
var height := PackedFloat32Array()
var kinds := PackedByteArray() # what lies on every tile, margins included
var ground := ShaderMaterial.new()
var water := ShaderMaterial.new()
var looks: Array[Image] = []
var pictures: Array[ImageTexture] = []
var stale := false


func _init() -> void:
	ground.shader = preload("res://land.gdshader")
	water.shader = preload("res://water.gdshader")
	for key: String in SURFACES:
		ground.set_shader_parameter(key, SURFACES[key])
	water.set_shader_parameter("noise", SURFACES.noise)
	for material: ShaderMaterial in [ground, water]:
		material.set_shader_parameter("clouds", SURFACES.noise)


func setup(of: Node3D, scene: Dictionary) -> void:
	world = of
	across = world.width + MARGIN * 2
	_survey(scene)
	looks.clear()
	pictures.clear()
	for k in 3:
		looks.append(Image.create_empty(across, across, false, Image.FORMAT_RGBA8))
	for i in kinds.size():
		var at := Vector2i(i % across, i / across)
		var tile := inside(at.x - MARGIN, at.y - MARGIN)
		if tile >= 0:
			show_tile(tile)
		else:
			_write(at, kinds[i], 0, 6 if kinds[i] == world.FOREST else 0)
	for k in 3:
		pictures.append(ImageTexture.create_from_image(looks[k]))
		ground.set_shader_parameter(["wet", "used", "lived"][k], pictures[k])
	water.set_shader_parameter("wet", pictures[0])
	for material: ShaderMaterial in [ground, water]:
		material.set_shader_parameter("across", float(across))
		material.set_shader_parameter("margin", float(MARGIN))
	ground.set_shader_parameter("fine", float(FINE))
	water.set_shader_parameter("level", LEVEL)
	if get_child_count() == 0:
		_lay()
	raise()


## The tile of the region at a place, or -1.
func inside(x: int, y: int) -> int:
	return y * world.width + x if x >= 0 and y >= 0 and x < world.width and y < world.height else -1


## Around the region the map of the world tells what there is, and past its edge is the sea.
func _survey(scene: Dictionary) -> void:
	kinds.resize(across * across)
	var cells := int(world.width) / COARSE
	var cols := int(scene.cols)
	var rows := int(scene.rows)
	var span := int(scene.span) if scene.span > 0 else cols
	var region := int(scene.region)
	var home := region % cols / span # the continent
	for y in across:
		for x in across:
			var tile := inside(x - MARGIN, y - MARGIN)
			if tile >= 0:
				kinds[y * across + x] = int(world.biomes[tile])
				continue
			var rough := hash(y * across + x) # a ragged border
			var column := floori((x - MARGIN + rough % 3 - 1) / float(COARSE)) + region % cols * cells
			var row := floori((y - MARGIN + rough / 3 % 3 - 1) / float(COARSE)) + region / cols * cells
			var on := column >= home * span * cells and column < (home + 1) * span * cells and row >= 0 and row < rows * cells
			kinds[y * across + x] = int(scene.land[row * cols * cells + column]) if on else world.SEA


func show_tile(i: int) -> void:
	var look: int = world.looks[i]
	_write(Vector2i(i % world.width, i / world.width) + Vector2i(MARGIN, MARGIN), int(world.biomes[i]), look, 0 if look >= 100 else look % 10)


func _write(at: Vector2i, biome: int, look: int, trees: int) -> void:
	var kind := look % 100 / 10 if look < 100 else 0
	var town := 1.0 if look >= 100 and biome != world.MOUNTAIN else 0.0
	looks[0].set_pixelv(at, Color(float(biome == 0), float(biome == world.SEA), float(biome == world.FOREST and look < 100 and kind != 1 and kind != 2), float(biome == world.DESERT)))
	looks[1].set_pixelv(at, Color(float(biome == world.SWAMP), float(biome == world.TUNDRA), float(kind == 2), float(kind == 1)))
	looks[2].set_pixelv(at, Color(town, trees / 10.0, float(kind == world.RUIN_LOOK), float(biome == world.MOUNTAIN)))
	stale = true


func show_season(tint: Color, crop: Color) -> void:
	ground.set_shader_parameter("land", Vector3(tint.r, tint.g, tint.b))
	ground.set_shader_parameter("crop", crop)


func _process(_delta: float) -> void:
	if stale:
		stale = false
		for k in 3:
			pictures[k].update(looks[k])


## How high the land is at a place counted in tiles.
func height_at(x: float, y: float) -> float:
	var u := clampf((x + 0.5 + MARGIN) * FINE, 0, wide - 1.001)
	var v := clampf((y + 0.5 + MARGIN) * FINE, 0, wide - 1.001)
	var at := int(v) * wide + int(u)
	var s := u - int(u)
	return lerpf(lerpf(height[at], height[at + 1], s), lerpf(height[at + wide], height[at + wide + 1], s), v - int(v))


## Tiles to the nearest one that is not of a kind, up to 9.
func _depth(of: Callable) -> Image:
	var deep := PackedFloat32Array()
	deep.resize(across * across)
	for i in deep.size():
		deep[i] = 9.0 if of.call(i) else 0.0
	for turn in 2: # there and back
		for n in deep.size():
			var i := n if turn == 0 else deep.size() - 1 - n
			if deep[i] == 0:
				continue
			var back := -1 if turn == 0 else 1
			var x := i % across
			var least := deep[i]
			if x + back >= 0 and x + back < across:
				least = minf(least, deep[i + back] + 1)
			var row := i + back * across
			if row >= 0 and row < deep.size():
				least = minf(least, deep[row] + 1)
				if x > 0:
					least = minf(least, deep[row - 1] + 1.4)
				if x < across - 1:
					least = minf(least, deep[row + 1] + 1.4)
			deep[i] = least
	return Image.create_from_data(across, across, false, Image.FORMAT_RF, deep.to_byte_array())


## Mountains are higher the further in they are, broken up by ridges. Around the town the
## land is level, and further out it rolls.
func raise() -> void:
	wide = across * FINE
	var mountain := _depth(func(i: int) -> bool:
		if kinds[i] != world.MOUNTAIN:
			return false
		var tile := inside(i % across - MARGIN, i / across - MARGIN)
		return tile < 0 or world.looks[tile] < 100) # a quarry or a mine is cut into its foot
	var river := _depth(func(i: int) -> bool: return kinds[i] == 0 or kinds[i] == world.SEA)
	mountain.resize(wide, wide, Image.INTERPOLATE_CUBIC)
	river.resize(wide, wide, Image.INTERPOLATE_CUBIC)
	var far := mountain.get_data().to_float32_array()
	var wet := river.get_data().to_float32_array()
	var ridges := FastNoiseLite.new()
	ridges.noise_type = FastNoiseLite.TYPE_SIMPLEX_SMOOTH
	ridges.fractal_type = FastNoiseLite.FRACTAL_RIDGED
	ridges.fractal_octaves = 5
	ridges.frequency = 0.17 / FINE
	ridges.seed = world.centre
	var hills := FastNoiseLite.new()
	hills.frequency = 0.045 / FINE
	hills.fractal_octaves = 2
	hills.seed = world.centre + 1
	height.resize(wide * wide)
	var town := Vector2(world.centre % world.width + MARGIN + 0.5, world.centre / world.width + MARGIN + 0.5) * FINE
	for y in wide:
		for x in wide:
			var i := y * wide + x
			var out := (Vector2(x, y) - town).length() / FINE
			var up := 0.0
			if out > 7:
				up = (hills.get_noise_2d(x, y) + 0.35) * HILLS * smoothstep(7, 18, out)
				up = maxf(up, 0)
			if wet[i] > 0.02:
				up = lerpf(up, 0, smoothstep(0.0, 0.3, wet[i]))
				up -= 0.55 * smoothstep(0.18, 1.6, wet[i]) + 0.12 * smoothstep(0.1, 0.5, wet[i])
			var deep := far[i] - 0.4
			if deep > 0:
				var ridge := ridges.get_noise_2d(x, y) * 0.5 + 0.5
				up += pow(deep, 0.85) * (0.2 + 1.5 * ridge * ridge) * 1.05
			height[i] = up
	var picture := Image.create_from_data(wide, wide, false, Image.FORMAT_RF, height.to_byte_array())
	picture.convert(Image.FORMAT_RH) # the finest that every phone can blend
	var texture := ImageTexture.create_from_image(picture)
	ground.set_shader_parameter("heights", texture)
	water.set_shader_parameter("heights", texture)


## Lays out the grid: finer inside the region than around it.
func _lay() -> void:
	var near := _grid(FINE)
	var far := _grid(1)
	for y in range(-MARGIN, world.height + MARGIN, PATCH):
		for x in range(-MARGIN, world.width + MARGIN, PATCH):
			var patch := MeshInstance3D.new()
			var close: bool = x >= -PATCH and y >= -PATCH and x <= world.width and y <= world.height
			patch.mesh = near if close else far
			patch.material_override = ground
			patch.position = Vector3(x - 0.5, 0, y - 0.5)
			patch.custom_aabb = AABB(Vector3(0, -2, 0), Vector3(PATCH, 11, PATCH))
			if not close:
				patch.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
			add_child(patch)
	var sheet := MeshInstance3D.new()
	var flat := PlaneMesh.new()
	flat.size = Vector2(across, across)
	sheet.mesh = flat
	sheet.material_override = water
	sheet.position = Vector3(world.width / 2.0 - 0.5, LEVEL, world.height / 2.0 - 0.5)
	sheet.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	add_child(sheet)


## A square of corners, with a skirt that hides the gap to a neighbour less fine.
func _grid(fine: int) -> ArrayMesh:
	var n := PATCH * fine
	var points := PackedVector3Array()
	var order := PackedInt32Array()
	for y in range(-1, n + 2):
		for x in range(-1, n + 2):
			var at := Vector3(clampi(x, 0, n), 0, clampi(y, 0, n)) / fine
			at.y = -0.6 if x < 0 or y < 0 or x > n or y > n else 0.0
			points.append(at)
	var row := n + 3
	for y in n + 2:
		for x in n + 2:
			var i := y * row + x
			order.append_array([i, i + 1, i + row, i + 1, i + row + 1, i + row])
	var parts := []
	parts.resize(Mesh.ARRAY_MAX)
	parts[Mesh.ARRAY_VERTEX] = points
	parts[Mesh.ARRAY_INDEX] = order
	var made := ArrayMesh.new()
	made.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, parts)
	return made
