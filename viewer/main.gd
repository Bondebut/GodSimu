extends Node
## Plays a world: live, on a server on this computer or on the local network, or
## back from a recording made with `simulation -replay file.json`.
##   godot --path viewer -- --replay=/path/file.json
##   godot --path viewer -- --host=192.168.1.5 --port=7777 --code=ABCDE
##   godot --path viewer -- --player=second   # another player on this computer
##   godot --path viewer -- --ui-scale=1.55   # as large as on a phone

const Text := preload("res://text.gd")
const Ui := preload("res://ui.gd")
const Parts := preload("res://parts.gd")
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
const TownPanel := preload("res://town_panel.gd")
const EconomyPanel := preload("res://economy_panel.gd")
const LorePanel := preload("res://lore_panel.gd")
const Sheet := preload("res://sheet.gd")
const Strip := preload("res://strip.gd")
const Alerts := preload("res://alerts.gd")
const Coach := preload("res://coach.gd")
const Sound := preload("res://sound.gd")

const SAMPLE := "res://sample_replay.json"
const VERSION := 9
const SPEEDS: Array[float] = [2, 6, 15] # months per second
const PACES := [[0, "หยุด"], [-1, "เวลาจริง"], [1, "1 วัน/วิ"], [5, "5 วัน/วิ"], [30, "1 เดือน/วิ"]]
const LOG_LINES := 4
const TAP := 10.0 # pixels a finger may slip and still tap
const COMPACT := 600.0 # below this height there is room for one thing at a time
const ROOMY := 1200.0 # from this width there is room between the two sides
## The categories, in the order of their buttons at the bottom: the name and the colour.
const CATEGORIES := {
	"god": ["เทพ", Color("f0c35a")], "town": ["เมือง", Color("ea9a6b")], "world": ["โลก", Color("82b8ea")],
	"aims": ["เป้าหมาย", Color("a3d284")], "annals": ["ประวัติ", Color("dcc9a2")],
}
const RULE := 1 # pages of the town
const ECONOMY := 3
const PACTS := 1 # pages of the world
const ARMY := 2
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
var journal: Label
var notice := Ui.label("", 17)
var notice_box: PanelContainer
var notice_left := 0.0
var economy_panel := EconomyPanel.new()
var town_panel := TownPanel.new()
var lore_panel := LorePanel.new()
var god_panel := GodPanel.new()
var faith_panel := FaithPanel.new()
var society_panel := SocietyPanel.new()
var world_panel := WorldPanel.new()
var diplomacy_panel := DiplomacyPanel.new()
var army_panel := ArmyPanel.new()
var aims_panel := AimsPanel.new()
var history_panel := HistoryPanel.new()
var sheet := Sheet.new() # the open category
var strip := Strip.new()
var alerts := Alerts.new()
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
var nav := {} # the buttons of the categories
var badges := {} # how much waits in each
var home_button: Button
var again_button: Button
var slider: HSlider
var play_button: Button
var speed_button: Button
var dialog := Dialog.new()
var left_side: Ui.Fit
var gate_fit: Ui.Fit
var journal_box: PanelContainer
var pace_box: PanelContainer
var pace_toggle: Button
var bar := Ui.row(8)
var bottom: PanelContainer
var field := MarginContainer.new() # between the line at the top and the buttons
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
		{"start": func(): did = {}; sheet.close(), "at": nothing, "done": func(): return did.get("pan", 0.0) > DRAG,
			"say": func(): return "คุณเป็นเทพของเมืองนี้ ชาวบ้านทำงานและตัดสินใจกันเอง คุณคอยช่วยพวกเขา เริ่มจาก%sเพื่อเลื่อนดูรอบเมือง" % ("ใช้นิ้วลากแผนที่" if mobile else "กดเมาส์ค้างบนแผนที่แล้วลาก")},
		{"at": nothing, "done": func(): return did.has("zoom"),
			"say": func(): return "%sเพื่อดูใกล้หรือไกล" % ("ถ่างหรือหุบสองนิ้วบนแผนที่" if mobile else "หมุนล้อเมาส์")},
		{"at": nothing, "done": func(): return did.has("turn"),
			"say": func(): return "%sเพื่อหมุนดูเมืองรอบด้าน" % ("บิดสองนิ้วบนแผนที่" if mobile else "กดเมาส์ขวาค้างแล้วลาก")},
		{"at": func(): return strip.town,
			"say": func(): return "แถบบนคือสภาพของเมือง ดูอาหารให้บ่อยที่สุด ตอนนี้พออีก %d วัน ถ้าต่ำกว่า 100 วันแปลว่าเมืองกำลังจะลำบาก" % last_frame.food_days},
		{"at": func(): return nav.god, "done": func(): return sheet.is_open("god", GodPanel.MIRACLES),
			"say": func(): return "คุณช่วยเมืองด้วยปาฏิหาริย์ กด \"เทพ\" เพื่อดูพลังของคุณ"},
		{"at": func(): return _spot("god", GodPanel.MIRACLES, god_panel.buttons[FIRST_POWER]), "done": func(): return sheet.is_open("god", GodPanel.MIRACLES) and god_panel.chosen == FIRST_POWER,
			"say": func(): return "เมืองใช้ไม้ทำบ้านและฟืน กด \"%s\" เพื่อช่วยให้ป่าโต" % growth},
		{"at": func(): return _spot("god", GodPanel.MIRACLES, god_panel.use), "done": func(): return aimed_power != "" or did.has("cast"),
			"say": func(): return "ด้านล่างมีคำอธิบายของพลัง กด \"เลือกพื้นที่บนแผนที่\""},
		{"start": func(): did.erase("cast"), "at": func(): return null if aimed_power != "" else _spot("god", GodPanel.MIRACLES, god_panel.use if god_panel.chosen >= 0 else god_panel.buttons[FIRST_POWER]), "done": func(): return did.has("cast"),
			"say": func(): return "แตะป่าใกล้เมืองในบริเวณที่สว่าง" if aimed_power != "" else "ยังไม่ได้ใช้ เลือก \"%s\" แล้วกด \"เลือกพื้นที่บนแผนที่\" อีกครั้ง" % growth},
	] + ([
		{"start": func(): did.erase("pace"), "at": func(): return pace_toggle if compact and not pace_box.visible else pace_bar, "done": func(): return did.has("pace"),
			"say": func(): return "คุณคุมเวลาของโลกได้ ลองเปลี่ยนความเร็วดู โลกเดินต่อเองแม้คุณไม่ทำอะไร"},
	] if host else []) + [
		{"start": sheet.close, "at": func(): return _spot("town", RULE, society_panel.counsels), "done": func(): return sheet.is_open("town", RULE),
			"say": func(): return "คุณไม่ได้สั่งชาวเมืองโดยตรง แต่ชี้นำสภาได้ว่าควรเน้นเรื่องใด กด \"เมือง\" แล้วเลือก \"การปกครอง\""},
		{"start": func(): sheet.close(); pace_box.hide(); tracker.show(), "at": func(): return tracker, "done": func(): return sheet.is_open("aims"),
			"say": func(): return "ไม่รู้จะทำอะไรต่อ ให้ดูเป้าหมายตรงนี้ ทำสำเร็จแล้วได้ศรัทธา กดเพื่อดูทั้งหมด"},
	]


