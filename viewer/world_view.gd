extends Node2D
## Draws one frame of a recorded world as an isometric map.

const HALF := Vector2(32, 16)
const GRASS := 1
const FOREST := 2
const MOUNTAIN := 3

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
}
const SNOW := preload("res://art/snow.svg")
const CROP := preload("res://art/crop.svg")
const PINE := preload("res://art/tree.svg")
const OAK := preload("res://art/tree_round.svg")
const HOUSE := preload("res://art/house.svg")
# In the order of world.BuildingKind.
const BUILDINGS: Array[Texture2D] = [
	null, preload("res://art/sawmill.svg"), preload("res://art/quarry.svg"), preload("res://art/granary.svg"),
	preload("res://art/market.svg"), preload("res://art/mine.svg"), preload("res://art/kiln.svg"),
	preload("res://art/smelter.svg"), preload("res://art/smithy.svg"), preload("res://art/town_hall.svg"),
	preload("res://art/temple.svg"),
]
const BUILDING_LOOK := 10000
const PEAK := preload("res://art/peak.svg")

var width := 0
var height := 0
var biomes: Array = []
var looks := PackedInt32Array()
var month := 0
var drought := false
var centre := 0
var stale := true


func setup(replay: Dictionary) -> void:
	width = int(replay.width)
	height = int(replay.height)
	biomes = replay.biomes
	centre = int(replay.centre_y) * width + int(replay.centre_x)
	looks.resize(width * height)
	looks.fill(0)


## Applies a frame's changed tiles: index, look, index, look...
func apply(changes: Array) -> void:
	for i in range(0, changes.size(), 2):
		looks[int(changes[i])] = int(changes[i + 1])
		stale = true


func show_month(new_month: int, in_drought: bool) -> void:
	if stale or month != new_month or drought != in_drought:
		queue_redraw()
	stale = false
	month = new_month
	drought = in_drought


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


func village_position() -> Vector2:
	return tile_position(centre)


func _draw() -> void:
	var land := LAND_TINT[month]
	if drought:
		land *= Color(1.15, 0.92, 0.7)
	for i in looks.size():
		_draw_ground(i, land)
	for i in looks.size():
		_draw_things(i)


func _draw_ground(i: int, land: Color) -> void:
	var at := tile_position(i) - Vector2(33, 17)
	var look := looks[i]
	var kind := look % 100 / 10
	if look >= BUILDING_LOOK and int(biomes[i]) == MOUNTAIN:
		draw_texture(TILES.rock, at)
	elif look >= 100:
		draw_texture(TILES.grass, at, land)
	elif kind == 2:
		draw_texture(TILES.field, at)
		draw_texture(CROP, at, CROP_TINT[month])
	elif kind == 1:
		draw_texture(TILES.plough, at, land.lerp(Color.WHITE, 0.4))
	else:
		match int(biomes[i]):
			GRASS: draw_texture(TILES.grass, at, land)
			FOREST: draw_texture(TILES.woods, at, land)
			MOUNTAIN: draw_texture(TILES.rock, at)
			_: draw_texture(TILES.water, at)
	if SNOW_BY_MONTH[month] > 0 and int(biomes[i]) != 0:
		draw_texture(SNOW, at, Color(1, 1, 1, SNOW_BY_MONTH[month]))


func _draw_things(i: int) -> void:
	var at := tile_position(i)
	var look := looks[i]
	if look >= BUILDING_LOOK:
		draw_texture_rect(BUILDINGS[look / BUILDING_LOOK], Rect2(at - Vector2(31, 42), Vector2(62, 60)), false)
		return
	if look >= 100:
		var houses := look / 100
		for n in houses:
			# Two rows of five, back to front.
			var spot := Vector2(n % 5 - 2, n / 5 * 1.0 - 0.5)
			var offset := Vector2((spot.x - spot.y * 2) * 9.6, (spot.x + spot.y * 2) * 4.8)
			draw_texture_rect(HOUSE, Rect2(at + offset - Vector2(8, 13), Vector2(16, 17.5)), false)
		return
	if int(biomes[i]) == MOUNTAIN:
		draw_texture(PEAK, at - Vector2(33, 42))
		return
	var trees := look % 10
	if trees == 0:
		return
	var count := (trees + 1) / 2
	var hashed := hash(i)
	for n in count:
		var h := hashed >> (n * 5)
		var offset := Vector2((h & 31) - 16, ((h >> 3) & 7) - 5 + n * 2)
		var size := Vector2(22, 34) * (0.62 + 0.045 * trees)
		var pine := (h & 3) == 0
		var tint := Color.WHITE if pine else LEAF_TINT[month]
		draw_texture_rect(PINE if pine else OAK, Rect2(at + offset - size * Vector2(0.5, 0.92), size), false, tint)
