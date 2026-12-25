extends VBoxContainer
## What people have learnt, what they are about to find out, and what they are becoming.

const Text := preload("res://text.gd")
const Ui := preload("res://ui.gd")
const Parts := preload("res://parts.gd")

var paths: Array = []
var era := Parts.Fact.new("ยุคสมัย")
var known := Parts.Fact.new("วิชาที่รู้แล้ว")
var near := Ui.Meter.new("", Color("7fb2f0"), 170)
var arts := Ui.label("", 14, true)
var way := Ui.label("", 14, true)
var leanings: Array[Ui.Meter] = []


func _ready() -> void:
	add_theme_constant_override("separation", 6)
	for part: Control in [Ui.section("วิชาความรู้"), era, known, near, arts, Ui.section("วิวัฒนาการ"), way]:
		add_child(part)
	for i in 3:
		leanings.append(Ui.Meter.new("", Color("7fb2f0"), 130))
		add_child(leanings[i])


func setup(scene: Dictionary) -> void:
	paths = scene.paths
	for i in leanings.size():
		leanings[i].caption.text = Text.PATHS[paths[i]]


func show_frame(frame: Dictionary) -> void:
	var s: Dictionary = frame.society
	var names: PackedStringArray = []
	for i in s.arts.size():
		if s.arts[i]:
			names.append(Text.ARTS[i][0])
	era.value.text = Text.ERAS[s.era] + (" · มีบ่อเวทมนตร์" if s.get("spring", false) else "")
	known.value.text = "%d จาก %d" % [names.size(), Text.ARTS.size()]
	arts.text = ", ".join(names) if not names.is_empty() else "ผู้คนค้นพบวิชาเองจากงานที่ทำทุกวัน"
	near.visible = s.has("near")
	if near.visible:
		near.caption.text = "ใกล้ค้นพบ: %s" % Text.ARTS[int(s.near) - 1][0]
		near.show_value(s.near_by, 1000, "%d%%" % (s.near_by / 10))
	if frame.path > 0:
		way.text = "อารยธรรมนี้เป็น%s" % Text.PATHS[paths[int(frame.path) - 1]]
	else:
		way.text = "ยังไม่ชัดเจน เส้นทางที่เกิน 60% และนำอยู่ 5 ปีจะเป็นตัวตนของอารยธรรม"
	for i in leanings.size():
		leanings[i].show_value(frame.leanings[i], 1000, "%d%%" % (frame.leanings[i] / 10))
