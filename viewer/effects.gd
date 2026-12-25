extends Node3D
## Shows what is not part of the land: holy ground, the area being aimed at, rain,
## soldiers from elsewhere, and the god appearing when a miracle happens. Names and
## numbers are drawn on the screen, over the place they belong to.

const Figure := preload("res://figure.gd")
const Models := preload("res://models.gd")
const Ui := preload("res://ui.gd")
const Text := preload("res://text.gd")
const APPEAR := 4.5 # seconds
const CLASH := 4.0
const DOME := 4.7 # tiles
const TALL := 2.6 # tiles that a god stands high
## Where the tents of a camp stand, the first few when there are not many.
const TENTS: Array[Vector2] = [
	Vector2(-0.15, -0.15), Vector2(-0.45, 0.55), Vector2(0.6, -0.4), Vector2(0.6, 0.7), Vector2(-1.0, 0.45), Vector2(0.5, -1.05), Vector2(-0.9, -0.4), Vector2(-0.35, -1.0),
]
const MEN_TO_A_TENT := 6
const MEN_TO_A_FIGURE := 3

@onready var world: Node3D = $"../World"
@onready var eye: Node3D = $"../Eye"

var scene := {}
var sites: Array = []
var raining := false
var shielded := false
var aim_radius := 0.0 # milli-tiles, 0 when not aiming
var aim_tile := -1
var centre := Vector2i.ZERO
var reach := 0.0
var clock := 0.0
var work := {} # the wonder being built here
var ruins := {} # what to call the ruins on this land, by tile
var siege := {} # soldiers from elsewhere, before the town or inside it
var fighting := 0.0 # seconds left of a battle
var font: Font = Ui.theme().default_font
var marks := Marks.new() # what is drawn on the screen
var holy := Node3D.new()
var camp := Node3D.new()
var men: MultiMeshInstance3D
var stands: Array[Transform3D] = [] # where the soldiers stand
var pitched := [] # what the camp was last put up for
var blessed := []
var dome := MeshInstance3D.new()
var rain := CPUParticles3D.new()
var drift := CPUParticles3D.new() # petals, leaves or snow on the wind
var sparks := CPUParticles3D.new()
var swords: Array[MeshInstance3D] = []
var god: Node3D # who is appearing
var god_age := 0.0
var god_light := OmniLight3D.new()
var rings: Array[MeshInstance3D] = []


## Names, and how far something has come.
class Marks extends Node2D:
	var of: Node3D

	func _draw() -> void:
		of.draw_marks()


func _ready() -> void:
	marks.of = self
	var layer := CanvasLayer.new()
	layer.layer = 0 # under the interface
	layer.add_child(marks)
	add_child(layer)
	add_child(holy)
	add_child(camp)
	var ball := SphereMesh.new()
	ball.radius = DOME
	ball.height = DOME * 2
	dome.mesh = ball
	var glass := ShaderMaterial.new()
	glass.shader = preload("res://dome.gdshader")
	dome.material_override = glass
	dome.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	dome.hide()
	add_child(dome)
	_make_rain()
	_make_drift()
	_make_sparks()
	for side in 2:
		var sword := Models.instance("sword")
		sword.hide()
		add_child(sword)
		swords.append(sword)
	for k in 3:
		var ring := MeshInstance3D.new()
		var hoop := TorusMesh.new()
		hoop.inner_radius = 0.93
		hoop.outer_radius = 1.0
		ring.mesh = hoop
		ring.material_override = _glow(Color.WHITE)
		ring.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		ring.hide()
		add_child(ring)
		rings.append(ring)
	god_light.omni_range = 7
	god_light.light_energy = 0
	add_child(god_light)


static func _glow(color: Color) -> StandardMaterial3D:
	var out := StandardMaterial3D.new()
	out.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
	out.transparency = BaseMaterial3D.TRANSPARENCY_ALPHA
	out.blend_mode = BaseMaterial3D.BLEND_MODE_ADD
	out.albedo_color = color
	return out


