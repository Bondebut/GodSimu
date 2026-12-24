extends Node
## Plays a world: live, on a server on this computer or on the local network, or
## back from a recording made with `simulation -replay file.json`.
##   godot --path viewer -- --replay=/path/file.json
##   godot --path viewer -- --host=192.168.1.5 --port=7777 --code=ABCDE
##   godot --path viewer -- --player=second   # another player on this computer
##   godot --path viewer -- --ui-scale=1.55   # as large as on a phone

const Text := preload("res://text.gd")
const Ui := preload("res://ui.gd")
const Creator := preload("res://creator.gd")
const GodPanel := preload("res://god_panel.gd")
const FaithPanel := preload("res://faith_panel.gd")
const SocietyPanel := preload("res://society_panel.gd")
const WorldPanel := preload("res://world_panel.gd")
const Settings := preload("res://settings.gd")
const Dialog := preload("res://dialog.gd")
const DiplomacyPanel := preload("res://diplomacy_panel.gd")

const SAMPLE := "res://sample_replay.json"
const VERSION := 6
const SPEEDS: Array[float] = [2, 6, 15] # months per second
const PACES := [[0, "หยุด"], [-1, "เวลาจริง"], [1, "1 วัน/วิ"], [5, "5 วัน/วิ"], [30, "1 เดือน/วิ"]]
const LOG_LINES := 6
const TAP := 10.0 # pixels a finger may slip and still tap
const COMPACT := 600.0 # below this height there is room for one thing at a time
const FINGER := 1500 # how close in milli-tiles a second tap has to be to mean the first

@onready var world: Node2D = $World
@onready var effects: Node2D = $Effects
@onready var camera: Camera2D = $Camera
@onready var ui: CanvasLayer = $UI
@onready var link: Node = $Link

var scene: Dictionary # what stays the same about the world on screen
var live := false
var host := false # on the server's own computer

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

var last_frame := {}
var compact := false
var unfolded := false # the town's details, on a small screen
var launched := false # whether the server beside the game has been started

var touches := {}
var fingers := false # the last press came from a finger
var pinched := false # more than one finger has been down since the last press
var pressed_at := Vector2.ZERO

var hud := MarginContainer.new()
var gate := MarginContainer.new() # shown while there is no server
var gate_text := Ui.label("", 17, true)
var host_box := LineEdit.new()
var code_box := LineEdit.new()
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
var society_panel := SocietyPanel.new()
var world_panel := WorldPanel.new()
var diplomacy_panel := DiplomacyPanel.new()
var panels: Array[Control] = [] # on the right, one at a time
var home_button: Button
var again_button: Button
var diplomacy_button: Button
var goods: GridContainer
var jobs: GridContainer
var family: Label
var slider: HSlider
var play_button: Button
var speed_button: Button
var dialog := Dialog.new()
var info := Ui.column(8)
var left_side: Ui.Fit
var right_side: Ui.Fit
var gate_fit: Ui.Fit
var journal_box: PanelContainer
var pace_box: PanelContainer
var pace_toggle: Button
var bar := Ui.row(8)
var middle := Control.new() # keeps the buttons at the two ends
var release := ""
var replay_bar := Ui.row(12)
var pace_bar := Ui.row(6)
var pace_buttons: Array[Button] = []


func _ready() -> void:
	get_window().title = "EON"
	if OS.has_feature("mobile"):
		OS.low_processor_usage_mode = true # draw only what changed, to spare the battery
	_build_ui()
	get_window().size_changed.connect(_layout)
	_layout()
	link.missed.connect(_launch)
	link.received.connect(_receive)
	link.lost.connect(_lose)
	for arg in OS.get_cmdline_user_args():
		if arg.begins_with("--ui-scale="):
			Settings.forced = float(arg.trim_prefix("--ui-scale="))
			_layout()
		if arg.begins_with("--replay="):
			_watch(arg.trim_prefix("--replay="))
			return
		if arg.begins_with("--port="):
			link.port = int(arg.trim_prefix("--port="))
		if arg.begins_with("--host="):
			link.host = arg.trim_prefix("--host=")
		if arg.begins_with("--code="):
			link.code = arg.trim_prefix("--code=")
		if arg.begins_with("--player="):
			link.player = arg.trim_prefix("--player=")
	host_box.text = link.host if link.host != "127.0.0.1" else ""
	code_box.text = link.code
	_knock()


# --- Live ---------------------------------------------------------------------


