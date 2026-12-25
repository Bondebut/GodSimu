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
const ArmyPanel := preload("res://army_panel.gd")
const AimsPanel := preload("res://aims_panel.gd")
const HistoryPanel := preload("res://history_panel.gd")
const Coach := preload("res://coach.gd")
const Sound := preload("res://sound.gd")

const SAMPLE := "res://sample_replay.json"
const VERSION := 9
const SPEEDS: Array[float] = [2, 6, 15] # months per second
const PACES := [[0, "หยุด"], [-1, "เวลาจริง"], [1, "1 วัน/วิ"], [5, "5 วัน/วิ"], [30, "1 เดือน/วิ"]]
const LOG_LINES := 6
const TAP := 10.0 # pixels a finger may slip and still tap
const COMPACT := 600.0 # below this height there is room for one thing at a time
const ROOMY := 1200.0 # from this width there is room between the two sides
## How the buttons at the bottom look, from roomy to tight: their least width, the gap
## between them and the size of the letters.
const BUTTONS := [[80, 10, 17], [66, 7, 17], [56, 6, 15], [48, 4, 14]]
const FIRST_POWER := 1 # the power the lesson uses, by number: growth
const DRAG := 80.0 # pixels that count as having moved the map
const CHEER := 5.0 # seconds
const TURN := 0.006 # radians for each pixel
const FINGER := 1500 # how close in milli-tiles a second tap has to be to mean the first

@onready var world: Node3D = $World
@onready var herds: Node3D = $Herds
@onready var effects: Node3D = $Effects
@onready var eye: Node3D = $Eye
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
var army_panel := ArmyPanel.new()
var aims_panel := AimsPanel.new()
var history_panel := HistoryPanel.new()
var coach := Coach.new()
var sound := Sound.new()
var did := {} # what the player has done since the current step of the lesson began
var tracker: PanelContainer # the next goals, always on screen
var tracked: Array[Ui.Meter] = []
var top := Ui.column(8) # in the middle, where there is room
var left := Ui.column(8)
var banner: PanelContainer
var cheer := Ui.label("", 22)
var cheer_more := Ui.label("", 15)
var cheers: Array = [] # still to be shown: a heading and a line below
var cheering := 0.0
var panels: Array[Control] = [] # on the right, one at a time
var home_button: Button
var again_button: Button
var diplomacy_button: Button
var army_button: Button # only while there is something to it
var god_button: Button
var faith_button: Button
var society_button: Button
var history_button: Button
var goods: GridContainer
var jobs: GridContainer
var nature: Array[Ui.Meter] = [] # grass, herds, beasts of prey and what was hunted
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
var fitted := [] # what the buttons were last made to fit
var middle := Control.new() # keeps the buttons at the two ends
var release := ""
var replay_bar := Ui.row(12)
var pace_bar := Ui.row(6)
var pace_buttons: Array[Button] = []


func _ready() -> void:
	get_window().title = "EON"
	add_child(sound)
	if OS.has_feature("mobile"):
		Engine.max_fps = 30 # to spare the battery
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
	sound.hush()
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
			_show_live(message.frame, false)
			if message.has("since"):
				_report(message.since, message.frame.get("events", []))
			if not Settings.read("guided", false) and not coach.teaching():
				_teach()
		"frame":
			_show_pace(int(message.pace))
			_show_live(message.frame)
		"done":
			did[message.do] = true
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
				sound.play("refused")
				_tell(why)


## News that is fresh is also seen and heard. What came while the player was away
## is only told.
func _show_live(frame: Dictionary, fresh := true) -> void:
	world.apply(frame.tiles)
	scene.globe = frame.globe
	_remember(frame)
	for event in frame.get("events", []):
		chronicle.insert(0, _dated(event))
		if fresh:
			_marvel(event)
	chronicle.resize(mini(chronicle.size(), LOG_LINES))
	journal.text = "\n".join(chronicle)
	_show(frame)


