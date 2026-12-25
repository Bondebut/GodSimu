extends RefCounted
## Pieces of the interface that are made of several others.

const Ui := preload("res://ui.gd")


## A button with other things on it than its own text.
class Tap extends Button:
	var content: Control
	var edge: Vector2

	func _init(inside: Control, action: Callable, margin := Vector2(6, 4)) -> void:
		theme_type_variation = "Plain"
		focus_mode = Control.FOCUS_NONE
		mouse_filter = Control.MOUSE_FILTER_PASS
		content = inside
		edge = margin
		content.mouse_filter = Control.MOUSE_FILTER_IGNORE
		add_child(content)
		content.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
		content.offset_left = edge.x
		content.offset_right = -edge.x
		content.offset_top = edge.y
		content.offset_bottom = -edge.y
		content.minimum_size_changed.connect(_fit)
		pressed.connect(action)

	func _ready() -> void:
		for part: Control in content.find_children("*", "Control", true, false):
			part.mouse_filter = Control.MOUSE_FILTER_IGNORE # or it would take the touch
		_fit()

	func _fit() -> void:
		custom_minimum_size = content.get_combined_minimum_size() + edge * 2


## A number with its picture and its name.
class Figure extends HBoxContainer:
	var picture: TextureRect
	var caption: Label
	var value: Label

	func _init(key: String, text: String, color := Ui.GOLD) -> void:
		add_theme_constant_override("separation", 7)
		picture = Ui.icon(key, 22, color)
		caption = Ui.label(text, 12)
		caption.modulate = Ui.FAINT
		value = Ui.label("", 16)
		var words := Ui.column(-3)
		words.alignment = BoxContainer.ALIGNMENT_CENTER
		words.add_child(caption)
		words.add_child(value)
		for part: Control in [picture, words]:
			part.mouse_filter = Control.MOUSE_FILTER_IGNORE
			add_child(part)


## A name on the left and what it is on the right.
class Fact extends HBoxContainer:
	var value := Ui.label("", 15, true)

	func _init(text: String) -> void:
		var caption := Ui.label(text, 15)
		caption.modulate = Ui.FAINT
		caption.size_flags_vertical = Control.SIZE_SHRINK_BEGIN
		value.horizontal_alignment = HORIZONTAL_ALIGNMENT_RIGHT
		value.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		add_child(caption)
		add_child(value)


## Several choices side by side, of which one is taken.
class Choices extends HBoxContainer:
	var buttons: Array[Button] = []

	func _init(names: Array, action: Callable, height := 40, size := 14) -> void:
		add_theme_constant_override("separation", 4)
		for i in names.size():
			var one := Ui.button(names[i], func(): mark(i); action.call(i), height, size, "Choice")
			one.toggle_mode = true
			one.size_flags_horizontal = Control.SIZE_EXPAND_FILL
			buttons.append(one)
			add_child(one)

	func mark(chosen: int) -> void:
		for i in buttons.size():
			buttons[i].set_pressed_no_signal(i == chosen)