## Waits for the server. The link keeps trying by itself.
func _knock() -> void:
	live = false
	hud.hide()
	creator.hide()
	if link.host == "127.0.0.1":
		gate_text.text = "กำลังรอเซิร์ฟเวอร์บนเครื่องนี้ (พอร์ต %d)\n\nเปิดเทอร์มินัลในโฟลเดอร์ของเกม แล้วรัน\n    go run ./cmd/server\nหน้าจอนี้จะเข้าเกมเองเมื่อพบเซิร์ฟเวอร์" % link.port
	else:
		gate_text.text = "กำลังติดต่อเซิร์ฟเวอร์ที่ %s พอร์ต %d" % [link.host, link.port]
	gate.show()


## Starts the server that comes in the same folder as the game, if there is one. It
## has a window of its own, and goes on when the game is closed.
func _launch() -> void:
	if launched or link.host != "127.0.0.1" or not OS.has_feature("template") or OS.has_feature("mobile"):
		return
	launched = true
	var folder := OS.get_executable_path().get_base_dir()
	var program := folder.path_join("eon-server.exe" if OS.has_feature("windows") else "eon-server")
	if not FileAccess.file_exists(program):
		return
	var world_file := folder.path_join("eon-world.json")
	if OS.create_process(program, ["-port", str(link.port), "-world", world_file], true) < 0:
		gate_text.text = "เปิดเซิร์ฟเวอร์ไม่สำเร็จ ลองเปิดไฟล์ start-server.bat ในโฟลเดอร์ของเกม"
	else:
		gate_text.text = "กำลังเปิดเซิร์ฟเวอร์ในหน้าต่างใหม่ แล้วจะเข้าเกมเอง

ถ้าหน้าต่างนั้นปิดไปทันที เปิดไฟล์ start-server.bat เพื่อดูว่าติดอะไร"


## Goes to another computer's server, or back to this one with an empty address.
func _visit() -> void:
	var address := host_box.text.strip_edges().split(":")
	link.host = address[0] if address[0] != "" else "127.0.0.1"
	link.port = int(address[1]) if address.size() > 1 else 7777
	link.code = code_box.text.strip_edges()
	link.reconnect()
	_knock()


func _lose() -> void:
	_stop_aiming()
	_knock()


func _receive(message: Dictionary) -> void:
	host = message.get("host", false)
	release = message.get("release", release)
	match message.type:
		"empty":
			if host:
				gate.hide()
				creator.open("create")
			else:
				gate_text.text = "เชื่อมต่อแล้ว กำลังรอให้เจ้าของเครื่องสร้างโลก"
		"lobby":
			live = false
			hud.hide()
			gate.hide()
			creator.open("join", message.get("names", []))
		"world":
			if not live or message.scene.seed != scene.seed:
				chronicle = []
			live = true
			frames = []
			gate.hide()
			creator.hide()
			_enter(message.scene)
			_show_pace(int(message.pace))
			_show_live(message.frame)
			if message.has("since"):
				_report(message.since, message.frame.get("events", []))
			elif not Settings.read("guided", false):
				_guide()
		"frame":
			_show_pace(int(message.pace))
			_show_live(message.frame)
		"done":
			if message.do == "feedback":
				_tell("เก็บความเห็นไว้แล้ว ขอบคุณ")
		"refused":
			var why: String = Text.REFUSALS.get(message.why, message.why)
			if message.do == "join":
				link.close()
				_knock()
				gate_text.text = why
			elif creator.visible:
				creator.problem.text = why
			else:
				_tell(why)


func _show_live(frame: Dictionary) -> void:
	world.apply(frame.tiles)
	scene.globe = frame.globe
	for event in frame.get("events", []):
		chronicle.insert(0, _dated(event))
		_marvel(event)
	chronicle.resize(mini(chronicle.size(), LOG_LINES))
	journal.text = "\n".join(chronicle)
	_show(frame)


## Lets a god appear where they have just worked a miracle on screen.
func _marvel(event: Dictionary) -> void:
	if event.event_type == "MIRACLE" and event.region == scene.region:
		var who: Dictionary = scene.globe.gods[int(event.payload.god) - 1].avatar
		effects.appear(int(event.payload.tile), Text.POWER_BY_NUMBER[int(event.payload.power)], who)