func _learnt() -> void:
	if not Settings.read("guided", false):
		_cheer("พร้อมเป็นเทพแล้ว", "เปิดบทเรียนนี้ซ้ำได้ที่ปุ่มเมนูมุมขวาบน")
	Settings.write("guided", true)


## Where to touch to get to a control on a page: the button of the category, then the
## tab, then the control itself.
func _spot(category: String, page: int, control: Control) -> Control:
	if not sheet.is_open(category):
		return nav[category]
	return control if sheet.is_open(category, page) else sheet.tab(page)


## Points out something new the first time the player could make use of it.
func _advise(frame: Dictionary, asked: int) -> void:
	var god: Dictionary = frame.god
	var mine: bool = frame.globe.regions[int(scene.region)].ruler == scene.you
	if mine and not god.get("prayers", {}).is_empty():
		var plea: String = god.prayers.keys()[0]
		coach.suggest("prayer", "ชาวบ้านกำลังอธิษฐาน%s ถ้าช่วยได้ก่อนหมดเวลา คนจะศรัทธาคุณมากขึ้น เปิด \"เทพ\" แล้วใช้พลังที่ตรงกับเรื่องที่ขอ" % Text.PLEAS[plea], func(): return _spot("god", GodPanel.MIRACLES, god_panel.prayers), func(): return sheet.is_open("god", GodPanel.MIRACLES) and god_panel.chosen >= 0)
	if ArmyPanel.troubles(frame.globe, scene) > 0 or mine and frame.war.threat == "embroiled":
		coach.suggest("army", "สงครามมาถึงเมืองของคุณแล้ว เปิด \"โลก\" แล้วเลือก \"กองทัพ\" เพื่อดูว่าเมืองพร้อมรบแค่ไหน เรียกคนออกรบ หรือเรียกกลับมาป้องกันบ้าน", func(): return _spot("world", ARMY, army_panel), func(): return sheet.is_open("world", ARMY))
	for i in scene.gifts.size():
		if not god.known[i] and god.faith >= scene.gifts[i].faith and god.knowledge >= scene.gifts[i].knowledge:
			coach.suggest("learn", "ศรัทธาของคุณพอเรียนรู้ \"%s\" แล้ว เลือกพลังนี้ในหน้า \"เทพ\"" % Text.POWERS[scene.gifts[i].key][0], func(): return _spot("god", GodPanel.MIRACLES, god_panel.buttons[i]), func(): return sheet.is_open("god", GodPanel.MIRACLES) and god_panel.chosen == i)
	if mine and frame.society.unrest >= 300:
		coach.suggest("unrest", "ผู้คนเริ่มไม่พอใจ เปิด \"เมือง\" แล้วเลือก \"การปกครอง\" เพื่อดูว่ากลุ่มไหนโกรธ และหนุนกลุ่มนั้นหรือขอให้ลดภาษีได้", func(): return _spot("town", RULE, society_panel.backs), func(): return sheet.is_open("town", RULE))
	if mine and not frame.society.figures.is_empty():
		var one: Dictionary = frame.society.figures[0]
		coach.suggest("figure", "%s กลายเป็น%sของเมือง คนแบบนี้เกิดขึ้นเองจากสิ่งที่เมืองเจอ เปิด \"ประวัติ\" แล้วเลือก \"บุคคลสำคัญ\" เพื่อดูว่าช่วยเมืองอย่างไร" % [one.name, Text.CALLINGS[one.calling][0]], func(): return _spot("annals", HistoryPanel.PEOPLE, history_panel), func(): return sheet.is_open("annals", HistoryPanel.PEOPLE))
	if asked > 0:
		coach.suggest("offer", "มีเทพองค์อื่นยื่นข้อเสนอมา เปิด \"โลก\" แล้วเลือก \"การทูต\" เพื่อตอบ", func(): return _spot("world", PACTS, diplomacy_panel), func(): return sheet.is_open("world", PACTS))
	if mine and not frame.aims.has("work"):
		for i in scene.wonders.size():
			if frame.aims.wonders[i].region < 0 and frame.aims.wonders[i].lacks.is_empty() and god.faith >= scene.wonders[i].faith:
				coach.suggest("wonder", "เมืองนี้พร้อมสร้าง \"%s\" ซึ่งมีได้แห่งเดียวในโลก เปิดเป้าหมายแล้วเลือก \"สิ่งมหัศจรรย์\"" % Text.BUILDINGS[scene.wonders[i].key], func(): return _spot("aims", AimsPanel.WONDERS, aims_panel), func(): return sheet.is_open("aims", AimsPanel.WONDERS))