## Lets a god appear where they have just worked a miracle on screen, cheers for
## what has been reached, and lets the news be heard.
func _marvel(event: Dictionary) -> void:
	sound.hear(event, int(scene.region))
	var p: Dictionary = event.get("payload", {})
	match event.event_type:
		"DEED":
			_cheer("สำเร็จ: %s" % Text.DEEDS.values()[int(p.deed)][0], "ได้ศรัทธา %s" % Text.number(p.faith))
		"FEAT":
			_cheer("ทั้งโลกทำสำเร็จ: %s" % Text.FEATS.values()[int(p.feat)][0], "เทพทุกองค์ได้ศรัทธา %s" % Text.number(p.faith))
		"WONDER_DONE":
			_cheer("%sสร้างเสร็จแล้ว" % Text.BUILDINGS[Text.BUILDING_BY_NUMBER[int(p.building)]], "ที่ %s มีแห่งเดียวในโลก" % Text.town(p.region, scene))
		"TOWN_TAKEN":
			sound.play("goal" if p.by == scene.you else "sorrow")
			if p.by == scene.you:
				_cheer("ยึด %s ได้แล้ว" % Text.town(event.region, scene) if p.held > 0 else "ทหารของคุณบุกเข้า %s ได้" % Text.town(event.region, scene), "ได้%s" % Text.spoils(p) if p.coins + p.food > 0 else "ในคลังไม่เหลืออะไรให้เอา")
		"SIEGE_LIFTED":
			if p.by != scene.you and scene.globe.regions[int(event.region)].ruler == scene.you:
				_cheer("%s พ้นจากการถูกล้อมแล้ว" % Text.town(event.region, scene), "ทหารของ %s กลับไป เพราะ%s" % [Text.god(p.by, scene), Text.RETREATS[int(p.why)]])
	if event.region != scene.region:
		return
	match event.event_type:
		"BATTLE":
			effects.clash()
		"FIGURE_ROSE":
			_cheer("%s: %s" % [Text.calling(p.calling), event.name], Text.CALLINGS[Text.CALLING_BY_NUMBER[int(p.calling)]][1], true)
		"RUINS_FOUND":
			_cheer("พบซาก %s" % event.name, "ได้เครื่องมือ %d ชิ้น และความรู้ %d อ่านเรื่องของเมืองนี้ได้ใน \"ประวัติ\"" % [p.tools, p.knowledge], true)
		"WOLVES":
			herds.raid()
	if event.event_type == "MIRACLE":
		var who: Dictionary = scene.globe.gods[int(event.payload.god) - 1].avatar
		var power: String = Text.POWER_BY_NUMBER[int(event.payload.power)]
		effects.appear(int(event.payload.tile), power, who)
		sound.play(Sound.MIRACLES[power])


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
	for part in [["ประชากร", "people"], ["เมือง", "towns"], ["ศรัทธา", "faith"], ["สัตว์ป่าในแดนของคุณ", "herds"]]:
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


## What is only nice to know waits for nobody: it is left out when there is more to
## cheer already.
func _cheer(heading: String, more: String, small := false) -> void:
	if not small or cheers.is_empty():
		cheers.append([heading, more])


## Shows one cheer after the other.
func _show_cheers(delta: float) -> void:
	cheering -= delta
	if cheering > 0 or not hud.visible:
		return
	banner.visible = not cheers.is_empty()
	if cheers.is_empty():
		return
	cheering = CHEER
	cheer.text = cheers[0][0]
	cheer_more.text = cheers[0][1]
	cheers.pop_front()
	banner.modulate.a = 0
	var show := create_tween()
	show.tween_property(banner, "modulate:a", 1.0, 0.25)
	show.tween_interval(CHEER - 0.9)
	show.tween_property(banner, "modulate:a", 0.0, 0.6)


func _guide() -> void:
	var choices := [["ปิด", func(): pass]]
	if live:
		choices.push_front(["เรียนแบบลงมือทำ", _teach])
	dialog.open("วิธีเล่น", Text.GUIDE, choices)


func _teach() -> void:
	coach.steps = _lesson()
	coach.start()