func _show_pace(now: int) -> void:
	pace = now
	if now != 0:
		resume = now
	for i in PACES.size():
		pace_buttons[i].set_pressed_no_signal(PACES[i][0] == now)
		pace_buttons[i].disabled = not host
	pace_toggle.text = "เวลา: %s" % PACES[PACES.map(func(p): return p[0]).find(now)][1]


## What has changed while the player was away, and the news that matters most.
func _report(since: Dictionary, events: Array) -> void:
	var then: Dictionary = since.then
	var now: Dictionary = since.now
	var lines: PackedStringArray = []
	for part in [["ประชากร", "people"], ["เมือง", "towns"], ["ศรัทธา", "faith"]]:
		var change := int(now[part[1]] - then[part[1]])
		lines.append("%s  %s%s" % [part[0], Text.number(now[part[1]]), "  (%s%s)" % ["+" if change > 0 else "-", Text.number(absi(change))] if change != 0 else "  (เท่าเดิม)"])
	var news: PackedStringArray = []
	for i in range(events.size() - 1, -1, -1):
		if events[i].event_type in Text.HEADLINES and news.size() < 8:
			news.append("· " + _dated(events[i]))
	if not news.is_empty():
		lines.append("\nเรื่องสำคัญล่าสุด")
		lines.append_array(news)
	dialog.open("ระหว่างที่คุณไม่อยู่ โลกผ่านไป %s" % Text.span(since.days), "\n".join(lines), [["ดูโลกของฉัน", func(): pass]])


func _guide() -> void:
	dialog.open("วิธีเล่น", Text.GUIDE, [["เริ่มเล่น", func(): Settings.write("guided", true)]])


func _menu() -> void:
	_stop_aiming()
	var choices := [
		["วิธีเล่น", _guide],
		["ตัวอักษร: %s" % Settings.size_name(), func(): Settings.next_size(); _layout(); _menu()],
	]
	if live:
		choices.append(["ส่งความเห็น", _ask_feedback])
	if live and host:
		choices.append(["โลกใหม่", func(): hud.hide(); creator.open("replace")])
	choices.append(["ปิด", func(): pass])
	dialog.open("เมนู", "EON %s" % (release if release != "" else str(ProjectSettings.get_setting("application/config/version"))), choices)


func _ask_feedback() -> void:
	dialog.open("ส่งความเห็น", "เล่าว่าเจออะไร หรืออยากให้เกมเป็นอย่างไร ข้อความเก็บเป็นไฟล์บนเครื่องที่เปิดเซิร์ฟเวอร์ พร้อมวันที่และสภาพเมืองของคุณในเกม ไม่ถูกส่งไปที่อื่น", [
		["ยกเลิก", func(): pass],
		["ส่ง", func(): _wish({"do": "feedback", "text": dialog.box.text.left(1000)})],
	], true)


func _wish(wish: Dictionary) -> void:
	link.say(wish)


func _aim(power: String, radius: float) -> void:
	aimed_power = power
	effects.aim(radius)
	if power != "":
		if compact and right_side.visible:
			_open(god_panel) # out of the way
		_tell("แตะพื้นที่ที่จะใช้%s" % Text.POWERS[power][0])


func _stop_aiming() -> void:
	if aimed_power != "":
		notice_box.hide()
		notice_left = 0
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
	scene.globe = frames[0].globe
	return ""


func show_frame(index: int) -> void:
	if index == current:
		return
	# Frames store only changes, so going back means starting over.
	if index < current:
		current = -1
	for i in range(current + 1, index + 1):
		world.apply(frames[i].tiles)
	scene.globe = frames[index].globe
	if index == current + 1:
		for event in frames[index].get("events", []):
			_marvel(event)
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
	society_panel.setup(scene, live)
	world_panel.setup(scene, live)
	diplomacy_panel.setup(scene, live)
	_stop_aiming()
	notice_box.hide()
	replay_bar.visible = not live
	last_frame = {}
	_layout()
	hud.show()
	camera.position = world.village_position()
	camera.zoom = Vector2.ONE


func _dated(event: Dictionary) -> String:
	return "ปี %d  %s" % [int(event.tick) / 6 / int(scene.days_per_year) + 1, Text.describe(event, scene)]