func _menu() -> void:
	_stop_aiming()
	var help := [["วิธีเล่น", _guide]]
	if live:
		help.append(["เรียนแบบลงมือทำ", _teach])
		help.append(["ส่งความเห็น", _ask_feedback])
	var groups := [
		["ช่วยเหลือ", help],
		["การแสดงผลและเสียง", [
			["ขนาดตัวอักษร", Settings.SIZES.map(func(s): return s[0]), Settings.size, func(i: int): Settings.write("size", i); _layout()],
		] + Sound.PARTS.keys().map(func(part): return [Sound.PARTS[part], Sound.LEVELS.map(func(l): return l[0]), Sound.level.bind(part), sound.set_level.bind(part)])],
	]
	if live and host:
		groups.append(["โลก", [["สร้างโลกใหม่", func(): hud.hide(); creator.open("replace")]]])
	dialog.open_menu("เมนู", groups, "EON %s" % (release if release != "" else ProjectSettings.get_setting("application/config/version")))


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
		if compact:
			sheet.close() # out of the way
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
	play_button.icon = Ui.picture("pause" if on else "play")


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
	town_panel.setup(scene)
	lore_panel.setup(scene)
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
	world.life.show_people(int(frame.population))
	var ruler: int = int(frame.globe.regions[int(scene.region)].ruler)
	strip.show_frame(frame, scene, "ปีที่ %d %s%s" % [
		day / int(scene.days_per_year) + 1, Text.SEASONS[month / 3], " วันที่ %d" % (day_of_year % 90 + 1) if live else "",
	])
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
	var troubled := ArmyPanel.troubles(frame.globe, scene)
	sheet.count("world", PACTS, asked)
	sheet.count("world", ARMY, troubled)
	_mark("god", frame.god.get("prayers", {}).size() if ruler == scene.you else 0)
	_mark("world", asked + troubled)
	alerts.show_worries(_worries(frame, asked, troubled))
	if live:
		_advise(frame, asked)


