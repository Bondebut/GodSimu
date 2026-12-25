extends PanelContainer
## The line at the top: the town on screen and what its god has, always in sight.
## Touching a part opens the page that tells more.

signal asked(category: String, page: int)
signal menu

const Text := preload("res://text.gd")
const Ui := preload("res://ui.gd")
const Parts := preload("res://parts.gd")
const GodPanel := preload("res://god_panel.gd")

var place := Ui.label("", 18)
var when := Ui.label("", 13)
var people := Parts.Figure.new("people", "ประชากร")
var food := Parts.Figure.new("food", "อาหารพออีก")
var coins := Parts.Figure.new("coins", "คลัง (เหรียญ)")
var faith := Parts.Figure.new("faith", "ศรัทธา")
var power := Parts.Figure.new("power", "พลังเทพ")
var tired := Parts.Figure.new("tired", "ความเหนื่อยล้า")
var town: Parts.Tap # everything about the town
var god: Parts.Tap
var small := false


func _ready() -> void:
	var names := Ui.column(-2)
	names.alignment = BoxContainer.ALIGNMENT_CENTER
	when.modulate = Ui.FAINT
	names.add_child(place)
	names.add_child(when)
	var left := Ui.row(20)
	for part: Control in [names, people, food, coins]:
		left.add_child(part)
	town = Parts.Tap.new(left, func(): asked.emit("town", 0))
	town.tooltip_text = "ดูเรื่องของเมือง"
	var right := Ui.row(20)
	for part: Control in [faith, power, tired]:
		right.add_child(part)
	god = Parts.Tap.new(right, func(): asked.emit("god", GodPanel.SELF))
	god.tooltip_text = "ดูฐานะของคุณ"
	var gap := Control.new()
	gap.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	gap.mouse_filter = Control.MOUSE_FILTER_IGNORE
	var button := Ui.button("", func(): menu.emit(), 44)
	button.custom_minimum_size.x = 48
	button.icon = Ui.picture("menu")
	button.icon_alignment = HORIZONTAL_ALIGNMENT_CENTER
	button.add_theme_constant_override("icon_max_width", 22)
	button.tooltip_text = "เมนู"
	var row := Ui.row(12)
	for part: Control in [town, gap, god, button]:
		row.add_child(part)
	add_child(row)
	var back: StyleBoxFlat = get_theme_stylebox("panel").duplicate()
	back.content_margin_top = 5
	back.content_margin_bottom = 5
	back.content_margin_left = 8
	back.content_margin_right = 8
	add_theme_stylebox_override("panel", back)


## A small screen has room for the four numbers that matter most.
func shrink(to_small: bool) -> void:
	small = to_small
	coins.visible = not small
	tired.visible = not small


func show_frame(frame: Dictionary, scene: Dictionary, date: String) -> void:
	var settled: bool = frame.settled
	place.text = scene.name if settled else "ดินแดนที่ไม่มีคนอยู่"
	when.text = "%s · %s" % [Text.TIERS[frame.tier] + Text.RACES[scene.race], date] if settled and not small else date
	people.visible = settled
	food.visible = settled
	coins.visible = settled and not small
	people.value.text = Text.number(frame.population)
	food.value.text = "%d วัน" % frame.food_days
	food.value.modulate = Ui.ROSE if frame.food_days < 100 else Color.WHITE
	coins.value.text = Text.number(frame.treasury)
	faith.value.text = Text.number(frame.god.faith) + ("" if small else "  +%s" % Text.number(frame.god.faith_day))
	power.value.text = "%d/%d" % [frame.god.power, frame.god.power_max]
	tired.value.text = "%d%%" % (frame.god.exhaustion / 10)
	tired.value.modulate = Ui.ROSE if frame.god.exhaustion >= 700 else Color.WHITE
