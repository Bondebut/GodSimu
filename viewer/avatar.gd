extends Control
## Draws the god from the choices made when it was created.

const SKIN := {"dawn": Color("f3cdb0"), "dusk": Color("8d5f49"), "moonlit": Color("cfd6e6"), "bronze": Color("c08552")}
const HAIR := {"dawn": Color("d98e3f"), "dusk": Color("2c2233"), "moonlit": Color("eef1fa"), "bronze": Color("5a3320")}
const AURA := {"nature": Color("7fd08a"), "water": Color("6cb8f0"), "fire": Color("f58a4b"), "earth": Color("d6b15c")}
const SHOULDER := {"slender": 25.0, "sturdy": 36.0, "tall": 27.0}
const SIZE := Vector2(160, 220)
## The peoples whose skin is not like a human's: the colour, and how much of it shows
## through each look.
const HIDE := {"orc": Color("6f9a4e"), "lizardfolk": Color("3f9c8a"), "insectoid": Color("b07a3a")}

var avatar := {}


func show_avatar(new_avatar: Dictionary) -> void:
	avatar = new_avatar
	queue_redraw()


func _draw() -> void:
	if avatar.is_empty():
		return
	var fit := minf(size.x / SIZE.x, size.y / SIZE.y)
	paint(self, avatar, size / 2 - SIZE * fit / 2, fit)


## Paints the figure in a box of SIZE times scale whose corner is at `at`.
static func paint(on: CanvasItem, who: Dictionary, at: Vector2, scale: float, alpha := 1.0) -> void:
	on.draw_set_transform(at, 0, Vector2(scale, scale))
	var aura: Color = AURA[who.element]
	var skin: Color = SKIN[who.look]
	var hair: Color = HAIR[who.look]
	if HIDE.has(who.kin):
		skin = skin.lerp(HIDE[who.kin], 0.75)
	var female: bool = who.sex == "female"
	var short: bool = who.kin == "dwarf"
	var top := 62.0 if short else (38.0 if who.build == "tall" else 48.0)
	var head := Vector2(80, top + 14)
	var wide: float = SHOULDER[who.build] + (6.0 if short else 0.0)
	var neck := head.y + 22
	var base := 210.0

	for i in 5:
		on.draw_circle(head, 58 - i * 7, _fade(aura, 0.07 * alpha))
	_symbol(on, who.symbol, Vector2(80, head.y), aura.lightened(0.35), alpha)

	# Long hair falls behind the shoulders.
	if (female or who.kin == "elf") and not who.kin in ["lizardfolk", "insectoid"]:
		_shape(on, [Vector2(60, head.y - 6), Vector2(100, head.y - 6), Vector2(106, neck + 44), Vector2(80, neck + 52), Vector2(54, neck + 44)], hair, alpha)

	_attire(on, who.attire, aura, neck, wide, base, alpha)

	# Hands, neck, ears and face.
	for side: float in [-1.0, 1.0]:
		on.draw_circle(Vector2(80 + side * (wide + 6), neck + 74), 6.5, _fade(skin, alpha))
		if who.kin == "elf":
			_shape(on, [Vector2(80 + side * 16, head.y - 4), Vector2(80 + side * 34, head.y - 14), Vector2(80 + side * 17, head.y + 7)], skin, alpha)
		elif who.kin == "beast":
			_shape(on, [Vector2(80 + side * 5, head.y - 16), Vector2(80 + side * 25, head.y - 38), Vector2(80 + side * 19, head.y - 6)], hair, alpha)
			_shape(on, [Vector2(80 + side * 10, head.y - 16), Vector2(80 + side * 21, head.y - 30), Vector2(80 + side * 17, head.y - 9)], skin, alpha)
		elif who.kin == "orc":
			_shape(on, [Vector2(80 + side * 17, head.y - 5), Vector2(80 + side * 31, head.y - 7), Vector2(80 + side * 17, head.y + 6)], skin, alpha)
	_shape(on, [Vector2(73, neck - 8), Vector2(87, neck - 8), Vector2(89, neck + 8), Vector2(71, neck + 8)], skin.darkened(0.12), alpha)
	if who.kin == "lizardfolk":
		_lizard(on, head, skin, hair, aura, alpha)
		on.draw_set_transform(Vector2.ZERO)
		return
	if who.kin == "insectoid":
		_insect(on, head, skin, hair, aura, alpha)
		on.draw_set_transform(Vector2.ZERO)
		return
	on.draw_circle(head, 20, _fade(skin, alpha))
	if who.kin == "orc": # a heavy jaw
		_shape(on, [head + Vector2(-19, 3), head + Vector2(19, 3), head + Vector2(15, 20), head + Vector2(6, 25), head + Vector2(-6, 25), head + Vector2(-15, 20)], skin, alpha)
	_shape(on, _arc(head + Vector2(0, -2), 21.5, PI, TAU) + [head + Vector2(14, -8), head + Vector2(-6, -12), head + Vector2(-17, -2)], hair, alpha)
	if short and who.sex != "female":
		_shape(on, [head + Vector2(-19, 5), head + Vector2(-8, 9), head + Vector2(8, 9), head + Vector2(19, 5), head + Vector2(13, 36), head + Vector2(0, 50), head + Vector2(-13, 36)], hair, alpha)
	for side: float in [-1.0, 1.0]:
		on.draw_circle(head + Vector2(side * 7.5, 2), 2.6, _fade(Color("1d2030"), alpha))
		on.draw_circle(head + Vector2(side * 7.5 + 0.8, 1.2), 0.9, _fade(aura.lightened(0.6), alpha))
	var mouth := {"kind": 3.0, "stern": -2.0, "wise": 0.5}[who.temper] as float
	on.draw_polyline([head + Vector2(-5, 10), head + Vector2(0, 10 + mouth), head + Vector2(5, 10)], _fade(Color("7a3b3b"), alpha), 1.6, true)
	if who.kin == "orc":
		for side: float in [-1.0, 1.0]:
			_shape(on, [head + Vector2(side * 7, 15), head + Vector2(side * 12, 14), head + Vector2(side * 11.5, 7)], Color("f4ecd2"), alpha)
	on.draw_set_transform(Vector2.ZERO)