## Writes on the button of a category how much waits there for an answer.
func _mark(category: String, how_many: int) -> void:
	badges[category].text = str(how_many)
	badges[category].visible = how_many > 0


## What needs the player now, the most pressing first.
func _worries(frame: Dictionary, asked: int, troubled: int) -> Array:
	var out := []
	var siege: Dictionary = frame.globe.regions[int(scene.region)].get("siege", {})
	var mine: bool = frame.globe.regions[int(scene.region)].ruler == scene.you
	if not siege.is_empty():
		out.append(["soldiers", "%s ถูก%s" % [scene.name, "ยึด" if siege.held else "ล้อม"], true, "world", ARMY])
	if troubled > (1 if mine and not siege.is_empty() else 0):
		out.append(["soldiers", "ข้าศึกอยู่ที่เมืองของคุณหรือกำลังมา %d เมือง" % troubled, true, "world", ARMY])
	if mine:
		for plea: String in frame.god.get("prayers", {}):
			out.append(["prayer", "ชาวบ้านอธิษฐาน%s อีก %d วัน" % [Text.PLEAS[plea], frame.god.prayers[plea]], false, "god", GodPanel.MIRACLES])
	if frame.settled and frame.food_days < 100:
		out.append(["food", "อาหารเหลือพออีก %d วัน" % frame.food_days, true, "town", ECONOMY])
	if frame.society.sick > 0:
		out.append(["sick", "โรคระบาดในเมือง", true, "town", 0])
	if frame.drought:
		out.append(["drought", "กำลังเกิดภัยแล้ง", true, "town", 0])
	if mine and frame.society.unrest >= 300:
		out.append(["alert", "ผู้คนไม่พอใจ %d%%" % (frame.society.unrest / 10), true, "town", RULE])
	if asked > 0:
		out.append(["offer", "เทพองค์อื่นรอคำตอบ %d เรื่อง" % asked, false, "world", PACTS])
	return out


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
	if diplomacy_panel.visible:
		diplomacy_panel.refresh()
	for panel in [town_panel, society_panel, faith_panel, economy_panel, lore_panel, army_panel, aims_panel, history_panel]:
		if panel.visible:
			panel.show_frame(last_frame)


## The player's largest town, or -1.
func _home() -> int:
	var best := -1
	var regions: Array = scene.globe.regions
	for i in regions.size():
		if regions[i].ruler == scene.you and regions[i].population > 0 and (best < 0 or regions[i].population > regions[best].population):
			best = i
	return best


