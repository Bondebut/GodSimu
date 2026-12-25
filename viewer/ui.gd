extends RefCounted
## Small builders shared by every screen.

const BRONZE := Color("b9965a")
const GOLD := Color("ffd36b")
const INK := Color("fbf6ea")
const FAINT := Color("b9c1da") # for what only explains
const ROSE := Color("f0968c")
const GREEN := Color("9ed6a0")


static func theme() -> Theme:
	var font: FontFile = preload("res://fonts/latin.woff2").duplicate()
	font.fallbacks = [preload("res://fonts/thai.woff2")]
	var theme := Theme.new()
	theme.default_font = font
	theme.default_font_size = 17
	var panel := _box(Color(0.066, 0.086, 0.170, 0.92), 10, 14, Color(BRONZE, 0.95))
	panel.shadow_color = Color(0, 0, 0, 0.35)
	panel.shadow_size = 8
	theme.set_stylebox("panel", "PanelContainer", panel)
	_buttons(theme, "Button", Color("2b3762"), Color(BRONZE, 0.5), 6, 8)
	_buttons(theme, "OptionButton", Color("2b3762"), Color(BRONZE, 0.5), 6, 8)
	# The one thing to do next.
	_buttons(theme, "Primary", Color("b57f26"), GOLD.darkened(0.15), 6, 8)
	# One of several pages or choices. The one that is chosen is filled.
	_buttons(theme, "Choice", Color(1, 1, 1, 0.05), Color.TRANSPARENT, 6, 6)
	theme.set_stylebox("pressed", "Choice", _box(Color("9c6f24"), 6, 6, GOLD.darkened(0.15)))
	# What can be touched without looking like a button.
	_buttons(theme, "Plain", Color.TRANSPARENT, Color.TRANSPARENT, 6, 4)
	theme.set_stylebox("pressed", "Plain", _box(Color(1, 1, 1, 0.12), 6, 4))
	for kind in ["Primary", "Choice", "Plain"]:
		theme.set_type_variation(kind, "Button")
	for kind in ["Label", "Button", "OptionButton", "LineEdit"]:
		theme.set_color("font_color", kind, INK)
	theme.set_color("font_disabled_color", "Button", Color(1, 1, 1, 0.45))
	theme.set_stylebox("normal", "LineEdit", _box(Color("111831"), 6, 8, Color(BRONZE, 0.5)))
	theme.set_stylebox("background", "ProgressBar", _box(Color(1, 1, 1, 0.1), 4, 0))
	var line := StyleBoxLine.new()
	line.color = Color(BRONZE, 0.4)
	theme.set_stylebox("separator", "HSeparator", line)
	theme.set_stylebox("scroll", "VScrollBar", _box(Color(1, 1, 1, 0.04), 3, 3))
	theme.set_stylebox("grabber", "VScrollBar", _box(Color(BRONZE, 0.6), 3, 3))
	for state in ["grabber_highlight", "grabber_pressed"]:
		theme.set_stylebox(state, "VScrollBar", _box(BRONZE, 3, 3))
	return theme


static func _buttons(theme: Theme, kind: String, color: Color, edge: Color, corner: int, margin: int) -> void:
	var bare := color.a == 0
	theme.set_stylebox("normal", kind, _box(color, corner, margin, edge))
	theme.set_stylebox("hover", kind, _box(Color(1, 1, 1, 0.08) if bare else color.lightened(0.1), corner, margin, edge))
	theme.set_stylebox("pressed", kind, _box(Color("9c6f24"), corner, margin, GOLD.darkened(0.15)))
	theme.set_stylebox("disabled", kind, _box(Color(color.darkened(0.3), color.a), corner, margin, Color(edge, edge.a * 0.4)))


static func _box(color: Color, corner: int, margin: int, edge := Color.TRANSPARENT) -> StyleBoxFlat:
	var box := StyleBoxFlat.new()
	if edge.a > 0:
		box.set_border_width_all(1)
		box.border_color = edge
	box.bg_color = color
	box.set_corner_radius_all(corner)
	box.set_content_margin_all(margin)
	return box


## A picture for a word, by the name of its file.
static func picture(key: String) -> Texture2D:
	return load("res://icons/%s.svg" % key)


static func icon(key: String, size := 20, color := INK) -> TextureRect:
	var out := TextureRect.new()
	out.texture = picture(key)
	out.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	out.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_CENTERED
	out.custom_minimum_size = Vector2(size, size)
	out.mouse_filter = Control.MOUSE_FILTER_IGNORE
	out.modulate = color
	return out


