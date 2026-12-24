extends PanelContainer
## Who governs the town and how each group feels about it, what a god can say in the
## matter, and what people have learnt.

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
var figures := Ui.label("", 14, true)
var word := Ui.label("", 14, true)
var backs := Ui.grid(3, [])
var levies := Ui.row(6)
var era := Ui.label("", 15, true)
var arts := Ui.label("", 14, true)
var near := Ui.Meter.new("", Color("7fb2f0"), 170)


func _ready() -> void:
	custom_minimum_size.x = 420
	var box := Ui.column(6)
	box.add_child(Ui.label("บ้านเมือง", 18))
	box.add_child(rule)
	for i in Text.BLOC_BY_NUMBER.size():
		var meter := Ui.Meter.new(Text.BLOCS[Text.BLOC_BY_NUMBER[i]][0], Text.BLOC_COLORS[i], 90)
		meter.value.custom_minimum_size.x = 130
		meter.tooltip_text = Text.BLOCS[Text.BLOC_BY_NUMBER[i]][2]
		blocs.append(meter)
		box.add_child(meter)
	for part in [unrest, joy, figures, HSeparator.new(), word, backs, levies, HSeparator.new(), era, near, arts]:
		box.add_child(part)
	for bloc: String in Text.BLOCS:
		backs.add_child(_button("หนุน" + Text.BLOCS[bloc][0], {"do": "back", "bloc": bloc}))
	backs.add_theme_constant_override("h_separation", 6)
	backs.add_theme_constant_override("v_separation", 6)
	levies.add_child(_button("ขอให้ลดภาษี", {"do": "levy", "levy": -1}))
	levies.add_child(_button("ขอให้เก็บภาษีหนักขึ้น", {"do": "levy", "levy": 1}))
	add_child(box)


func _button(text: String, wish: Dictionary) -> Button:
	var out := Ui.button(text, func(): wished.emit(wish.merged({"region": region})), 40, 14)
	out.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	return out


func setup(scene: Dictionary, is_live: bool) -> void:
	live = is_live
	you = int(scene.you)
	region = int(scene.region)
	backs.visible = live
	levies.visible = live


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
	figures.text = "บุคคลสำคัญ: %s" % (", ".join(s.figures.map(func(f): return "%s (%s)" % [f.name, Text.CALLINGS[f.calling][0]])) if not s.figures.is_empty() else "ยังไม่มี")
	var who := {"you": you, "globe": frame.globe}
	var said: PackedStringArray = []
	if s.has("backed"):
		said.append("%sหนุนหลัง%s อีก %d วัน" % [Text.god(s.backed_by, who), Text.BLOCS[s.backed][0], s.back_days])
	if s.has("levy"):
		said.append("%sขอให้%s อีก %d วัน" % [Text.god(s.levy_by, who), "เก็บภาษีหนักขึ้น" if s.levy > 0 else "ลดภาษี", s.levy_days])
	if live:
		said.append("ใช้ศรัทธา 300 ต่อครั้ง ได้ผลแค่ไหนขึ้นกับอำนาจของคุณ (%d%%)" % (frame.god.authority / 10))
	word.text = "\n".join(said)
	word.visible = not said.is_empty()
	var known: PackedStringArray = []
	for i in s.arts.size():
		if s.arts[i]:
			known.append(Text.ARTS[i][0])
	era.text = "%s · รู้แล้ว %d จาก %d วิชา%s" % [Text.ERAS[s.era], known.size(), Text.ARTS.size(), " · มีบ่อเวทมนตร์" if s.get("spring", false) else ""]
	arts.text = ", ".join(known) if not known.is_empty() else "ผู้คนค้นพบวิชาเองจากงานที่ทำทุกวัน"
	near.visible = s.has("near")
	if near.visible:
		near.caption.text = "ใกล้ค้นพบ: %s" % Text.ARTS[int(s.near) - 1][0]
		near.show_value(s.near_by, 1000, "%d%%" % (s.near_by / 10))


func _mood(n: float) -> String:
	if n >= 250:
		return "พอใจ"
	if n >= -50:
		return "เฉยๆ"
	return "ไม่พอใจ" if n >= -300 else "โกรธ"
