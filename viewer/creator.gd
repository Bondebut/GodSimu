extends MarginContainer
## The screen where a player makes their god and picks the people to watch over.

signal created(wish: Dictionary)
signal cancelled

const Text := preload("res://text.gd")
const Ui := preload("res://ui.gd")
const Avatar := preload("res://avatar.gd")

var name_box := LineEdit.new()
var epithet_box := LineEdit.new()
var race_box := OptionButton.new()
var seed_box := LineEdit.new()
var picks := {}
var portrait := Avatar.new()
var hint := Ui.label("", 15, true)
var problem := Ui.label("", 15, true)
var cancel_button: Button
var warning := Ui.label("โลกปัจจุบันจะถูกเก็บเป็นไฟล์ .old", 14)


func _ready() -> void:
	set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	for side in ["left", "right"]:
		add_theme_constant_override("margin_" + side, 24)
	for side in ["top", "bottom"]:
		add_theme_constant_override("margin_" + side, 16)
	var page := Ui.row(24)
	portrait.custom_minimum_size = Vector2(240, 330)
	portrait.size_flags_vertical = Control.SIZE_EXPAND_FILL
	hint.custom_minimum_size.x = 240
	var left := Ui.column(10)
	left.add_child(portrait)
	left.add_child(hint)
	page.add_child(left)

	var form := Ui.column(9)
	form.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	form.add_child(Ui.label("สร้างเทพของคุณ", 24))
	var fields := GridContainer.new()
	fields.columns = 4
	fields.add_theme_constant_override("h_separation", 12)
	fields.add_theme_constant_override("v_separation", 9)
	name_box.placeholder_text = "เช่น อรุณา"
	epithet_box.placeholder_text = "เช่น ผู้ปลุกฤดูใบไม้ผลิ"
	for box: LineEdit in [name_box, epithet_box]:
		box.max_length = 24
	_field(fields, "ชื่อ", name_box)
	_field(fields, "ฉายา", epithet_box)
	for part: String in Text.AVATAR:
		var box := OptionButton.new()
		for choice in Text.AVATAR[part][1]:
			box.add_item(choice[1])
		box.item_selected.connect(func(_i: int): _refresh())
		picks[part] = box
		_field(fields, Text.AVATAR[part][0], box)
	form.add_child(fields)
	form.add_child(HSeparator.new())
	form.add_child(Ui.label("โลกของคุณ", 20))
	var world_fields := GridContainer.new()
	world_fields.columns = 4
	world_fields.add_theme_constant_override("h_separation", 12)
	for race: String in Text.RACES:
		race_box.add_item(Text.RACES[race])
	seed_box.placeholder_text = "เว้นว่างเพื่อสุ่ม"
	seed_box.max_length = 9
	_field(world_fields, "เผ่าที่ดูแล", race_box)
	_field(world_fields, "เลขแผนที่", seed_box)
	form.add_child(world_fields)
	form.add_child(problem)
	var buttons := Ui.row(12)
	cancel_button = Ui.button("กลับไปโลกเดิม", func(): cancelled.emit())
	buttons.add_child(Ui.button("สุ่มรูปลักษณ์", _shuffle))
	buttons.add_child(cancel_button)
	buttons.add_child(Ui.button("เริ่มสร้างโลก", _create))
	form.add_child(buttons)
	form.add_child(warning)
	page.add_child(form)
	add_child(Ui.panel(page, Control.SIZE_SHRINK_CENTER, Control.SIZE_SHRINK_CENTER))
	_refresh()


func open(replacing: bool) -> void:
	cancel_button.visible = replacing
	warning.visible = replacing
	problem.text = ""
	show()


func _field(to: GridContainer, text: String, box: Control) -> void:
	to.add_child(Ui.label(text, 15))
	box.custom_minimum_size = Vector2(210, 40)
	to.add_child(box)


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


func _shuffle() -> void:
	for box: OptionButton in picks.values():
		box.select(randi() % box.item_count)
	_refresh()


func _create() -> void:
	if name_box.text.strip_edges() == "":
		problem.text = "ตั้งชื่อเทพก่อน"
		return
	if seed_box.text != "" and not (seed_box.text.is_valid_int() and int(seed_box.text) >= 0):
		problem.text = "เลขแผนที่ต้องเป็นตัวเลข"
		return
	created.emit({
		"do": "create", "avatar": _avatar(), "race": Text.RACES.keys()[race_box.selected],
		"seed": int(seed_box.text) if seed_box.text != "" else randi() % 1_000_000,
	})