func _unhandled_input(event: InputEvent) -> void:
	if not hud.visible:
		return
	if world_panel.visible:
		if event.is_action_pressed("ui_cancel"):
			sheet.close()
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
		if aimed_power != "":
			_stop_aiming()
		else:
			sheet.close()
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
		screen.texture_filter = CanvasItem.TEXTURE_FILTER_LINEAR_WITH_MIPMAPS # for the small pictures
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
	waiting.add_child(Ui.section("เข้าร่วมโลกของเพื่อนในวงเครือข่ายเดียวกัน"))
	host_box.placeholder_text = "เช่น 192.168.1.5:7777"
	code_box.placeholder_text = "รหัสเข้าร่วม"
	host_box.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	code_box.custom_minimum_size.x = 140
	var visit := Ui.row(8)
	for part in [host_box, code_box, Ui.button("เชื่อมต่อ", _visit, 48, 17, "Primary")]:
		visit.add_child(part)
	waiting.add_child(visit)
	waiting.add_child(Ui.section("ยังไม่อยากเล่น"))
	waiting.add_child(Ui.button("ดูโลกตัวอย่าง (เล่นไม่ได้)", _watch.bind(SAMPLE)))
	gate_fit = Ui.Fit.new(waiting)
	gate.add_child(Ui.panel(gate_fit, Control.SIZE_SHRINK_CENTER, Control.SIZE_SHRINK_CENTER))

	strip.asked.connect(sheet.open)
	strip.menu.connect(_menu)
	alerts.asked.connect(sheet.open)
	journal = Ui.label("", 14, true)
	journal.max_lines_visible = 6
	journal_box = _card("ข่าวล่าสุด", journal, func(): sheet.open("annals", 1))
	home_button = Ui.button("กลับบ้าน", func(): _wish({"do": "look", "region": _home()}), 48, 17, "Primary")
	home_button.icon = Ui.picture("home")
	home_button.add_theme_constant_override("icon_max_width", 22)
	home_button.add_theme_constant_override("h_separation", 10)
	home_button.alignment = HORIZONTAL_ALIGNMENT_LEFT
	again_button = Ui.button("เริ่มต้นใหม่ในโลกนี้", func(): hud.hide(); creator.open("again"), 48, 17, "Primary")
	left.custom_minimum_size.x = 320
	for part: Control in [home_button, again_button, alerts, journal_box]:
		left.add_child(part)
	left_side = Ui.Fit.new(left)
	left_side.size_flags_horizontal = Control.SIZE_SHRINK_BEGIN
	left_side.size_flags_vertical = Control.SIZE_SHRINK_BEGIN
	left_side.vertical_scroll_mode = ScrollContainer.SCROLL_MODE_AUTO
	left_side.mouse_filter = Control.MOUSE_FILTER_STOP # or a tap here would also reach the land behind
	field.size_flags_vertical = Control.SIZE_EXPAND_FILL
	field.mouse_filter = Control.MOUSE_FILTER_IGNORE
	field.add_child(left_side)
	_build_sheet()
	_build_middle()
	god_panel.wished.connect(_wish)
	god_panel.aiming.connect(_aim)
	faith_panel.wished.connect(_wish)
	society_panel.wished.connect(_wish)
	aims_panel.wished.connect(_wish)
	diplomacy_panel.wished.connect(_wish)
	army_panel.wished.connect(_wish)
	world_panel.wished.connect(_wish)
	world_panel.closed.connect(sheet.close)

	notice_box = Ui.panel(notice, Control.SIZE_SHRINK_CENTER)
	notice_box.mouse_filter = Control.MOUSE_FILTER_IGNORE
	notice_box.hide()

	play_button = Ui.button("หยุด", _toggle_play)
	speed_button = Ui.button("เร็ว x1", _cycle_speed)
	for button: Button in [play_button, speed_button]:
		button.add_theme_constant_override("icon_max_width", 18)
	slider = HSlider.new()
	slider.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	slider.size_flags_vertical = Control.SIZE_SHRINK_CENTER
	slider.focus_mode = Control.FOCUS_NONE
	slider.custom_minimum_size.x = 70
	slider.value_changed.connect(func(v: float): show_frame(int(v)))
	for part in [play_button, speed_button, slider]:
		replay_bar.add_child(part)
	for choice in PACES:
		var button := Ui.button(choice[1], func(): did.pace = true; _wish({"do": "pace", "pace": choice[0]}), 48, 15, "Choice")
		button.toggle_mode = true
		pace_buttons.append(button)
		pace_bar.add_child(button)
	pace_toggle = Ui.button("", func(): pace_box.visible = not pace_box.visible, 48, 15)
	pace_toggle.icon = Ui.picture("time")
	pace_toggle.add_theme_constant_override("icon_max_width", 20)
	for button: Button in [play_button, speed_button, pace_toggle] + pace_buttons:
		button.size_flags_vertical = Control.SIZE_SHRINK_CENTER
	pace_box = Ui.panel(Control.new(), Control.SIZE_SHRINK_BEGIN)
	pace_box.hide()
	replay_bar.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	pace_bar.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	for part: Control in [pace_toggle, pace_bar, replay_bar]:
		bar.add_child(part)
	middle.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	middle.mouse_filter = Control.MOUSE_FILTER_IGNORE
	bar.add_child(middle)
	for key: String in CATEGORIES:
		bar.add_child(_nav_button(key))
	bottom = Ui.panel(bar)
	var back: StyleBoxFlat = theme.get_stylebox("panel", "PanelContainer").duplicate()
	back.set_content_margin_all(6)
	bottom.add_theme_stylebox_override("panel", back)
	var floats := Ui.column(6) # over the land, above the buttons
	floats.size_flags_vertical = Control.SIZE_SHRINK_END
	floats.mouse_filter = Control.MOUSE_FILTER_IGNORE
	floats.add_child(notice_box)
	floats.add_child(pace_box)
	field.add_child(floats)
	var page := Ui.column(8)
	page.mouse_filter = Control.MOUSE_FILTER_IGNORE
	for part: Control in [strip, field, bottom]:
		page.add_child(part)
	hud.add_child(page)
	field.add_child(sheet)
	sheet.turned.connect(_turned)
	coach.light.cover = sheet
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
	if nav.is_empty():
		return
	var place_: Control = top if space.x >= ROOMY and not compact else left
	if coach.get_parent() != place_:
		coach.reparent(place_, false)
		place_.move_child(coach, 0)
	coach.shrink(compact)
	strip.shrink(compact)
	top.size_flags_horizontal = Control.SIZE_SHRINK_END if compact else Control.SIZE_SHRINK_CENTER # clear of the lesson
	alerts.most = 2 if compact else 4
	for key: String in nav:
		nav[key].custom_minimum_size = Vector2(72, 50) if compact else Vector2(96, 60)
		nav[key].add_theme_font_size_override("font_size", 13 if compact else 15)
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
	journal_box.visible = not compact
	if compact and not was:
		sheet.close()
	left_side.limit = room - strip.get_combined_minimum_size().y - bottom.get_combined_minimum_size().y - 16
	left_side.fit()
	_place_sheet(room)
	if not last_frame.is_empty():
		_show(last_frame)


