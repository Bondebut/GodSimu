extends VBoxContainer
## What people believe, and who leads them in it.

signal wished(wish: Dictionary)

const Text := preload("res://text.gd")
const Ui := preload("res://ui.gd")
const Parts := preload("res://parts.gd")

var live := false
var region := 0
var zealous := false
var you := 0
var schools: Array[Ui.Meter] = []
var tension := Ui.Meter.new("ความตึงเครียด", Color("d9695f"), 130)
var main := Parts.Fact.new("คำสอนหลัก")
var leader := Parts.Fact.new("ผู้นำ")
var decree := Ui.button("", func(): wished.emit({"do": "decree", "region": region, "zealous": not zealous}), 40, 14)


func _ready() -> void:
	add_theme_constant_override("separation", 6)
	add_child(Ui.section("ผู้คนเชื่ออะไร"))
	for i in Text.TENETS.size():
		schools.append(Ui.Meter.new(Text.TENETS[i], Text.TENET_COLORS[i], 130))
		add_child(schools[i])
	for part: Control in [Ui.section("ศาสนาของเมือง"), main, leader, tension, decree]:
		add_child(part)


func setup(scene: Dictionary, is_live: bool) -> void:
	you = int(scene.you)
	live = is_live
	region = int(scene.region)


func show_frame(frame: Dictionary) -> void:
	var faith: Dictionary = frame.faith
	for i in schools.size():
		var n: float = faith.followers[i]
		schools[i].visible = n > 0
		schools[i].show_value(n, frame.population, "%d คน" % n)
	tension.show_value(faith.tension, 1000, "%d%%" % (faith.tension / 10))
	main.value.text = Text.TENETS[int(faith.main)]
	leader.visible = faith.has("leader")
	leader.value.text = faith.get("leader", "")
	zealous = faith.zealous
	decree.visible = live and frame.globe.regions[region].ruler == you
	decree.text = "ให้เชื่อได้ตามใจ" if zealous else "ประกาศศาสนาเดียว (คนเข้ารีตเร็วขึ้น แต่ขัดแย้งมากขึ้น)"
