extends Node3D
## The camera, the sun and the sky. The camera looks at a spot on the land from a
## distance, and can be turned around it and tilted.

const NEAREST := 3.5 # tiles from the spot
const FURTHEST := 62.0
const FIRST := 21.0
const LOWEST := 0.10 # radians above the horizon
const HIGHEST := 1.35
const SUNWARDS := Vector3(0.72, -0.66, -0.36) # the way the light goes
const CLEAR := Color("a6d8ea") # the air far away
const SHADE := Color("8f9fe6") # what lies in the shade is blue, and never black
const HASTE := 10.0 # how fast it follows

@onready var world: Node3D = $"../World"

var camera := Camera3D.new()
var sun := DirectionalLight3D.new()
var air := WorldEnvironment.new()
var sky := ShaderMaterial.new()
var spot := Vector3.ZERO # where it looks
var far := FIRST
var turned := PI / 4
var tilt := 0.0 # added to what goes with the distance
var now_far := FIRST
var now_spot := Vector3.ZERO
var now_turned := PI / 4
var gloom := 0.0 # how dark the clouds are while it rains


func _ready() -> void:
	camera.fov = 32
	camera.near = 0.3
	camera.far = 220
	add_child(camera)
	sun.basis = Basis.looking_at(SUNWARDS)
	sun.light_color = Color(1.0, 0.90, 0.72)
	sun.shadow_enabled = true
	sun.shadow_bias = 0.03
	sun.shadow_normal_bias = 1.2
	sun.directional_shadow_mode = DirectionalLight3D.SHADOW_ORTHOGONAL if OS.has_feature("mobile") else DirectionalLight3D.SHADOW_PARALLEL_4_SPLITS
	add_child(sun)
	sky.shader = preload("res://sky.gdshader")
	var e := Environment.new()
	e.background_mode = Environment.BG_SKY
	e.sky = Sky.new()
	e.sky.sky_material = sky
	e.ambient_light_source = Environment.AMBIENT_SOURCE_COLOR
	e.ambient_light_color = SHADE
	e.tonemap_mode = Environment.TONE_MAPPER_FILMIC
	e.tonemap_exposure = 1.0
	e.tonemap_white = 6.0
	e.adjustment_enabled = true
	e.adjustment_saturation = 1.03
	e.adjustment_contrast = 1.10
	e.glow_enabled = true
	e.glow_intensity = 0.5
	e.glow_bloom = 0.10
	e.glow_hdr_threshold = 1.0
	if not OS.has_feature("mobile"):
		e.ssao_enabled = true
		e.ssao_radius = 0.22
		e.ssao_intensity = 0.5
	e.fog_enabled = true
	e.fog_light_color = CLEAR
	e.fog_sun_scatter = 0.1
	e.fog_sky_affect = 0.0
	air.environment = e
	add_child(air)
	place(true)


## Goes to look at the town from where one usually does.
func go_home() -> void:
	spot = world.village_position()
	far = FIRST
	turned = PI / 4
	tilt = 0
	place(true)


func pan(by: Vector2) -> void:
	var tall := get_viewport().get_visible_rect().size.y
	var step := now_far * 2 * tan(deg_to_rad(camera.fov) / 2) / tall
	var move := Vector3(-by.x, 0, -by.y / sin(_height())) * step
	spot += move.rotated(Vector3.UP, turned)
	spot.x = clampf(spot.x, 0, world.width - 1)
	spot.z = clampf(spot.z, 0, world.height - 1)


func zoom(by: float) -> void:
	far = clampf(far / by, NEAREST, FURTHEST)


func turn(by: float) -> void:
	turned += by


func lean(by: float) -> void:
	var usual := _usual(far)
	tilt = clampf(tilt + by, LOWEST - usual, HIGHEST - usual)


## The further away, the more it looks down.
static func _usual(distance: float) -> float:
	return lerpf(0.52, 0.98, smoothstep(0.0, 1.0, inverse_lerp(log(NEAREST), log(FURTHEST), log(distance))))


func _height() -> float:
	return clampf(_usual(now_far) + tilt, LOWEST, HIGHEST)


func _process(delta: float) -> void:
	var step := 1 - exp(-HASTE * delta)
	if now_spot.distance_to(spot) + absf(now_far - far) + absf(now_turned - turned) > 0.0005:
		now_spot = now_spot.lerp(spot, step)
		now_far = lerpf(now_far, far, step)
		now_turned = lerpf(now_turned, turned, step)
	place()


func place(at_once := false) -> void:
	if at_once:
		now_spot = spot
		now_far = far
		now_turned = turned
	var up := _height()
	var middle := now_spot
	if world.width > 0:
		middle.y = maxf(world.land.height_at(middle.x, middle.z), 0) * 0.7
	var way := Vector3(0, sin(up), cos(up)).rotated(Vector3.UP, now_turned)
	var at := middle + way * now_far
	if world.width > 0: # never inside a mountain
		at.y = maxf(at.y, world.land.height_at(at.x, at.z) + 0.8)
	camera.look_at_from_position(at, middle)
	sun.directional_shadow_max_distance = now_far * 2.2 + 6
	var e := air.environment
	e.fog_density = lerpf(0.0060, 0.0016, clampf(now_far / 40, 0, 1)) * (1 + gloom * 1.5)
	sun.light_energy = 2.9 * (1 - 0.60 * gloom)
	e.ambient_light_energy = 1.05 - 0.10 * gloom
	sky.set_shader_parameter("gloom", gloom)
	e.fog_light_color = CLEAR.lerp(Color("7f8a94"), gloom)


func overcast(on: bool) -> void:
	gloom = 1.0 if on else 0.0


## The tile under a point of the screen, or -1.
func tile_under(at: Vector2) -> int:
	return world.tile_along(camera.project_ray_origin(at), camera.project_ray_normal(at))
