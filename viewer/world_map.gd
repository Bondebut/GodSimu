extends Control
## The whole world seen from above, each continent apart: who rules where, the towns, the
## caravans on their way, and the armies.

signal picked(region: int)

const Text := preload("res://text.gd")
const Flag := preload("res://flag.gd")
const SEA := Color("3aa5cf")
const WATER := [0, 4] # river and sea, among the kinds of land
const LAND: Array[Color] = [SEA, Color("a5c966"), Color("5a9a4e"), Color("a9a2ae"),
	SEA, Color("f0d79a"), Color("7da262"), Color("e6edf4"),
]
const HIGH: Array[float] = [0.0, 0.3, 0.36, 1.0, 0.0, 0.32, 0.27, 0.33]
const REGION_TILES := 64.0
## Where each continent lies on the chart, in regions, by how many there are.
const GAP := 0.5
const CHART := [[], [Vector2(0, 0)], [Vector2(0, 0), Vector2(1, 0)], [Vector2(0, 0), Vector2(1, 0), Vector2(0.5, 1)]]

var reliefs: Array[ColorRect] = [] # a continent each, under everything that is drawn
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
	for old in reliefs:
		old.queue_free()
	reliefs.clear()
	var wide := across / lands
	for land in lands:
		var image := Image.create(wide, rows * 16, false, Image.FORMAT_RGBA8)
		for y in rows * 16:
			for x in wide:
				image.set_pixel(x, y, _ground(scene.land, across, land * wide, (land + 1) * wide, land * wide + x, y))
		_add_relief(image)
	queue_redraw()


## The colour of the ground, and how high it is. Under water it is that of the shore, so
## that the shore does not turn blue where the two meet.
func _ground(land: Array, across: int, from: int, to: int, x: int, y: int) -> Color:
	var kind := int(land[y * across + x])
	if not kind in WATER:
		return Color(LAND[kind], HIGH[kind])
	var sum := Color(0, 0, 0, 0)
	for down in range(maxi(y - 1, 0), mini(y + 2, rows * 16)):
		for right in range(maxi(x - 1, from), mini(x + 2, to)):
			var near := int(land[down * across + right])
			if not near in WATER:
				sum += Color(LAND[near], 1)
	return Color(LAND[1], 0) if sum.a == 0 else Color(sum.r / sum.a, sum.g / sum.a, sum.b / sum.a, 0)


func _add_relief(image: Image) -> void:
	var paint := ShaderMaterial.new()
	paint.shader = preload("res://relief.gdshader")
	paint.set_shader_parameter("ground", ImageTexture.create_from_image(image))
	paint.set_shader_parameter("noise", preload("res://surfaces/noise.png"))
	paint.set_shader_parameter("cells", Vector2(image.get_size()))
	paint.set_shader_parameter("sea", SEA)
	var relief := ColorRect.new()
	relief.material = paint
	relief.show_behind_parent = true
	relief.mouse_filter = Control.MOUSE_FILTER_IGNORE
	add_child(relief)
	reliefs.append(relief)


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
	for land in lands:
		reliefs[land].position = _corner() + _shore(land) * side
		reliefs[land].size = Vector2(span, rows) * side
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
