extends PanelContainer
## Soldiers: how ready the town on screen is for a fight and why, the armies on the
## road, the towns under siege, and where people could be called on to march. No one
## number says who is stronger, so everything that counts has a line of its own.

signal wished(wish: Dictionary)

const Text := preload("res://text.gd")
const Ui := preload("res://ui.gd")
const FAITH := 300 # what the word of a god costs
const GOLD := Color("ffd76a")
const ROSE := Color("f0968c")
const GREEN := Color("9ed6a0")
const STEEL := Color("9fb4cc")
## How everyone on one side measures up to the other, in words: from how much, what it
## is called and in which colour.
const ODDS := [
	[1800, "ได้เปรียบมาก", GREEN], [1200, "ได้เปรียบ", GREEN], [850, "สูสี", GOLD], [500, "เสียเปรียบ", ROSE], [0, "แทบไม่มีหวัง", ROSE],
]

var scene := {}
var live := false
var frame := {}
var drawn := "" # what the panel shows now, to rebuild it only when that changes
var box := Ui.column(6)


func _ready() -> void:
	custom_minimum_size.x = 420
	add_child(box)


func setup(new_scene: Dictionary, is_live: bool) -> void:
	scene = new_scene
	live = is_live
	drawn = ""


func show_frame(new_frame: Dictionary) -> void:
	frame = new_frame
	refresh()


## A button must not vanish under a finger, so nothing is rebuilt while one is down.
func refresh() -> void:
	if frame.is_empty() or Input.is_mouse_button_pressed(MOUSE_BUTTON_LEFT):
		return
	var globe: Dictionary = frame.globe
	var now := JSON.stringify([
		frame.war, globe.armies, globe.regions.map(func(r): return [r.ruler, r.get("siege", {})]), frame.god.faith >= FAITH, live, scene.region,
	])
	if now == drawn:
		return
	drawn = now
	for old in box.get_children():
		box.remove_child(old)
		old.queue_free()
	box.add_child(Ui.label("กองทัพ", 18))
	_draw_town()
	_draw_troubles()
	_draw_armies()
	if _mine(int(scene.region)):
		_draw_choices()


## Whether there is anything about war that the player should know.
static func matters(new_frame: Dictionary, scene_: Dictionary) -> bool:
	if new_frame.war.threat != "quiet" and new_frame.globe.regions[int(scene_.region)].ruler == scene_.you:
		return true
	return troubles(new_frame.globe, scene_) > 0 or new_frame.globe.armies.any(func(a): return a.god == scene_.you)


## How many of the player's towns are under siege, held, or about to be.
static func troubles(globe: Dictionary, scene_: Dictionary) -> int:
	var towns := {}
	for i in globe.regions.size():
		if globe.regions[i].ruler == scene_.you and globe.regions[i].has("siege"):
			towns[i] = true
	for a in globe.armies:
		if comes_for(a, globe, scene_):
			towns[int(a.to)] = true
	return towns.size()


static func comes_for(a: Dictionary, globe: Dictionary, scene_: Dictionary) -> bool:
	return a.god != scene_.you and not a.back and not a.camped and not a.help and globe.regions[int(a.to)].ruler == scene_.you


func _mine(region: int) -> bool:
	return frame.globe.regions[region].ruler == scene.you


func _say(text: String, color := Color.WHITE, size := 14) -> void:
	var line := Ui.label(text, size, true)
	line.modulate = color
	box.add_child(line)


# --- The town on screen ---------------------------------------------------------


func _draw_town() -> void:
	var war: Dictionary = frame.war
	var here := int(scene.region)
	if not frame.settled:
		_say("ไม่มีคนอยู่ที่นี่")
		return
	var works: PackedStringArray = []
	works.append("มีค่ายทหาร" if war.barracks else "ยังไม่มีค่ายทหาร")
	works.append("กำแพง %d%%" % (war.walls / 10) if war.walls > 0 else "ยังไม่มีกำแพง")
	if not _mine(here):
		_say("%s เป็นของ %s มีทหารราว %d คน · %s" % [Text.town(here, scene), Text.god(frame.globe.regions[here].ruler, scene), war.soldiers, " · ".join(works)])
		return
	_say(Text.THREATS[war.threat])
	var siege: Dictionary = frame.globe.regions[here].get("siege", {})
	if not siege.is_empty():
		_draw_siege(siege)
	if war.threat == "quiet" and war.soldiers == 0 and siege.is_empty():
		return
	var text := "ทหารในเมือง %d คน" % war.soldiers
	if war.away > 0:
		text += " ออกศึก %d คน" % war.away
	if war.wanted > war.soldiers + war.away:
		text += " กำลังฝึกให้ถึง %d คน" % war.wanted
	_say("%s\nอาวุธในคลัง %d ชิ้น · %s" % [text, war.weapons, " · ".join(works)])
	_draw_guard(war.guard)


