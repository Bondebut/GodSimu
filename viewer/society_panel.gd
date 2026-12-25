extends VBoxContainer
## Who governs the town and how each group feels about it, and what a god can say in
## the matter.

signal wished(wish: Dictionary)

const Text := preload("res://text.gd")
const Ui := preload("res://ui.gd")

var live := false
var region := 0
var you := 0
var rule := Ui.label("", 15, true)
var blocs: Array[Ui.Meter] = []
var unrest := Ui.Meter.new("ความไม่พอใจ", Color("d9695f"), 90)
var joy := Ui.Meter.new("ความสุขสบาย", Color("ffd76a"), 90)
var cost := Ui.label("", 13, true)
var guidance := Ui.column(6)
var counsel := Ui.label("", 14, true)
var backed := Ui.label("", 14, true)
var levied := Ui.label("", 14, true)
var counsels: GridContainer
var backs: GridContainer
var levies := Ui.row(6)


func _ready() -> void:
	add_theme_constant_override("separation", 6)
	for part: Control in [Ui.section("ใครปกครอง"), rule, unrest, joy, Ui.section("กลุ่มในเมือง")]:
		add_child(part)
	for i in Text.BLOC_BY_NUMBER.size():
		var meter := Ui.Meter.new(Text.BLOCS[Text.BLOC_BY_NUMBER[i]][0], Text.BLOC_COLORS[i], 90)
		meter.value.custom_minimum_size.x = 130
		meter.tooltip_text = Text.BLOCS[Text.BLOC_BY_NUMBER[i]][2]
		blocs.append(meter)
		add_child(meter)
	counsels = _buttons(Text.POLICIES.keys().map(func(policy): return _button(Text.POLICIES[policy], {"do": "counsel", "policy": policy})))
	backs = _buttons(Text.BLOCS.keys().map(func(bloc): return _button("หนุน" + Text.BLOCS[bloc][0], {"do": "back", "bloc": bloc})))
	levies.add_child(_button("ขอให้ลดภาษี", {"do": "levy", "levy": -1}))
	levies.add_child(_button("ขอให้เก็บภาษีหนักขึ้น", {"do": "levy", "levy": 1}))
	cost.modulate = Ui.FAINT
	guidance.add_child(cost)
	for part: Array in [["ชี้นำสภา: ควรเน้นเรื่องใด", counsel, counsels], ["หนุนหลังกลุ่ม", backed, backs], ["ภาษี", levied, levies]]:
		guidance.add_child(Ui.section(part[0]))
		part[1].modulate = Ui.GREEN
		guidance.add_child(part[1])
		guidance.add_child(part[2])
	add_child(guidance)


func _buttons(all: Array) -> GridContainer:
	var out := GridContainer.new()
	out.columns = 3
	out.add_theme_constant_override("h_separation", 6)
	out.add_theme_constant_override("v_separation", 6)
	for button: Button in all:
		out.add_child(button)
	return out


func _button(text: String, wish: Dictionary) -> Button:
	var out := Ui.button(text, func(): wished.emit(wish.merged({"region": region})), 40, 14)
	out.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	return out


func setup(scene: Dictionary, is_live: bool) -> void:
	live = is_live
	you = int(scene.you)
	region = int(scene.region)
	for part: Control in [cost, counsels, backs, levies]:
		part.visible = live


func show_frame(frame: Dictionary) -> void:
	var s: Dictionary = frame.society
	var number := Text.BLOC_BY_NUMBER.find(s.rule)
	rule.text = "%s มา %d ปี · ภาษีการค้า %d%%" % [Text.BLOCS[s.rule][1], s.years, s.tax / 10]
	if s.has("leader"):
		rule.text += "\n%s: %s" % [Text.LEADERS[number], s.leader]
	if s.has("rising"):
		rule.text += "\n%sมีเสียงมากกว่าผู้ปกครอง และอาจขึ้นแทน" % Text.BLOCS[s.rising][0]
	if s.has("strike"):
		rule.text += "\nช่างหยุดงานอีก %d วัน" % s.strike
	if s.has("boycott"):
		rule.text += "\nพ่อค้าปิดร้านอีก %d วัน" % s.boycott
	for i in blocs.size():
		blocs[i].show_value(s.share[i], 500, "%d%% · %s" % [s.share[i] / 10, _mood(s.mood[i])] if s.share[i] > 0 else "ยังไม่มี")
	unrest.show_value(s.unrest, 1000, "%d%%" % (s.unrest / 10))
	joy.show_value(s.joy, 1000, "%d%%" % (s.joy / 10))
	var who := {"you": you, "globe": frame.globe}
	var god: Dictionary = frame.god
	cost.text = "ใช้ศรัทธา 300 ต่อครั้ง ได้ผลแค่ไหนขึ้นกับอำนาจของคุณ (%d%%)" % (god.authority / 10)
	counsel.visible = god.has("counsel")
	if counsel.visible:
		counsel.text = "%sกำลังชี้นำให้%s อีก %d วัน" % [Text.god(god.get("counsel_by", 0), who), Text.POLICIES[god.counsel], god.counsel_days]
	backed.visible = s.has("backed")
	if backed.visible:
		backed.text = "%sหนุนหลัง%s อีก %d วัน" % [Text.god(s.backed_by, who), Text.BLOCS[s.backed][0], s.back_days]
	levied.visible = s.has("levy")
	if levied.visible:
		levied.text = "%sขอให้%s อีก %d วัน" % [Text.god(s.levy_by, who), "เก็บภาษีหนักขึ้น" if s.levy > 0 else "ลดภาษี", s.levy_days]
	guidance.visible = live or counsel.visible or backed.visible or levied.visible


func _mood(n: float) -> String:
	if n >= 250:
		return "พอใจ"
	if n >= -50:
		return "เฉยๆ"
	return "ไม่พอใจ" if n >= -300 else "โกรธ"
