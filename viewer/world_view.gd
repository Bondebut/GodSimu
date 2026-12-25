extends Node2D
## Draws the land of one region as an isometric map. It is cut into chunks, and only
## the ones that look different and are on screen are drawn again, a few at a time.

const Text := preload("res://text.gd")
const HALF := Vector2(32, 16)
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
const LEAF_TINT: Array[Color] = [
	Color(1.1, 1.15, 0.9), Color(1.1, 1.2, 0.9), Color(1, 1.1, 0.95),
	Color(1, 1, 1), Color(1, 1, 1), Color(1.05, 1, 0.9),
	Color(1.35, 1.1, 0.8), Color(1.7, 1.0, 0.7), Color(1.5, 0.9, 0.8),
	Color(1.5, 1.2, 1.7), Color(1.7, 1.35, 2.0), Color(1.4, 1.2, 1.5),
]
# Fields are bare, green, ripe, then stubble under snow.
const CROP_TINT: Array[Color] = [
	Color(0, 0, 0, 0), Color(0.55, 0.75, 0.35, 0.5), Color(0.5, 0.75, 0.3, 0.9),
	Color(0.55, 0.78, 0.3), Color(0.75, 0.8, 0.3), Color(0.9, 0.78, 0.3),
	Color(0.98, 0.8, 0.3), Color(0.98, 0.8, 0.3, 0.7), Color(0.9, 0.75, 0.4, 0.35),
	Color(1, 1, 1, 0.3), Color(1, 1, 1, 0.4), Color(1, 1, 1, 0.2),
]

const SNOW_BY_MONTH: Array[float] = [0.1, 0, 0, 0, 0, 0, 0, 0, 0.05, 0.45, 0.75, 0.45]

## Rendered from models by art/models.py, SHARP times as large as they are on the map.
const REAL := "res://art/real/"
const SHARP := 3.0
const OAKS: Array[String] = ["oak_1", "oak_2", "oak_3", "oak_4"]
const PINES: Array[String] = ["pine_1", "pine_2", "pine_3"]
const HOUSES: Array[String] = ["house_1", "house_2", "house_3", "house_4", "house_5"]
## Where houses stand on a tile, from the back to the front, and which are built first.
const PLOTS: Array[Vector3] = [
	Vector3(-0.34, -0.34, 7), Vector3(-0.02, -0.36, 3), Vector3(-0.33, -0.01, 4), Vector3(0.31, -0.33, 8), Vector3(0.0, 0.0, 0),
	Vector3(-0.35, 0.33, 9), Vector3(0.33, 0.01, 1), Vector3(-0.01, 0.34, 2), Vector3(0.2, 0.2, 5), Vector3(0.37, 0.36, 6),
]
const GROVE: Array[Vector2] = [Vector2(-0.27, -0.25), Vector2(0.24, -0.28), Vector2(-0.02, 0.02), Vector2(-0.24, 0.27), Vector2(0.28, 0.25)]
const HOUSE := preload("res://art/house.svg")
## What each people builds its own way. Whoever is not here builds as humans do.
const STYLES := {
	"elf": {"house": preload("res://art/elf/house.svg"), "market": preload("res://art/elf/market.svg"),
		"town_hall": preload("res://art/elf/town_hall.svg"), "temple": preload("res://art/elf/temple.svg")},
	"dwarf": {"house": preload("res://art/dwarf/house.svg"), "market": preload("res://art/dwarf/market.svg"),
		"town_hall": preload("res://art/dwarf/town_hall.svg"), "temple": preload("res://art/dwarf/temple.svg")},
	"orc": {"house": preload("res://art/orc/house.svg"), "market": preload("res://art/orc/market.svg"),
		"town_hall": preload("res://art/orc/town_hall.svg"), "temple": preload("res://art/orc/temple.svg")},
	"lizardfolk": {"house": preload("res://art/lizardfolk/house.svg"), "market": preload("res://art/lizardfolk/market.svg"),
		"town_hall": preload("res://art/lizardfolk/town_hall.svg"), "temple": preload("res://art/lizardfolk/temple.svg")},
	"insectoid": {"house": preload("res://art/insectoid/house.svg"), "market": preload("res://art/insectoid/market.svg"),
		"town_hall": preload("res://art/insectoid/town_hall.svg"), "temple": preload("res://art/insectoid/temple.svg")},
}
# In the order of world.BuildingKind.
const BUILDINGS: Array[Texture2D] = [
	null, preload("res://art/sawmill.svg"), preload("res://art/quarry.svg"), preload("res://art/granary.svg"),
	preload("res://art/market.svg"), preload("res://art/mine.svg"), preload("res://art/kiln.svg"),
	preload("res://art/smelter.svg"), preload("res://art/smithy.svg"), preload("res://art/town_hall.svg"),
	preload("res://art/temple.svg"), preload("res://art/school.svg"), preload("res://art/harbour.svg"),
	preload("res://art/vineyard.svg"), preload("res://art/spice_garden.svg"), preload("res://art/fur_lodge.svg"),
	preload("res://art/works.svg"), preload("res://art/tower.svg"), preload("res://art/monument.svg"),
	preload("res://art/world_tree.svg"), preload("res://art/lighthouse.svg"), preload("res://art/world_forge.svg"),
	preload("res://art/great_library.svg"), preload("res://art/sky_garden.svg"), preload("res://art/cathedral.svg"),
	preload("res://art/barracks.svg"), preload("res://art/walls.svg"),
]
const WONDERS := 19 # the first of them
const AFTER_WONDERS := 25
const RUINS: Array[Texture2D] = [preload("res://art/ruin_wall.svg"), preload("res://art/ruin_columns.svg"), preload("res://art/ruin_stones.svg")]
const RELIC := preload("res://art/ruin_monument.svg") # what a great town leaves behind
const RUIN_LOOK := 3 # tens
const BUILDING_LOOK := 10000
const SHEET := 2048 # pixels across the atlas
const GAP := 8 # around each picture, so that small copies do not run into each other
const CHUNK := 8 # tiles along each side
const CHUNKS_PER_FRAME := 6