func _draw_siege(siege: Dictionary) -> void:
	var who := Text.whose(siege.by, scene)
	if siege.held:
		_say("ทหาร%s %d คนยึดเมืองไว้ ถ้าอยู่นานพอ ผู้คนจะเปลี่ยนไปฟังเขาแทนคุณ ส่งกองทัพจากเมืองอื่นมาขับไล่ได้" % [who, siege.men], ROSE)
		return
	_say("ทหาร%s %d คนล้อมเมืองมา %d วัน" % [who, siege.men, siege.days], ROSE)
	var worn := Ui.Meter.new("แนวป้องกันเสียไป", ROSE, 130)
	worn.show_value(siege.worn, 1000, "%d%%" % (siege.worn / 10))
	box.add_child(worn)
	_say("ถ้าทุกวันเป็นแบบวันนี้ เมืองจะแตกในราว %d วัน" % siege.left if siege.left > 0 else "ตอนนี้เมืองยังยันไว้ได้", GOLD if siege.left > 0 else GREEN)


## What an enemy would find here, one thing at a time.
func _draw_guard(guard: Dictionary) -> void:
	_title("ถ้าถูกโจมตีตอนนี้")
	_say("ทหาร %d คน และชาวเมืองช่วยป้องกันอีก %d คน" % [guard.men, guard.get("folk", 0)])
	for part in [
		["การฝึก", guard.drill - 1000, 500, "%+d%%"], ["มีอาวุธ", guard.arms, 1000, "%d%%"], ["คุณภาพอาวุธ", guard.craft - 1000, 250, "%+d%%"],
		["กำลังใจ", guard.morale, 1000, "%d%%"], ["ผู้นำ", guard.lead - 1000, 250, "%+d%%"], ["ชัยภูมิและกำแพง", guard.ground - 1000, 700, "%+d%%"],
	]:
		var meter := Ui.Meter.new(part[0], STEEL, 130)
		meter.show_value(part[1], part[2], part[3] % (part[1] / 10))
		box.add_child(meter)
	_say("ชาวเมืองตีอาวุธ สร้างค่ายทหารและกำแพงเองเมื่อมีศัตรูอยู่ใกล้ กำลังใจมาจากความสุขสบาย อำนาจของคุณ และความอิ่มท้อง", Color(1, 1, 1, 0.75), 13)


# --- On the road ----------------------------------------------------------------


## Enemies on their way, and what has become of the other towns.
func _draw_troubles() -> void:
	for a in frame.globe.armies:
		if comes_for(a, frame.globe, scene):
			_say("ข้าศึก %d คน%s กำลังมาที่ %s อีก %d วันจะถึง" % [a.men, Text.whose(a.god, scene), Text.town(a.to, scene), a.days], ROSE)
	for i in frame.globe.regions.size():
		var siege: Dictionary = frame.globe.regions[i].get("siege", {})
		if i == int(scene.region) or siege.is_empty() or not _mine(i):
			continue
		_say("%s ถูกทหาร%s %s มา %d วัน" % [Text.town(i, scene), Text.whose(siege.by, scene), "ยึดไว้" if siege.held else "ล้อม", siege.days], ROSE)
		if live:
			box.add_child(Ui.button("ไปที่ %s" % Text.town(i, scene), func(): wished.emit({"do": "look", "region": i}), 36, 14))


func _draw_armies() -> void:
	for a in frame.globe.armies:
		if a.god == scene.you:
			_draw_army(a)
		elif a.help and not a.back and _mine(int(a.to)):
			_say("กองทัพ %d คน%s กำลังมาช่วย %s อีก %d วันจะถึง" % [a.men, Text.whose(a.god, scene), Text.town(a.to, scene), a.days], GREEN)