func _make_rain() -> void:
	rain.amount = 260 if OS.has_feature("mobile") else 700
	rain.lifetime = 0.8
	rain.preprocess = 0.8
	rain.emission_shape = CPUParticles3D.EMISSION_SHAPE_BOX
	rain.emission_box_extents = Vector3(9, 0.5, 9)
	rain.direction = Vector3(0.1, -1, 0.04)
	rain.spread = 1
	rain.gravity = Vector3.ZERO
	rain.initial_velocity_min = 10
	rain.initial_velocity_max = 12
	var drop := QuadMesh.new()
	drop.size = Vector2(0.012, 0.42)
	var look := _glow(Color(0.7, 0.8, 0.95, 0.3))
	look.blend_mode = BaseMaterial3D.BLEND_MODE_MIX
	look.billboard_mode = BaseMaterial3D.BILLBOARD_FIXED_Y
	look.cull_mode = BaseMaterial3D.CULL_DISABLED
	drop.material = look
	rain.mesh = drop
	rain.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	rain.emitting = false
	rain.hide()
	add_child(rain)


func _make_drift() -> void:
	drift.amount = 45 if OS.has_feature("mobile") else 130
	drift.lifetime = 7
	drift.preprocess = 7
	drift.local_coords = false
	drift.emission_shape = CPUParticles3D.EMISSION_SHAPE_BOX
	drift.emission_box_extents = Vector3(4, 1.0, 4)
	drift.direction = Vector3(1, -0.55, 0.35)
	drift.spread = 14
	drift.gravity = Vector3.ZERO
	drift.initial_velocity_min = 0.25
	drift.initial_velocity_max = 0.55
	drift.scale_amount_min = 0.6
	drift.scale_amount_max = 1.2
	var petal := QuadMesh.new()
	petal.size = Vector2(0.085, 0.085)
	var look := ShaderMaterial.new()
	look.shader = preload("res://drift.gdshader")
	petal.material = look
	drift.mesh = petal
	drift.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	add_child(drift)


## Only where one looks from close by, and in the months in which something falls.
func _show_drift() -> void:
	var cold: bool = world._snow() > 0.3
	drift.visible = eye.now_far < 18 and (cold or world.zone != "south" and world.month in [0, 1, 6, 7, 8])
	var over: Vector3 = eye.now_spot + Vector3(-1.2, 1.9, -0.4)
	var jumped := drift.position.distance_to(over) > 5
	drift.position = over
	if jumped: # what was in the air stayed behind
		drift.restart()
	drift.mesh.material.set_shader_parameter("flake", cold)


func _make_sparks() -> void:
	sparks.amount = 40
	sparks.lifetime = 0.5
	sparks.direction = Vector3.UP
	sparks.spread = 80
	sparks.initial_velocity_min = 0.8
	sparks.initial_velocity_max = 2.0
	sparks.gravity = Vector3(0, -4, 0)
	var spark := QuadMesh.new()
	spark.size = Vector2(0.035, 0.035)
	var look := _glow(Color(1, 0.75, 0.35))
	look.billboard_mode = BaseMaterial3D.BILLBOARD_ENABLED
	spark.material = look
	sparks.mesh = spark
	sparks.emitting = false
	sparks.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	add_child(sparks)


func _process(delta: float) -> void:
	clock += delta
	marks.queue_redraw()
	_show_drift()
	if fighting > 0:
		fighting = maxf(fighting - delta, 0)
		_fight()
	if god != null:
		_show_god(delta)


func setup(new_scene: Dictionary) -> void:
	scene = new_scene
	centre = Vector2i(int(scene.centre_x), int(scene.centre_y))
	reach = scene.reach
	ruins = {}
	siege = {}
	fighting = 0
	pitched = []
	blessed = []
	_dismiss()
	var middle: Vector3 = world.village_position()
	dome.position = middle
	rain.position = middle + Vector3(0, 7, 0)
	_stop_fight()


func show_frame(frame: Dictionary) -> void:
	sites = frame.faith.get("sites", [])
	var lasting: Dictionary = frame.god.get("lasting", {})
	raining = lasting.has("rain")
	rain.visible = raining
	rain.emitting = raining
	eye.overcast(raining)
	work = frame.aims.get("work", {})
	shielded = lasting.has("shield")
	dome.visible = shielded
	siege = frame.globe.regions[int(scene.region)].get("siege", {})
	_bless()
	_pitch()


## Stands stones on holy ground.
func _bless() -> void:
	var now := sites.filter(func(site): return world.looks[int(site)] < world.BUILDING_LOOK)
	if now == blessed:
		return
	blessed = now
	for old in holy.get_children():
		old.queue_free()
	for site in now:
		var stones := Models.instance("shrine")
		stones.position = world.tile_position(int(site))
		holy.add_child(stones)


