extends Control
## The whole world seen from above, each continent apart: who rules where, the towns, the
## caravans on their way, and the armies.

signal picked(region: int)

const Text := preload("res://text.gd")
const Flag := preload("res://flag.gd")
const SEA := Color("2c5f82")
const LAND: Array[Color] = [Color("3f7fae"), Color("8fb573"), Color("5c8f58"), Color("8b8f98"),
	SEA, Color("dcc484"), Color("6f8558"), Color("aeb596"),
]
const REGION_TILES := 64.0
## Where each continent lies on the chart, in regions, by how many there are.
const GAP := 0.5
const CHART := [[], [Vector2(0, 0)], [Vector2(0, 0), Vector2(1, 0)], [Vector2(0, 0), Vector2(1, 0), Vector2(0.5, 1)]]

var texture: ImageTexture
var cols := 1
var rows := 1
var span := 1 # columns of a continent
var lands := 1
var zones: Array = []
var globe := {}
var wonders := {} # names by region
var ruins: Array = []
var chosen := 0
var on_screen := 0


func setup(scene: Dictionary) -> void:
	cols = int(scene.cols)
	rows = int(scene.rows)
	span = int(scene.span) if scene.span > 0 else cols
	lands = cols / span
	zones = scene.zones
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
		for i in cols * rows:
			if _square(i).has_point(event.position):
				chosen = i
				picked.emit(chosen)
				queue_redraw()


func _scale() -> float:
	var whole := _chart() * REGION_TILES
	return minf(size.x / whole.x, size.y / whole.y)


## The size of the whole chart, in regions.
func _chart() -> Vector2:
	var most := Vector2.ZERO
	for at: Vector2 in CHART[lands]:
		most = most.max(at)
	return Vector2(span, rows) + most * Vector2(span + GAP, rows + GAP)


## The corner of a region on the chart, in regions.
func _cell(region: int) -> Vector2:
	var column := region % cols
	return _shore(column / span) + Vector2(column % span, region / cols)


func _shore(land: int) -> Vector2:
	return CHART[lands][land] * Vector2(span + GAP, rows + GAP)


func _corner() -> Vector2:
	return (size - _chart() * REGION_TILES * _scale()) / 2


func _place(region: int) -> Vector2:
	var r: Dictionary = globe.regions[region]
	return _corner() + (_cell(region) * REGION_TILES + Vector2(r.x, r.y)) * _scale()


func _square(region: int) -> Rect2:
	var side := REGION_TILES * _scale()
	return Rect2(_corner() + _cell(region) * side, Vector2(side, side))


func _draw() -> void:
	if globe.is_empty():
		return
	var side := REGION_TILES * _scale()
	if lands > 1:
		draw_rect(Rect2(Vector2.ZERO, size), SEA)
	for land in lands:
		var picture := texture.get_size() / Vector2(lands, 1)
		draw_texture_rect_region(texture, Rect2(_corner() + _shore(land) * side, Vector2(span, rows) * side), Rect2(Vector2(land * picture.x, 0), picture))
	for i in globe.regions.size():
		_draw_region(i)
	for r: Dictionary in ruins:
		_draw_ruin(_corner() + (_cell(int(r.region)) * REGION_TILES + Vector2(r.x, r.y)) * _scale(), r.known)
	for c in globe.caravans:
		var from := _place(int(c.from))
		var to := _place(int(c.to))
		draw_dashed_line(from, to, Color(1, 1, 1, 0.55), 2, 7)
		draw_circle(from.lerp(to, c.gone / 1000.0), 5, Color("fff1c4"))
	for a in globe.armies:
		if not a.camped:
			draw_line(_place(int(a.home)), _place(int(a.to)), Color(Text.god_color(a.god), 0.8), 3, true)
	for i in globe.regions.size():
		_draw_town(i)
	for a in globe.armies:
		_draw_army(a)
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
	var small := _square(i).size.x < 80 # there is only room for a name
	var radius := _radius(i)
	draw_circle(at, radius + 2, Color(0.07, 0.1, 0.14))
	if r.has("siege"):
		# A ring closes around the town as its defence wears down.
		var share: float = 1.0 if r.siege.held else r.siege.worn / 1000.0
		draw_arc(at, radius + 5, 0, TAU, 40, Color(0.07, 0.1, 0.14, 0.85), 6, true)
		draw_arc(at, radius + 5, -PI / 2, -PI / 2 + TAU * maxf(share, 0.04), 40, Color("ff5a3c"), 4, true)
	draw_circle(at, radius, Text.god_color(r.ruler))
	if r.hungry:
		draw_circle(at, radius * 0.45, Color("c0392b"))
	for n in wonders.get(i, []).size():
		_draw_star(at + Vector2(n * 15, -radius - 11), 8)
	var font := get_theme_font("font", "Label")
	var letters := 10 if small else 14 if lands == 1 else 12
	for pass_ in 2:
		var ink := Color(0.07, 0.1, 0.14) if pass_ == 0 else Color.WHITE
		var spot := Vector2(_square(i).position.x, at.y + radius + letters + 3)
		for line in [r.name] if small else [r.name, "%d คน" % r.population]:
			if pass_ == 0:
				draw_string_outline(font, spot, line, HORIZONTAL_ALIGNMENT_CENTER, _square(i).size.x, letters, 5, ink)
			else:
				draw_string(font, spot, line, HORIZONTAL_ALIGNMENT_CENTER, _square(i).size.x, letters, ink)
			spot.y += letters + 2


func _radius(i: int) -> float:
	return 5 + sqrt(globe.regions[i].population) / (8 if _square(i).size.x < 80 else 4)


## An army on its way, or before the gate, with how many they are.
func _draw_army(a: Dictionary) -> void:
	var home := _place(int(a.home))
	var to := _place(int(a.to))
	var at := to.move_toward(home, _radius(int(a.to)) + 14) if a.camped else home.lerp(to, 1 - a.gone / 1000.0 if a.back else a.gone / 1000.0)
	Flag.paint(self, at + Vector2(0, 6), Text.god_color(a.god), 26)
	var font := get_theme_font("font", "Label")
	var spot := at + Vector2(-20, 20)
	draw_string_outline(font, spot, str(int(a.men)), HORIZONTAL_ALIGNMENT_CENTER, 40, 13, 5, Color(0.07, 0.1, 0.14))
	draw_string(font, spot, str(int(a.men)), HORIZONTAL_ALIGNMENT_CENTER, 40, 13, Color.WHITE)


## Three broken pillars, fainter while nobody has been there.
func _draw_ruin(at: Vector2, known: bool) -> void:
	var ink := Color(0.07, 0.1, 0.14, 0.9 if known else 0.45)
	var stone := Color(0.95, 0.92, 0.84, 1.0 if known else 0.6)
	var parts: Array[Rect2] = [Rect2(-6, -6, 3, 6), Rect2(-1.5, -10, 3, 10), Rect2(3, -4, 3, 4), Rect2(-7, 0, 14, 2.5)]
	for part in parts:
		draw_rect(Rect2(at + part.position, part.size).grow(1.2), ink)
	for part in parts:
		draw_rect(Rect2(at + part.position, part.size), stone)


func _draw_star(at: Vector2, radius: float) -> void:
	var points: PackedVector2Array = []
	for k in 10:
		points.append(at + Vector2.from_angle(k * TAU / 10 - PI / 2) * (radius if k % 2 == 0 else radius * 0.45))
	draw_colored_polygon(points, Color("ffd76a"))
	points.append(points[0])
	draw_polyline(points, Color(0.07, 0.1, 0.14), 1.5, true)