## The lesson, one thing to do at a time.
func _lesson() -> Array:
	var nothing := func(): return null
	var mobile := OS.has_feature("mobile")
	var growth: String = Text.POWERS[Text.POWER_BY_NUMBER[FIRST_POWER]][0]
	return [
		{"start": func(): did = {}; _close_panels(), "at": nothing, "done": func(): return did.get("pan", 0.0) > DRAG,
			"say": func(): return "คุณเป็นเทพของเมืองนี้ ชาวบ้านทำงานและตัดสินใจกันเอง คุณคอยช่วยพวกเขา เริ่มจาก%sเพื่อเลื่อนดูรอบเมือง" % ("ใช้นิ้วลากแผนที่" if mobile else "กดเมาส์ค้างบนแผนที่แล้วลาก")},
		{"at": nothing, "done": func(): return did.has("zoom"),
			"say": func(): return "%sเพื่อดูใกล้หรือไกล" % ("ถ่างหรือหุบสองนิ้วบนแผนที่" if mobile else "หมุนล้อเมาส์")},
		{"at": nothing, "done": func(): return did.has("turn"),
			"say": func(): return "%sเพื่อหมุนดูเมืองรอบด้าน" % ("บิดสองนิ้วบนแผนที่" if mobile else "กดเมาส์ขวาค้างแล้วลาก")},
		{"at": func(): return title.get_parent().get_parent(),
			"say": func(): return "ตรงนี้คือสภาพของเมือง ดูอาหารให้บ่อยที่สุด ตอนนี้พออีก %d วัน ถ้าต่ำกว่า 100 วันแปลว่าเมืองกำลังจะลำบาก" % last_frame.food_days},
		{"at": func(): return god_button, "done": func(): return god_panel.visible,
			"say": func(): return "คุณช่วยเมืองด้วยปาฏิหาริย์ กด \"เทพ\" เพื่อดูพลังของคุณ"},
		{"at": func(): return god_panel.buttons[FIRST_POWER] if god_panel.visible else god_button, "done": func(): return god_panel.visible and god_panel.chosen == FIRST_POWER,
			"say": func(): return "เมืองใช้ไม้ทำบ้านและฟืน กด \"%s\" เพื่อช่วยให้ป่าโต" % growth},
		{"at": func(): return god_panel.use, "done": func(): return aimed_power != "" or did.has("cast"),
			"say": func(): return "ใต้ปุ่มมีคำอธิบายของพลัง กด \"เลือกพื้นที่บนแผนที่\""},
		{"start": func(): did.erase("cast"), "at": func(): return null if aimed_power != "" else god_panel.use if god_panel.visible else god_button, "done": func(): return did.has("cast"),
			"say": func(): return "แตะป่าใกล้เมืองในบริเวณที่สว่าง" if aimed_power != "" else "ยังไม่ได้ใช้ เลือก \"%s\" แล้วกด \"เลือกพื้นที่บนแผนที่\" อีกครั้ง" % growth},
	] + ([
		{"start": func(): did.erase("pace"), "at": func(): return pace_toggle if compact and not pace_box.visible else pace_bar, "done": func(): return did.has("pace"),
			"say": func(): return "คุณคุมเวลาของโลกได้ ลองเปลี่ยนความเร็วดู โลกเดินต่อเองแม้คุณไม่ทำอะไร"},
	] if host else []) + [
		{"start": _close_panels, "at": func(): return faith_button, "done": func(): return faith_panel.visible,
			"say": func(): return "คุณไม่ได้สั่งชาวเมืองโดยตรง แต่ชี้นำสภาได้ว่าควรเน้นเรื่องใด กด \"ศาสนา\" เพื่อดู"},
		{"start": func(): _close_panels(); pace_box.hide(), "at": func(): return tracker, "done": func(): return aims_panel.visible,
			"say": func(): return "ไม่รู้จะทำอะไรต่อ ให้ดูเป้าหมายตรงนี้ ทำสำเร็จแล้วได้ศรัทธา กดเพื่อดูทั้งหมด"},
	]


