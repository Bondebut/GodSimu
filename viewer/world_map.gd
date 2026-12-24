extends Control
## The whole continent seen from above: who rules where, the towns, and the
## caravans on their way.

signal picked(region: int)

const Text := preload("res://text.gd")
const LAND: Array[Color] = [Color("3f7fae"), Color("8fb573"), Color("5c8f58"), Color("8b8f98")]
const REGION_TILES := 64.0

var texture: ImageTexture
var cols := 1
var rows := 1
var globe := {}
var chosen := 0
var on_screen := 0


func setup(scene: Dictionary) -> void:
	cols = int(scene.cols)
	rows = int(scene.rows)
	on_screen = int(scene.region)
	chosen = on_screen
	var across: int = scene.land.size() / (rows * cols * 16) * cols
	var image := Image.create(across, rows * 16, false, Image.FORMAT_RGB8)
	for i in scene.land.size():
		image.set_pixel(i % across, i / across, LAND[int(scene.land[i])])
	texture = ImageTexture.create_from_image(image)
	texture_filter = CanvasItem.TEXTURE_FILTER_NEAREST
	queue_redraw()


func show_globe(new_globe: Dictionary) -> void:
	globe = new_globe
	if is_visible_in_tree():
		queue_redraw()


func _gui_input(event: InputEvent) -> void:
	if event is InputEventMouseButton and event.pressed and event.button_index == MOUSE_BUTTON_LEFT:
		var at: Vector2 = (event.position - _corner()) / (_scale() * REGION_TILES)
		if Rect2(0, 0, cols, rows).has_point(at):
			chosen = int(at.y) * cols + int(at.x)
			picked.emit(chosen)
			queue_redraw()


func _scale() -> float:
	return minf(size.x / (cols * REGION_TILES), size.y / (rows * REGION_TILES))


func _corner() -> Vector2:
	return (size - Vector2(cols, rows) * REGION_TILES * _scale()) / 2


func _place(region: int) -> Vector2:
	var r: Dictionary = globe.regions[region]
	return _corner() + (Vector2(region % cols, region / cols) * REGION_TILES + Vector2(r.x, r.y)) * _scale()


func _square(region: int) -> Rect2:
	var side := REGION_TILES * _scale()
	return Rect2(_corner() + Vector2(region % cols, region / cols) * side, Vector2(side, side))


func _draw() -> void:
	if globe.is_empty():
		return
	draw_texture_rect(texture, Rect2(_corner(), Vector2(cols, rows) * REGION_TILES * _scale()), false)
	for i in globe.regions.size():
		_draw_region(i)
	for c in globe.caravans:
		var from := _place(int(c.from))
		var to := _place(int(c.to))
		draw_dashed_line(from, to, Color(1, 1, 1, 0.55), 2, 7)
		draw_circle(from.lerp(to, c.gone / 1000.0), 5, Color("fff1c4"))
	for i in globe.regions.size():
		_draw_town(i)
	draw_rect(_square(on_screen).grow(-3), Color(1, 1, 1, 0.5), false, 2)
	draw_rect(_square(chosen).grow(-2), Color.WHITE, false, 4)


func _draw_region(i: int) -> void:
	var r: Dictionary = globe.regions[i]
	var box := _square(i)
	if r.ruler > 0:
		var color := Text.god_color(r.ruler)
		draw_rect(box, Color(color, 0.3))
		draw_rect(box.grow(-2), color, false, 3)
	else:
		draw_rect(box, Color(0, 0, 0, 0.25), false, 1)
	if r.holder > 0 and r.holder != r.ruler:
		# Stripes in the colour of whoever people really obey.
		var color := Color(Text.god_color(r.holder), 0.75)
		var step := box.size.x / 6
		for k in range(1, 12):
			var d := k * step
			var from := Vector2(minf(d, box.size.x), maxf(d - box.size.x, 0))
			draw_line(box.position + from, box.position + Vector2(from.y, from.x), color, 2)


func _draw_town(i: int) -> void:
	var r: Dictionary = globe.regions[i]
	if r.population == 0:
		return
	var at := _place(i)
	var radius := 5 + sqrt(r.population) / 4
	draw_circle(at, radius + 2, Color(0.07, 0.1, 0.14))
	draw_circle(at, radius, Text.god_color(r.ruler))
	if r.hungry:
		draw_circle(at, radius * 0.45, Color("c0392b"))
	var font := get_theme_font("font", "Label")
	for pass_ in 2:
		var ink := Color(0.07, 0.1, 0.14) if pass_ == 0 else Color.WHITE
		var spot := Vector2(_square(i).position.x, at.y + radius + 17)
		for line in [r.name, "%d คน" % r.population]:
			if pass_ == 0:
				draw_string_outline(font, spot, line, HORIZONTAL_ALIGNMENT_CENTER, _square(i).size.x, 14, 5, ink)
			else:
				draw_string(font, spot, line, HORIZONTAL_ALIGNMENT_CENTER, _square(i).size.x, 14, ink)
			spot.y += 16
