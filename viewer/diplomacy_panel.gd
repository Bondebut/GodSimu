extends PanelContainer
## The other gods: how each stands with the player, what they offer, and what
## binds them.

signal wished(wish: Dictionary)

const Text := preload("res://text.gd")
const Ui := preload("res://ui.gd")
const TRIBUTES := [50, 100, 150, 200, 300, 0]
const LEAVE_FAITH := 500

var scene := {}
var live := false
var globe := {}
var chosen := 0
var terms := {"tribute": 100, "defend": true, "passage": true, "peace": true}
var drawn := "" # what the panel shows now, to rebuild it only when that changes

var scroll := ScrollContainer.new()
var box := Ui.column(6)


func _ready() -> void:
	custom_minimum_size.x = 420
	scroll.horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
	scroll.custom_minimum_size.y = 540
	box.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	scroll.add_child(box)
	add_child(scroll)


func setup(new_scene: Dictionary, is_live: bool) -> void:
	scene = new_scene
	live = is_live
	drawn = ""


func show_globe(new_globe: Dictionary) -> void:
	globe = new_globe
	if visible:
		refresh()


## A button must not vanish under a finger, so nothing is rebuilt while one is down.
func refresh() -> void:
	if globe.is_empty() or Input.is_mouse_button_pressed(MOUSE_BUTTON_LEFT):
		return
	var now := JSON.stringify([
		globe.gods.map(func(g): return [g.stance, _tenth(g.trust), _tenth(g.reputation), g.towns, int(g.people / 20), g.away, int(g.sheltered / 30), g.since >= 30]),
		globe.offers.map(func(o): return [o.id, _tenth(o.days)]),
		globe.contracts.map(func(c): return [c.suzerain, c.vassal, c.until, _left(c) <= 180]), chosen, terms, live, scene.region,
	])
	if now == drawn:
		return
	drawn = now
	for old in box.get_children():
		box.remove_child(old)
		old.queue_free()
	_draw_offers()
	box.add_child(Ui.label("เทพในทวีปนี้", 18))
	if globe.gods.size() < 2:
		box.add_child(Ui.label("ยังมีคุณเพียงองค์เดียว", 14))
	for god in globe.gods:
		if god.id != scene.you:
			_draw_god(god)


func _tenth(n: float) -> int:
	return int(n / 10)


func _left(contract: Dictionary) -> int:
	return int(contract.until) - int(scene.day)


func _draw_offers() -> void:
	if globe.offers.is_empty():
		return
	box.add_child(Ui.label("ข้อเสนอ", 18))
	for offer in globe.offers:
		var mine: bool = offer.from == scene.you
		var text := "คุณเสนอ%sต่อ %s" % [Text.OFFERS[offer.kind], Text.god(offer.to, scene)] if mine \
			else "%s เสนอ%s" % [Text.god(offer.from, scene), {"protect": "รับคุณเป็นบริวาร", "serve": "ตัวเป็นบริวารของคุณ"}.get(offer.kind, Text.OFFERS[offer.kind])]
		if offer.kind in ["protect", "serve"]:
			text += "\n" + _describe(offer.terms)
		var about := Ui.label("%s\nรอคำตอบอีกราว %d วัน" % [text, offer.days], 14, true)
		box.add_child(about)
		if not live:
			continue
		var row := Ui.row(6)
		if not mine:
			row.add_child(_ask("ตกลง", {"do": "answer", "offer": offer.id, "accept": true}))
		row.add_child(_ask("ถอนข้อเสนอ" if mine else "ปฏิเสธ", {"do": "answer", "offer": offer.id, "accept": false}))
		box.add_child(row)
	box.add_child(HSeparator.new())


func _describe(t: Dictionary) -> String:
	var parts: PackedStringArray = ["ส่วย %d%% ของรายได้จากการค้า" % (t.tribute / 10)]
	if t.defend:
		parts.append("ผู้คุ้มครองต้องช่วยเมื่อถูกโจมตี")
	if t.passage:
		parts.append("ค้าขายถึงกันได้")
	if t.peace:
		parts.append("ไม่โจมตีพันธมิตรของกันและกัน")
	return " · ".join(parts)


func _draw_god(god: Dictionary) -> void:
	var id := int(god.id)
	var button := Ui.button("%s  ·  %s" % [god.avatar.name, Text.STANCES[god.stance]], _choose.bind(id), 40, 16)
	button.alignment = HORIZONTAL_ALIGNMENT_LEFT
	button.toggle_mode = true
	button.set_pressed_no_signal(id == chosen)
	button.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	var row := Ui.row(8)
	var dot := ColorRect.new()
	dot.color = Text.god_color(id)
	dot.custom_minimum_size = Vector2(8, 40)
	row.add_child(dot)
	row.add_child(button)
	box.add_child(row)
	var bond := {}
	for c in globe.contracts:
		if id in [int(c.suzerain), int(c.vassal)] and int(scene.you) in [int(c.suzerain), int(c.vassal)]:
			bond = c
	var facts := "%d เมือง %s คน · ไว้ใจคุณ %+d%% · ชื่อเสียง %+d%%" % [god.towns, Text.number(god.people), god.trust / 10, god.reputation / 10]
	if not bond.is_empty():
		facts += "\nบริวารของคุณ" if int(bond.vassal) == id else "\nผู้คุ้มครองของคุณ"
	if id != chosen:
		box.add_child(Ui.label(facts, 13, true))
		return
	facts += "\n" + ("เทพที่โลกเล่นเอง" if god.steward else ("ผู้เล่น (ไม่อยู่ตอนนี้)" if god.away else "ผู้เล่น (อยู่ตอนนี้)"))
	facts += " · ธาตุ%s" % _choice("element", god.avatar.element) + " · " + _choice("temper", god.avatar.temper)
	if god.sheltered > 0:
		facts += "\nได้รับความคุ้มครองของผู้มาใหม่อีก %d วัน" % god.sheltered
	for c in globe.contracts:
		if int(c.vassal) == id and int(c.suzerain) != int(scene.you):
			facts += "\nเป็นบริวารของ %s" % Text.god(c.suzerain, scene)
	box.add_child(Ui.label(facts, 13, true))
	if live and god.towns > 0:
		_draw_choices(god, bond)
	box.add_child(HSeparator.new())