func _learnt() -> void:
	if not Settings.read("guided", false):
		_cheer("พร้อมเป็นเทพแล้ว", "เปิดบทเรียนนี้ซ้ำได้ที่ปุ่ม \"เมนู\"")
	Settings.write("guided", true)


## Points out something new the first time the player could make use of it.
func _advise(frame: Dictionary, asked: int) -> void:
	var god: Dictionary = frame.god
	var mine: bool = frame.globe.regions[int(scene.region)].ruler == scene.you
	if mine and not god.get("prayers", {}).is_empty():
		var plea: String = god.prayers.keys()[0]
		coach.suggest("prayer", "ชาวบ้านกำลังอธิษฐาน%s ถ้าช่วยได้ก่อนหมดเวลา คนจะศรัทธาคุณมากขึ้น เปิด \"เทพ\" แล้วใช้พลังที่ตรงกับเรื่องที่ขอ" % Text.PLEAS[plea], func(): return god_panel.prayers if god_panel.visible else god_button, func(): return god_panel.visible and god_panel.chosen >= 0)
	if ArmyPanel.troubles(frame.globe, scene) > 0 or mine and frame.war.threat == "embroiled":
		coach.suggest("army", "สงครามมาถึงเมืองของคุณแล้ว เปิด \"กองทัพ\" เพื่อดูว่าเมืองพร้อมรบแค่ไหน เรียกคนออกรบ หรือเรียกกลับมาป้องกันบ้าน", func(): return army_button, func(): return army_panel.visible)
	for i in scene.gifts.size():
		if not god.known[i] and god.faith >= scene.gifts[i].faith and god.knowledge >= scene.gifts[i].knowledge:
			coach.suggest("learn", "ศรัทธาของคุณพอเรียนรู้ \"%s\" แล้ว เลือกพลังนี้ในหน้า \"เทพ\"" % Text.POWERS[scene.gifts[i].key][0], func(): return god_panel.buttons[i] if god_panel.visible else god_button, func(): return god_panel.visible and god_panel.chosen == i)
	if mine and frame.society.unrest >= 300:
		coach.suggest("unrest", "ผู้คนเริ่มไม่พอใจ เปิด \"บ้านเมือง\" เพื่อดูว่ากลุ่มไหนโกรธ และหนุนกลุ่มนั้นหรือขอให้ลดภาษีได้", func(): return society_button, func(): return society_panel.visible)
	if mine and not frame.society.figures.is_empty():
		var one: Dictionary = frame.society.figures[0]
		coach.suggest("figure", "%s กลายเป็น%sของเมือง คนแบบนี้เกิดขึ้นเองจากสิ่งที่เมืองเจอ เปิด \"ประวัติ\" แล้วเลือก \"บุคคลสำคัญ\" เพื่อดูว่าช่วยเมืองอย่างไร" % [one.name, Text.CALLINGS[one.calling][0]], func(): return history_panel.tabs[HistoryPanel.PEOPLE] if history_panel.visible else history_button, func(): return history_panel.visible and history_panel.shown == HistoryPanel.PEOPLE)
	if asked > 0:
		coach.suggest("offer", "มีเทพองค์อื่นยื่นข้อเสนอมา เปิด \"การทูต\" เพื่อตอบ", func(): return diplomacy_button, func(): return diplomacy_panel.visible)
	if mine and not frame.aims.has("work"):
		for i in scene.wonders.size():
			if frame.aims.wonders[i].region < 0 and frame.aims.wonders[i].lacks.is_empty() and god.faith >= scene.wonders[i].faith:
				coach.suggest("wonder", "เมืองนี้พร้อมสร้าง \"%s\" ซึ่งมีได้แห่งเดียวในโลก เปิดเป้าหมายแล้วเลือก \"สิ่งมหัศจรรย์\"" % Text.BUILDINGS[scene.wonders[i].key], func(): return aims_panel.tabs[AimsPanel.WONDERS] if aims_panel.visible else tracker, func(): return aims_panel.visible and aims_panel.shown == AimsPanel.WONDERS)


