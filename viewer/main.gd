extends Node
## Plays a world: live, on the server running on this computer, or back from a
## recording made with `simulation -replay file.json`.
##   godot --path viewer -- --replay=/path/file.json
##   godot --path viewer -- --port=7777

const Text := preload("res://text.gd")
const Ui := preload("res://ui.gd")
const Creator := preload("res://creator.gd")
const GodPanel := preload("res://god_panel.gd")
const FaithPanel := preload("res://faith_panel.gd")

const SAMPLE := "res://sample_replay.json"
const VERSION := 3
const SPEEDS: Array[float] = [2, 6, 15] # months per second
const PACES := [[0, "หยุด"], [-1, "เวลาจริง"], [1, "1 วัน/วิ"], [5, "5 วัน/วิ"], [30, "1 เดือน/วิ"]]
const LOG_LINES := 6
const TAP := 10.0 # pixels a finger may slip and still tap

@onready var world: Node2D = $World
@onready var effects: Node2D = $Effects
@onready var camera: Camera2D = $Camera
@onready var ui: CanvasLayer = $UI
@onready var link: Node = $Link

var scene: Dictionary # what stays the same about the world on screen
var live := false

# Recording.
var frames: Array = []
var current := -1
var playing := true
var speed := 0
var elapsed := 0.0

# Live.
var chronicle: PackedStringArray = []
var pace := 0
var resume := 1
var aimed_power := ""

var touches := {}
var pressed_at := Vector2.ZERO

var hud := MarginContainer.new()
var gate := MarginContainer.new() # shown while there is no server
var gate_text := Ui.label("", 17, true)
var creator := Creator.new()
var stats: Label
var title: Label
var journal: Label
var notice := Ui.label("", 17)
var notice_box: PanelContainer
var notice_left := 0.0
var economy: PanelContainer
var god_panel := GodPanel.new()
var faith_panel := FaithPanel.new()
var goods: GridContainer
var jobs: GridContainer
var family: Label
var slider: HSlider
var play_button: Button
var speed_button: Button
var replay_bar := Ui.row(12)
var pace_bar := Ui.row(6)
var pace_buttons: Array[Button] = []


func _ready() -> void:
	_build_ui()
	link.received.connect(_receive)
	link.lost.connect(_lose)
	for arg in OS.get_cmdline_user_args():
		if arg.begins_with("--replay="):
			_watch(arg.trim_prefix("--replay="))
			return
		if arg.begins_with("--port="):
			link.port = int(arg.trim_prefix("--port="))
	_knock()


# --- Live ---------------------------------------------------------------------


## Waits for the server. The link keeps trying by itself.
func _knock() -> void:
	live = false
	hud.hide()
	creator.hide()
	gate_text.text = "กำลังรอเซิร์ฟเวอร์บนเครื่องนี้ (พอร์ต %d)\n\nเปิดเทอร์มินัลในโฟลเดอร์ของเกม แล้วรัน\n    go run ./cmd/server\nหน้าจอนี้จะเข้าเกมเองเมื่อพบเซิร์ฟเวอร์" % link.port
	gate.show()


func _lose() -> void:
	_stop_aiming()
	_knock()


func _receive(message: Dictionary) -> void:
	match message.type:
		"empty":
			gate.hide()
			creator.open(false)
		"world":
			live = true
			frames = []
			chronicle = []
			gate.hide()
			creator.hide()
			_enter(message.scene)
			_show_pace(int(message.pace))
			_show_live(message.frame)
		"frame":
			_show_pace(int(message.pace))
			_show_live(message.frame)
		"refused":
			var why: String = Text.REFUSALS.get(message.why, message.why)
			if message.do == "join":
				link.close()
				gate_text.text = why
			elif creator.visible:
				creator.problem.text = why
			else:
				_tell(why)


func _show_live(frame: Dictionary) -> void:
	world.apply(frame.tiles)
	for event in frame.get("events", []):
		chronicle.insert(0, _dated(event))
		if event.event_type == "MIRACLE":
			effects.appear(int(event.payload.tile), Text.POWER_BY_NUMBER[int(event.payload.power)])
	chronicle.resize(mini(chronicle.size(), LOG_LINES))
	journal.text = "\n".join(chronicle)
	_show(frame)


func _show_pace(now: int) -> void:
	pace = now
	if now != 0:
		resume = now
	for i in PACES.size():
		pace_buttons[i].set_pressed_no_signal(PACES[i][0] == now)


