extends SubViewportContainer
## The god as it will stand on the land, lit in front of nothing.

const Figure := preload("res://figure.gd")

var view := SubViewport.new()
var figure := Figure.new()
var camera := Camera3D.new()


func _init() -> void:
	stretch = true
	mouse_filter = Control.MOUSE_FILTER_IGNORE
	var over := CanvasItemMaterial.new() # what glows lies over what is behind as light
	over.blend_mode = CanvasItemMaterial.BLEND_MODE_PREMULT_ALPHA
	material = over
	view.own_world_3d = true
	view.transparent_bg = true
	view.msaa_3d = Viewport.MSAA_4X
	view.render_target_update_mode = SubViewport.UPDATE_ONCE
	add_child(view)
	camera.fov = 20
	camera.position = Vector3(0, 1.24, 6.5)
	camera.rotation.x = -0.03
	view.add_child(camera)
	var key := DirectionalLight3D.new()
	key.basis = Basis.looking_at(Vector3(-0.6, -0.7, -0.8))
	key.light_color = Color(1.0, 0.975, 0.93)
	key.light_energy = 1.3
	view.add_child(key)
	var air := WorldEnvironment.new()
	var e := Environment.new()
	e.background_mode = Environment.BG_CLEAR_COLOR
	e.ambient_light_source = Environment.AMBIENT_SOURCE_COLOR
	e.ambient_light_color = Color("8fa3c0")
	e.ambient_light_energy = 0.6
	e.tonemap_mode = Environment.TONE_MAPPER_LINEAR
	e.tonemap_exposure = 1.0
	air.environment = e
	view.add_child(air)
	figure.rotation.y = 0.35
	view.add_child(figure)
	resized.connect(_paint)
	visibility_changed.connect(_paint)


## Shows the head and shoulders only, for where there is little room.
func close_up() -> void:
	camera.position = Vector3(0, 1.68, 3.1)


func show_avatar(who: Dictionary) -> void:
	figure.show_avatar(who)
	_paint()


## A picture is enough, for the figure stands still.
func _paint() -> void:
	view.render_target_update_mode = SubViewport.UPDATE_ONCE
