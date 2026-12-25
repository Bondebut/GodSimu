extends PanelContainer
## What people remember: the history of the town on screen and of the whole world, the
## people of note, and the towns that are gone.

const Text := preload("res://text.gd")
const Ui := preload("res://ui.gd")
const PAGES := ["เมืองนี้", "ทั้งโลก", "บุคคลสำคัญ", "ซากเมือง"]
const PEOPLE := 2 # pages
const RUINS := 3
const GOLD := Color("ffd76a")
const ROSE := Color("f0968c")
const GREEN := Color("9ed6a0")
const STONE := Color("cdbf98")
const STEP := 40 # lines shown at once
const KEPT := 400 # lines in memory
## What stands out in a list, and in which colour.
const COLORS := {
	"SETTLEMENT_FOUNDED": GOLD, "TIER_CHANGED": GOLD, "ERA_BEGAN": GOLD, "CIVILIZATION_EVOLVED": GOLD,
	"FEAT": GOLD, "WONDER_DONE": GOLD, "GOD_ARRIVED": GOLD, "RUINS_FOUND": STONE,
	"TOWN_FELL": ROSE, "WONDER_FELL": ROSE, "WAR": ROSE, "UPRISING": ROSE, "REBELLION": ROSE, "PLAGUE_ENDED": ROSE, "FOOD_SHORTAGE": ROSE,
	"TOWN_TAKEN": ROSE, "SIEGE_BEGAN": ROSE, "BATTLE": ROSE, "ARMY_LOST": ROSE, "TOWN_FREED": GREEN, "SIEGE_LIFTED": GREEN,
	"FLOOD": ROSE, "STORM": ROSE, "QUAKE": ROSE, "WILDFIRE": ROSE, "WOLVES": ROSE, "STRIFE": ROSE, "PLOT": ROSE, "RIOT": ROSE,
	"FIGURE_ROSE": GREEN, "FIGURE_DIED": GREEN, "FIGURE_LEFT": GREEN, "FIGURE_CAME": GREEN,
}

var scene := {}
var town: Array = [] # lines, oldest first
var all: Array = []
var ruins: Array = []
var figures: Array = [] # who is alive, as last shown
var shown := 0
var many := STEP
var stale := true
var tabs: Array[Button] = []
var heading := Ui.label("", 14)
var list := Ui.column(0)


## A line of a history: the year, a bead on the thread of time, and what happened.
class Line extends HBoxContainer:
	func _init(year: String, text: String, color: Color) -> void:
		add_theme_constant_override("separation", 6)
		var when := Ui.label(year, 13)
		when.custom_minimum_size.x = 58
		when.horizontal_alignment = HORIZONTAL_ALIGNMENT_RIGHT
		when.size_flags_vertical = Control.SIZE_SHRINK_BEGIN
		when.modulate.a = 0.7
		var what := Ui.label(text, 14, true)
		what.modulate = color
		what.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		for part: Control in [when, Bead.new(color), what]:
			add_child(part)


class Bead extends Control:
	var color: Color

	func _init(of: Color) -> void:
		color = of
		custom_minimum_size.x = 14

	func _draw() -> void:
		draw_line(Vector2(7, 0), Vector2(7, size.y), Color(1, 1, 1, 0.25), 2)
		draw_circle(Vector2(7, 11), 4, color)


func _ready() -> void:
	custom_minimum_size.x = 420
	var box := Ui.column(8)
	var top := Ui.row(8)
	var name_ := Ui.label("ประวัติศาสตร์", 18)
	name_.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	top.add_child(name_)
	top.add_child(heading)
	box.add_child(top)
	var row := Ui.row(6)
	for i in PAGES.size():
		var tab := Ui.button(PAGES[i], turn.bind(i), 40, 14)
		tab.toggle_mode = true
		tab.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		tab.set_pressed_no_signal(i == 0)
		tabs.append(tab)
		row.add_child(tab)
	box.add_child(row)
	box.add_child(list)
	add_child(box)