func _on_land(at: Vector2) -> Vector3:
	return Vector3(at.x, world.land.height_at(at.x, at.y), at.y)


## Puts up the camp of those who lie before the town, or their guard inside it.
func _pitch() -> void:
	var now := [] if siege.is_empty() else [siege.by, siege.held, siege.get("tile", -1), ceili(siege.men / MEN_TO_A_TENT), ceili(siege.men / MEN_TO_A_FIGURE)]
	if now == pitched:
		return
	pitched = now
	world.clear_camp(-1 if siege.is_empty() or siege.held else int(siege.tile))
	for old in camp.get_children():
		old.queue_free()
	men = null
	stands.clear()
	if now.is_empty():
		return
	var color := Text.god_color(siege.by)
	var town := Vector2(centre)
	var at := town if siege.held else Vector2(spot(int(siege.tile)))
	var banner := Models.instance("flag")
	banner.material_override = Models.dyed(color, true)
	banner.scale = Vector3.ONE * (1.7 if siege.held else 1.2)
	banner.position = _on_land(at + (Vector2(0.55, 0.55) if siege.held else Vector2(0.1, 0.2)))
	camp.add_child(banner)
	var places: Array[Vector2] = []
	if siege.held:
		for i in clampi(ceili(siege.men / MEN_TO_A_FIGURE), 2, 12):
			places.append(at + Vector2.from_angle(i * TAU / 12) * (1.15 if i % 2 == 0 else 1.35))
	else:
		var tents: Array[Transform3D] = []
		for i in clampi(ceili(siege.men / MEN_TO_A_TENT), 1, TENTS.size()):
			tents.append(Transform3D(Basis(Vector3.UP, i * 1.9), _on_land(at + TENTS[i])))
		var canvas := Models.many("tent", tents)
		canvas.material_override = Models.dyed(color)
		camp.add_child(canvas)
		for i in clampi(ceili(siege.men / MEN_TO_A_FIGURE), 2, 16):
			places.append(at + Vector2.from_angle(i * 2.4) * (0.75 + i % 4 * 0.24))
	for place in places:
		var way := (town - place) if not siege.held else (place - town)
		stands.append(Transform3D(Basis(Vector3.UP, atan2(way.x, way.y)), _on_land(place)))
	men = Models.many("soldier", stands)
	men.material_override = Models.dyed(color)
	camp.add_child(men)


func appear(tile: int, power: String, who: Dictionary) -> void:
	_dismiss()
	god = Figure.new()
	god.show_avatar(who)
	god.go_out()
	god.scale = Vector3.ONE * TALL / Figure.HIGH
	god.position = world.tile_position(tile)
	add_child(god)
	god_age = 0
	var color: Color = Color("ff6a4a") if power == "wrath" else Figure.AURA[who.element]
	god_light.light_color = color
	for ring in rings:
		ring.material_override.albedo_color = color
		ring.position = god.position
		ring.show()


func _dismiss() -> void:
	if god != null:
		god.queue_free()
	god = null
	god_light.light_energy = 0
	for ring in rings:
		ring.hide()


func _show_god(delta: float) -> void:
	god_age += delta
	if god_age >= APPEAR:
		_dismiss()
		return
	var strong := clampf(minf(god_age / 0.6, (APPEAR - god_age) / 0.9), 0, 1)
	var ground: float = maxf(world.land.height_at(god.position.x, god.position.z), 0)
	god.position.y = ground + 0.35 + 0.08 * sin(clock * 2) - (1 - strong) * 0.5
	god.fade(strong)
	god.rotation.x = -0.24 # leans back, for one looks down on it
	god.rotation.y = eye.now_turned # looks at whoever is watching
	god_light.position = god.position + Vector3(0, 1.4, 0)
	god_light.light_energy = 3.5 * strong
	for k in rings.size():
		var out := fposmod(god_age * 0.45 + k / 3.0, 1.0)
		rings[k].scale = Vector3(0.4 + out * 3.4, 0.5, 0.4 + out * 3.4)
		rings[k].position.y = ground + 0.06
		rings[k].material_override.albedo_color.a = (1 - out) * strong * 0.8


## Two sides fight before the town.
func clash() -> void:
	fighting = CLASH


