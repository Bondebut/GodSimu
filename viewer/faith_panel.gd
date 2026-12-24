extends PanelContainer
## What people believe, how the god guides them, and what they are becoming.

signal wished(wish: Dictionary)

const Text := preload("res://text.gd")
const Ui := preload("res://ui.gd")

var paths: Array = []
var live := false
var region := 0
var zealous := false
var you := 0
var schools: Array[Ui.Meter] = []
var tension := Ui.Meter.new("ความตึงเครียด", Color("d9695f"), 130)
var leader := Ui.label("", 14, true)
var decree := Ui.button("", func(): wished.emit({"do": "decree", "region": region, "zealous": not zealous}), 40, 14)
var counsel := Ui.label("", 14, true)
var counsels := Ui.grid(3, [])
var way := Ui.label("", 15, true)
var leanings: Array[Ui.Meter] = []


func _ready() -> void:
	custom_minimum_size.x = 420
	var box := Ui.column(6)
	box.add_child(Ui.label("ศาสนา", 18))
	for i in Text.TENETS.size():
		schools.append(Ui.Meter.new(Text.TENETS[i], Text.TENET_COLORS[i], 130))
		box.add_child(schools[i])
	for part in [tension, leader, decree, HSeparator.new(), Ui.label("ชี้นำสภา", 18), counsel, counsels, HSeparator.new(), Ui.label("วิวัฒนาการ", 18), way]:
		box.add_child(part)
	counsels.add_theme_constant_override("h_separation", 6)
	counsels.add_theme_constant_override("v_separation", 6)
	for policy: String in Text.POLICIES:
		var button := Ui.button(Text.POLICIES[policy], func(): wished.emit({"do": "counsel", "region": region, "policy": policy}), 40, 14)
		button.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		counsels.add_child(button)
	for i in 3:
		leanings.append(Ui.Meter.new("", Color("7fb2f0"), 130))
		box.add_child(leanings[i])
	add_child(box)


func setup(scene: Dictionary, is_live: bool) -> void:
	paths = scene.paths
	you = int(scene.you)
	live = is_live
	region = int(scene.region)
	counsels.visible = live
	for i in leanings.size():
		leanings[i].caption.text = Text.PATHS[paths[i]]


func show_frame(frame: Dictionary) -> void:
	var faith: Dictionary = frame.faith
	for i in schools.size():
		var n: float = faith.followers[i]
		schools[i].visible = n > 0
		schools[i].show_value(n, frame.population, "%d คน" % n)
	tension.show_value(faith.tension, 1000, "%d%%" % (faith.tension / 10))
	leader.text = "คำสอนหลัก: %s%s" % [Text.TENETS[int(faith.main)], ("\nผู้นำ: " + faith.leader) if faith.has("leader") else ""]
	zealous = faith.zealous
	decree.visible = live and frame.globe.regions[region].ruler == you
	decree.text = "ให้เชื่อได้ตามใจ" if zealous else "ประกาศศาสนาเดียว (คนเข้ารีตเร็วขึ้น แต่ขัดแย้งมากขึ้น)"
	var god: Dictionary = frame.god
	if god.has("counsel"):
		counsel.text = "%sกำลังชี้นำให้%s อีก %d วัน" % [Text.god(god.get("counsel_by", 0), {"you": you, "globe": frame.globe}), Text.POLICIES[god.counsel], god.counsel_days]
	else:
		counsel.text = "ใช้ศรัทธา 300 สภาจะฟังแค่ไหนขึ้นกับอำนาจของคุณ (%d%%)" % (god.authority / 10)
	if frame.path > 0:
		way.text = "อารยธรรมนี้เป็น%s" % Text.PATHS[paths[int(frame.path) - 1]]
	else:
		way.text = "ยังไม่ชัดเจน เส้นทางที่เกิน 60% และนำอยู่ 5 ปีจะเป็นตัวตนของอารยธรรม"
	for i in leanings.size():
		leanings[i].show_value(frame.leanings[i], 1000, "%d%%" % (frame.leanings[i] / 10))