func _wish(wish: Dictionary) -> void:
	link.say(wish)


func _aim(power: String, radius: float) -> void:
	aimed_power = power
	effects.aim(radius)
	if power != "":
		_tell("แตะพื้นที่ที่จะใช้%s" % Text.POWERS[power][0])


func _stop_aiming() -> void:
	if aimed_power != "":
		notice_box.hide()
	_aim("", 0)


func _tell(text: String) -> void:
	notice.text = text
	notice_box.show()
	notice_left = 4.0


# --- Recording ----------------------------------------------------------------


func _watch(path: String) -> void:
	link.close()
	live = false
	var problem := _load(path)
	if problem != "":
		push_error(problem)
		gate_text.text = problem
		gate.show()
		hud.hide()
		return
	gate.hide()
	slider.max_value = frames.size() - 1
	_enter(scene)
	current = -1
	_set_playing(true)
	show_frame(0)


func _load(path: String) -> String:
	var file := FileAccess.open(path, FileAccess.READ)
	if file == null:
		return "เปิดไฟล์ไม่ได้: %s" % path
	var data = JSON.parse_string(file.get_as_text())
	if not data is Dictionary or data.get("version") != VERSION or data.get("frames", []).is_empty():
		return "ไฟล์นี้ไม่ใช่บันทึกโลกที่หน้าจอนี้อ่านได้: %s" % path
	scene = data
	frames = data.frames
	return ""


func show_frame(index: int) -> void:
	if index == current:
		return
	# Frames store only changes, so going back means starting over.
	if index < current:
		current = -1
	for i in range(current + 1, index + 1):
		world.apply(frames[i].tiles)
	if index == current + 1:
		for event in frames[index].get("events", []):
			if event.event_type == "MIRACLE":
				effects.appear(int(event.payload.tile), Text.POWER_BY_NUMBER[int(event.payload.power)])
	current = index
	slider.set_value_no_signal(index)
	journal.text = _journal(index)
	_show(frames[index])


## The latest events up to this frame, newest first.
func _journal(index: int) -> String:
	var lines: PackedStringArray = []
	for i in range(index, -1, -1):
		var events: Array = frames[i].get("events", [])
		for n in range(events.size() - 1, -1, -1):
			lines.append(_dated(events[n]))
			if lines.size() == LOG_LINES:
				return "\n".join(lines)
	return "\n".join(lines)


func _set_playing(on: bool) -> void:
	playing = on
	play_button.text = "หยุด" if on else "เล่น"


func _toggle_play() -> void:
	if not playing and current == frames.size() - 1:
		show_frame(0)
	_set_playing(not playing)


func _cycle_speed() -> void:
	speed = (speed + 1) % SPEEDS.size()
	speed_button.text = "เร็ว x%d" % (speed + 1)


# --- Both ---------------------------------------------------------------------


func _process(delta: float) -> void:
	if notice_left > 0:
		notice_left -= delta
		notice_box.visible = notice_left > 0
	if live or not playing or frames.is_empty():
		return
	elapsed += delta * SPEEDS[speed]
	var steps := int(elapsed)
	if steps == 0:
		return
	elapsed -= steps
	show_frame(mini(current + steps, frames.size() - 1))
	if current == frames.size() - 1:
		_set_playing(false)


## Sets up the screen for a world before its first frame.
func _enter(new_scene: Dictionary) -> void:
	scene = new_scene
	world.setup(scene)
	effects.setup(scene)
	god_panel.setup(scene, live)
	faith_panel.setup(scene, live)
	_stop_aiming()
	notice_box.hide()
	replay_bar.visible = not live
	pace_bar.visible = live
	hud.show()
	camera.position = world.village_position()
	camera.zoom = Vector2.ONE


func _dated(event: Dictionary) -> String:
	return "ปี %d  %s" % [int(event.tick) / 6 / int(scene.days_per_year) + 1, Text.describe(event, scene)]


