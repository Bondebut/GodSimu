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

const TILES := {
	"grass": preload("res://art/grass.svg"), "woods": preload("res://art/woods.svg"),
	"water": preload("res://art/water.svg"), "rock": preload("res://art/rock.svg"),
	"plough": preload("res://art/plough.svg"), "field": preload("res://art/field.svg"),
	"sea": preload("res://art/sea.svg"), "desert": preload("res://art/desert.svg"),
	"swamp": preload("res://art/swamp.svg"), "tundra": preload("res://art/tundra.svg"),
}
const SNOW := preload("res://art/snow.svg")
const CROP := preload("res://art/crop.svg")
const PINE := preload("res://art/tree.svg")
const OAK := preload("res://art/tree_round.svg")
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
## The ground that shows around buildings where it is not grass.
const BARE := {DESERT: "desert", TUNDRA: "tundra"}
const BUILDING_LOOK := 10000
const CHUNK := 8 # tiles along each side
const CHUNKS_PER_FRAME := 6
const PEAK := preload("res://art/peak.svg")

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
var grounds: Array[Node2D] = []
var things: Array[Node2D] = [] # above every ground
var stale := PackedByteArray() # by chunk
var waiting := false # whether any chunk is stale
var atlas: ImageTexture
var places := {} # where each texture lies in the atlas


func _ready() -> void:
	_pack()


## Puts every picture into one texture, so that a chunk is one thing to draw.
func _pack() -> void:
	var pictures: Array[Texture2D] = [SNOW, CROP, PINE, OAK, HOUSE, PEAK, RELIC]
	pictures.append_array(RUINS)
	pictures.append_array(TILES.values())
	pictures.append_array(BUILDINGS.slice(1))
	for own: Dictionary in STYLES.values():
		pictures.append_array(own.values())
	var at := Vector2i(2, 2)
	var row := 0
	for picture in pictures:
		var size := Vector2i(picture.get_size())
		if at.x + size.x + 2 > 512:
			at = Vector2i(2, at.y + row + 4)
			row = 0
		places[picture] = Rect2(at, size)
		at.x += size.x + 4
		row = maxi(row, size.y)
	var sheet := Image.create_empty(512, at.y + row + 2, false, Image.FORMAT_RGBA8)
	for picture in pictures:
		var image := picture.get_image()
		image.convert(Image.FORMAT_RGBA8)
		sheet.blit_rect(image, Rect2i(Vector2i.ZERO, image.get_size()), Vector2i(places[picture].position))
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
	if grounds.size() != count:
		for old in grounds + things:
			old.queue_free()
		grounds = _layer(count, _draw_ground)
		things = _layer(count, _draw_things)
		stale.resize(count)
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
	for node in grounds + things:
		node.queue_redraw()


## Applies a frame's changed tiles: index, look, index, look...
func apply(changes: Array) -> void:
	for i in range(0, changes.size(), 2):
		var tile := int(changes[i])
		looks[tile] = int(changes[i + 1])
		stale[tile / width / CHUNK * across + tile % width / CHUNK] = 1
		waiting = true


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
			grounds[i].queue_redraw()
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


func _draw_ground(chunk: int) -> void:
	var land := LAND_TINT[month]
	if drought:
		land *= Color(1.15, 0.92, 0.7)
	for i in _tiles_of(chunk):
		_draw_tile(grounds[chunk], i, land)


func _paint(on: Node2D, picture: Texture2D, box: Rect2, tint := Color.WHITE) -> void:
	on.draw_texture_rect_region(atlas, box, places[picture], tint)


func _put(on: Node2D, picture: Texture2D, at: Vector2, tint := Color.WHITE) -> void:
	_paint(on, picture, Rect2(at, places[picture].size), tint)


func _draw_tile(on: Node2D, i: int, land: Color) -> void:
	var at := tile_position(i) - Vector2(33, 17)
	var look := looks[i]
	var kind := look % 100 / 10
	if look >= BUILDING_LOOK and int(biomes[i]) == MOUNTAIN:
		_put(on, TILES.rock, at)
	elif look >= 100:
		_put(on, TILES[BARE.get(int(biomes[i]), "grass")], at, land)
	elif kind == 2:
		_put(on, TILES.field, at)
		_put(on, CROP, at, CROP_TINT[month])
	elif kind == 1:
		_put(on, TILES.plough, at, land.lerp(Color.WHITE, 0.4))
	else:
		match int(biomes[i]):
			GRASS: _put(on, TILES.grass, at, land)
			FOREST: _put(on, TILES.woods, at, land)
			MOUNTAIN: _put(on, TILES.rock, at)
			SEA: _put(on, TILES.sea, at)
			DESERT: _put(on, TILES.desert, at)
			SWAMP: _put(on, TILES.swamp, at, land)
			TUNDRA: _put(on, TILES.tundra, at, land)
			_: _put(on, TILES.water, at)
	var snow := _snow()
	if snow > 0 and not int(biomes[i]) in [0, SEA]:
		_put(on, SNOW, at, Color(1, 1, 1, snow))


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
			_paint(on, style.get(Text.BUILDING_BY_NUMBER[kind], BUILDINGS[kind]), Rect2(at - Vector2(31, 42), Vector2(62, 60)))
		return
	if look >= 100:
		var houses := look / 100
		for n in houses:
			# Two rows of five, back to front.
			var spot := Vector2(n % 5 - 2, n / 5 * 1.0 - 0.5)
			var offset := Vector2((spot.x - spot.y * 2) * 9.6, (spot.x + spot.y * 2) * 4.8)
			_paint(on, style.get("house", HOUSE), Rect2(at + offset - Vector2(8, 13), Vector2(16, 17.5)))
		return
	if int(biomes[i]) == MOUNTAIN:
		_put(on, PEAK, at - Vector2(33, 42))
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
	for n in count:
		var h := hashed >> (n * 5)
		var offset := Vector2((h & 31) - 16, ((h >> 3) & 7) - 5 + n * 2)
		var size := Vector2(22, 34) * (0.62 + 0.045 * trees)
		var pine := (h & 3) == 0
		var tint := Color.WHITE if pine else LEAF_TINT[month]
		_paint(on, PINE if pine else OAK, Rect2(at + offset - size * Vector2(0.5, 0.92), size), tint)