func _menu() -> void:
	_stop_aiming()
	var choices := [
		["วิธีเล่น", _guide],
		["ตัวอักษร: %s" % Settings.size_name(), func(): Settings.next_size(); _layout(); _menu()],
	]
	for part: String in Sound.PARTS:
		choices.append([Sound.caption(part), func(): sound.next_level(part); _menu()])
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
		history_panel.forget()
	scene.globe = frames[index].globe
	for i in range(current + 1, index + 1):
		world.apply(frames[i].tiles)
		_remember(frames[i])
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
	_show_cheers(delta)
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


## Takes in what is new in the history of the world, and shows where the ruins lie.
func _remember(frame: Dictionary) -> void:
	history_panel.read(frame)
	if not frame.has("ruins"):
		return
	world_panel.show_ruins(frame.ruins)
	var relics := {}
	effects.ruins = {}
	for r: Dictionary in frame.ruins:
		if r.region == scene.region:
			var tile := int(r.y) * int(scene.width) + int(r.x)
			effects.ruins[tile] = "ซาก %s" % r.name if r.known else "ซากโบราณ"
			if r.great:
				relics[tile] = true
	world.show_relics(relics)


## Sets up the screen for a world before its first frame.
func _enter(new_scene: Dictionary) -> void:
	scene = new_scene
	world.setup(scene)
	herds.setup()
	effects.setup(scene)
	god_panel.setup(scene, live)
	faith_panel.setup(scene, live)
	society_panel.setup(scene, live)
	world_panel.setup(scene, live)
	diplomacy_panel.setup(scene, live)
	army_panel.setup(scene, live)
	aims_panel.setup(scene, live)
	history_panel.setup(scene)
	cheers.clear()
	_stop_aiming()
	notice_box.hide()
	replay_bar.visible = not live
	last_frame = {}
	_layout()
	hud.show()
	eye.go_home()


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
	herds.show_frame(frame)
	var place := "%s · %s%s" % [scene.name, Text.TIERS[frame.tier], Text.RACES[scene.race]] if frame.settled else "ดินแดนที่ไม่มีคนอยู่"
	title.text = "%s\nปีที่ %d %s%s" % [
		place, day / int(scene.days_per_year) + 1,
		Text.SEASONS[month / 3], " วันที่ %d" % (day_of_year % 90 + 1) if live else "",
	]
	if frame.drought:
		title.text += " · ภัยแล้ง"
	if frame.society.sick > 0:
		title.text += " · โรคระบาด"
	var siege: Dictionary = frame.globe.regions[int(scene.region)].get("siege", {})
	if not siege.is_empty():
		title.text += " · ถูกยึด" if siege.held else " · ถูกล้อม"
	var ruler: int = int(frame.globe.regions[int(scene.region)].ruler)
	var lines := [
		"ปกครองโดย  %s" % Text.god(ruler, scene),
		"ประชากร  %d คน" % frame.population,
		"ครอบครัว  %d · บ้าน  %d หลัง" % [frame.families, frame.houses],
		"อาหารพออีก  %d วัน" % frame.food_days,
		"ป่ารอบหมู่บ้าน  %d%%%s" % [frame.forest, " (อนุรักษ์)" if frame.conserve else ""],
		"สัตว์ป่า  %s %s · %s %d" % [Text.animals(scene.region, scene)[0], Text.number(frame.wild.herd), Text.animals(scene.region, scene)[1], frame.wild.pack],
		"อุณหภูมิ  %d°C" % frame.temperature,
		"ยุคสมัย  %s" % Text.ERAS[frame.society.era],
		"ปกครองแบบ  %s%s" % [Text.BLOCS[frame.society.rule][1], " (คนไม่พอใจ)" if frame.society.unrest >= 200 else ""],
		"นโยบาย  %s" % Text.POLICIES[frame.policy],
		"กำลังสร้าง  %s" % (Text.BUILDINGS[frame.building] if frame.has("building") else "-"),
		"คลังหมู่บ้าน  %d เหรียญ" % frame.treasury,
	]
	if frame.war.soldiers + frame.war.away > 0:
		lines.append("ทหาร  %d คน%s" % [frame.war.soldiers, " · ออกศึก %d" % frame.war.away if frame.war.away > 0 else ""])
	if frame.path > 0:
		lines.append("อารยธรรม  %s" % Text.PATHS[scene.paths[int(frame.path) - 1]])
	stats.text = "\n".join(lines)
	if compact and not unfolded:
		title.text += "\n%d คน · อาหาร %d วัน%s" % [frame.population, frame.food_days, " · มีคำอธิษฐาน" if not frame.god.get("prayers", {}).is_empty() else ""]
	_show_goals(frame)
	sound.show_frame(frame, month)
	_show_panels()
	var standing := {}
	for i in scene.wonders.size():
		var region := int(frame.aims.wonders[i].region)
		if region >= 0:
			standing[region] = standing.get(region, []) + [Text.BUILDINGS[scene.wonders[i].key]]
	world_panel.show_wonders(standing)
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
	var troubled := ArmyPanel.troubles(frame.globe, scene)
	army_button.text = "กองทัพ" if troubled == 0 else "กองทัพ (%d)" % troubled
	army_button.visible = army_panel.visible or ArmyPanel.matters(frame, scene)
	_fit_buttons()
	if live:
		_advise(frame, asked)