## A wide page takes the whole screen, and on a small one the window covers the line at
## the top as well.
func _place_sheet(room: float) -> void:
	var wide: bool = world_panel.visible
	var place: Control = hud if wide or compact else field
	if sheet.get_parent() != place:
		sheet.reparent(place, false)
	if place == field:
		field.move_child(sheet, 1) # under the lesson and what is cheered
	sheet.layout(room if wide else room - bottom.get_combined_minimum_size().y - 8 if compact else left_side.limit, place == hud)


## The parts of the screen that a notch or rounded corners take: left, top, right,
## bottom.
func _safe_edges(space: Vector2) -> Array[float]:
	if not OS.has_feature("mobile"):
		return [0.0, 0.0, 0.0, 0.0]
	var whole := Vector2(DisplayServer.screen_get_size())
	var safe := Rect2(DisplayServer.get_display_safe_area())
	var scale := space / whole
	return [safe.position.x * scale.x, safe.position.y * scale.y, (whole.x - safe.end.x) * scale.x, (whole.y - safe.end.y) * scale.y]


## Follows the window on the right to another page.
func _turned() -> void:
	for key: String in nav:
		nav[key].set_pressed_no_signal(sheet.is_open(key))
	if world_panel.visible:
		_stop_aiming()
		world_panel.refresh()
		world_panel.map.queue_redraw()
	pace_box.hide()
	_show_panels()
	var space := get_window().get_visible_rect().size
	_place_sheet(space.y - hud.get_theme_constant("margin_top") - hud.get_theme_constant("margin_bottom"))
	if not last_frame.is_empty():
		_show(last_frame)