func _draw_army(a: Dictionary) -> void:
	_title("กองทัพจาก %s" % Text.town(a.home, scene))
	var to := Text.town(a.to, scene)
	var siege: Dictionary = frame.globe.regions[int(a.to)].get("siege", {})
	var where := "กำลังกลับจาก %s อีก %d วันถึงบ้าน" % [to, a.days] if a.back \
		else "ยึด %s ไว้" % to if a.camped and siege.get("held", false) \
		else "ล้อม %s อยู่ แนวป้องกันเสียไป %d%%" % [to, siege.get("worn", 0) / 10] if a.camped \
		else "กำลังไป%s %s อีก %d วันจะถึง" % ["ช่วย" if a.help else "ตี", to, a.days]
	if a.camped and siege.get("left", 0) > 0:
		where += " อีกราว %d วันน่าจะแตก" % siege.left
	var lines := [where, "ทหาร %d คน%s%s" % [a.men, " เสียไป %d คน" % a.lost if a.get("lost", 0) > 0 else "", " นำโดย %s" % a.captain if a.has("captain") else ""]]
	_say("\n".join(lines))
	for part in [["มีอาวุธ", a.get("arms", 0)], ["กำลังใจ", a.get("morale", 0)]]:
		var meter := Ui.Meter.new(part[0], STEEL if part[1] >= 400 else ROSE, 130)
		meter.show_value(part[1], 1000, "%d%%" % (part[1] / 10))
		box.add_child(meter)
	_say("เสบียงพออีก %d วัน%s" % [a.get("food_days", 0), "" if a.back else " ถ้ากำลังใจต่ำกว่า 25% ทหารจะกลับบ้านเอง"])
	if live and not a.back:
		box.add_child(Ui.button("เรียกกลับบ้าน", func(): wished.emit({"do": "recall", "region": int(a.home)}), 36, 14))


# --- What a god can say ---------------------------------------------------------


func _draw_choices() -> void:
	var war: Dictionary = frame.war
	if war.has("call"):
		_title("เรียกคนไปที่ %s แล้ว" % Text.town(war.call.to, scene))
		var lacks: Array = war.call.lacks.map(func(l): return Text.LACKS[l])
		_say("ยังไม่ออกเดินทาง: %s\nถ้าไม่พร้อมภายใน %d วัน ชาวเมืองจะเลิกคิด" % [", ".join(lacks), war.call.days] if not lacks.is_empty() else "พร้อมออกเดินทางแล้ว")
		if live:
			box.add_child(Ui.button("ยกเลิก", func(): wished.emit({"do": "recall", "region": int(scene.region)}), 36, 14))
		return
	if war.targets.is_empty() or war.away > 0:
		return
	_title("ยกทัพจาก %s" % Text.town(scene.region, scene))
	if frame.globe.regions[int(scene.region)].has("siege") or frame.globe.armies.any(func(a): return comes_for(a, frame.globe, scene) and a.to == scene.region):
		_say("ชาวเมืองไม่ทิ้งบ้านไปไหน ขณะที่ข้าศึกอยู่หน้าเมืองหรือกำลังมา")
		return
	var open: Array = war.targets.filter(func(t): return not t.has("why"))
	open.sort_custom(func(a, b): return a.odds > b.odds)
	for t: Dictionary in open:
		_draw_target(t)
	for t: Dictionary in war.targets:
		if t.has("why"):
			_say("%s: %s" % [Text.town(t.region, scene), Text.REFUSALS.get(t.why, t.why)], Color(1, 1, 1, 0.65), 13)
	if not open.is_empty():
		_say("คุณเรียกได้ แต่ชาวเมืองจะออกเดินทางเองเมื่อมีทหาร เสบียง และเวลาพอ", Color(1, 1, 1, 0.75), 13)


func _draw_target(t: Dictionary) -> void:
	var name_ := Text.town(t.region, scene)
	_say("%s %s %s" % ["ช่วย" if t.help else "ตี", name_, Text.whose(frame.globe.regions[int(t.region)].ruler, scene)], Color.WHITE, 15)
	var row := Ui.row(8)
	var text := "ไปได้ %d คน ใช้เวลา %d วัน\nเจอข้าศึกราว %d คน%s" % [t.men, t.days, t.foes, " หลังกำแพง" if t.walled and not t.help else ""]
	var facts := Ui.label(text, 13, true)
	facts.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	row.add_child(facts)
	var word: Array = ODDS.filter(func(o): return t.odds >= o[0])[0]
	var odds := Ui.label(word[1], 15)
	odds.modulate = word[2]
	row.add_child(odds)
	box.add_child(row)
	if live:
		var button := Ui.button("เรียกคนไป%s ใช้ศรัทธา %d" % ["ช่วย" if t.help else "ตี", FAITH], func(): wished.emit({"do": "rouse", "region": int(scene.region), "target": int(t.region)}), 36, 14)
		button.disabled = frame.god.faith < FAITH
		box.add_child(button)


func _title(text: String) -> void:
	box.add_child(HSeparator.new())
	var line := Ui.label(text, 16, true)
	line.modulate = GOLD
	box.add_child(line)