## Keeps the goals that are nearest in sight.
func _show_goals(frame: Dictionary) -> void:
	var next := AimsPanel.next(frame.aims, 1 if compact else tracked.size())
	for i in tracked.size():
		tracked[i].visible = i < next.size()
		if i < next.size():
			tracked[i].caption.text = Text.DEEDS[next[i].key][0]
			tracked[i].show_value(next[i].have, next[i].goal, "%s/%s" % [Text.number(next[i].have), Text.number(next[i].goal)])
	tracker.visible = not coach.teaching() or coach.light.target == tracker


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
	if army_panel.visible:
		army_panel.show_frame(last_frame)
	if aims_panel.visible:
		aims_panel.show_frame(last_frame)
	if history_panel.visible:
		history_panel.show_frame(last_frame)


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
	var wild: Dictionary = frame.wild
	var animals := Text.animals(scene.region, scene)
	nature[0].show_value(wild.grass, 1000, "%d%%" % (wild.grass / 10))
	nature[1].caption.text = "ฝูง%s" % animals[0]
	nature[1].show_value(wild.herd, wild.range, "%s ตัว (เลี้ยงไหว %s)" % [Text.number(wild.herd), Text.number(wild.range)])
	nature[2].caption.text = animals[1]
	nature[2].show_value(wild.pack, wild.range * 0.03, "%d ตัว" % wild.pack)
	nature[3].show_value(wild.hunted, wild.herd, "%d ตัวในรอบปี" % wild.hunted)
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
			pressed_at = event.position
	elif event is InputEventMouseButton and event.button_index == MOUSE_BUTTON_LEFT:
		if pressed_at.distance_to(event.position) < TAP and not pinched:
			_tap(event.position)
	elif event is InputEventMouseButton and event.button_index == MOUSE_BUTTON_RIGHT:
		if pressed_at.distance_to(event.position) < TAP:
			_stop_aiming()
	elif event is InputEventMouseMotion:
		if event.button_mask & (MOUSE_BUTTON_MASK_RIGHT | MOUSE_BUTTON_MASK_MIDDLE):
			_turn(event.relative)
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
			var before: Vector2 = event.position - event.relative - pivot
			var after: Vector2 = event.position - pivot
			_zoom(after.length() / maxf(before.length(), 1.0))
			if absf(before.angle_to(after)) > 0.01:
				did.turn = true
			eye.turn(before.angle_to(after)) # two fingers also turn the land
			eye.lean(event.relative.y * TURN * 0.35)
		touches[event.index] = event.position
	elif event is InputEventKey and event.pressed and event.keycode in [KEY_Q, KEY_E]:
		_turn(Vector2(40 if event.keycode == KEY_Q else -40, 0))
	elif event.is_action_pressed("ui_cancel"):
		_stop_aiming()
	elif event.is_action_pressed("ui_accept"):
		if live:
			_wish({"do": "pace", "pace": resume if pace == 0 else 0})
		else:
			_toggle_play()


