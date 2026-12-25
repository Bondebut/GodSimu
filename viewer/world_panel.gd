extends HBoxContainer
## The map of the world, with what is known about the region picked on it.

signal wished(wish: Dictionary)
signal closed

const Text := preload("res://text.gd")
const Ui := preload("res://ui.gd")
const WorldMap := preload("res://world_map.gd")

var scene := {}
var live := false
var globe := {}

var map := WorldMap.new()
var title := Ui.label("", 21)
var facts := Ui.label("", 15, true)
var sways := Ui.column(4)
var meters: Array[Ui.Meter] = []
var sways_heading := Ui.section("อิทธิพลของเทพ")
var trade_heading := Ui.section("ค้าขายในรอบปี")
var trade := Ui.label("", 14, true)
var look := Ui.button("ไปดูที่นี่", func(): wished.emit({"do": "look", "region": map.chosen}); closed.emit(), 48, 17, "Primary")


func _ready() -> void:
	size_flags_vertical = Control.SIZE_EXPAND_FILL
	add_theme_constant_override("separation", 18)
	map.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	map.size_flags_vertical = Control.SIZE_EXPAND_FILL
	map.picked.connect(func(_region: int): refresh())
	add_child(map)
	var side := Ui.column(10)
	side.custom_minimum_size.x = 350
	side.add_child(title)
	var scroll := ScrollContainer.new()
	scroll.horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
	scroll.size_flags_vertical = Control.SIZE_EXPAND_FILL
	var news := Ui.column(6)
	news.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	var beside := MarginContainer.new() # keeps it away from the bar
	beside.add_theme_constant_override("margin_right", 10)
	beside.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	beside.add_child(news)
	scroll.add_child(beside)
	side.add_child(scroll)
	var signs := Ui.label("สีพื้น: ผู้ปกครอง · ลายเฉียง: ผู้ที่คนเชื่อฟังจริง\nเส้นประ: กองคาราวาน · จุดแดง: กำลังขาดอาหาร · ดาว: มีสิ่งมหัศจรรย์\nเสาหัก: ซากเมือง (สีจาง: ยังไม่มีใครสำรวจ)\nธง: กองทัพ · วงแดง: เมืองที่ถูกล้อม", 13, true)
	signs.modulate = Ui.FAINT
	for part: Control in [facts, sways_heading, sways, trade_heading, trade, Ui.section("สัญลักษณ์บนแผนที่"), signs]:
		news.add_child(part)
	side.add_child(look)
	add_child(side)


func setup(new_scene: Dictionary, is_live: bool) -> void:
	scene = new_scene
	live = is_live
	map.setup(scene)


## Wonders are lists of names by region.
func show_wonders(standing: Dictionary) -> void:
	map.wonders = standing


func show_ruins(ruins: Array) -> void:
	map.ruins = ruins


func show_globe(new_globe: Dictionary) -> void:
	globe = new_globe
	map.show_globe(globe)
	if visible:
		refresh()


func refresh() -> void:
	var r: Dictionary = globe.regions[map.chosen]
	look.visible = live
	look.disabled = map.chosen == int(scene.region)
	title.text = Text.town(map.chosen, scene)
	var lines: PackedStringArray = []
	var settled: bool = r.population > 0
	var zone := Text.zone(map.chosen, scene)
	lines.append("%s (%s)" % [Text.ZONES[zone], Text.ZONE_HINTS[zone]])
	if settled:
		lines.append("%s%s · %d คน" % [Text.TIERS[r.tier], Text.RACES[r.race], r.population])
		lines.append("ปกครองโดย %s" % Text.god(r.ruler, scene))
		if r.holder != r.ruler and r.holder > 0:
			lines.append("แต่ผู้คนเชื่อฟัง %s มากกว่า" % Text.god(r.holder, scene))
		if r.slipping > 0:
			lines.append("กำลังหลุดมือ เดือนที่ %d จาก 24" % r.slipping)
		if r.has("siege"):
			var q: Dictionary = r.siege
			lines.append("ถูกทหาร%s %d คน%s %d วันแล้ว%s" % [Text.whose(q.by, scene), q.men, "ยึดไว้" if q.held else "ล้อม", q.days, "" if q.held else " แนวป้องกันเสียไป %d%%" % (q.worn / 10)])
		lines.append("อาหารพออีก %d วัน%s" % [r.food_days, " (ขาดแคลน)" if r.hungry else ""])
		if map.wonders.has(map.chosen):
			lines.append("สิ่งมหัศจรรย์: %s" % ", ".join(map.wonders[map.chosen]))
		if r.drought:
			lines.append("กำลังแล้ง")
		if r.sick:
			lines.append("มีโรคระบาด")
		lines.append("%s · %s" % [Text.ERAS[r.era], Text.BLOCS[r.rule][1]])
		if r.unrest >= 200:
			lines.append("ผู้คนไม่พอใจ %d%%" % (r.unrest / 10))
		if r.prayers > 0:
			lines.append("มีคำอธิษฐานรอคำตอบ %d เรื่อง" % r.prayers)
		for omen in r.get("omens", []):
			lines.append("คำทำนาย: %s ในอีก %d วัน" % [Text.OMENS[int(omen.kind)], omen.day])
	elif r.free:
		lines.append("ดินแดนว่าง ตั้งเมืองได้")
	elif r.get("name", "") != "":
		lines.append("เมืองร้าง ต้องรอให้ผืนดินฟื้นก่อน")
	else:
		lines.append("ไม่มีที่ราบใกล้น้ำพอจะตั้งเมือง")
	for ruin: Dictionary in map.ruins:
		if ruin.region == map.chosen:
			lines.append("ซาก %s เมืองของ%s ร้างมา %s ปี" % [ruin.name, Text.RACES[ruin.race], Text.number((scene.day - ruin.fell) / scene.days_per_year)] if ruin.known else "มีซากโบราณที่ยังไม่มีใครสำรวจ")
	facts.text = "\n".join(lines)
	_show_sways(r.flocks if settled else [])
	sways_heading.visible = settled
	trade_heading.visible = settled
	trade.visible = settled
	if not r.market:
		trade.text = "ยังไม่มีตลาด จึงค้าขายกับเมืองอื่นไม่ได้"
		return
	trade.text = "ส่งออก: %s\nนำเข้า: %s\nเดือนล่าสุด รับ %d จ่าย %d เหรียญ" % [_goods(r.sent), _goods(r.got), r.earned, r.spent]


func _goods(amounts: Array) -> String:
	var out: PackedStringArray = []
	for i in amounts.size():
		if amounts[i] > 0:
			out.append("%s %s" % [Text.GOODS[i], Text.number(amounts[i])])
	return ", ".join(out) if not out.is_empty() else "-"


## One bar of influence for each god, with how far each would be obeyed.
func _show_sways(flocks: Array) -> void:
	while meters.size() < flocks.size():
		var meter := Ui.Meter.new("", Color.WHITE, 90)
		meter.value.custom_minimum_size.x = 150
		meters.append(meter)
		sways.add_child(meter)
	for i in meters.size():
		meters[i].visible = i < flocks.size()
		if i < flocks.size():
			var f: Dictionary = flocks[i]
			meters[i].caption.text = Text.god(f.god, scene)
			meters[i].tint(Text.god_color(f.god))
			meters[i].show_value(f.influence, 1000, "อิทธิพล %d%% คุม %d%%" % [f.influence / 10, f.control / 10])