func _show(frame: Dictionary) -> void:
	var day := int(frame.day)
	var day_of_year := day % int(scene.days_per_year)
	var month := day_of_year / 30
	scene.day = day
	last_frame = frame
	world.show_month(month, frame.drought)
	effects.show_frame(frame)
	var place := "%s · %s%s" % [scene.name, Text.TIERS[frame.tier], Text.RACES[scene.race]] if frame.settled else "ดินแดนที่ไม่มีคนอยู่"
	title.text = "%s\nปีที่ %d %s%s" % [
		place, day / int(scene.days_per_year) + 1,
		Text.SEASONS[month / 3], " วันที่ %d" % (day_of_year % 90 + 1) if live else "",
	]
	if frame.drought:
		title.text += " · ภัยแล้ง"
	if frame.society.sick > 0:
		title.text += " · โรคระบาด"
	var ruler: int = int(frame.globe.regions[int(scene.region)].ruler)
	var lines := [
		"ปกครองโดย  %s" % Text.god(ruler, scene),
		"ประชากร  %d คน" % frame.population,
		"ครอบครัว  %d · บ้าน  %d หลัง" % [frame.families, frame.houses],
		"อาหารพออีก  %d วัน" % frame.food_days,
		"ป่ารอบหมู่บ้าน  %d%%%s" % [frame.forest, " (อนุรักษ์)" if frame.conserve else ""],
		"อุณหภูมิ  %d°C" % frame.temperature,
		"ยุคสมัย  %s" % Text.ERAS[frame.society.era],
		"ปกครองแบบ  %s%s" % [Text.BLOCS[frame.society.rule][1], " (คนไม่พอใจ)" if frame.society.unrest >= 200 else ""],
		"นโยบาย  %s" % Text.POLICIES[frame.policy],
		"กำลังสร้าง  %s" % (Text.BUILDINGS[frame.building] if frame.has("building") else "-"),
		"คลังหมู่บ้าน  %d เหรียญ" % frame.treasury,
	]
	if frame.path > 0:
		lines.append("อารยธรรม  %s" % Text.PATHS[scene.paths[int(frame.path) - 1]])
	stats.text = "\n".join(lines)
	if compact and not unfolded:
		title.text += "\n%d คน · อาหาร %d วัน%s" % [frame.population, frame.food_days, " · มีคำอธิษฐาน" if not frame.god.get("prayers", {}).is_empty() else ""]
	_show_panels()
	world_panel.show_globe(frame.globe)
	diplomacy_panel.show_globe(frame.globe)
	var home := _home()
	home_button.visible = live and home >= 0 and ruler != scene.you
	again_button.visible = live and home < 0
	var asked := 0
	for offer in frame.globe.offers:
		if offer.to == scene.you:
			asked += 1
	diplomacy_button.text = "การทูต" if asked == 0 else "การทูต (%d)" % asked


## Brings the open panel up to date. The others wait until they are opened.
func _show_panels() -> void:
	if last_frame.is_empty():
		return
	if god_panel.visible:
		god_panel.show_god(last_frame.god)
	if faith_panel.visible:
		faith_panel.show_frame(last_frame)
	if society_panel.visible:
		society_panel.show_frame(last_frame)
	if economy.visible:
		_show_economy(last_frame)