## The categories and their pages.
func _build_sheet() -> void:
	var pages := {
		"god": [
			{"name": "ปาฏิหาริย์", "panel": god_panel, "turn": GodPanel.MIRACLES, "foot": god_panel.foot},
			{"name": "ตัวคุณ", "panel": god_panel, "turn": GodPanel.SELF},
		],
		"town": [
			{"name": "ภาพรวม", "panel": town_panel}, {"name": "การปกครอง", "panel": society_panel}, {"name": "ศาสนา", "panel": faith_panel},
			{"name": "เศรษฐกิจ", "panel": economy_panel}, {"name": "ความรู้", "panel": lore_panel},
		],
		"world": [
			{"name": "แผนที่", "panel": world_panel, "wide": true}, {"name": "การทูต", "panel": diplomacy_panel}, {"name": "กองทัพ", "panel": army_panel},
		],
		"aims": [
			{"name": "ของฉัน", "panel": aims_panel, "turn": 0}, {"name": "ของทั้งโลก", "panel": aims_panel, "turn": 1},
			{"name": "สิ่งมหัศจรรย์", "panel": aims_panel, "turn": AimsPanel.WONDERS},
		],
		"annals": [
			{"name": "เมืองนี้", "panel": history_panel, "turn": 0}, {"name": "ทั้งโลก", "panel": history_panel, "turn": 1},
			{"name": "บุคคลสำคัญ", "panel": history_panel, "turn": HistoryPanel.PEOPLE}, {"name": "ซากเมือง", "panel": history_panel, "turn": HistoryPanel.RUINS},
		],
	}
	for key: String in CATEGORIES:
		sheet.add_category(key, CATEGORIES[key][0], CATEGORIES[key][1], pages[key])


func _nav_button(key: String) -> Button:
	var out := Ui.button(CATEGORIES[key][0], sheet.toggle.bind(key), 60, 15, "Choice")
	out.toggle_mode = true
	out.icon = Ui.picture(key)
	out.icon_alignment = HORIZONTAL_ALIGNMENT_CENTER
	out.vertical_icon_alignment = VERTICAL_ALIGNMENT_TOP
	out.add_theme_constant_override("icon_max_width", 24)
	out.add_theme_constant_override("v_separation", 0)
	for state in ["normal", "hover", "pressed", "hover_pressed"]:
		out.add_theme_color_override("icon_%s_color" % state, CATEGORIES[key][1])
	nav[key] = out
	var badge := Ui.label("", 12)
	var spot := StyleBoxFlat.new()
	spot.bg_color = Color("c8452f")
	spot.set_corner_radius_all(9)
	spot.content_margin_left = 6
	spot.content_margin_right = 6
	badge.add_theme_stylebox_override("normal", spot)
	badge.set_anchors_and_offsets_preset(Control.PRESET_TOP_RIGHT)
	badge.grow_horizontal = Control.GROW_DIRECTION_BEGIN
	badge.offset_top = 2
	badge.offset_right = -4
	badge.mouse_filter = Control.MOUSE_FILTER_IGNORE
	badge.hide()
	out.add_child(badge)
	badges[key] = badge
	return out


## A box with a heading that opens a page when it is touched.
func _card(heading: String, content: Control, action: Callable) -> PanelContainer:
	var box := Ui.column(4)
	var head := Ui.section(heading)
	var more := Ui.label("ดูทั้งหมด", 13)
	more.modulate = Ui.FAINT
	head.add_child(more)
	for part: Control in [head, content]:
		box.add_child(part)
	var out := Ui.panel(Parts.Tap.new(box, action, Vector2(8, 4)))
	out.mouse_filter = Control.MOUSE_FILTER_PASS
	var back: StyleBoxFlat = hud.theme.get_stylebox("panel", "PanelContainer").duplicate()
	back.set_content_margin_all(6)
	out.add_theme_stylebox_override("panel", back)
	return out


## The next goals, the lesson and the cheers. Where there is no room in the middle,
## the first two go to the left side.
func _build_middle() -> void:
	var goals := Ui.column(4)
	for i in 2:
		tracked.append(Ui.Meter.new("", AimsPanel.GOLD, 170))
		tracked[i].bar.custom_minimum_size.x = 40
		tracked[i].value.custom_minimum_size.x = 56
		goals.add_child(tracked[i])
	tracker = _card("เป้าหมายต่อไป", goals, func(): sheet.open("aims"))
	left.add_child(tracker)
	left.move_child(tracker, journal_box.get_index())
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
	for part: Control in [coach, banner]:
		top.add_child(part)
	field.add_child(top)
