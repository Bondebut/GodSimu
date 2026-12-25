extends MarginContainer
## The screen where a player makes their god and picks the people to watch over:
## in a new world, in one that others have begun, or again after losing everyone.

signal created(wish: Dictionary)
signal cancelled

const Text := preload("res://text.gd")
const Ui := preload("res://ui.gd")
const Portrait := preload("res://portrait.gd")

## The most gods the world plays itself, by its size.
const ROOM := [5, 8, 8]

const LOOKS := [["รูปร่างหน้าตา", ["kin", "sex", "build", "look", "attire", "symbol"]], ["ธาตุและบุคลิก", ["element", "temper"]]]

var name_box := LineEdit.new()
var epithet_box := LineEdit.new()
var race_box := OptionButton.new()
var seed_box := LineEdit.new()
var others_box := OptionButton.new()
var lands_box := OptionButton.new()
var people := Ui.label("", 14, true)
var mode := "create"
var god_parts: Array[Control] = [] # hidden when the god already exists
var world_parts: Array[Control] = [] # only for a new world
var heading := Ui.label("", 24)
var start_button: Button
var picks := {}
var portrait := Portrait.new()
var hint := Ui.label("", 14, true)
var problem := Ui.label("", 15, true)
var cancel_button: Button
var fit: Ui.Fit
var boxes: Array[Control] = [] # everything there is to fill in
var warning := Ui.label("โลกปัจจุบันจะถูกเก็บเป็นไฟล์ .old", 14)


func _ready() -> void:
	set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	for side in ["left", "right"]:
		add_theme_constant_override("margin_" + side, 24)
	for side in ["top", "bottom"]:
		add_theme_constant_override("margin_" + side, 16)
	var page := Ui.row(24)
	portrait.custom_minimum_size = Vector2(240, 330)
	portrait.size_flags_vertical = Control.SIZE_SHRINK_BEGIN
	page.add_child(portrait)

	var form := Ui.column(6)
	form.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	form.add_child(heading)
	name_box.placeholder_text = "เช่น อรุณา"
	epithet_box.placeholder_text = "เช่น ผู้ปลุกฤดูใบไม้ผลิ"
	for box: LineEdit in [name_box, epithet_box]:
		box.max_length = 24
	var fields := _fields(form)
	_field(fields, "ชื่อ", name_box, god_parts)
	_field(fields, "ฉายา", epithet_box, god_parts)
	for group: Array in LOOKS:
		fields = _group(form, group[0])
		for part: String in group[1]:
			var box := OptionButton.new()
			for choice in Text.AVATAR[part][1]:
				box.add_item(choice[1])
			box.item_selected.connect(func(_i: int): _refresh())
			picks[part] = box
			_field(fields, Text.AVATAR[part][0], box, god_parts)
	form.add_child(hint)
	god_parts.append(hint)
	form.add_child(Ui.section("ผู้คนและโลก"))
	var world_fields := _fields(form)
	for race: String in Text.RACES:
		race_box.add_item(Text.RACES[race])
	seed_box.placeholder_text = "เว้นว่างเพื่อสุ่ม"
	seed_box.max_length = 9
	_field(world_fields, "เผ่าที่ดูแล", race_box)
	_field(world_fields, "เลขแผนที่", seed_box, world_parts)
	for n in 3:
		lands_box.add_item("%d ทวีป" % (n + 1))
	lands_box.select(1)
	lands_box.item_selected.connect(_make_room)
	_field(world_fields, "ขนาดโลก", lands_box, world_parts)
	_field(world_fields, "เทพที่โลกเล่นเอง", others_box, world_parts)
	_make_room(1)
	others_box.select(4)
	race_box.item_selected.connect(func(_i: int): _refresh())
	form.add_child(people)
	var buttons := Ui.row(12)
	cancel_button = Ui.button("กลับไปโลกเดิม", func(): cancelled.emit())
	var shuffle := Ui.button("สุ่มรูปลักษณ์", _shuffle)
	god_parts.append_array([portrait, shuffle])
	buttons.alignment = BoxContainer.ALIGNMENT_END
	problem.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	for line: Label in [warning, problem]:
		line.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
		buttons.add_child(line)
	problem.modulate = Ui.ROSE
	buttons.add_child(shuffle)
	buttons.add_child(cancel_button)
	start_button = Ui.button("", _create, 48, 17, "Primary")
	buttons.add_child(start_button)
	page.add_child(form)
	fit = Ui.Fit.new(page)
	var sheet := Ui.column(9)
	for part in [fit, buttons]:
		sheet.add_child(part)
	add_child(Ui.panel(sheet, Control.SIZE_SHRINK_CENTER, Control.SIZE_SHRINK_CENTER))
	_refresh()