## The player's largest town, or -1.
func _home() -> int:
	var best := -1
	var regions: Array = scene.globe.regions
	for i in regions.size():
		if regions[i].ruler == scene.you and regions[i].population > 0 and (best < 0 or regions[i].population > regions[best].population):
			best = i
	return best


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
	if not hud.visible or world_panel.visible:
		return
	if event is InputEventMouseButton and event.pressed:
		if event.button_index == MOUSE_BUTTON_WHEEL_UP:
			_zoom(1.1)
		elif event.button_index == MOUSE_BUTTON_WHEEL_DOWN:
			_zoom(1 / 1.1)
		elif event.button_index == MOUSE_BUTTON_LEFT:
			pressed_at = event.position
			fingers = event.device == InputEvent.DEVICE_ID_EMULATION
			pinched = false
			if not fingers:
				_point(event.position)
		elif event.button_index == MOUSE_BUTTON_RIGHT:
			_stop_aiming()
	elif event is InputEventMouseButton and event.button_index == MOUSE_BUTTON_LEFT:
		if pressed_at.distance_to(event.position) < TAP and not pinched:
			_tap(event.position)
	elif event is InputEventMouseMotion:
		if event.device != InputEvent.DEVICE_ID_EMULATION:
			_point(event.position)
		if event.button_mask & MOUSE_BUTTON_MASK_LEFT and touches.is_empty():
			_pan(event.relative)
	elif event is InputEventScreenTouch:
		if event.pressed:
			touches[event.index] = event.position
			pinched = pinched or touches.size() > 1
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
	if fingers:
		# A finger hides what it points at, so show the place and ask once more.
		if not effects.in_reach(effects.aim_tile) or effects.distance(effects.spot(effects.aim_tile), effects.spot(tile)) > FINGER:
			effects.aim_tile = tile
			_tell("แตะที่เดิมอีกครั้งเพื่อใช้%s หรือแตะที่อื่นเพื่อย้าย" % Text.POWERS[aimed_power][0])
			return
		tile = effects.aim_tile
	_wish({"do": "cast", "region": scene.region, "power": aimed_power, "tile": tile})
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
	waiting.add_child(HSeparator.new())
	waiting.add_child(Ui.label("เข้าร่วมโลกของเพื่อนในวงเครือข่ายเดียวกัน", 17))
	host_box.placeholder_text = "เช่น 192.168.1.5:7777"
	code_box.placeholder_text = "รหัสเข้าร่วม"
	host_box.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	code_box.custom_minimum_size.x = 140
	var visit := Ui.row(8)
	for part in [host_box, code_box, Ui.button("เชื่อมต่อ", _visit)]:
		visit.add_child(part)
	waiting.add_child(visit)
	waiting.add_child(HSeparator.new())
	waiting.add_child(Ui.button("ดูโลกตัวอย่าง (เล่นไม่ได้)", _watch.bind(SAMPLE)))
	gate_fit = Ui.Fit.new(waiting)
	gate.add_child(Ui.panel(gate_fit, Control.SIZE_SHRINK_CENTER, Control.SIZE_SHRINK_CENTER))

	title = Ui.label("", 21)
	stats = Ui.label("", 15)
	info.add_child(title)
	info.add_child(stats)
	journal = Ui.label("", 14, true)
	journal.custom_minimum_size.x = 290
	journal.max_lines_visible = 8
	var left := Ui.column(8)
	var info_box := Ui.panel(info)
	info_box.mouse_filter = Control.MOUSE_FILTER_PASS
	info_box.gui_input.connect(_fold)
	journal_box = Ui.panel(journal)
	journal_box.mouse_filter = Control.MOUSE_FILTER_PASS
	left.add_child(info_box)
	left.add_child(journal_box)
	left_side = Ui.Fit.new(left)
	left_side.size_flags_horizontal = Control.SIZE_SHRINK_BEGIN
	left_side.size_flags_vertical = Control.SIZE_SHRINK_BEGIN
	hud.add_child(left_side)

	var right := Ui.column(8)
	right_side = Ui.Fit.new(right)
	right_side.size_flags_horizontal = Control.SIZE_SHRINK_END
	right_side.size_flags_vertical = Control.SIZE_SHRINK_BEGIN
	economy = _economy_panel()
	panels = [god_panel, faith_panel, society_panel, economy, diplomacy_panel]
	for panel: PanelContainer in panels:
		panel.size_flags_vertical = Control.SIZE_SHRINK_BEGIN
		panel.mouse_filter = Control.MOUSE_FILTER_PASS
		right.add_child(panel)
	hud.add_child(right_side)
	god_panel.wished.connect(_wish)
	god_panel.aiming.connect(_aim)
	faith_panel.wished.connect(_wish)
	society_panel.wished.connect(_wish)
	diplomacy_panel.wished.connect(_wish)
	world_panel.wished.connect(_wish)
	world_panel.closed.connect(world_panel.hide)

	notice_box = Ui.panel(notice, Control.SIZE_SHRINK_CENTER)
	notice_box.mouse_filter = Control.MOUSE_FILTER_IGNORE
	notice_box.hide()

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
	home_button = Ui.button("กลับบ้าน", func(): _wish({"do": "look", "region": _home()}))
	again_button = Ui.button("เริ่มต้นใหม่ในโลกนี้", func(): hud.hide(); creator.open("again"))
	pace_toggle = Ui.button("", func(): pace_box.visible = not pace_box.visible)
	pace_box = Ui.panel(Control.new(), Control.SIZE_SHRINK_BEGIN)
	pace_box.hide()
	replay_bar.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	pace_bar.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	for part: Control in [pace_toggle, pace_bar, replay_bar]:
		bar.add_child(part)
	middle.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	for part: Control in [home_button, again_button, middle]:
		bar.add_child(part)
	bar.add_child(Ui.button("แผนที่โลก", _toggle_map))
	diplomacy_button = Ui.button("การทูต", _open.bind(diplomacy_panel))
	bar.add_child(diplomacy_button)
	bar.add_child(Ui.button("เทพ", _open.bind(god_panel)))
	bar.add_child(Ui.button("ศาสนา", _open.bind(faith_panel)))
	bar.add_child(Ui.button("บ้านเมือง", _open.bind(society_panel)))
	bar.add_child(Ui.button("เศรษฐกิจ", _open.bind(economy)))
	bar.add_child(Ui.button("เมนู", _menu))
	var bottom := Ui.column(6)
	bottom.size_flags_vertical = Control.SIZE_SHRINK_END
	bottom.mouse_filter = Control.MOUSE_FILTER_IGNORE
	bottom.add_child(notice_box)
	bottom.add_child(pace_box)
	bottom.add_child(Ui.panel(bar))
	hud.add_child(bottom)
	world_panel.hide()
	hud.add_child(world_panel)
	for panel in panels:
		panel.hide()
	dialog.theme = theme
	ui.add_child(dialog)