func _show(frame: Dictionary) -> void:
	var day := int(frame.day)
	var day_of_year := day % int(scene.days_per_year)
	var month := day_of_year / 30
	world.show_month(month, frame.drought)
	effects.show_frame(frame)
	title.text = "%s · %s%s\nปีที่ %d %s%s" % [
		scene.name, Text.TIERS[frame.tier], Text.RACES[scene.race], day / int(scene.days_per_year) + 1,
		Text.SEASONS[month / 3], " วันที่ %d" % (day_of_year % 90 + 1) if live else "",
	]
	if frame.drought:
		title.text += " · ภัยแล้ง"
	var lines := [
		"ประชากร  %d คน" % frame.population,
		"ครอบครัว  %d · บ้าน  %d หลัง" % [frame.families, frame.houses],
		"อาหารพออีก  %d วัน" % frame.food_days,
		"ป่ารอบหมู่บ้าน  %d%%%s" % [frame.forest, " (อนุรักษ์)" if frame.conserve else ""],
		"อุณหภูมิ  %d°C" % frame.temperature,
		"นโยบาย  %s" % Text.POLICIES[frame.policy],
		"กำลังสร้าง  %s" % (Text.BUILDINGS[frame.building] if frame.has("building") else "-"),
		"คลังหมู่บ้าน  %d เหรียญ" % frame.treasury,
	]
	if frame.path > 0:
		lines.append("อารยธรรม  %s" % Text.PATHS[scene.paths[int(frame.path) - 1]])
	stats.text = "\n".join(lines)
	_show_economy(frame)
	god_panel.show_god(frame.god)
	faith_panel.show_frame(frame)


func _show_economy(frame: Dictionary) -> void:
	for i in Text.GOODS.size():
		(goods.get_child(i * 3 + 4) as Label).text = str(int(frame.stock[i]))
		(goods.get_child(i * 3 + 5) as Label).text = "%.2f" % (frame.prices[i] / 1000.0)
	for i in Text.JOB_BY_NUMBER.size():
		(jobs.get_child(i * 2 + 1) as Label).text = str(int(frame.jobs[i]))
	if frame.has("leading"):
		var f: Dictionary = frame.leading
		family.text = "ครอบครัวที่มั่งคั่งที่สุด: %s\n%d คน · %d เหรียญ · หัวหน้าเป็น%s" % [
			f.name, f.members, f.coins, Text.JOBS[f.job] if f.job != "none" else "ผู้สูงอายุ",
		]
	else:
		family.text = ""


func _unhandled_input(event: InputEvent) -> void:
	if not hud.visible:
		return
	if event is InputEventMouseButton and event.pressed:
		if event.button_index == MOUSE_BUTTON_WHEEL_UP:
			_zoom(1.1)
		elif event.button_index == MOUSE_BUTTON_WHEEL_DOWN:
			_zoom(1 / 1.1)
		elif event.button_index == MOUSE_BUTTON_LEFT:
			pressed_at = event.position
			_point(event.position)
		elif event.button_index == MOUSE_BUTTON_RIGHT:
			_stop_aiming()
	elif event is InputEventMouseButton and event.button_index == MOUSE_BUTTON_LEFT:
		if pressed_at.distance_to(event.position) < TAP:
			_tap(event.position)
	elif event is InputEventMouseMotion:
		_point(event.position)
		if event.button_mask & MOUSE_BUTTON_MASK_LEFT and touches.is_empty():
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
	elif event.is_action_pressed("ui_cancel"):
		_stop_aiming()
	elif event.is_action_pressed("ui_accept"):
		if live:
			_wish({"do": "pace", "pace": resume if pace == 0 else 0})
		else:
			_toggle_play()


func _point(at: Vector2) -> void:
	if aimed_power != "":
		effects.aim_tile = _tile_under(at)


func _tap(at: Vector2) -> void:
	if aimed_power == "":
		return
	var tile := _tile_under(at)
	if not effects.in_reach(tile):
		_tell(Text.REFUSALS.out_of_reach)
		return
	_wish({"do": "cast", "power": aimed_power, "tile": tile})
	_stop_aiming()


func _tile_under(at: Vector2) -> int:
	return world.tile_at(world.get_canvas_transform().affine_inverse() * at)


func _pan(by: Vector2) -> void:
	var half: Vector2 = Vector2(world.width, world.height / 2.0) * 32
	camera.position = (camera.position - by / camera.zoom).clamp(Vector2(-half.x, 0), Vector2(half.x, half.y * 2))


func _zoom(by: float) -> void:
	camera.zoom = (camera.zoom * by).clampf(0.3, 3.0)