func turn(page: int) -> void:
	shown = page
	many = STEP
	for i in tabs.size():
		tabs[i].set_pressed_no_signal(i == page)
	_write()


func setup(new_scene: Dictionary) -> void:
	scene = new_scene
	forget()


## Starts over, for another town or for a recording that goes back in time.
func forget() -> void:
	town = []
	all = []
	ruins = []
	figures = []
	stale = true


## Takes in what a frame has to tell. Each line comes only once.
func read(frame: Dictionary) -> void:
	for line: Dictionary in frame.get("annals", []):
		_add(town, line, int(scene.region))
	for line: Dictionary in frame.get("chronicle", []):
		_add(all, line, int(line.get("r", 0)) - 1)
	if frame.has("ruins"):
		ruins = frame.ruins
		stale = true


func _add(to: Array, line: Dictionary, region: int) -> void:
	line.region = region
	to.append(line)
	if to.size() > KEPT:
		to.remove_at(1) # the founding stays
	stale = true


func show_frame(frame: Dictionary) -> void:
	if frame.society.figures != figures:
		figures = frame.society.figures
		stale = true
	if stale:
		_write()


func _write() -> void:
	stale = false
	for old in list.get_children():
		list.remove_child(old)
		old.queue_free()
	heading.text = ""
	match shown:
		PEOPLE: _write_people()
		RUINS: _write_ruins()
		_: _write_lines(all if shown == 1 else town, shown == 1)


## The latest comes first, and more of the past at the touch of a button.
func _write_lines(lines: Array, of_world: bool) -> void:
	heading.text = Text.town(scene.region, scene) if not of_world else "%d เรื่อง" % lines.size()
	if lines.is_empty():
		_say("ยังไม่มีใครเคยอยู่ที่นี่ จึงยังไม่มีเรื่องให้จดจำ" if not of_world else "โลกนี้เพิ่งเริ่มต้น ยังไม่มีเรื่องให้จดจำ")
		return
	var names := {} # of the towns that stood in a region before the one that is there now
	for i in range(lines.size() - 1, maxi(lines.size() - many, 0) - 1, -1):
		var line: Dictionary = lines[i]
		if line.k == "TOWN_FELL":
			names[line.region] = line.n
		var text := Text.history(line, scene, of_world)
		if of_world and line.region >= 0 and line.k != "TOWN_FELL":
			text = "%s: %s" % [names.get(line.region, Text.town(line.region, scene)), text]
		list.add_child(Line.new("ปีที่ %d" % _year(line.d), text, COLORS.get(line.k, Color.WHITE)))
	if lines.size() > many:
		var more := Ui.button("ย้อนไปอีก", func(): many += STEP; _write(), 40, 14)
		list.add_child(more)


func _write_people() -> void:
	_title("ยังมีชีวิตอยู่")
	for f: Dictionary in figures:
		var calling: Array = Text.CALLINGS[f.calling]
		_card("%s · %s" % [f.name, calling[0]], "%s อายุ %d ปี · %s\n%s" % [
			Text.JOBS[f.job] if f.job != "none" else "ผู้สูงอายุ", f.age, "เป็นที่รู้จักมา %d ปี" % f.years if f.years > 0 else "เพิ่งเป็นที่รู้จัก", calling[1]], GOLD)
	if figures.is_empty():
		_say("ตอนนี้ไม่มีใครโดดเด่น บุคคลสำคัญเกิดขึ้นเองจากสิ่งที่เมืองเจอ เช่น งานช่างที่คึกคัก ภัยพิบัติ หรือความโกรธ")
	var gone := _legends()
	if gone.is_empty():
		return
	_title("ตำนานของเมือง")
	for one: Dictionary in gone:
		_card("%s · %s" % [one.name, Text.calling(one.calling)], one.fate, GREEN)


