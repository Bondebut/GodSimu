extends PanelContainer
## What there is to strive for: the god's own goals, those the whole world shares, and
## the wonders of which there can be only one each.

signal wished(wish: Dictionary)

const Text := preload("res://text.gd")
const Ui := preload("res://ui.gd")
const PAGES := ["ของฉัน", "ของทั้งโลก", "สิ่งมหัศจรรย์"]
const GOLD := Color("ffd76a")
const WONDERS := 2 # the page

var scene := {}
var live := false
var shown := 0
var tabs: Array[Button] = []
var pages: Array[VBoxContainer] = []
var summary := Ui.label("", 14)
var deeds: Array[Goal] = []
var feats: Array[Goal] = []
var works: Array[Work] = []


## One goal: its name, how far it has come, and a line below.
class Goal extends VBoxContainer:
	var meter := Ui.Meter.new("", GOLD, 210)
	var below := Ui.label("", 13, true)

	func _init(text: String) -> void:
		add_theme_constant_override("separation", 0)
		meter.caption.text = text
		meter.value.custom_minimum_size.x = 90
		below.modulate.a = 0.75
		add_child(meter)
		add_child(below)

	func show_mark(have: float, goal: float, done: bool, more: String) -> void:
		meter.show_value(goal if done else have, goal, "สำเร็จ" if done else "%s/%s" % [Text.number(have), Text.number(goal)])
		meter.modulate = GOLD if done else Color.WHITE
		below.text = more


## One wonder: what it does, where it stands or what is lacking, and the button that
## makes the town on screen dream of it.
class Work extends VBoxContainer:
	var heading := Ui.label("", 15)
	var state := Ui.label("", 13, true)
	var button: Button

	func _init(key: String, inspire: Callable) -> void:
		add_theme_constant_override("separation", 2)
		heading.text = Text.BUILDINGS[key]
		var gift := Ui.label(Text.WONDER_GIFTS[key], 13, true)
		gift.modulate.a = 0.75
		button = Ui.button("", inspire, 40, 14)
		for part: Control in [heading, gift, state, button, HSeparator.new()]:
			add_child(part)


func _ready() -> void:
	custom_minimum_size.x = 420
	var box := Ui.column(8)
	var heading := Ui.row(8)
	var name_ := Ui.label("เป้าหมาย", 18)
	name_.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	heading.add_child(name_)
	heading.add_child(summary)
	box.add_child(heading)
	var row := Ui.row(6)
	for i in PAGES.size():
		var tab := Ui.button(PAGES[i], turn.bind(i), 40, 14)
		tab.toggle_mode = true
		tab.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		tabs.append(tab)
		row.add_child(tab)
		pages.append(Ui.column(8))
	box.add_child(row)
	for page in pages:
		box.add_child(page)
	for key: String in Text.DEEDS:
		deeds.append(Goal.new(Text.DEEDS[key][0]))
		pages[0].add_child(deeds[-1])
	pages[1].add_child(Ui.label("เทพทุกองค์ช่วยกันทำ และได้รางวัลพร้อมกัน องค์ที่ทำมากที่สุดได้ความรู้เป็นสองเท่า", 13, true))
	for key: String in Text.FEATS:
		feats.append(Goal.new(Text.FEATS[key][0]))
		pages[1].add_child(feats[-1])
	add_child(box)
	turn(0)


func turn(page: int) -> void:
	shown = page
	for i in pages.size():
		pages[i].visible = i == page
		tabs[i].set_pressed_no_signal(i == page)


func setup(new_scene: Dictionary, is_live: bool) -> void:
	scene = new_scene
	live = is_live
	if works.is_empty():
		pages[WONDERS].add_child(Ui.label("แต่ละแห่งมีได้แห่งเดียวในโลก ใครสร้างเสร็จก่อนเป็นของเมืองนั้น", 13, true))
		for w: Dictionary in scene.wonders:
			works.append(Work.new(w.key, func(): wished.emit({"do": "inspire", "region": int(scene.region), "wonder": w.key})))
			pages[WONDERS].add_child(works[-1])


