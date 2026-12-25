extends PanelContainer
## Teaches the game by having the player do things: one step at a time, with what to
## touch lit up. Later it gives a tip the first time something new turns up.

signal finished

const Ui := preload("res://ui.gd")
const Settings := preload("res://settings.gd")
const TIP_GAP := 40.0 # seconds between two tips

## Each step is what to say, which control to light up (or null), and whether it has
## been done. A step that says so has a button of its own instead.
var steps := []
var at := -1
var tip := {}
var quiet := 0.0
var count := Ui.label("", 13)
var words := Ui.label("", 16, true)
var next_button := Ui.button("เข้าใจแล้ว", _next, 40, 14)
var skip_button := Ui.button("ข้ามขั้นนี้", _next, 40, 14)
var stop_button := Ui.button("เลิกเรียน", stop, 40, 14)
var light := Light.new()


## A frame that beats around whatever should be touched.
class Light extends Control:
	var target: Control
	var cover: Control # what may lie over the target
	var clock := 0.0

	func _init() -> void:
		mouse_filter = Control.MOUSE_FILTER_IGNORE
		set_anchors_preset(Control.PRESET_FULL_RECT)
		top_level = true

	func _process(delta: float) -> void:
		clock += delta
		visible = is_instance_valid(target) and target.is_visible_in_tree() and not _covered()
		if visible:
			queue_redraw()

	func _covered() -> bool:
		return cover.is_visible_in_tree() and not cover.is_ancestor_of(target) and cover.get_global_rect().intersects(target.get_global_rect())

	func _draw() -> void:
		if not is_instance_valid(target):
			return
		var beat := 0.5 + 0.5 * sin(clock * 5)
		var box := target.get_global_rect().grow(3 + 4 * beat)
		draw_rect(box, Color(1, 0.84, 0.42, 0.10 + 0.08 * beat))
		draw_rect(box, Color(1, 0.84, 0.42, 0.65 + 0.35 * beat), false, 3)


func _ready() -> void:
	var box := Ui.column(8)
	count.modulate = Color("ffd76a")
	var row := Ui.row(8)
	row.alignment = BoxContainer.ALIGNMENT_END
	for button in [stop_button, skip_button, next_button]:
		row.add_child(button)
	for part: Control in [count, words, row]:
		box.add_child(part)
	add_child(box)
	hide()


## Takes less room on a small screen.
func shrink(small: bool) -> void:
	words.add_theme_font_size_override("font_size", 14 if small else 16)


func teaching() -> bool:
	return at >= 0


func start() -> void:
	tip = {}
	at = -1
	_next()


func _next() -> void:
	if not tip.is_empty():
		_drop_tip()
		return
	at += 1
	if at >= steps.size():
		at = -1
		_end()
		return
	if steps[at].has("start"):
		steps[at].start.call()
	show()
	_show()


func stop() -> void:
	if tip.is_empty():
		at = -1
		_end()
	else:
		_drop_tip()


func _end() -> void:
	hide()
	light.target = null
	quiet = TIP_GAP
	finished.emit()


## A tip is given once on this device, and only when nothing else is being said.
func suggest(key: String, text: String, target: Callable, done: Callable) -> void:
	if done.call():
		return # they know already
	if teaching() or not tip.is_empty() or quiet > 0 or Settings.read("tip_" + key, false):
		return
	tip = {"key": key, "say": func(): return text, "at": target, "done": done}
	show()
	_show()


func _drop_tip() -> void:
	Settings.write("tip_" + tip.key, true)
	tip = {}
	quiet = TIP_GAP
	light.target = null
	hide()


func _show() -> void:
	var step: Dictionary = steps[at] if teaching() else tip
	count.text = "บทเรียน ขั้นที่ %d จาก %d" % [at + 1, steps.size()] if teaching() else "คำแนะนำ"
	words.text = step.say.call()
	_point_at(step.at.call())
	stop_button.visible = teaching()
	skip_button.visible = teaching() and step.has("done")
	next_button.visible = not skip_button.visible


## Scrolls to what should be touched when that is out of sight.
func _point_at(target: Control) -> void:
	if target == light.target:
		return
	light.target = target
	var around: Node = target.get_parent() if target != null else null
	while around != null:
		if around is ScrollContainer:
			around.ensure_control_visible.call_deferred(target)
			return
		around = around.get_parent()


func _process(delta: float) -> void:
	quiet = maxf(quiet - delta, 0)
	if not is_visible_in_tree() or not (teaching() or not tip.is_empty()):
		return
	var step: Dictionary = steps[at] if teaching() else tip
	if step.has("done") and step.done.call():
		_next()
		return
	_show()