## A long snout, slit eyes, and a crest where others have hair.
static func _lizard(on: CanvasItem, head: Vector2, skin: Color, crest: Color, aura: Color, alpha: float) -> void:
	for i in 5:
		var way := Vector2.from_angle(PI * 1.5 + (i - 2) * 0.42)
		var side := way.orthogonal() * 6
		_shape(on, [head + way * 14 - side, head + way * (36 - absi(i - 2) * 4), head + way * 14 + side], crest, alpha)
	on.draw_circle(head + Vector2(0, -2), 19, _fade(skin, alpha))
	_shape(on, [head + Vector2(-16, 0), head + Vector2(16, 0), head + Vector2(11, 20), head + Vector2(5, 25), head + Vector2(-5, 25), head + Vector2(-11, 20)], skin.lightened(0.12), alpha)
	for side: float in [-1.0, 1.0]:
		on.draw_circle(head + Vector2(side * 10, -4), 5, _fade(aura.lightened(0.55), alpha))
		on.draw_line(head + Vector2(side * 10, -8), head + Vector2(side * 10, 0), _fade(Color("1d2030"), alpha), 2.2, true)
		on.draw_circle(head + Vector2(side * 3, 15), 1.1, _fade(skin.darkened(0.5), alpha))
		for row in 2:
			on.draw_circle(head + Vector2(side * (14 - row * 3), 7 + row * 5), 1.6, _fade(skin.darkened(0.2), alpha))
	on.draw_polyline([head + Vector2(-9, 19), head + Vector2(0, 21.5), head + Vector2(9, 19)], _fade(skin.darkened(0.5), alpha), 1.4, true)


## Large eyes of many facets, feelers, and jaws that open sideways.
static func _insect(on: CanvasItem, head: Vector2, skin: Color, shell: Color, aura: Color, alpha: float) -> void:
	for side: float in [-1.0, 1.0]:
		on.draw_polyline([head + Vector2(side * 6, -15), head + Vector2(side * 14, -32), head + Vector2(side * 28, -38)], _fade(shell, alpha), 2.6, true)
		on.draw_circle(head + Vector2(side * 28, -38), 3.2, _fade(aura.lightened(0.3), alpha))
		on.draw_polyline([head + Vector2(side * 8, 14), head + Vector2(side * 11, 22), head + Vector2(side * 3, 27)], _fade(shell, alpha), 3.4, true)
	_shape(on, [head + Vector2(-17, -12), head + Vector2(0, -20), head + Vector2(17, -12), head + Vector2(15, 6), head + Vector2(6, 21), head + Vector2(-6, 21), head + Vector2(-15, 6)], skin, alpha)
	_shape(on, [head + Vector2(-9, -16), head + Vector2(0, -20), head + Vector2(9, -16), head + Vector2(0, 0)], shell, alpha)
	for side: float in [-1.0, 1.0]:
		var eye := head + Vector2(side * 12, -1)
		on.draw_circle(eye, 8.5, _fade(Color("221a2c"), alpha))
		for i in 6:
			on.draw_circle(eye + Vector2.from_angle(i * TAU / 6) * 4.6, 1.6, _fade(aura.lightened(0.25), alpha))
		on.draw_circle(eye, 1.8, _fade(aura.lightened(0.5), alpha))


