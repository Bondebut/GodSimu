extends MarginContainer
## One message over the whole game at a time: how to play, what happened while the
## player was away, or a box to write in.

const Ui := preload("res://ui.gd")

var heading := Ui.label("", 22)
var body := Ui.label("", 16, true)
var box := TextEdit.new()
var buttons := HFlowContainer.new()
var inside := Ui.column(12)
var fit := Ui.Fit.new(inside)


func _ready() -> void:
	set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	mouse_filter = Control.MOUSE_FILTER_STOP # nothing behind it can be touched
	body.custom_minimum_size.x = 560
	box.custom_minimum_size = Vector2(560, 130)
	box.wrap_mode = TextEdit.LINE_WRAPPING_BOUNDARY
	inside.add_child(body)
	inside.add_child(box)
	buttons.alignment = FlowContainer.ALIGNMENT_END
	for gap in ["h_separation", "v_separation"]:
		buttons.add_theme_constant_override(gap, 10)
	var page := Ui.column(12)
	for part in [heading, fit, buttons]:
		page.add_child(part)
	var panel := Ui.panel(page, Control.SIZE_SHRINK_CENTER, Control.SIZE_SHRINK_CENTER)
	add_child(panel)
	var back: StyleBoxFlat = panel.get_theme_stylebox("panel").duplicate()
	back.bg_color.a = 1
	panel.add_theme_stylebox_override("panel", back)
	hide()


func _draw() -> void:
	draw_rect(Rect2(Vector2.ZERO, size), Color(0, 0, 0, 0.45))


## Choices are pairs of a text and what to do. Each of them closes the dialog.
func open(title: String, text: String, choices: Array, writing := false) -> void:
	heading.text = title
	body.text = text
	box.visible = writing
	box.text = ""
	for old in buttons.get_children():
		buttons.remove_child(old)
		old.queue_free()
	for choice in choices:
		buttons.add_child(Ui.button(choice[0], func():
			hide()
			choice[1].call()))
	fit.scroll_vertical = 0
	show()
	if writing:
		box.grab_focus()


func layout(space: Vector2) -> void:
	fit.limit = space.y - 170
	var wide := minf(560, space.x - 60)
	body.custom_minimum_size.x = wide
	box.custom_minimum_size.x = wide
	fit.fit()
