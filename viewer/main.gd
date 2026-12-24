extends Node
## Plays back a world recorded with `simulation -replay file.json`.
## Open another recording with: godot --path viewer -- --replay=/path/file.json

const SAMPLE := "res://sample_replay.json"
const SPEEDS: Array[float] = [2, 6, 15] # months per second
const SEASONS := ["ฤดูใบไม้ผลิ", "ฤดูร้อน", "ฤดูใบไม้ร่วง", "ฤดูหนาว"]
const TIERS := {
	"abandoned": "ร้าง", "outpost": "จุดตั้งถิ่นฐาน", "village": "หมู่บ้าน", "town": "เมือง",
}
const TIER_BY_NUMBER := ["abandoned", "outpost", "village", "town"]
const LOG_LINES := 7

@onready var world: Node2D = $World
@onready var camera: Camera2D = $Camera
@onready var ui: CanvasLayer = $UI

var replay: Dictionary
var current := -1
var playing := true
var speed := 0
var elapsed := 0.0
var touches := {}

var stats: Label
var title: Label
var journal: Label
var slider: HSlider
var play_button: Button
var speed_button: Button


func _ready() -> void:
	_build_ui()
	var path := SAMPLE
	for arg in OS.get_cmdline_user_args():
		if arg.begins_with("--replay="):
			path = arg.trim_prefix("--replay=")
	var problem := _load(path)
	if problem != "":
		push_error(problem)
		title.text = problem
		playing = false
		set_process(false)
		return
	slider.max_value = replay.frames.size() - 1
	world.setup(replay)
	show_frame(0)
	camera.position = world.village_position()
	camera.zoom = Vector2.ONE


func _load(path: String) -> String:
	var file := FileAccess.open(path, FileAccess.READ)
	if file == null:
		return "เปิดไฟล์ไม่ได้: %s" % path
	var data = JSON.parse_string(file.get_as_text())
	if not data is Dictionary or data.get("version") != 1 or data.get("frames", []).is_empty():
		return "ไฟล์นี้ไม่ใช่บันทึกโลกที่หน้าจอนี้อ่านได้: %s" % path
	replay = data
	return ""


func _process(delta: float) -> void:
	if not playing:
		return
	elapsed += delta * SPEEDS[speed]
	var steps := int(elapsed)
	if steps == 0:
		return
	elapsed -= steps
	show_frame(mini(current + steps, replay.frames.size() - 1))
	if current == replay.frames.size() - 1:
		_set_playing(false)


func show_frame(index: int) -> void:
	if index == current:
		return
	# Frames store only changes, so going back means starting over.
	if index < current:
		current = -1
	for i in range(current + 1, index + 1):
		world.apply(replay.frames[i].tiles)
	current = index
	var frame: Dictionary = replay.frames[index]
	var day := int(frame.day)
	var month := day % int(replay.days_per_year) / 30
	world.show_month(month, frame.drought)
	slider.set_value_no_signal(index)
	title.text = "%s · %s\nปีที่ %d %s%s" % [
		replay.name, TIERS[frame.tier], day / int(replay.days_per_year) + 1, SEASONS[month / 3],
		" · ภัยแล้ง" if frame.drought else "",
	]
	stats.text = "ประชากร  %d คน\nบ้าน  %d หลัง\nอาหารพออีก  %d วัน\nไม้ในคลัง  %d\nป่ารอบหมู่บ้าน  %d%%\nอุณหภูมิ  %d°C" % [
		frame.population, frame.houses, frame.food_days, frame.wood, frame.forest, frame.temperature,
	]
	journal.text = _journal(index)


## The latest events up to this frame, newest first.
func _journal(index: int) -> String:
	var lines: PackedStringArray = []
	for i in range(index, -1, -1):
		var events: Array = replay.frames[i].get("events", [])
		for n in range(events.size() - 1, -1, -1):
			var event: Dictionary = events[n]
			var year := int(event.tick) / 6 / int(replay.days_per_year) + 1
			lines.append("ปี %d  %s" % [year, _describe(event)])
			if lines.size() == LOG_LINES:
				return "\n".join(lines)
	return "\n".join(lines)


func _describe(event: Dictionary) -> String:
	var p: Dictionary = event.get("payload", {})
	match event.event_type:
		"SETTLEMENT_FOUNDED": return "ก่อตั้งถิ่นฐาน %d คน" % p.population
		"HARVEST": return "เก็บเกี่ยวอาหาร %d หน่วย จาก %d แปลง" % [p.food, p.fields]
		"DROUGHT_STARTED": return "เกิดภัยแล้ง ฝนหาย %d%%" % p.rain_lost_percent
		"DROUGHT_ENDED": return "ภัยแล้งสิ้นสุด"
		"FOOD_SHORTAGE": return "อาหารขาดแคลน"
		"FOOD_SHORTAGE_ENDED": return "พ้นภาวะอาหารขาดแคลน"
		"FAMILIES_ARRIVED": return "ครอบครัวใหม่ย้ายเข้า %d คน" % p.people
		"PEOPLE_LEFT": return "ย้ายหนีความอดอยาก %d คน" % p.people
		"TIER_CHANGED": return "กลายเป็น%s" % TIERS[TIER_BY_NUMBER[int(p.to)]]
	return event.event_type