## Fits the interface to the window. A small screen shows less at once: the town in
## three lines until it is touched, and the pace of time behind a button.
func _layout() -> void:
	var window := get_window()
	window.content_scale_factor = Settings.scale(window)
	var space := window.get_visible_rect().size
	var was := compact
	compact = space.y < COMPACT
	var edge := 8 if compact else 16
	var safe := _safe_edges(space)
	for screen: MarginContainer in [hud, gate, creator, dialog]:
		for i in 4:
			screen.add_theme_constant_override("margin_" + ["left", "top", "right", "bottom"][i], maxi(edge, int(safe[i])))
	var room := space.y - maxf(edge, safe[1]) - maxf(edge, safe[3])
	creator.layout(space)
	dialog.layout(space)
	gate_fit.limit = room - 28
	gate_fit.fit()
	if panels.is_empty():
		return
	bar.add_theme_constant_override("separation", 6 if compact else 10)
	for part in bar.get_children() + pace_bar.get_children():
		if part is Button:
			part.custom_minimum_size.x = 60 if compact else 80
	left_side.limit = room - 84
	right_side.limit = room - 84
	left_side.fit()
	right_side.fit()
	pace_toggle.visible = live and compact
	if not pace_toggle.visible:
		pace_box.hide()
	var place: Control = pace_box if compact else bar
	if pace_bar.get_parent() != place:
		pace_bar.reparent(place, false)
		if place == bar:
			bar.move_child(pace_bar, 1)
	pace_bar.visible = live
	middle.visible = live
	_show_details()
	if last_frame.is_empty() or was != compact:
		var open := panels.filter(func(p: Control): return p.visible)
		if compact and not open.is_empty():
			_open(open[0]) # closes it
		elif not compact and open.is_empty():
			_open(god_panel)
	if not last_frame.is_empty():
		_show(last_frame)


## The parts of the screen that a notch or rounded corners take: left, top, right,
## bottom.
func _safe_edges(space: Vector2) -> Array[float]:
	if not OS.has_feature("mobile"):
		return [0.0, 0.0, 0.0, 0.0]
	var whole := Vector2(DisplayServer.screen_get_size())
	var safe := Rect2(DisplayServer.get_display_safe_area())
	var scale := space / whole
	return [safe.position.x * scale.x, safe.position.y * scale.y, (whole.x - safe.end.x) * scale.x, (whole.y - safe.end.y) * scale.y]


func _show_details() -> void:
	stats.visible = not compact or unfolded
	journal_box.visible = not compact or unfolded


func _fold(event: InputEvent) -> void:
	if compact and event is InputEventMouseButton and event.button_index == MOUSE_BUTTON_LEFT and not event.pressed:
		unfolded = not unfolded
		_show_details()
		_show(last_frame)


func _toggle_map() -> void:
	_stop_aiming()
	world_panel.visible = not world_panel.visible
	if world_panel.visible:
		world_panel.refresh()
		world_panel.map.queue_redraw()


## Shows one panel at a time, or none when it is already open.
func _open(panel: Control) -> void:
	var opening := not panel.visible
	for other in panels:
		other.visible = other == panel and opening
	right_side.visible = opening
	right_side.scroll_vertical = 0
	if opening and compact and unfolded:
		unfolded = false
		_show_details()
	_show_panels()
	if diplomacy_panel.visible:
		diplomacy_panel.refresh()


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