func show_frame(frame: Dictionary) -> void:
	var aims: Dictionary = frame.aims
	var done := 0
	var all := 0
	for i in deeds.size():
		var d: Dictionary = aims.deeds[i]
		deeds[i].visible = d.goal > 0 or d.day > 0
		if not deeds[i].visible:
			continue
		all += 1
		if d.day > 0:
			done += 1
			deeds[i].show_mark(d.goal, d.goal, true, "ปีที่ %d" % _year(d.day))
		else:
			deeds[i].show_mark(d.have, d.goal, false, "%s\nรางวัล ศรัทธา %s" % [Text.DEEDS[d.key][1], Text.number(d.faith)])
	summary.text = "สำเร็จ %d จาก %d" % [done, all]
	# What is still to be done comes first.
	var at := 0
	for finished in [false, true]:
		for i in deeds.size():
			if (aims.deeds[i].day > 0) == finished:
				if deeds[i].get_index() != at:
					pages[0].move_child(deeds[i], at)
				at += 1
	for i in feats.size():
		var f: Dictionary = aims.feats[i]
		feats[i].visible = f.goal > 0 or f.day > 0
		var more: String = Text.FEATS[f.key][1]
		if f.day > 0:
			more += " · ปีที่ %d" % _year(f.day)
		if f.led > 0:
			more += " · มากที่สุด: %s" % Text.god(f.led, scene)
		feats[i].show_mark(f.have, f.goal, f.day > 0, more)
	for i in works.size():
		_show_work(i, frame)


func _show_work(i: int, frame: Dictionary) -> void:
	var w: Dictionary = scene.wonders[i]
	var place: Dictionary = frame.aims.wonders[i]
	var row := works[i]
	var now: Dictionary = frame.aims.get("work", {})
	row.button.visible = false
	row.heading.modulate = Color.WHITE
	if place.region >= 0:
		row.heading.modulate = GOLD
		row.state.text = "อยู่ที่ %s สร้างโดย %s ปีที่ %d" % [Text.town(place.region, scene), Text.god(place.god, scene), _year(place.day)]
	elif now.get("building", 0) == w.building:
		row.state.text = "กำลังสร้าง %d%%" % (now.done / 10) if now.tile >= 0 else "ชาวเมืองกำลังสะสมวัสดุ %d%% ความฝันจะอยู่อีก %s" % [now.done / 10, Text.span(now.days)]
	elif not frame.settled:
		row.state.text = "ไม่มีคนอยู่ที่นี่"
	else:
		var lines: PackedStringArray = []
		for lack: String in place.lacks:
			lines.append(_lack(lack, w, frame))
		row.button.visible = live and lines.is_empty() and frame.globe.regions[int(scene.region)].ruler == scene.you
		row.button.text = "ดลใจชาวเมืองให้สร้าง ใช้ศรัทธา %s" % Text.number(w.faith)
		row.button.disabled = frame.god.faith < w.faith or not now.is_empty()
		if not lines.is_empty():
			row.state.text = "ยังขาด: " + ", ".join(lines)
		else:
			var cost: PackedStringArray = []
			for good in w.cost.size():
				if w.cost[good] > 0:
					cost.append("%s %s" % [Text.GOODS[good], Text.number(w.cost[good])])
			row.state.text = "พร้อมสร้าง ใช้ " + ", ".join(cost)


func _lack(kind: String, w: Dictionary, frame: Dictionary) -> String:
	match kind:
		"art": return "วิชา%s" % Text.ARTS[int(w.art)][0]
		"people": return "คน %d คน (ตอนนี้ %d)" % [w.people, frame.population]
		"near": return Text.BUILDINGS[Text.BUILDING_BY_NUMBER[int(w.near)]]
		"woods": return "ป่ารอบเมือง %d%% (ตอนนี้ %d%%)" % [w.woods, frame.forest]
	return "บ่อหิน โรงเลื่อย%s" % (" และโรงหลอม" if w.iron else "")


## Days are kept plus one, so that zero can mean never.
func _year(day: float) -> int:
	return int(day - 1) / int(scene.days_per_year) + 1


## The goals nearest to being reached, easiest first among equals.
static func next(aims: Dictionary, most: int) -> Array:
	var left: Array = aims.deeds.filter(func(d): return d.day == 0 and d.goal > 0)
	var order := {}
	for i in left.size():
		order[left[i].key] = i - 4.0 * left[i].have / left[i].goal
	left.sort_custom(func(a, b): return order[a.key] < order[b.key])
	return left.slice(0, most)