## Everybody the town has known who is not there any more, the latest first.
func _legends() -> Array:
	var out: Array = []
	var known := {} # when each became known, by name
	for line: Dictionary in town:
		match line.k:
			"FIGURE_ROSE", "FIGURE_CAME":
				known[line.n] = line
			"FIGURE_DIED", "FIGURE_LEFT", "REBEL_RESTED", "GOVERNMENT_CHANGED":
				if not known.has(line.get("n", "")):
					continue
				var fate := "เสียชีวิตในวัย %d ปี" % line.p.age if line.k == "FIGURE_DIED" else "ย้ายไปอยู่ที่อื่น" if line.k == "FIGURE_LEFT" else "เลิกราไปเองเมื่อผู้คนพอใจ" if line.k == "REBEL_RESTED" else "ยึดอำนาจได้สำเร็จ"
				out.push_front({"name": line.n, "calling": known[line.n].p.calling, "fate": "ปีที่ %d ถึง %d · %s" % [_year(known[line.n].d), _year(line.d), fate]})
				known.erase(line.n)
	return out


func _write_ruins() -> void:
	var unknown := 0
	for r: Dictionary in ruins:
		if not r.known:
			unknown += 1
	heading.text = "%d แห่ง" % ruins.size()
	if unknown > 0:
		_say("ยังมีซากโบราณอีก %d แห่งที่ไม่มีใครเข้าไปสำรวจ คนจากเมืองใกล้ๆ จะพบเองเมื่อถึงเวลา และนักสำรวจพบได้เร็วกว่าคนอื่น" % unknown)
	# What was found or lost last comes first.
	var known := ruins.filter(func(r): return r.known)
	known.sort_custom(func(a, b): return _latest(a) > _latest(b))
	for r: Dictionary in known:
		var lines: PackedStringArray = []
		var today := int(scene.get("day", 0))
		if r.ancient:
			lines.append("เมืองโบราณของ%s ร้างมา %s ปี ไม่มีใครรู้ว่าเพราะอะไร" % [Text.RACES[r.race], Text.number((today - r.fell) / scene.days_per_year)])
		else:
			lines.append("เมืองของ%s ปีที่ %d ถึง %d %s" % [Text.RACES[r.race], _year(r.get("founded", 0)), _year(r.fell), Text.ENDS[r.end]])
		var near: String = scene.globe.regions[int(r.region)].get("name", "")
		lines.append("%s · อยู่%s" % ["เคยมีคนถึง %s คน" % Text.number(r.people) if r.has("people") else Text.ERAS[r.era], "ใกล้ %s" % near if near not in ["", r.name] else "ที่แดน %d" % (r.region + 1)])
		if r.has("found"):
			lines.append("คนจาก %s เข้าไปสำรวจในปีที่ %d" % [Text.town(r.by, scene), _year(r.found - 1)])
		var arts: PackedStringArray = []
		for a in r.get("arts", []):
			arts.append(Text.ARTS[int(a)][0])
		if not arts.is_empty():
			lines.append("เคยรู้: %s" % ", ".join(arts))
		_card(r.name, "\n".join(lines), GOLD if r.ancient else ROSE)
	if ruins.is_empty():
		_say("ยังไม่มีเมืองไหนล่มสลาย")


func _latest(r: Dictionary) -> float:
	return maxf(r.get("found", 0), r.fell)


func _title(text: String) -> void:
	var line := Ui.label(text, 15)
	line.modulate = Color(1, 1, 1, 0.75)
	line.custom_minimum_size.y = 30
	line.vertical_alignment = VERTICAL_ALIGNMENT_BOTTOM
	list.add_child(line)


func _say(text: String) -> void:
	list.add_child(Ui.label(text, 14, true))


func _card(name_: String, more: String, color: Color) -> void:
	var box := Ui.column(0)
	var first := Ui.label(name_, 15, true)
	first.modulate = color
	var rest := Ui.label(more, 13, true)
	rest.modulate.a = 0.85
	box.add_child(first)
	box.add_child(rest)
	box.add_child(HSeparator.new())
	list.add_child(box)


func _year(day: float) -> int:
	return int(day) / int(scene.days_per_year) + 1