func _point(at: Vector2) -> void:
	if aimed_power != "":
		effects.point(_tile_under(at))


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
			effects.point(tile)
			_tell("แตะที่เดิมอีกครั้งเพื่อใช้%s หรือแตะที่อื่นเพื่อย้าย" % Text.POWERS[aimed_power][0])
			return
		tile = effects.aim_tile
	_wish({"do": "cast", "region": scene.region, "power": aimed_power, "tile": tile})
	_stop_aiming()


func _tile_under(at: Vector2) -> int:
	return eye.tile_under(at)


func _pan(by: Vector2) -> void:
	did.pan = did.get("pan", 0.0) + by.length()
	eye.pan(by)


func _zoom(by: float) -> void:
	did.zoom = true
	eye.zoom(by)


## Turns the view around, and tilts it.
func _turn(by: Vector2) -> void:
	did.turn = true
	eye.turn(-by.x * TURN)
	eye.lean(by.y * TURN)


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
	panels = [god_panel, faith_panel, society_panel, economy, diplomacy_panel, army_panel, aims_panel, history_panel]
	for panel: PanelContainer in panels:
		panel.size_flags_vertical = Control.SIZE_SHRINK_BEGIN
		panel.mouse_filter = Control.MOUSE_FILTER_PASS
		right.add_child(panel)
	hud.add_child(right_side)
	for side: Ui.Fit in [left_side, right_side]:
		side.mouse_filter = Control.MOUSE_FILTER_STOP # or a tap here would also reach the land behind
	_build_middle()
	god_panel.wished.connect(_wish)
	god_panel.aiming.connect(_aim)
	faith_panel.wished.connect(_wish)
	society_panel.wished.connect(_wish)
	aims_panel.wished.connect(_wish)
	diplomacy_panel.wished.connect(_wish)
	army_panel.wished.connect(_wish)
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
	slider.custom_minimum_size.x = 70
	slider.value_changed.connect(func(v: float): show_frame(int(v)))
	for part in [play_button, speed_button, slider]:
		replay_bar.add_child(part)
	for choice in PACES:
		var button := Ui.button(choice[1], func(): did.pace = true; _wish({"do": "pace", "pace": choice[0]}))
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
	army_button = Ui.button("กองทัพ", _open.bind(army_panel))
	bar.add_child(army_button)
	god_button = Ui.button("เทพ", _open.bind(god_panel))
	faith_button = Ui.button("ศาสนา", _open.bind(faith_panel))
	society_button = Ui.button("บ้านเมือง", _open.bind(society_panel))
	for button: Button in [god_button, faith_button, society_button]:
		bar.add_child(button)
	bar.add_child(Ui.button("เศรษฐกิจ", _open.bind(economy)))
	history_button = Ui.button("ประวัติ", _open.bind(history_panel))
	bar.add_child(history_button)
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
	coach.light.theme = theme
	ui.add_child(coach.light)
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
	var roomy := space.x >= ROOMY and not compact
	for part: Control in [tracker, coach]:
		var place_: Control = top if roomy else left
		if part.get_parent() != place_:
			part.reparent(place_, false)
	if roomy:
		top.move_child(banner, -1)
	else:
		left.move_child(coach, 1)
		left.move_child(tracker, 1)
	coach.shrink(compact)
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
	_fit_buttons()
	_show_details()
	if last_frame.is_empty() or was != compact:
		var open := panels.filter(func(p: Control): return p.visible)
		if compact and not open.is_empty():
			_open(open[0]) # closes it
		elif not compact and open.is_empty():
			_open(god_panel)
	if not last_frame.is_empty():
		_show(last_frame)