func _build_ui() -> void:
	var theme := Ui.theme()
	for screen: MarginContainer in [hud, gate]:
		screen.theme = theme
		screen.set_anchors_preset(Control.PRESET_FULL_RECT)
		for side in ["left", "right", "top", "bottom"]:
			screen.add_theme_constant_override("margin_" + side, 16)
		ui.add_child(screen)
	hud.mouse_filter = Control.MOUSE_FILTER_IGNORE
	hud.hide()
	creator.theme = theme
	creator.hide()
	ui.add_child(creator)
	creator.created.connect(_wish)
	creator.cancelled.connect(func(): creator.hide(); hud.show())

	var waiting := Ui.column(16)
	waiting.add_child(Ui.label("EON", 30))
	gate_text.custom_minimum_size.x = 520
	waiting.add_child(gate_text)
	waiting.add_child(Ui.button("ดูโลกตัวอย่าง (เล่นไม่ได้)", _watch.bind(SAMPLE)))
	gate.add_child(Ui.panel(waiting, Control.SIZE_SHRINK_CENTER, Control.SIZE_SHRINK_CENTER))

	var info := Ui.column(10)
	title = Ui.label("", 21)
	stats = Ui.label("", 15)
	info.add_child(title)
	info.add_child(stats)
	journal = Ui.label("", 14, true)
	journal.custom_minimum_size.x = 290
	var left := Ui.column(8)
	left.size_flags_horizontal = Control.SIZE_SHRINK_BEGIN
	left.size_flags_vertical = Control.SIZE_SHRINK_BEGIN
	left.mouse_filter = Control.MOUSE_FILTER_IGNORE
	left.add_child(Ui.panel(info))
	left.add_child(Ui.panel(journal))
	hud.add_child(left)

	var right := Ui.column(8)
	right.size_flags_horizontal = Control.SIZE_SHRINK_END
	right.size_flags_vertical = Control.SIZE_SHRINK_BEGIN
	right.mouse_filter = Control.MOUSE_FILTER_IGNORE
	economy = _economy_panel()
	for panel: PanelContainer in [god_panel, faith_panel, economy]:
		panel.size_flags_vertical = Control.SIZE_SHRINK_BEGIN
		right.add_child(panel)
	hud.add_child(right)
	god_panel.wished.connect(_wish)
	god_panel.aiming.connect(_aim)
	faith_panel.wished.connect(_wish)

	notice_box = Ui.panel(notice, Control.SIZE_SHRINK_CENTER)
	notice_box.mouse_filter = Control.MOUSE_FILTER_IGNORE
	notice_box.hide()
	hud.add_child(notice_box)

	var bar := Ui.row(12)
	play_button = Ui.button("หยุด", _toggle_play)
	speed_button = Ui.button("เร็ว x1", _cycle_speed)
	slider = HSlider.new()
	slider.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	slider.size_flags_vertical = Control.SIZE_SHRINK_CENTER
	slider.focus_mode = Control.FOCUS_NONE
	slider.value_changed.connect(func(v: float): show_frame(int(v)))
	for part in [play_button, speed_button, slider]:
		replay_bar.add_child(part)
	for choice in PACES:
		var button := Ui.button(choice[1], func(): _wish({"do": "pace", "pace": choice[0]}))
		button.toggle_mode = true
		pace_buttons.append(button)
		pace_bar.add_child(button)
	pace_bar.add_child(Ui.button("โลกใหม่", func(): hud.hide(); creator.open(true)))
	for part: Control in [replay_bar, pace_bar]:
		part.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		bar.add_child(part)
	bar.add_child(Ui.button("เทพ", _open.bind(god_panel)))
	bar.add_child(Ui.button("ศาสนา", _open.bind(faith_panel)))
	bar.add_child(Ui.button("เศรษฐกิจ", _open.bind(economy)))
	hud.add_child(Ui.panel(bar, Control.SIZE_FILL, Control.SIZE_SHRINK_END))
	_open(god_panel)


## Shows one panel at a time, or none when it is already open.
func _open(panel: Control) -> void:
	var opening := not panel.visible or panel == god_panel and faith_panel.visible and economy.visible
	for other: Control in [god_panel, faith_panel, economy]:
		other.visible = other == panel and opening


## Stock and price of every good, how many work in each job, and the family doing
## best.
func _economy_panel() -> PanelContainer:
	var box := Ui.column(4)
	goods = Ui.grid(3, ["สินค้า", "ในคลัง", "ราคา (เหรียญ)"])
	for good in Text.GOODS:
		Ui.cells(goods, [good, "", ""])
	jobs = Ui.grid(4, [])
	for job in Text.JOB_BY_NUMBER:
		Ui.cells(jobs, [Text.JOBS[job], ""])
	family = Ui.label("", 14)
	for part in [goods, HSeparator.new(), jobs, HSeparator.new(), family]:
		box.add_child(part)
	return Ui.panel(box)