var width := 0
var height := 0
var biomes: Array = []
var looks := PackedInt32Array()
var month := 0
var drought := false
var centre := 0
var zone := "temperate"
var style := {} # of STYLES, for the people who live here
var relics := {} # tiles in the middle of the ruins of a great town

var across := 0 # chunks
var land := preload("res://land.gd").new()
var things: Array[Node2D] = [] # above the ground
var stale := PackedByteArray() # by chunk
var waiting := false # whether any chunk is stale
var atlas: ImageTexture
var places := {} # where each texture lies in the atlas
var real := {} # the rendered pictures by name: [texture, where its foot is]


func _ready() -> void:
	texture_filter = CanvasItem.TEXTURE_FILTER_LINEAR_WITH_MIPMAPS
	var feet: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(REAL + "sprites.json"))
	for key: String in feet:
		real[key] = [load(REAL + key + ".png"), Vector2(feet[key][0], feet[key][1])]
	_pack()
	add_child(land)


## Puts every picture into one texture, so that a chunk is one thing to draw.
func _pack() -> void:
	var pictures: Array[Texture2D] = [HOUSE, RELIC]
	pictures.append_array(RUINS)
	pictures.append_array(BUILDINGS.slice(1))
	for own: Dictionary in STYLES.values():
		pictures.append_array(own.values())
	for own: Array in real.values():
		pictures.append(own[0])
	var at := Vector2i(GAP, GAP)
	var row := 0
	for picture in pictures:
		var size := Vector2i(picture.get_size())
		if at.x + size.x + GAP > SHEET:
			at = Vector2i(GAP, at.y + row + GAP * 2)
			row = 0
		places[picture] = Rect2(at, size)
		at.x += size.x + GAP * 2
		row = maxi(row, size.y)
	var sheet := Image.create_empty(SHEET, at.y + row + GAP, false, Image.FORMAT_RGBA8)
	for picture in pictures:
		var image := picture.get_image()
		image.decompress()
		image.convert(Image.FORMAT_RGBA8)
		image.clear_mipmaps()
		image.fix_alpha_edges()
		sheet.blit_rect(image, Rect2i(Vector2i.ZERO, image.get_size()), Vector2i(places[picture].position))
	sheet.generate_mipmaps()
	atlas = ImageTexture.create_from_image(sheet)