func _fight() -> void:
	var from := Vector2(spot(int(siege.tile))) if siege.has("tile") and not siege.held else Vector2(centre)
	var at := _on_land(from.lerp(Vector2(centre), 0.3))
	var beat := absf(sin(clock * 7))
	var strong := clampf(minf(fighting, CLASH - fighting) * 2.5, 0, 1)
	sparks.position = at + Vector3(0, 1.5, 0)
	sparks.emitting = fighting > 0.5
	for side in 2:
		var lean := (0.55 + 0.35 * beat) * (1 if side == 0 else -1)
		swords[side].visible = fighting > 0
		var turn := Basis(Vector3.UP, eye.now_turned) * Basis(Vector3.BACK, lean)
		swords[side].transform = Transform3D(turn.scaled(Vector3.ONE * strong * 1.4), at + Vector3(0, 0.9, 0) + Basis(Vector3.UP, eye.now_turned) * Vector3(0.28 if side == 0 else -0.28, 0, 0.03 * side))
	if men != null:
		for i in stands.size():
			var moved := stands[i]
			if fighting > 0:
				moved.origin += Vector3(sin(clock * 9 + i * 2), 0.25 * absf(sin(clock * 12 + i)), sin(clock * 11 + i * 5)) * 0.07
			men.multimesh.set_instance_transform(i, moved)
	if fighting <= 0:
		_stop_fight()


func _stop_fight() -> void:
	sparks.emitting = false
	for sword in swords:
		sword.hide()


func aim(radius: float) -> void:
	aim_radius = radius
	aim_tile = -1
	_show_aim()


func point(tile: int) -> void:
	aim_tile = tile
	_show_aim()


func _show_aim() -> void:
	var here := spot(aim_tile) if in_reach(aim_tile) else Vector2i(-1, -1)
	world.land.ground.set_shader_parameter("aim", Vector4(here.x, here.y, aim_radius / 1000, 1 if aim_radius > 0 else 0))
	world.land.ground.set_shader_parameter("reach", Vector3(centre.x, centre.y, reach / 1000))


## The same estimate of distance as the simulation, in milli-tiles.
static func distance(a: Vector2i, b: Vector2i) -> int:
	var d := (a - b).abs()
	return maxi(d.x, d.y) * 1000 + mini(d.x, d.y) * 400


func in_reach(tile: int) -> bool:
	return tile >= 0 and distance(centre, spot(tile)) <= reach


func spot(tile: int) -> Vector2i:
	return Vector2i(tile % world.width, tile / world.width)


func draw_marks() -> void:
	if world.width == 0:
		return
	for tile: int in ruins:
		if world.is_ruin(tile):
			_draw_name(world.tile_position(tile) + Vector3(0, 0.95, 0), ruins[tile])
	if not siege.is_empty() and not siege.held:
		var at: Vector3 = world.tile_position(int(siege.tile))
		_draw_bar(at + Vector3(0, 1.35, 0), siege.worn / 1000.0, Color("ff7a5c"))
		_draw_name(at + Vector3(0, 1.35, 0), "%s %d คน" % [Text.god(siege.by, scene), siege.men], -8)
	if work.get("tile", -1) >= 0:
		_draw_bar(world.tile_position(int(work.tile)) + Vector3(0, 2.1, 0), work.done / 1000.0, Color("f0c04f"))


## Where a place is on the screen, or nothing when it is behind the eye or far away.
func _seen(at: Vector3) -> Variant:
	if eye.camera.is_position_behind(at) or eye.camera.global_position.distance_to(at) > 48:
		return null
	return eye.camera.unproject_position(at)


func _draw_name(where: Vector3, text: String, lift := 0) -> void:
	var at = _seen(where)
	if at == null:
		return
	var from: Vector2 = at - Vector2(110, -lift)
	marks.draw_string_outline(font, from, text, HORIZONTAL_ALIGNMENT_CENTER, 220, 14, 6, Color(0.05, 0.06, 0.07, 0.8))
	marks.draw_string(font, from, text, HORIZONTAL_ALIGNMENT_CENTER, 220, 14, Color("f4ecd8"))


func _draw_bar(where: Vector3, share: float, color: Color) -> void:
	var at = _seen(where)
	if at == null:
		return
	marks.draw_rect(Rect2(at - Vector2(41, 0), Vector2(82, 10)), Color(0.05, 0.06, 0.07, 0.85))
	marks.draw_rect(Rect2(at - Vector2(39, -2), Vector2(78 * share, 6)), color)