static func _attire(on: CanvasItem, kind: String, aura: Color, neck: float, wide: float, base: float, alpha: float) -> void:
	var cloth := aura.darkened(0.35)
	if kind == "armour":
		cloth = Color("8b95a8")
	elif kind == "leaves":
		cloth = Color("4f8a4c")
	for side: float in [-1.0, 1.0]: # sleeves
		_shape(on, [Vector2(80 + side * wide * 0.7, neck + 6), Vector2(80 + side * (wide + 3), neck + 14), Vector2(80 + side * (wide + 15), neck + 72), Vector2(80 + side * (wide - 5), neck + 72)], cloth.darkened(0.12), alpha)
	_shape(on, [Vector2(80 - wide, neck + 10), Vector2(68, neck + 2), Vector2(92, neck + 2), Vector2(80 + wide, neck + 10), Vector2(80 + wide * 0.75, neck + 60), Vector2(80 + wide * 1.35, base), Vector2(80 - wide * 1.35, base), Vector2(80 - wide * 0.75, neck + 60)], cloth, alpha)
	var trim := aura.lightened(0.45)
	match kind:
		"robe":
			_shape(on, [Vector2(76, neck + 4), Vector2(84, neck + 4), Vector2(88, base), Vector2(72, base)], trim, alpha)
		"armour":
			_shape(on, [Vector2(80 - wide * 0.8, neck + 12), Vector2(80 + wide * 0.8, neck + 12), Vector2(80 + wide * 0.6, neck + 44), Vector2(80, neck + 56), Vector2(80 - wide * 0.6, neck + 44)], Color("c5ccd9"), alpha)
			for side: float in [-1.0, 1.0]:
				on.draw_circle(Vector2(80 + side * wide, neck + 14), 10, _fade(Color("aab3c4"), alpha))
			on.draw_circle(Vector2(80, neck + 30), 6, _fade(aura, alpha))
		"leaves":
			for row in 5:
				var y := neck + 26 + row * 24
				var half := wide * (0.75 + row * 0.12)
				for n in 5:
					var x := 80 + (n - 2) * half * 0.42
					_shape(on, [Vector2(x - 7, y), Vector2(x, y - 6), Vector2(x + 7, y), Vector2(x, y + 15)], Color("6fae5d") if (row + n) % 2 == 0 else Color("5c9a55"), alpha)
	on.draw_line(Vector2(80 - wide * 0.76, neck + 60), Vector2(80 + wide * 0.76, neck + 60), _fade(trim, alpha), 4, true)


## The emblem that shines behind the head.
static func _symbol(on: CanvasItem, kind: String, at: Vector2, color: Color, alpha: float) -> void:
	var ink := _fade(color, 0.9 * alpha)
	match kind:
		"sun":
			on.draw_arc(at, 31, 0, TAU, 40, ink, 3, true)
			for i in 12:
				var ray := Vector2.from_angle(i * TAU / 12)
				on.draw_line(at + ray * 35, at + ray * (46 if i % 2 == 0 else 41), ink, 3, true)
		"moon":
			_shape(on, _arc(at, 42, PI * 0.75, PI * 2.25) + _arc(at + Vector2(0, 9), 37, PI * 2.2, PI * 0.8), color, 0.9 * alpha)
		"tree":
			for i in 7:
				var branch := Vector2.from_angle(PI + i * PI / 6)
				on.draw_line(at + branch * 22, at + branch * 40, ink, 2.5, true)
				on.draw_circle(at + branch * 43, 5, ink)
		"wave":
			for k in 3:
				var points := PackedVector2Array()
				for i in 25:
					points.append(at + Vector2(i * 4 - 48, -12 + k * 12 + sin(i * 0.9 + k) * 4))
				on.draw_polyline(points, ink, 2.5, true)
		"flame":
			for i in 7:
				var out := Vector2.from_angle(PI + i * PI / 6)
				var side := out.orthogonal() * 7
				_shape(on, [at + out * 24 - side, at + out * (48 if i % 2 == 1 else 40), at + out * 24 + side], color, 0.85 * alpha)
		"peak":
			_shape(on, [at + Vector2(-48, 18), at + Vector2(-24, -20), at + Vector2(-12, -6), at + Vector2(0, -42), at + Vector2(14, -8), at + Vector2(26, -22), at + Vector2(48, 18)], color, 0.7 * alpha)


static func _arc(at: Vector2, radius: float, from: float, to: float) -> Array:
	var points := []
	for i in 17:
		points.append(at + Vector2.from_angle(lerpf(from, to, i / 16.0)) * radius)
	return points


static func _shape(on: CanvasItem, points: Array, color: Color, alpha: float) -> void:
	var outline := PackedVector2Array(points)
	on.draw_colored_polygon(outline, _fade(color, alpha))
	outline.append(outline[0])
	on.draw_polyline(outline, _fade(color, alpha), 1.0, true) # soft edges


static func _fade(color: Color, alpha: float) -> Color:
	return Color(color, color.a * alpha)