func setup(replay: Dictionary) -> void:
	width = int(replay.width)
	height = int(replay.height)
	biomes = replay.biomes
	zone = Text.zone(int(replay.region), replay)
	style = STYLES.get(replay.race, {})
	centre = int(replay.centre_y) * width + int(replay.centre_x)
	looks.resize(width * height)
	looks.fill(0)
	relics = {}
	across = ceili(width / float(CHUNK))
	var count := across * ceili(height / float(CHUNK))
	if things.size() != count:
		for old in things:
			old.queue_free()
		things = _layer(count, _draw_things)
		stale.resize(count)
	land.setup(self)
	_show_season()
	_redraw_all()


func _layer(count: int, draw: Callable) -> Array[Node2D]:
	var out: Array[Node2D] = []
	for i in count:
		var node := Node2D.new()
		node.draw.connect(draw.bind(i))
		add_child(node)
		out.append(node)
	return out


## Draws the whole land at once, for a first look at it.
func _redraw_all() -> void:
	stale.fill(0)
	waiting = false
	for node in things:
		node.queue_redraw()


## Applies a frame's changed tiles: index, look, index, look...
func apply(changes: Array) -> void:
	var dug := false # whether a mountain has changed shape
	for i in range(0, changes.size(), 2):
		var tile := int(changes[i])
		var rock := int(biomes[tile]) == MOUNTAIN and (looks[tile] >= 100) != (int(changes[i + 1]) >= 100)
		looks[tile] = int(changes[i + 1])
		land.show_tile(tile)
		if rock:
			dug = true
		stale[tile / width / CHUNK * across + tile % width / CHUNK] = 1
		waiting = true
	if dug:
		land.raise()
		_redraw_all()


## Marks the middle of every ruin on this land that was a great town once.
func show_relics(tiles: Dictionary) -> void:
	for tile: int in tiles.keys() + relics.keys():
		if tiles.has(tile) != relics.has(tile):
			stale[tile / width / CHUNK * across + tile % width / CHUNK] = 1
			waiting = true
	relics = tiles


func show_month(new_month: int, in_drought: bool) -> void:
	if month != new_month or drought != in_drought:
		month = new_month
		drought = in_drought
		_show_season()
		stale.fill(1)
		waiting = true


func _process(_delta: float) -> void:
	if not waiting:
		return
	var view := get_canvas_transform().affine_inverse() * get_viewport_rect()
	var left := CHUNKS_PER_FRAME
	waiting = false
	for i in stale.size():
		if stale[i] == 0:
			continue
		waiting = true
		if view.intersects(_chunk_rect(i)):
			stale[i] = 0
			things[i].queue_redraw()
			left -= 1
			if left == 0:
				return


## Everything a chunk may paint on, trees and roofs included.
func _chunk_rect(i: int) -> Rect2:
	var corner := Vector2(i % across, i / across) * CHUNK
	var top := Vector2(corner.x - corner.y, corner.x + corner.y) * HALF
	return Rect2(top - Vector2(CHUNK * HALF.x + 32, 110), Vector2(CHUNK * HALF.x * 2 + 64, CHUNK * HALF.y * 2 + 142))


func _tiles_of(chunk: int) -> PackedInt32Array:
	var out: PackedInt32Array = []
	var x := chunk % across * CHUNK
	var y := chunk / across * CHUNK
	for row in range(y, mini(y + CHUNK, height)):
		for column in range(x, mini(x + CHUNK, width)):
			out.append(row * width + column)
	return out


func tile_position(index: int) -> Vector2:
	var x := index % width
	var y := index / width
	return Vector2(x - y, x + y) * HALF


## The tile under a point of the map, or -1.
func tile_at(at: Vector2) -> int:
	var spot := at / HALF
	var x := floori((spot.x + spot.y) / 2 + 0.5)
	var y := floori((spot.y - spot.x) / 2 + 0.5)
	return y * width + x if x >= 0 and y >= 0 and x < width and y < height else -1


