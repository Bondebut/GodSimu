extends MeshInstance2D
## The ground of one region in one piece: a shader blends what lies on every tile, and
## the mountains are a real height field, drawn from the back to the front.

const GROUND := {
	"grass": preload("res://art/real/ground/grass.png"), "leaves": preload("res://art/real/ground/forest.png"),
	"rock": preload("res://art/real/ground/rock.png"), "soil": preload("res://art/real/ground/soil.png"),
	"sand": preload("res://art/real/ground/sand.png"), "cobble": preload("res://art/real/ground/cobble.png"),
	"noise": preload("res://art/real/ground/noise.png"),
}
const STEP := 5 # corners of the height field to a tile
const TALL := 100.0 # pixels that count as a height of 1
const RISE := 39.2 # pixels that a height of one tile takes on the map
const STEEPEST := 6.0
## How the sunlight moves over the land for every tile it goes along y, and how far it sinks.
const SUN_X := -0.58
const SUN_DOWN := 1.61 * RISE

var world: Node2D
var height := PackedFloat32Array() # in pixels, STEP to a tile
var wide := 0 # of the height field
var looks: Array[Image] = []
var pictures: Array[ImageTexture] = []
var stale := false


func _init() -> void:
	material = ShaderMaterial.new()
	material.shader = preload("res://land.gdshader")
	for key: String in GROUND:
		material.set_shader_parameter(key, GROUND[key])
	material.set_shader_parameter("steepest", STEEPEST)


func setup(of: Node2D) -> void:
	world = of
	looks.clear()
	pictures.clear()
	for k in 3:
		looks.append(Image.create_empty(world.width, world.height, false, Image.FORMAT_RGBA8))
		pictures.append(ImageTexture.create_from_image(looks[k]))
		material.set_shader_parameter(["wet", "used", "lived"][k], pictures[k])
	material.set_shader_parameter("size", Vector2(world.width, world.height))
	for i in world.width * world.height:
		show_tile(i)
	raise()


func show_tile(i: int) -> void:
	var at := Vector2i(i % world.width, i / world.width)
	var look: int = world.looks[i]
	var kind := look % 100 / 10 if look < 100 else 0
	var biome := int(world.biomes[i])
	var town := 1.0 if look >= 100 and biome != world.MOUNTAIN else 0.0
	looks[0].set_pixelv(at, Color(float(biome == 0), float(biome == world.SEA), float(biome == world.FOREST and look < 100 and kind != 1 and kind != 2), float(biome == world.DESERT)))
	looks[1].set_pixelv(at, Color(float(biome == world.SWAMP), float(biome == world.TUNDRA), float(kind == 2), float(kind == 1)))
	looks[2].set_pixelv(at, Color(town, 0.0 if look >= 100 else look % 10 / 10.0, float(kind == world.RUIN_LOOK), float(biome == world.MOUNTAIN)))
	stale = true


func show_season(land: Color, crop: Color, snow: float) -> void:
	material.set_shader_parameter("land", Vector3(land.r, land.g, land.b))
	material.set_shader_parameter("crop", crop)
	material.set_shader_parameter("snow", snow)


func _process(_delta: float) -> void:
	if stale:
		stale = false
		for k in 3:
			pictures[k].update(looks[k])


## How high the land is at a place counted in tiles, in pixels.
func height_at(x: float, y: float) -> float:
	var c := clampi(int((x + 0.5) * STEP), 0, wide - 1)
	var r := clampi(int((y + 0.5) * STEP), 0, height.size() / wide - 1)
	return height[r * wide + c]


## Whether a mountain nearer to the eye covers the ground at a point of the map.
func hides(at: Vector2) -> bool:
	var x: float = at.x / 64 + at.y / 32
	var y: float = at.y / 32 - at.x / 64
	for k in range(1, 13):
		if height_at(x + k * 0.25, y + k * 0.25) > k * 8 + 2:
			return true
	return false