## Takes the largest buttons that fit side by side at the bottom.
func _fit_buttons() -> void:
	var width := get_window().get_visible_rect().size.x
	var state := [width, compact, live, home_button.visible, again_button.visible, diplomacy_button.text, army_button.visible, army_button.text, pace_toggle.text]
	if state == fitted:
		return
	fitted = state
	var room := width - hud.get_theme_constant("margin_left") - hud.get_theme_constant("margin_right") - 28
	for look: Array in BUTTONS:
		for row: Control in [bar, pace_bar, replay_bar]:
			row.add_theme_constant_override("separation", look[1])
			for part in row.get_children():
				if part is Button:
					part.custom_minimum_size.x = look[0]
					part.add_theme_font_size_override("font_size", look[2])
		if bar.get_combined_minimum_size().x <= room:
			break
	# Trying on what was too large has stretched the rows.
	for row: Control in [bar, pace_bar]:
		row.get_parent().queue_sort()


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


func _close_panels() -> void:
	for panel in panels:
		if panel.visible:
			_open(panel)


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
	if not last_frame.is_empty():
		_show_goals(last_frame)


## The next goals, the lesson and the cheers. Where there is no room in the middle,
## the first two go to the left side.
func _build_middle() -> void:
	var goals := Ui.column(4)
	for i in 2:
		tracked.append(Ui.Meter.new("", AimsPanel.GOLD, 190))
		tracked[i].bar.custom_minimum_size.x = 40
		tracked[i].value.custom_minimum_size.x = 56
		goals.add_child(tracked[i])
	var heading := Ui.label("เป้าหมายต่อไป", 13)
	heading.modulate = AimsPanel.GOLD
	goals.add_child(heading)
	goals.move_child(heading, 0)
	tracker = Ui.panel(goals)
	tracker.custom_minimum_size.x = 330
	tracker.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
	tracker.gui_input.connect(func(event: InputEvent):
		if event is InputEventMouseButton and event.button_index == MOUSE_BUTTON_LEFT and not event.pressed:
			sound.play("tap")
			_open(aims_panel))
	coach.custom_minimum_size.x = 330
	coach.finished.connect(_learnt)
	var cheer_box := Ui.column(2)
	for line: Label in [cheer, cheer_more]:
		line.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
		cheer_box.add_child(line)
	cheer.modulate = AimsPanel.GOLD
	banner = Ui.panel(cheer_box, Control.SIZE_SHRINK_CENTER)
	var frame := StyleBoxFlat.new()
	frame.bg_color = Color(0.13, 0.11, 0.06, 0.95)
	frame.border_color = AimsPanel.GOLD
	frame.set_border_width_all(2)
	frame.set_corner_radius_all(10)
	frame.set_content_margin_all(16)
	banner.add_theme_stylebox_override("panel", frame)
	banner.mouse_filter = Control.MOUSE_FILTER_IGNORE
	banner.hide()
	top.size_flags_horizontal = Control.SIZE_SHRINK_CENTER
	top.size_flags_vertical = Control.SIZE_SHRINK_BEGIN
	top.mouse_filter = Control.MOUSE_FILTER_IGNORE
	for part: Control in [tracker, coach, banner]:
		top.add_child(part)
	hud.add_child(top)


## Stock and price of every good, how many work in each job, the family doing best,
## and how the land around them is faring.
func _economy_panel() -> PanelContainer:
	var box := Ui.column(4)
	goods = Ui.grid(3, ["สินค้า", "ในคลัง", "ราคา (เหรียญ)"])
	for good in Text.GOODS:
		Ui.cells(goods, [good, "", ""])
	jobs = Ui.grid(4, [])
	for job in Text.JOB_BY_NUMBER:
		Ui.cells(jobs, [Text.JOBS[job], ""])
	family = Ui.label("", 14)
	for part in [goods, HSeparator.new(), jobs, HSeparator.new(), family, HSeparator.new()]:
		box.add_child(part)
	for part in [["ทุ่งหญ้า", Color("8fcf6a")], ["", Color("d9a566")], ["", Color("d9695f")], ["ล่าได้", Color("9aa4b2")]]:
		nature.append(Ui.Meter.new(part[0], part[1], 100))
		nature[-1].value.custom_minimum_size.x = 170
		box.add_child(nature[-1])
	return Ui.panel(box)