func is_ruin(tile: int) -> bool:
	return looks[tile] / 10 == RUIN_LOOK


func village_position() -> Vector2:
	return tile_position(centre)


func _show_season() -> void:
	var tint := LAND_TINT[month]
	if drought:
		tint *= Color(1.15, 0.92, 0.7)
	land.show_season(tint, CROP_TINT[month], _snow())


func _paint(on: Node2D, picture: Texture2D, box: Rect2, tint := Color.WHITE) -> void:
	on.draw_texture_rect_region(atlas, box, places[picture], tint)


func _put(on: Node2D, picture: Texture2D, at: Vector2, tint := Color.WHITE) -> void:
	_paint(on, picture, Rect2(at, places[picture].size), tint)


## Draws a rendered picture with its foot at a point of the map.
func _stand(on: Node2D, key: String, at: Vector2, size := 1.0, tint := Color.WHITE) -> void:
	var own: Array = real[key]
	_paint(on, own[0], Rect2(at - own[1] * size / SHARP, places[own[0]].size * size / SHARP), tint)


## The south hardly sees any, and the north has more of it.
func _snow() -> float:
	match zone:
		"south": return SNOW_BY_MONTH[month] * 0.15
		"north": return minf(SNOW_BY_MONTH[month] * 1.25, 0.95)
	return SNOW_BY_MONTH[month]


func _draw_things(chunk: int) -> void:
	for i in _tiles_of(chunk):
		_draw_thing(things[chunk], i)


func _draw_thing(on: Node2D, i: int) -> void:
	var at := tile_position(i)
	var look := looks[i]
	if look >= BUILDING_LOOK:
		var kind := look / BUILDING_LOOK
		if kind >= WONDERS and kind < AFTER_WONDERS:
			_put(on, BUILDINGS[kind], at - Vector2(48, 92))
		else:
			var key: String = Text.BUILDING_BY_NUMBER[kind]
			if real.has(key) and not style.has(key):
				_stand(on, key, at)
			else:
				_paint(on, style.get(key, BUILDINGS[kind]), Rect2(at - Vector2(31, 42), Vector2(62, 60)))
		return
	if look >= 100:
		for n in PLOTS.size():
			var plot := PLOTS[n]
			if plot.z >= look / 100:
				continue
			var h := hash(i * 16 + n)
			var spot := at + _on_tile(plot.x + (h % 7 - 3) * 0.012, plot.y + (h / 7 % 7 - 3) * 0.012)
			if style.has("house"):
				_paint(on, style.house, Rect2(spot - Vector2(8, 13), Vector2(16, 17.5)))
			else:
				_stand(on, HOUSES[h / 49 % HOUSES.size()], spot, 1.12)
		return
	if int(biomes[i]) == MOUNTAIN:
		return
	var trees := look % 10
	var hashed := hash(i)
	if is_ruin(i):
		if relics.has(i):
			_put(on, RELIC, at - Vector2(31, 42))
			return
		_put(on, RUINS[hashed % RUINS.size()], at - Vector2(31, 42))
		trees = mini(trees, 2)
	if trees == 0:
		return
	var count := (trees + 1) / 2
	for n in GROVE.size():
		if (n * 3 + hashed) % GROVE.size() >= count:
			continue
		var h := hash(i * 16 + n)
		var spot := at + _on_tile(GROVE[n].x + (h % 17 - 8) * 0.022, GROVE[n].y + (h / 17 % 17 - 8) * 0.022)
		if land.hides(spot):
			continue
		var size := (0.8 + 0.05 * trees) * (0.85 + (h / 289 % 7) * 0.05)
		if h / 2023 % 4 == 0:
			_stand(on, PINES[h / 8092 % PINES.size()], spot, size)
		else:
			_stand(on, OAKS[h / 8092 % OAKS.size()], spot, size, LEAF_TINT[month])


## A step on the map for one counted in tiles.
func _on_tile(x: float, y: float) -> Vector2:
	return Vector2(x - y, x + y) * HALF