## Offers as many other gods as a world of this size has room for.
func _make_room(size: int) -> void:
	var before := others_box.selected
	others_box.clear()
	for n in ROOM[size] + 1:
		others_box.add_item("ไม่มี" if n == 0 else "%d องค์" % n)
	others_box.select(clampi(before, 0, ROOM[size]))


func layout(space: Vector2) -> void:
	var narrow := space.x < 1000
	for box: Control in boxes:
		box.custom_minimum_size.x = 140 if narrow else 210
	portrait.custom_minimum_size = Vector2(170, 240) if narrow else Vector2(240, 340)
	fit.limit = space.y - 120
	fit.fit()


## Opens for a new world ("create", or "replace" when there is one already), to join
## one that others made ("join"), or to begin again in it ("again").
func open(new_mode: String, names: Array = []) -> void:
	mode = new_mode
	var making := mode in ["create", "replace"]
	heading.text = "เริ่มต้นใหม่" if mode == "again" else "สร้างเทพของคุณ"
	if not names.is_empty():
		heading.text += "  ·  ในโลกนี้มี " + ", ".join(names)
	heading.add_theme_font_size_override("font_size", 24 if names.is_empty() else 18)
	for part in god_parts:
		part.visible = mode != "again"
	for part in world_parts:
		part.visible = making
	start_button.text = "เริ่มสร้างโลก" if making else "เข้าสู่โลก"
	cancel_button.visible = mode in ["replace", "again"]
	warning.visible = mode == "replace"
	problem.text = ""
	show()


## A heading that belongs to the god, with room for fields below.
func _group(to: Control, text: String) -> GridContainer:
	var heading_ := Ui.section(text)
	to.add_child(heading_)
	god_parts.append(heading_)
	return _fields(to)


func _fields(to: Control) -> GridContainer:
	var out := GridContainer.new()
	out.columns = 4
	out.add_theme_constant_override("h_separation", 12)
	out.add_theme_constant_override("v_separation", 6)
	to.add_child(out)
	return out


func _field(to: GridContainer, text: String, box: Control, group: Array[Control] = []) -> void:
	var caption := Ui.label(text, 15)
	caption.custom_minimum_size.x = 112
	to.add_child(caption)
	box.custom_minimum_size = Vector2(210, 40)
	boxes.append(box)
	to.add_child(box)
	group.append_array([caption, box])


func _avatar() -> Dictionary:
	var out := {"name": name_box.text, "epithet": epithet_box.text}
	for part: String in picks:
		out[part] = Text.AVATAR[part][1][picks[part].selected][0]
	return out


func _refresh() -> void:
	problem.text = ""
	var avatar := _avatar()
	portrait.show_avatar(avatar)
	hint.text = "%s\n%s" % [Text.ELEMENT_HINTS[avatar.element], Text.TEMPER_HINTS[avatar.temper]]
	people.text = Text.RACE_HINTS[Text.RACES.keys()[race_box.selected]]


func _shuffle() -> void:
	for box: OptionButton in picks.values():
		box.select(randi() % box.item_count)
	_refresh()


func _create() -> void:
	if mode != "again" and name_box.text.strip_edges() == "":
		problem.text = "ตั้งชื่อเทพก่อน"
		return
	if seed_box.text != "" and not (seed_box.text.is_valid_int() and int(seed_box.text) >= 0):
		problem.text = "เลขแผนที่ต้องเป็นตัวเลข"
		return
	created.emit({
		"do": "create" if mode in ["create", "replace"] else "enter",
		"others": others_box.selected, "lands": lands_box.selected + 1, "avatar": _avatar(), "race": Text.RACES.keys()[race_box.selected],
		"seed": int(seed_box.text) if seed_box.text != "" else randi() % 1_000_000,
	})
