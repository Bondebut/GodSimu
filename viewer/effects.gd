extends Node2D
## Draws what is not part of the land: holy ground, the area being aimed at, rain,
## soldiers from elsewhere, and the god appearing when a miracle happens.

const Avatar := preload("res://avatar.gd")
const Ui := preload("res://ui.gd")
const Text := preload("res://text.gd")
const Flag := preload("res://flag.gd")
const TENT := preload("res://art/tent.svg")
const SOLDIER := preload("res://art/soldier.svg")
const APPEAR := 3.0 # seconds
const CLASH := 4.0
const WAVE := 0.15 # seconds between two pictures of a flag in the wind
## Where the tents of a camp stand, the first few when there are not many.
const TENTS: Array[Vector2] = [
	Vector2(0, -6), Vector2(-34, 6), Vector2(33, 8), Vector2(-4, 22), Vector2(-62, -8), Vector2(60, -7), Vector2(-26, -20), Vector2(30, -20),
]
const MEN_TO_A_TENT := 6
const MEN_TO_A_FIGURE := 3

@onready var world: Node2D = $"../World"

var scene := {}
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
var siege := {} # soldiers from elsewhere, before the town or inside it
var fighting := 0.0 # seconds left of a battle
var waited := 0.0
var font: Font = Ui.theme().default_font


func _process(delta: float) -> void:
	clock += delta
	for show in shows:
		show.age += delta
	shows = shows.filter(func(s): return s.age < APPEAR)
	fighting = maxf(fighting - delta, 0)
	waited += delta
	if raining or aim_radius > 0 or fighting > 0 or not shows.is_empty() or not siege.is_empty() and waited > WAVE:
		waited = 0
		queue_redraw()


func setup(new_scene: Dictionary) -> void:
	texture_filter = CanvasItem.TEXTURE_FILTER_LINEAR_WITH_MIPMAPS
	scene = new_scene
	centre = Vector2i(int(scene.centre_x), int(scene.centre_y))
	reach = scene.reach
	ruins = {}
	siege = {}
	fighting = 0
	shows.clear()


func show_frame(frame: Dictionary) -> void:
	sites = frame.faith.get("sites", [])
	var lasting: Dictionary = frame.god.get("lasting", {})
	raining = lasting.has("rain")
	work = frame.aims.get("work", {})
	shielded = lasting.has("shield")
	siege = frame.globe.regions[int(scene.region)].get("siege", {})
	queue_redraw()


func appear(tile: int, power: String, who: Dictionary) -> void:
	shows = [{"tile": tile, "power": power, "avatar": who, "age": 0.0}]


## Two sides fight before the town.
func clash() -> void:
	fighting = CLASH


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
			var own: Array = world.real.shrine
			var at: Vector2 = world.tile_position(int(site)) - own[1] / world.SHARP
			draw_texture_rect(own[0], Rect2(at, own[0].get_size() / world.SHARP), false)
	for tile: int in ruins:
		if world.is_ruin(tile):
			_draw_name(world.tile_position(tile) + Vector2(0, 36), ruins[tile])
	if not siege.is_empty():
		if siege.held:
			_draw_garrison()
		else:
			_draw_camp()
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


## The tents of those who lie before the town, how many they are, and how far they
## have worn down its defence.
func _draw_camp() -> void:
	var at: Vector2 = world.tile_position(int(siege.tile))
	var color := Text.god_color(siege.by)
	var things: Array = [] # [where it stands, what it is], the furthest first
	for spot_ in TENTS.slice(0, clampi(ceili(siege.men / MEN_TO_A_TENT), 1, TENTS.size())):
		things.append([spot_, TENT])
	for i in clampi(ceili(siege.men / MEN_TO_A_FIGURE), 2, 16):
		var turn := Vector2.from_angle(i * 2.4) * Vector2(1, 0.5) * (34 + i % 4 * 13)
		if fighting > 0:
			turn += Vector2(sin(clock * 9 + i * 2), sin(clock * 11 + i * 5) * 0.5) * 7
		things.append([turn, SOLDIER])
	things.sort_custom(func(a, b): return a[0].y < b[0].y)
	for thing in things:
		_put(thing[1], at + thing[0], color)
	Flag.paint(self, at + Vector2(0, -12), color, 46, clock)
	_draw_bar(at - Vector2(0, 74), siege.worn / 1000.0, Color("ff7a5c"))
	_draw_name(at + Vector2(0, 52), "%s %d คน" % [Text.god(siege.by, scene), siege.men])
	if fighting > 0:
		_draw_clash(at.lerp(world.village_position(), 0.3))


## Soldiers in the middle of a town that is not theirs.
func _draw_garrison() -> void:
	var at: Vector2 = world.village_position()
	var color := Text.god_color(siege.by)
	for i in clampi(ceili(siege.men / MEN_TO_A_FIGURE), 2, 12):
		_put(SOLDIER, at + Vector2(i % 6 * 13 - 32 - i / 6 * 6, 30 + i / 6 * 9), color)
	Flag.paint(self, at + Vector2(0, 16), color, 84, clock)


func _put(picture: Texture2D, foot: Vector2, color: Color) -> void:
	var size := picture.get_size()
	draw_texture(picture, foot - Vector2(size.x / 2, size.y - 3), color.lerp(Color.WHITE, 0.25) if picture == SOLDIER else Color.WHITE)


## Crossed swords, with sparks where they meet.
func _draw_clash(at: Vector2) -> void:
	var alpha := clampf(minf(fighting, CLASH - fighting) * 2.5, 0, 1)
	var beat := absf(sin(clock * 7))
	at.y -= 60
	for side in [-1, 1]:
		var tip := at + Vector2(side * (22 - 6 * beat), -26)
		var hilt := at + Vector2(-side * (17 - 4 * beat), 19)
		var along := (tip - hilt).normalized()
		var across := along.orthogonal()
		draw_line(hilt, tip, Color(0.07, 0.1, 0.14, alpha), 7, true)
		draw_line(hilt, tip, Color(0.9, 0.94, 0.98, alpha), 4, true)
		var guard := hilt + along * 9
		draw_line(guard - across * 8, guard + across * 8, Color(0.79, 0.6, 0.25, alpha), 4, true)
	for k in 7:
		var way := Vector2.from_angle(k * TAU / 7 + clock)
		draw_line(at + way * (5 + 8 * beat), at + way * (9 + 15 * beat), Color(1, 0.85, 0.4, alpha * beat), 2, true)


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
	_draw_bar(world.tile_position(int(work.tile)) - Vector2(0, 106), work.done / 1000.0, Color("f0c04f"))


func _draw_bar(at: Vector2, share: float, color: Color) -> void:
	draw_rect(Rect2(at - Vector2(40, 0), Vector2(80, 10)), Color(0.07, 0.1, 0.14, 0.9))
	draw_rect(Rect2(at - Vector2(38, -2), Vector2(76 * share, 6)), color)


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
