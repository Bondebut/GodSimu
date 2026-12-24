extends Node2D
## Draws what is not part of the land: holy ground, the area being aimed at,
## rain, and the god appearing when a miracle happens.

const Avatar := preload("res://avatar.gd")
const Ui := preload("res://ui.gd")
const SHRINE := preload("res://art/shrine.svg")
const APPEAR := 3.0 # seconds

@onready var world: Node2D = $"../World"

var sites: Array = []
var raining := false
var shielded := false
var aim_radius := 0.0 # milli-tiles, 0 when not aiming
var aim_tile := -1
var centre := Vector2i.ZERO
var reach := 0.0
var shows: Array[Dictionary] = [] # {tile, power, avatar, age}
var clock := 0.0
var work := {} # the wonder being built here
var ruins := {} # what to call the ruins on this land, by tile
var font: Font = Ui.theme().default_font


func _process(delta: float) -> void:
	clock += delta
	for show in shows:
		show.age += delta
	shows = shows.filter(func(s): return s.age < APPEAR)
	if raining or aim_radius > 0 or not shows.is_empty():
		queue_redraw()


func setup(scene: Dictionary) -> void:
	centre = Vector2i(int(scene.centre_x), int(scene.centre_y))
	reach = scene.reach
	ruins = {}
	shows.clear()


func show_frame(frame: Dictionary) -> void:
	sites = frame.faith.get("sites", [])
	var lasting: Dictionary = frame.god.get("lasting", {})
	raining = lasting.has("rain")
	work = frame.aims.get("work", {})
	shielded = lasting.has("shield")
	queue_redraw()


func appear(tile: int, power: String, who: Dictionary) -> void:
	shows = [{"tile": tile, "power": power, "avatar": who, "age": 0.0}]


func aim(radius: float) -> void:
	aim_radius = radius
	aim_tile = -1
	queue_redraw()


## The same estimate of distance as the simulation, in milli-tiles.
static func distance(a: Vector2i, b: Vector2i) -> int:
	var d := (a - b).abs()
	return maxi(d.x, d.y) * 1000 + mini(d.x, d.y) * 400


func in_reach(tile: int) -> bool:
	return tile >= 0 and distance(centre, spot(tile)) <= reach


func spot(tile: int) -> Vector2i:
	return Vector2i(tile % world.width, tile / world.width)


func _draw() -> void:
	if world.width == 0:
		return
	for site in sites:
		if world.looks[int(site)] < world.BUILDING_LOOK:
			draw_texture(SHRINE, world.tile_position(int(site)) - Vector2(31, 42))
	for tile: int in ruins:
		if world.is_ruin(tile):
			_draw_name(world.tile_position(tile) + Vector2(0, 36), ruins[tile])
	if shielded:
		var middle: Vector2 = world.tile_position(centre.y * world.width + centre.x)
		draw_set_transform(middle, 0, Vector2(1, 0.5))
		draw_circle(Vector2.ZERO, 210, Color(0.6, 0.8, 1, 0.1))
		draw_arc(Vector2.ZERO, 210, 0, TAU, 64, Color(0.75, 0.88, 1, 0.7), 3, true)
		draw_set_transform(Vector2.ZERO)
	if aim_radius > 0:
		_draw_aim()
	if raining:
		_draw_rain()
	if work.get("tile", -1) >= 0:
		_draw_work()
	for show in shows:
		_draw_show(show)


func _draw_name(at: Vector2, text: String) -> void:
	var from := at - Vector2(100, 0)
	draw_string_outline(font, from, text, HORIZONTAL_ALIGNMENT_CENTER, 200, 13, 5, Color(0.07, 0.1, 0.14, 0.85))
	draw_string(font, from, text, HORIZONTAL_ALIGNMENT_CENTER, 200, 13, Color("f1ead8"))


func _draw_aim() -> void:
	for tile in world.looks.size():
		var here := spot(tile)
		var near := distance(centre, here)
		if near > reach:
			continue
		var color := Color(1, 1, 1, 0.05)
		if in_reach(aim_tile) and distance(spot(aim_tile), here) <= aim_radius:
			color = Color(1, 0.85, 0.35, 0.55)
		var at: Vector2 = world.tile_position(tile)
		draw_colored_polygon([at + Vector2(0, -16), at + Vector2(32, 0), at + Vector2(0, 16), at + Vector2(-32, 0)], color)


## How far a wonder has come, over the place where it rises.
func _draw_work() -> void:
	var at: Vector2 = world.tile_position(int(work.tile)) - Vector2(40, 106)
	draw_rect(Rect2(at, Vector2(80, 10)), Color(0.07, 0.1, 0.14, 0.9))
	draw_rect(Rect2(at + Vector2(2, 2), Vector2(76 * work.done / 1000.0, 6)), Color("f0c04f"))


func _draw_rain() -> void:
	var middle: Vector2 = world.tile_position(centre.y * world.width + centre.x)
	for i in 260:
		var seed := hash(i)
		var fall := fposmod(clock * 1.6 + (seed & 1023) / 1024.0, 1.0)
		var drop := Vector2((seed >> 10 & 1023) - 512, ((seed >> 20 & 511) - 256))
		var from := middle + drop + Vector2(20, -160) * (1 - fall)
		draw_line(from, from + Vector2(-3, 22), Color(0.72, 0.85, 1, 0.55 * sin(fall * PI)), 1.5)


func _draw_show(show: Dictionary) -> void:
	var at: Vector2 = world.tile_position(int(show.tile))
	var t: float = show.age / APPEAR
	var alpha := clampf(minf(show.age / 0.4, (APPEAR - show.age) / 0.8), 0, 1)
	var color: Color = Color("ff6a4a") if show.power == "wrath" else Avatar.AURA[show.avatar.element]
	draw_set_transform(at, 0, Vector2(1, 0.5))
	for k in 3:
		var ring := fposmod(t * 2 + k / 3.0, 1.0)
		draw_arc(Vector2.ZERO, 20 + ring * 150, 0, TAU, 48, Color(color, (1 - ring) * alpha), 5, true)
	draw_set_transform(Vector2.ZERO)
	var scale := 0.9
	var corner := at - Vector2(Avatar.SIZE.x / 2, Avatar.SIZE.y + 30 + 6 * sin(clock * 2)) * scale
	Avatar.paint(self, show.avatar, corner, scale, alpha)
