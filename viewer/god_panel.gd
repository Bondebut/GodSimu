extends VBoxContainer
## The god's own pages: the miracles, with what people ask for, and the god itself.

signal wished(wish: Dictionary)
signal aiming(power: String, radius: float)

const Text := preload("res://text.gd")
const Ui := preload("res://ui.gd")
const Parts := preload("res://parts.gd")
const Portrait := preload("res://portrait.gd")
const MIRACLES := 0 # pages
const SELF := 1

var gifts: Array = []
var god := {}
var live := false
var region := 0
var chosen := -1

var pages: Array[VBoxContainer] = [Ui.column(6), Ui.column(6)]
var portrait := Portrait.new()
var title := Ui.label("", 20)
var epithet := Ui.label("", 14, true)
var power := Ui.Meter.new("พลังเทพ", Color("f0c04f"))
var tired := Ui.Meter.new("ความเหนื่อยล้า", Color("d9695f"))
var faith := Ui.label("", 15)
var traits: Array[Parts.Fact] = []
var prayers := Ui.label("", 15, true)
var buttons: Array[Button] = []
var foot := Ui.column(6) # what the chosen power does, and the button to use it
var about := Ui.label("", 14, true)
var use := Ui.button("", _use, 44, 16, "Primary")
var offers := Ui.row()
var lasting := Ui.label("", 14, true)


func _ready() -> void:
	prayers.modulate = Color("ffe08a")
	lasting.modulate = Ui.GREEN
	for text in [["แปลงศรัทธาเป็นพลัง 50", 50], ["แปลงจนเต็ม", 0]]:
		var button := Ui.button(text[0], _offer.bind(text[1]), 40, 14)
		button.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		offers.add_child(button)
	for part: Control in [prayers, power, tired, offers, lasting]:
		pages[MIRACLES].add_child(part)
	for i in Text.POWER_BY_NUMBER.size():
		var button := Ui.button("", _choose.bind(i), 50, 14)
		button.toggle_mode = true
		button.icon = Ui.picture(Text.POWER_BY_NUMBER[i])
		button.alignment = HORIZONTAL_ALIGNMENT_LEFT
		button.add_theme_constant_override("icon_max_width", 24)
		button.add_theme_constant_override("h_separation", 8)
		button.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		buttons.append(button)
	foot.add_child(about)
	foot.add_child(use)
	var top := Ui.row(14)
	portrait.custom_minimum_size = Vector2(110, 140)
	portrait.close_up()
	var names := Ui.column(2)
	names.alignment = BoxContainer.ALIGNMENT_CENTER
	names.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	for part: Control in [title, epithet, faith]:
		names.add_child(part)
	top.add_child(portrait)
	top.add_child(names)
	pages[SELF].add_child(top)
	pages[SELF].add_child(Ui.section("ฐานะในโลก"))
	for text in ["อิทธิพล", "ความรู้", "อำนาจ", "ชื่อเสียง"]:
		traits.append(Parts.Fact.new(text))
		pages[SELF].add_child(traits[-1])
	for page in pages:
		add_child(page)
	turn(MIRACLES)


func turn(page: int) -> void:
	for i in pages.size():
		pages[i].visible = i == page


## Puts the powers in groups, the small ones first.
func _sort_powers() -> void:
	if buttons[0].get_parent() != null:
		return
	for rank: String in Text.RANKS:
		var grid := GridContainer.new()
		grid.columns = 3 if gifts.filter(func(g): return g.rank == rank).size() > 2 else 2
		grid.add_theme_constant_override("h_separation", 6)
		grid.add_theme_constant_override("v_separation", 6)
		for i in gifts.size():
			if gifts[i].rank == rank:
				grid.add_child(buttons[i])
		pages[MIRACLES].add_child(Ui.section(Text.RANKS[rank]))
		pages[MIRACLES].add_child(grid)


func setup(scene: Dictionary, is_live: bool) -> void:
	gifts = scene.gifts
	live = is_live
	region = int(scene.region)
	chosen = -1
	_sort_powers()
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
		traits[i].value.text = values[i]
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
	about.text = "%s: %s" % Text.POWERS[gift.key]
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
