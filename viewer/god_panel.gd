extends PanelContainer
## The god's own panel: what it has, what people ask of it, and what it can do.

signal wished(wish: Dictionary)
signal aiming(power: String, radius: float)

const Text := preload("res://text.gd")
const Ui := preload("res://ui.gd")
const Portrait := preload("res://portrait.gd")

var gifts: Array = []
var god := {}
var live := false
var region := 0
var chosen := -1

var portrait := Portrait.new()
var title := Ui.label("", 18)
var epithet := Ui.label("", 14)
var power := Ui.Meter.new("พลังเทพ", Color("f0c04f"))
var tired := Ui.Meter.new("ความเหนื่อยล้า", Color("d9695f"))
var faith := Ui.label("", 15)
var traits := Ui.grid(4, [])
var prayers := Ui.label("", 15, true)
var buttons: Array[Button] = []
var grid := GridContainer.new()
var about := Ui.label("", 14, true)
var use := Ui.button("", _use, 40, 16)
var offers := Ui.row()
var lasting := Ui.label("", 14, true)


func _ready() -> void:
	custom_minimum_size.x = 420
	var box := Ui.column(6)
	var top := Ui.row(12)
	portrait.custom_minimum_size = Vector2(72, 92)
	portrait.close_up()
	var names := Ui.column(2)
	names.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	for part in [title, epithet, faith]:
		names.add_child(part)
	top.add_child(portrait)
	top.add_child(names)
	for text in ["อิทธิพล", "ความรู้", "อำนาจ", "ชื่อเสียง"]:
		Ui.cells(traits, [text, ""])
	prayers.modulate = Color("ffe08a")
	grid.columns = 4
	grid.add_theme_constant_override("h_separation", 6)
	grid.add_theme_constant_override("v_separation", 6)
	for i in Text.POWER_BY_NUMBER.size():
		var button := Ui.button("", _choose.bind(i), 46, 14)
		button.toggle_mode = true
		button.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		buttons.append(button)
		grid.add_child(button)
	offers.add_child(Ui.button("แปลงศรัทธาเป็นพลัง 50", _offer.bind(50), 40, 14))
	offers.add_child(Ui.button("แปลงจนเต็ม", _offer.bind(0), 40, 14))
	for part in [top, power, tired, traits, lasting, prayers, offers, grid, about, use]:
		box.add_child(part)
	add_child(box)


func setup(scene: Dictionary, is_live: bool) -> void:
	gifts = scene.gifts
	live = is_live
	region = int(scene.region)
	chosen = -1
	portrait.show_avatar(scene.avatar)
	title.text = scene.avatar.name
	epithet.text = scene.avatar.epithet
	epithet.visible = epithet.text != ""
	offers.visible = live
	for button in buttons:
		button.button_pressed = false


func show_god(new_god: Dictionary) -> void:
	god = new_god
	power.show_value(god.power, god.power_max, "%d/%d" % [god.power, god.power_max])
	tired.show_value(god.exhaustion, 1000, "%d%%" % (god.exhaustion / 10))
	faith.text = "ศรัทธา %s (+%s ต่อวัน)" % [Text.number(god.faith), Text.number(god.faith_day)]
	var values := ["%d%%" % (god.influence / 10), Text.number(god.knowledge), "%d%%" % (god.authority / 10), "%+d" % (god.reputation / 10)]
	for i in values.size():
		(traits.get_child(i * 2 + 1) as Label).text = values[i]
	var pleas: PackedStringArray = []
	for plea: String in god.get("prayers", {}):
		pleas.append("%s (รออีก %d วัน)" % [Text.PLEAS[plea], god.prayers[plea]])
	prayers.text = "ชาวบ้านอธิษฐาน: " + ", ".join(pleas)
	prayers.visible = not pleas.is_empty()
	var active: PackedStringArray = []
	for key: String in god.get("lasting", {}):
		active.append("%s อีก %d วัน" % [Text.POWERS[key][0], god.lasting[key]])
	lasting.text = "กำลังแสดงผล: " + ", ".join(active)
	lasting.visible = not active.is_empty()
	for i in buttons.size():
		var key: String = gifts[i].key
		buttons[i].text = "%s\n%s" % [Text.POWERS[key][0], ("พลัง %d" % god.prices[i]) if god.known[i] else "ยังไม่ได้เรียน"]
		buttons[i].modulate = Color.WHITE if god.known[i] and god.power >= god.prices[i] else Color(1, 1, 1, 0.65)
	_explain()


func _choose(i: int) -> void:
	chosen = i if buttons[i].button_pressed else -1
	for n in buttons.size():
		buttons[n].set_pressed_no_signal(n == chosen)
	aiming.emit("", 0)
	_explain()


## Says what the chosen power does and offers the one thing to do next.
func _explain() -> void:
	about.visible = chosen >= 0
	use.visible = chosen >= 0 and live
	if chosen < 0:
		return
	var gift: Dictionary = gifts[chosen]
	about.text = "%s: %s" % [Text.RANKS[gift.rank], Text.POWERS[gift.key][1]]
	if not god.known[chosen]:
		use.text = "เรียนรู้ ใช้ศรัทธา %s" % Text.number(gift.faith)
		if gift.knowledge > 0:
			use.text += " ต้องมีความรู้ %d" % gift.knowledge
		use.disabled = god.faith < gift.faith or god.knowledge < gift.knowledge
	else:
		use.text = "เลือกพื้นที่บนแผนที่" if gift.aimed else "ใช้พลังนี้"
		use.disabled = god.power < god.prices[chosen] or god.exhaustion >= 1000


func _use() -> void:
	var gift: Dictionary = gifts[chosen]
	if not god.known[chosen]:
		wished.emit({"do": "unlock", "power": gift.key})
	elif gift.aimed:
		aiming.emit(gift.key, gift.radius)
	else:
		wished.emit({"do": "cast", "region": region, "power": gift.key})


## Twenty faith make one power. Zero asks for as much as there is room for.
func _offer(amount: int) -> void:
	var room := int(god.power_max - god.power) + 1
	var faith_given := mini((amount if amount > 0 else room) * 20, int(god.faith))
	wished.emit({"do": "offer", "faith": faith_given})