## The heading of a group of things that belong together.
static func section(text: String) -> HBoxContainer:
	var out := row(10)
	out.custom_minimum_size.y = 30
	var name_ := label(text, 15)
	name_.modulate = GOLD
	var line := HSeparator.new()
	line.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	line.mouse_filter = Control.MOUSE_FILTER_IGNORE
	out.add_child(name_)
	out.add_child(line)
	return out


static func label(text := "", size := 17, wrap := false) -> Label:
	var out := Label.new()
	out.text = text
	out.add_theme_font_size_override("font_size", size)
	if wrap:
		out.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
		out.custom_minimum_size.x = 100
	return out


static func button(text: String, action: Callable, height := 48, size := 17, kind := "") -> Button:
	var out := Button.new()
	out.theme_type_variation = kind
	out.text = text
	out.custom_minimum_size = Vector2(88 if height >= 48 else 0, height)
	out.add_theme_font_size_override("font_size", size)
	out.focus_mode = Control.FOCUS_NONE
	out.mouse_filter = Control.MOUSE_FILTER_PASS # so that a finger on it can still scroll
	out.pressed.connect(action)
	return out


static func panel(content: Control, across := Control.SIZE_FILL, down := Control.SIZE_SHRINK_BEGIN) -> PanelContainer:
	var out := PanelContainer.new()
	out.size_flags_horizontal = across
	out.size_flags_vertical = down
	out.add_child(content)
	return out


static func column(gap := 6) -> VBoxContainer:
	var out := VBoxContainer.new()
	out.add_theme_constant_override("separation", gap)
	return out


static func row(gap := 8) -> HBoxContainer:
	var out := HBoxContainer.new()
	out.add_theme_constant_override("separation", gap)
	return out


static func grid(columns: int, headings: Array) -> GridContainer:
	var out := GridContainer.new()
	out.columns = columns
	out.add_theme_constant_override("h_separation", 14)
	out.add_theme_constant_override("v_separation", 0)
	cells(out, headings)
	return out


## Adds one row: a name, then numbers aligned to the right.
static func cells(to: GridContainer, texts: Array) -> void:
	for i in texts.size():
		var cell := label(texts[i], 14)
		cell.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		if i > 0:
			cell.horizontal_alignment = HORIZONTAL_ALIGNMENT_RIGHT
		to.add_child(cell)


## As tall as what is in it, until it reaches the limit. Then it scrolls.
class Fit extends ScrollContainer:
	var limit := 10000.0
	var content: Control

	func _init(inside: Control) -> void:
		content = inside
		horizontal_scroll_mode = SCROLL_MODE_DISABLED
		# A bar that came and went would change how text wraps, and with it the
		# height that decides whether there is a bar.
		vertical_scroll_mode = SCROLL_MODE_RESERVE
		inside.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		var beside := MarginContainer.new() # keeps it away from the bar
		beside.add_theme_constant_override("margin_right", 8)
		beside.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		beside.mouse_filter = Control.MOUSE_FILTER_PASS
		beside.add_child(inside)
		add_child(beside)
		inside.minimum_size_changed.connect(fit)

	func fit() -> void:
		custom_minimum_size.y = maxf(minf(content.get_combined_minimum_size().y, limit), 0)


## A named bar from 0 to a maximum, with its value written at the end.
class Meter extends HBoxContainer:
	var bar := ProgressBar.new()
	var caption := Label.new()
	var value := Label.new()
	var paint := StyleBoxFlat.new()

	func _init(text: String, color: Color, width := 110) -> void:
		add_theme_constant_override("separation", 8)
		for part: Label in [caption, value]:
			part.add_theme_font_size_override("font_size", 14)
		caption.text = text
		caption.custom_minimum_size.x = width
		bar.show_percentage = false
		bar.custom_minimum_size = Vector2(60, 10)
		bar.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		bar.size_flags_vertical = Control.SIZE_SHRINK_CENTER
		paint.set_corner_radius_all(4)
		bar.add_theme_stylebox_override("fill", paint)
		tint(color)
		value.custom_minimum_size.x = 64
		value.horizontal_alignment = HORIZONTAL_ALIGNMENT_RIGHT
		for part: Control in [caption, bar, value]:
			add_child(part)

	func show_value(now: float, most: float, text: String) -> void:
		bar.max_value = maxf(most, 1)
		bar.value = now
		value.text = text

	func tint(color: Color) -> void:
		paint.bg_color = color