func _set_playing(on: bool) -> void:
	playing = on
	play_button.text = "หยุด" if on else "เล่น"


func _toggle_play() -> void:
	if not playing and current == replay.frames.size() - 1:
		show_frame(0)
	_set_playing(not playing)


func _cycle_speed() -> void:
	speed = (speed + 1) % SPEEDS.size()
	speed_button.text = "เร็ว x%d" % (speed + 1)


func _unhandled_input(event: InputEvent) -> void:
	if event is InputEventMouseButton and event.pressed:
		if event.button_index == MOUSE_BUTTON_WHEEL_UP:
			_zoom(1.1)
		elif event.button_index == MOUSE_BUTTON_WHEEL_DOWN:
			_zoom(1 / 1.1)
	elif event is InputEventMouseMotion and event.button_mask & MOUSE_BUTTON_MASK_LEFT and touches.is_empty():
		_pan(event.relative)
	elif event is InputEventScreenTouch:
		if event.pressed:
			touches[event.index] = event.position
		else:
			touches.erase(event.index)
	elif event is InputEventScreenDrag:
		var others := touches.keys().filter(func(k): return k != event.index)
		if others.is_empty():
			_pan(event.relative)
		else:
			var pivot: Vector2 = touches[others[0]]
			var before := pivot.distance_to(event.position - event.relative)
			_zoom(pivot.distance_to(event.position) / maxf(before, 1.0))
		touches[event.index] = event.position
	elif event.is_action_pressed("ui_accept"):
		_toggle_play()


func _pan(by: Vector2) -> void:
	var half: Vector2 = Vector2(world.width, world.height / 2.0) * 32
	camera.position = (camera.position - by / camera.zoom).clamp(Vector2(-half.x, 0), Vector2(half.x, half.y * 2))


func _zoom(by: float) -> void:
	camera.zoom = (camera.zoom * by).clampf(0.3, 3.0)


func _build_ui() -> void:
	var font: FontFile = preload("res://fonts/latin.woff2").duplicate()
	font.fallbacks = [preload("res://fonts/thai.woff2")]
	var theme := Theme.new()
	theme.default_font = font
	theme.default_font_size = 17
	var box := StyleBoxFlat.new()
	box.bg_color = Color(0.07, 0.1, 0.14, 0.82)
	box.set_corner_radius_all(8)
	box.set_content_margin_all(14)
	theme.set_stylebox("panel", "PanelContainer", box)
	var shades := {"normal": 0.36, "hover": 0.45, "pressed": 0.28}
	for state in shades:
		var face := StyleBoxFlat.new()
		face.bg_color = Color.from_hsv(0.57, 0.45, shades[state])
		face.set_corner_radius_all(6)
		theme.set_stylebox(state, "Button", face)

	var root := MarginContainer.new()
	root.theme = theme
	root.set_anchors_preset(Control.PRESET_FULL_RECT)
	root.mouse_filter = Control.MOUSE_FILTER_IGNORE
	for side in ["left", "right", "top", "bottom"]:
		root.add_theme_constant_override("margin_" + side, 16)
	ui.add_child(root)

	var info := VBoxContainer.new()
	info.add_theme_constant_override("separation", 10)
	title = Label.new()
	title.add_theme_font_size_override("font_size", 21)
	stats = Label.new()
	info.add_child(title)
	info.add_child(stats)
	root.add_child(_panel(info, Control.SIZE_SHRINK_BEGIN, Control.SIZE_SHRINK_BEGIN))

	journal = Label.new()
	journal.custom_minimum_size.x = 300
	journal.add_theme_font_size_override("font_size", 15)
	root.add_child(_panel(journal, Control.SIZE_SHRINK_END, Control.SIZE_SHRINK_BEGIN))

	var bar := HBoxContainer.new()
	bar.add_theme_constant_override("separation", 12)
	play_button = _button("หยุด", _toggle_play)
	speed_button = _button("เร็ว x1", _cycle_speed)
	slider = HSlider.new()
	slider.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	slider.size_flags_vertical = Control.SIZE_SHRINK_CENTER
	slider.focus_mode = Control.FOCUS_NONE
	slider.value_changed.connect(func(v: float): show_frame(int(v)))
	bar.add_child(play_button)
	bar.add_child(speed_button)
	bar.add_child(slider)
	root.add_child(_panel(bar, Control.SIZE_FILL, Control.SIZE_SHRINK_END))


func _panel(content: Control, across: int, down: int) -> PanelContainer:
	var panel := PanelContainer.new()
	panel.size_flags_horizontal = across
	panel.size_flags_vertical = down
	panel.add_child(content)
	return panel


func _button(text: String, action: Callable) -> Button:
	var button := Button.new()
	button.text = text
	button.custom_minimum_size = Vector2(88, 48)
	button.focus_mode = Control.FOCUS_NONE
	button.pressed.connect(action)
	return button