func _choice(part: String, key: String) -> String:
	for choice in Text.AVATAR[part][1]:
		if choice[0] == key:
			return choice[1]
	return key


## Only what the rules would allow now is offered.
func _draw_choices(god: Dictionary, bond: Dictionary) -> void:
	var id := int(god.id)
	var flow := HFlowContainer.new()
	flow.add_theme_constant_override("h_separation", 6)
	flow.add_theme_constant_override("v_separation", 6)
	box.add_child(flow)
	var stance: String = god.stance
	if stance in ["neutral", "rival"]:
		flow.add_child(_ask("เสนอเปิดการค้า", {"do": "propose", "god": id, "kind": "trade"}))
	if stance in ["neutral", "trade"]:
		flow.add_child(_ask("เสนอเป็นพันธมิตร", {"do": "propose", "god": id, "kind": "ally"}))
	if stance in ["rival", "enemy", "war"]:
		flow.add_child(_ask("เสนอสงบศึก", {"do": "propose", "god": id, "kind": "peace"}))
	if stance in ["trade", "ally"]:
		flow.add_child(_ask("เลิกข้อตกลง", {"do": "declare", "god": id, "stance": "neutral"}))
	if bond.is_empty():
		if stance in ["neutral", "trade"]:
			flow.add_child(_ask("ประกาศเป็นคู่แข่ง", {"do": "declare", "god": id, "stance": "rival"}))
		if stance in ["neutral", "trade", "rival"]:
			flow.add_child(_ask("ประกาศเป็นศัตรู", {"do": "declare", "god": id, "stance": "enemy"}))
		if stance == "enemy":
			var war := _ask("ประกาศสงคราม", {"do": "declare", "god": id, "stance": "war"})
			war.disabled = god.since < 30 or god.sheltered > 0
			flow.add_child(war)
			if war.disabled:
				box.add_child(Ui.label("ประกาศสงครามได้เมื่อเป็นศัตรูกันครบ 30 วัน และอีกฝ่ายพ้นความคุ้มครองแล้ว", 13, true))
	if stance in ["enemy", "war"]:
		return
	box.add_child(Ui.label("สัญญาบริวาร", 16))
	var renewing := not bond.is_empty()
	if renewing:
		box.add_child(Ui.label("%s\nเหลืออีกราว %d วัน" % [_describe(bond.terms), _left(bond)], 13, true))
	if not renewing or _left(bond) <= 180:
		_draw_terms()
		var row := Ui.row(6)
		var serving: bool = renewing and int(bond.vassal) == int(scene.you)
		if not renewing or not serving:
			row.add_child(_ask("เสนอต่อสัญญา" if renewing else "เสนอคุ้มครอง", {"do": "propose", "god": id, "kind": "protect", "terms": terms.duplicate()}))
		if not renewing or serving:
			row.add_child(_ask("เสนอต่อสัญญา" if renewing else "ขอเป็นบริวาร", {"do": "propose", "god": id, "kind": "serve", "terms": terms.duplicate()}))
		box.add_child(row)
	if not renewing:
		return
	var row := Ui.row(6)
	if int(bond.suzerain) == int(scene.you):
		row.add_child(_ask("ปล่อยเป็นอิสระ", {"do": "release", "god": id}))
	else:
		row.add_child(_ask("จ่ายศรัทธา %d เพื่อเลิก" % LEAVE_FAITH, {"do": "release", "god": id}))
		row.add_child(_ask("ก่อกบฏ", {"do": "release", "god": id, "rebel": true}))
	box.add_child(row)


func _draw_terms() -> void:
	var flow := HFlowContainer.new()
	flow.add_theme_constant_override("h_separation", 6)
	flow.add_theme_constant_override("v_separation", 6)
	flow.add_child(Ui.button("ส่วย %d%%" % (terms.tribute / 10), func():
		terms.tribute = TRIBUTES[(TRIBUTES.find(terms.tribute) + 1) % TRIBUTES.size()]
		refresh.call_deferred(), 36, 14))
	for part in [["defend", "ช่วยเมื่อถูกโจมตี"], ["passage", "ค้าขายถึงกัน"], ["peace", "ไม่โจมตีพันธมิตร"]]:
		var button := Ui.button(part[1], func(): terms[part[0]] = not terms[part[0]], 36, 14)
		button.toggle_mode = true
		button.set_pressed_no_signal(terms[part[0]])
		flow.add_child(button)
	box.add_child(flow)


func _choose(id: int) -> void:
	chosen = 0 if chosen == id else id
	refresh.call_deferred()


func _ask(text: String, wish: Dictionary) -> Button:
	return Ui.button(text, func(): wished.emit(wish), 36, 14)