## Mountains are higher the further in they are, broken up by ridges.
func raise() -> void:
	var across: int = world.width
	var down: int = world.height
	var deep := PackedFloat32Array()
	deep.resize(across * down)
	for i in deep.size():
		# A quarry or a mine is cut into the foot of the mountain.
		deep[i] = 9.0 if int(world.biomes[i]) == world.MOUNTAIN and world.looks[i] < 100 else 0.0
	for pass_ in 2: # there and back, which is enough for a distance
		for n in deep.size():
			var i := n if pass_ == 0 else deep.size() - 1 - n
			var back := -1 if pass_ == 0 else 1
			var x := i % across
			var y := i / across + back
			var side := x + back
			if side >= 0 and side < across:
				deep[i] = minf(deep[i], deep[i + back] + 1)
			if y >= 0 and y < down:
				deep[i] = minf(deep[i], deep[y * across + x] + 1)
				for e in [-1, 1]:
					if x + e >= 0 and x + e < across:
						deep[i] = minf(deep[i], deep[y * across + x + e] + 1.4)
	var smooth := Image.create_from_data(across, down, false, Image.FORMAT_RF, deep.to_byte_array())
	smooth.resize(across * STEP, down * STEP, Image.INTERPOLATE_CUBIC)
	var far := smooth.get_data().to_float32_array()
	var ridges := FastNoiseLite.new()
	ridges.noise_type = FastNoiseLite.TYPE_SIMPLEX_SMOOTH
	ridges.fractal_type = FastNoiseLite.FRACTAL_RIDGED
	ridges.fractal_octaves = 5
	ridges.frequency = 0.21 / STEP
	ridges.seed = world.centre
	wide = across * STEP
	var tall := down * STEP
	height.resize(wide * tall)
	height.fill(0)
	for i in far.size():
		var inside := far[i] - 0.55
		if inside > 0:
			var ridge := ridges.get_noise_2d(i % wide, i / wide) * 0.5 + 0.5
			height[i] = minf(36 * pow(inside, 0.75) * (0.22 + 1.2 * ridge * ridge) + 5 * inside * ridge, TALL)
	_light(tall)
	_build(tall)


## Writes down the slopes and where the mountains throw their shadow.
func _light(tall: int) -> void:
	var out := PackedByteArray()
	out.resize(wide * tall * 4)
	var shade := PackedFloat32Array() # how high the shadow reaches
	shade.resize(wide * tall)
	var sink := SUN_DOWN / STEP
	var scale_ := STEP / 2.0 / RISE / STEEPEST * 127
	for y in range(tall - 1, -1, -1):
		for x in wide:
			var i := y * wide + x
			var h := height[i]
			var dark := 0.0
			if y < tall - 1:
				var from := x + SUN_X
				var c := maxi(floori(from), 0)
				var t := clampf(from - c, 0, 1)
				var above := i - x + wide
				dark = lerpf(shade[above + c], shade[above + mini(c + 1, wide - 1)], t) - sink
			shade[i] = maxf(h, dark)
			var sun := 255.0
			if dark > h:
				sun = 255 * clampf(1 - (dark - h) / 5, 0, 1)
			var slope_x := height[i + 1 if x < wide - 1 else i] - height[i - 1 if x > 0 else i]
			var slope_y := height[i + wide if y < tall - 1 else i] - height[i - wide if y > 0 else i]
			out[i * 4] = clampi(128 + int(slope_x * scale_), 0, 255)
			out[i * 4 + 1] = clampi(128 + int(slope_y * scale_), 0, 255)
			out[i * 4 + 2] = int(sun)
			out[i * 4 + 3] = int(h / TALL * 255)
	material.set_shader_parameter("relief", ImageTexture.create_from_image(Image.create_from_data(wide, tall, false, Image.FORMAT_RGBA8, out)))


func _build(tall: int) -> void:
	var points := PackedVector2Array()
	var places := PackedVector2Array()
	var order := PackedInt32Array()
	for corner in [Vector2(0, 0), Vector2(world.width, 0), Vector2(world.width, world.height), Vector2(0, world.height)]:
		places.append(corner)
		points.append(_seen(corner, 0))
	order.append_array([0, 1, 2, 0, 2, 3])
	var known := {} # corner to vertex
	for line in range(0, wide + tall - 3): # from the back to the front
		for x in range(maxi(0, line - tall + 2), mini(line, wide - 2) + 1):
			var at := (line - x) * wide + x
			if height[at] + height[at + 1] + height[at + wide] + height[at + wide + 1] <= 0:
				continue
			var four: PackedInt32Array = []
			for i: int in [at, at + 1, at + wide + 1, at + wide]:
				if not known.has(i):
					known[i] = points.size()
					var place := Vector2(i % wide + 0.5, i / wide + 0.5) / STEP
					places.append(place)
					points.append(_seen(place, height[i]))
				four.append(known[i])
			order.append_array([four[0], four[1], four[2], four[0], four[2], four[3]])
	var parts := []
	parts.resize(Mesh.ARRAY_MAX)
	parts[Mesh.ARRAY_VERTEX] = points
	parts[Mesh.ARRAY_TEX_UV] = places
	parts[Mesh.ARRAY_INDEX] = order
	var made := ArrayMesh.new()
	made.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, parts)
	mesh = made


func _seen(place: Vector2, up: float) -> Vector2:
	var p := place - Vector2(0.5, 0.5)
	return Vector2(p.x - p.y, p.x + p.y) * Vector2(32, 16) - Vector2(0, up)
