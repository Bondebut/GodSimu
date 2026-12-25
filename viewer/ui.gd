extends RefCounted
## Small builders shared by every screen.

const BRONZE := Color("a5854c")


static func theme() -> Theme:
	var font: FontFile = preload("res://fonts/latin.woff2").duplicate()
	font.fallbacks = [preload("res://fonts/thai.woff2")]
	var theme := Theme.new()
	theme.default_font = font
	theme.default_font_size = 17
	var panel := _box(Color(0.075, 0.073, 0.068, 0.92), 5, 14, Color(BRONZE, 0.7))
	panel.shadow_color = Color(0, 0, 0, 0.4)
	panel.shadow_size = 8
	theme.set_stylebox("panel", "PanelContainer", panel)
	var shades := {
		"normal": [Color("35312b"), Color(BRONZE, 0.55)], "hover": [Color("464037"), BRONZE],
		"pressed": [Color("7a5c2c"), BRONZE.lightened(0.4)], "disabled": [Color("24221f"), Color(BRONZE, 0.2)],
	}
	for state in shades:
		for kind in ["Button", "OptionButton"]:
			var face := _box(shades[state][0], 4, 6, shades[state][1])
			if state != "pressed": # stands out a little from the panel
				face.shadow_color = Color(0, 0, 0, 0.35)
				face.shadow_size = 2
				face.shadow_offset = Vector2(0, 1)
			theme.set_stylebox(state, kind, face)
	for kind in ["Label", "Button", "OptionButton", "LineEdit"]:
		theme.set_color("font_color", kind, Color("f1eadb"))
	theme.set_color("font_disabled_color", "Button", Color(1, 1, 1, 0.45))
	theme.set_stylebox("normal", "LineEdit", _box(Color("1c1a17"), 4, 8, Color(BRONZE, 0.55)))
	theme.set_stylebox("background", "ProgressBar", _box(Color("2a2824"), 4, 0))
	theme.set_stylebox("fill", "ProgressBar", _box(Color("5b8fd6"), 4, 0))
	return theme


static func _box(color: Color, corner: int, margin: int, edge := Color.TRANSPARENT) -> StyleBoxFlat:
	var box := StyleBoxFlat.new()
	if edge.a > 0:
		box.set_border_width_all(1)
		box.border_color = edge
	box.bg_color = color
	box.set_corner_radius_all(corner)
	box.set_content_margin_all(margin)
	return box


static func label(text := "", size := 17, wrap := false) -> Label:
	var out := Label.new()
	out.text = text
	out.add_theme_font_size_override("font_size", size)
	if wrap:
		out.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
		out.custom_minimum_size.x = 100
	return out


static func button(text: String, action: Callable, height := 48, size := 17) -> Button:
	var out := Button.new()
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
		add_child(inside)
		inside.minimum_size_changed.connect(fit)

	func fit() -> void:
		custom_minimum_size.y = maxf(minf(content.get_combined_minimum_size().y, limit), 0)


## A named bar from 0 to a maximum, with its value written at the end.
class Meter extends HBoxContainer:
	var bar := ProgressBar.new()
	var caption := Label.new()
	var value := Label.new()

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
		bar.modulate = color.lightened(0.2)
		bar.add_theme_stylebox_override("fill", _white())
		value.custom_minimum_size.x = 64
		value.horizontal_alignment = HORIZONTAL_ALIGNMENT_RIGHT
		for part: Control in [caption, bar, value]:
			add_child(part)

	func show_value(now: float, most: float, text: String) -> void:
		bar.max_value = maxf(most, 1)
		bar.value = now
		value.text = text

	static func _white() -> StyleBoxFlat:
		var box := StyleBoxFlat.new()
		box.bg_color = Color.WHITE
		box.set_corner_radius_all(4)
		return box
