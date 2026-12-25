extends VBoxContainer
## The town on screen at a glance: its people, how they live, and the land around them.

const Text := preload("res://text.gd")
const Ui := preload("res://ui.gd")
const Parts := preload("res://parts.gd")
const GROUPS := [
	["ผู้คน", {"ruler": "ปกครองโดย", "people": "ประชากร", "families": "ครอบครัว", "soldiers": "ทหาร", "figures": "บุคคลสำคัญ"}],
	["ความเป็นอยู่", {"food": "อาหารพออีก", "coins": "คลังหมู่บ้าน", "building": "กำลังสร้าง", "policy": "นโยบาย"}],
	["อารยธรรม", {"era": "ยุคสมัย", "rule": "ปกครองแบบ", "path": "ตัวตน"}],
	["ธรรมชาติ", {"temperature": "อุณหภูมิ", "forest": "ป่ารอบหมู่บ้าน"}],
]

var scene := {}
var facts := {}
var nature: Array[Ui.Meter] = [] # grass, herds, beasts of prey and what was hunted


func _ready() -> void:
	add_theme_constant_override("separation", 5)
	for group: Array in GROUPS:
		add_child(Ui.section(group[0]))
		for key: String in group[1]:
			facts[key] = Parts.Fact.new(group[1][key])
			add_child(facts[key])
	for part in [["ทุ่งหญ้า", Color("8fcf6a")], ["", Color("d9a566")], ["", Color("d9695f")], ["ล่าได้", Color("9aa4b2")]]:
		nature.append(Ui.Meter.new(part[0], part[1], 100))
		nature[-1].value.custom_minimum_size.x = 170
		add_child(nature[-1])


func setup(new_scene: Dictionary) -> void:
	scene = new_scene


func show_frame(frame: Dictionary) -> void:
	var s: Dictionary = frame.society
	var war: Dictionary = frame.war
	_put("ruler", Text.god(frame.globe.regions[int(scene.region)].ruler, scene))
	_put("people", "%d คน" % frame.population)
	_put("families", "%d ครอบครัว · บ้าน %d หลัง" % [frame.families, frame.houses])
	_put("soldiers", "%d คน%s" % [war.soldiers, " · ออกศึก %d" % war.away if war.away > 0 else ""] if war.soldiers + war.away > 0 else "")
	_put("figures", "\n".join(s.figures.map(func(f): return "%s (%s)" % [f.name, Text.CALLINGS[f.calling][0]])))
	_put("food", "%d วัน" % frame.food_days)
	_put("coins", "%s เหรียญ" % Text.number(frame.treasury))
	_put("building", Text.BUILDINGS[frame.building] if frame.has("building") else "-")
	_put("policy", Text.POLICIES[frame.policy])
	_put("era", Text.ERAS[s.era])
	_put("rule", "%s%s" % [Text.BLOCS[s.rule][1], " (คนไม่พอใจ)" if s.unrest >= 200 else ""])
	_put("path", Text.PATHS[scene.paths[int(frame.path) - 1]] if frame.path > 0 else "")
	_put("temperature", "%d°C" % frame.temperature)
	_put("forest", "%d%%%s" % [frame.forest, " (อนุรักษ์)" if frame.conserve else ""])
	var wild: Dictionary = frame.wild
	var animals := Text.animals(scene.region, scene)
	nature[0].show_value(wild.grass, 1000, "%d%%" % (wild.grass / 10))
	nature[1].caption.text = "ฝูง%s" % animals[0]
	nature[1].show_value(wild.herd, wild.range, "%s ตัว (เลี้ยงไหว %s)" % [Text.number(wild.herd), Text.number(wild.range)])
	nature[2].caption.text = animals[1]
	nature[2].show_value(wild.pack, wild.range * 0.03, "%d ตัว" % wild.pack)
	nature[3].show_value(wild.hunted, wild.herd, "%d ตัวในรอบปี" % wild.hunted)


## What there is nothing to say about is left out.
func _put(key: String, text: String) -> void:
	facts[key].visible = text != ""
	facts[key].value.text = text
