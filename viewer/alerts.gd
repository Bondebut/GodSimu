extends PanelContainer
## What needs the player now, the most pressing first. Touching a line opens the page
## where something can be done about it.

signal asked(category: String, page: int)

const Ui := preload("res://ui.gd")
const Parts := preload("res://parts.gd")

var most := 4 # lines
var drawn := ""
var list := Ui.column(0)


func _ready() -> void:
	add_child(list)
	hide()


## Each worry is a picture, what to say, whether it is bad, and the page to open. A line
## must not vanish under a finger, so nothing is rebuilt while one is down.
func show_worries(worries: Array) -> void:
	var now := str(worries, most)
	if now == drawn or Input.is_mouse_button_pressed(MOUSE_BUTTON_LEFT):
		return
	drawn = now
	for old in list.get_children():
		list.remove_child(old)
		old.queue_free()
	visible = not worries.is_empty()
	list.add_child(Ui.section("ต้องดูแลตอนนี้"))
	for one: Array in worries.slice(0, most):
		var row := Ui.row(10)
		var picture := Ui.icon(one[0], 20, Ui.ROSE if one[2] else Ui.GOLD)
		picture.size_flags_vertical = Control.SIZE_SHRINK_CENTER
		var words := Ui.label(one[1], 14, true)
		words.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		words.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
		words.custom_minimum_size.y = 28
		row.add_child(picture)
		row.add_child(words)
		list.add_child(Parts.Tap.new(row, func(): asked.emit(one[3], one[4])))
