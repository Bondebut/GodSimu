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
const LOG_LINES := 6
const RACES := {"human": "มนุษย์", "elf": "เอลฟ์", "dwarf": "คนแคระ"}
const POLICIES := {"balanced": "สมดุล", "food": "อาหารมาก่อน", "industry": "เน้นอุตสาหกรรม"}
const POLICY_BY_NUMBER := ["balanced", "food", "industry"]
const JOBS := {
	"farmer": "ชาวนา", "forager": "หาของป่า", "woodcutter": "คนตัดไม้", "builder": "ช่างก่อสร้าง",
	"miner": "คนงานเหมือง", "sawyer": "ช่างเลื่อย", "smith": "ช่างโลหะ", "merchant": "พ่อค้า",
	"none": "เด็กและผู้สูงอายุ",
}
const JOB_BY_NUMBER := ["none", "farmer", "forager", "woodcutter", "builder", "miner", "sawyer", "smith", "merchant"]
const GOODS := ["อาหาร", "ไม้", "หิน", "ไม้แปรรูป", "แร่เหล็ก", "ถ่าน", "เหล็ก", "เครื่องมือ"]
const BUILDINGS := {
	"sawmill": "โรงเลื่อย", "quarry": "บ่อหิน", "granary": "ยุ้งฉาง", "market": "ตลาด", "mine": "เหมืองเหล็ก",
	"kiln": "เตาเผาถ่าน", "smelter": "โรงหลอม", "smithy": "โรงตีเหล็ก", "town_hall": "ศาลากลาง",
}
const BUILDING_BY_NUMBER := [
	"none", "sawmill", "quarry", "granary", "market", "mine", "kiln", "smelter", "smithy", "town_hall",
]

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
var economy: PanelContainer
var goods: GridContainer
var jobs: GridContainer
var family: Label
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
	if not data is Dictionary or data.get("version") != 2 or data.get("frames", []).is_empty():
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
	title.text = "%s · %s%s\nปีที่ %d %s%s" % [
		replay.name, TIERS[frame.tier], RACES[replay.race], day / int(replay.days_per_year) + 1, SEASONS[month / 3],
		" · ภัยแล้ง" if frame.drought else "",
	]
	stats.text = "\n".join([
		"ประชากร  %d คน" % frame.population,
		"ครอบครัว  %d · บ้าน  %d หลัง" % [frame.families, frame.houses],
		"อาหารพออีก  %d วัน" % frame.food_days,
		"ป่ารอบหมู่บ้าน  %d%%%s" % [frame.forest, " (อนุรักษ์)" if frame.conserve else ""],
		"อุณหภูมิ  %d°C" % frame.temperature,
		"นโยบาย  %s" % POLICIES[frame.policy],
		"กำลังสร้าง  %s" % (BUILDINGS[frame.building] if frame.has("building") else "-"),
		"คลังหมู่บ้าน  %d เหรียญ" % frame.treasury,
	])
	_show_economy(frame)
	journal.text = _journal(index)


func _show_economy(frame: Dictionary) -> void:
	for i in GOODS.size():
		(goods.get_child(i * 3 + 4) as Label).text = str(int(frame.stock[i]))
		(goods.get_child(i * 3 + 5) as Label).text = "%.2f" % (frame.prices[i] / 1000.0)
	for i in JOB_BY_NUMBER.size():
		(jobs.get_child(i * 2 + 1) as Label).text = str(int(frame.jobs[i]))
	if frame.has("leading"):
		var f: Dictionary = frame.leading
		family.text = "ครอบครัวที่มั่งคั่งที่สุด: %s\n%d คน · %d เหรียญ · หัวหน้าเป็น%s" % [
			f.name, f.members, f.coins, JOBS[f.job] if f.job != "none" else "ผู้สูงอายุ",
		]
	else:
		family.text = ""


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
		"BUILDING_DONE": return "สร้าง%sเสร็จ" % BUILDINGS[BUILDING_BY_NUMBER[int(p.building)]]
		"BUILDING_LOST": return "%sพังลง" % BUILDINGS[BUILDING_BY_NUMBER[int(p.building)]]
		"POLICY_CHANGED": return "สภาเปลี่ยนนโยบายเป็น%s" % POLICIES[POLICY_BY_NUMBER[int(p.to)]]
		"WOODS_PROTECTED": return "สภาสั่งอนุรักษ์ป่า เหลือ %d%%" % p.forest_percent
		"WOODS_OPENED": return "สภาเลิกอนุรักษ์ป่า"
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
	var right := VBoxContainer.new()
	right.size_flags_horizontal = Control.SIZE_SHRINK_END
	right.size_flags_vertical = Control.SIZE_SHRINK_BEGIN
	right.mouse_filter = Control.MOUSE_FILTER_IGNORE
	right.add_theme_constant_override("separation", 8)
	right.add_child(_panel(journal, Control.SIZE_FILL, Control.SIZE_SHRINK_BEGIN))
	economy = _economy_panel()
	right.add_child(economy)
	root.add_child(right)

	var bar := HBoxContainer.new()
	bar.add_theme_constant_override("separation", 12)
	play_button = _button("หยุด", _toggle_play)
	speed_button = _button("เร็ว x1", _cycle_speed)
	var economy_button := _button("เศรษฐกิจ", func(): economy.visible = not economy.visible)
	slider = HSlider.new()
	slider.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	slider.size_flags_vertical = Control.SIZE_SHRINK_CENTER
	slider.focus_mode = Control.FOCUS_NONE
	slider.value_changed.connect(func(v: float): show_frame(int(v)))
	bar.add_child(play_button)
	bar.add_child(speed_button)
	bar.add_child(slider)
	bar.add_child(economy_button)
	root.add_child(_panel(bar, Control.SIZE_FILL, Control.SIZE_SHRINK_END))


## Stock and price of every good, how many work in each job, and the family doing
## best.
func _economy_panel() -> PanelContainer:
	var box := VBoxContainer.new()
	box.add_theme_constant_override("separation", 4)
	goods = _grid(3, ["สินค้า", "ในคลัง", "ราคา (เหรียญ)"])
	for good in GOODS:
		_cells(goods, [good, "", ""])
	jobs = _grid(4, [])
	for job in JOB_BY_NUMBER:
		_cells(jobs, [JOBS[job], ""])
	family = Label.new()
	family.add_theme_font_size_override("font_size", 14)
	for part in [goods, HSeparator.new(), jobs, HSeparator.new(), family]:
		box.add_child(part)
	return _panel(box, Control.SIZE_FILL, Control.SIZE_SHRINK_BEGIN)


func _grid(columns: int, headings: Array) -> GridContainer:
	var grid := GridContainer.new()
	grid.columns = columns
	grid.add_theme_constant_override("h_separation", 14)
	grid.add_theme_constant_override("v_separation", 0)
	_cells(grid, headings)
	return grid


## Adds one row: a name, then numbers aligned to the right.
func _cells(grid: GridContainer, texts: Array) -> void:
	for i in texts.size():
		var label := Label.new()
		label.text = texts[i]
		label.add_theme_font_size_override("font_size", 14)
		label.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		if i > 0:
			label.horizontal_alignment = HORIZONTAL_ALIGNMENT_RIGHT
		grid.add_child(label)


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
