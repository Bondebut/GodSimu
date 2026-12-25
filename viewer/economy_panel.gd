extends VBoxContainer
## Stock and price of every good, how many work in each job, and the family doing best.

const Text := preload("res://text.gd")
const Ui := preload("res://ui.gd")

var goods := Ui.grid(3, ["สินค้า", "ในคลัง", "ราคา (เหรียญ)"])
var jobs := Ui.grid(4, [])
var family_heading := Ui.section("ครอบครัวที่มั่งคั่งที่สุด")
var family := Ui.label("", 14, true)


func _ready() -> void:
	add_theme_constant_override("separation", 4)
	for i in 3:
		(goods.get_child(i) as Label).modulate = Ui.FAINT
	for good in Text.GOODS:
		Ui.cells(goods, [good, "", ""])
	for job in Text.JOB_BY_NUMBER:
		Ui.cells(jobs, [Text.JOBS[job], ""])
	for part: Control in [Ui.section("สินค้าในเมือง"), goods, Ui.section("อาชีพของผู้คน"), jobs, family_heading, family]:
		add_child(part)


func show_frame(frame: Dictionary) -> void:
	for i in Text.GOODS.size():
		(goods.get_child(i * 3 + 4) as Label).text = Text.number(frame.stock[i])
		(goods.get_child(i * 3 + 5) as Label).text = "%.2f" % (frame.prices[i] / 1000.0)
	for i in Text.JOB_BY_NUMBER.size():
		(jobs.get_child(i * 2 + 1) as Label).text = str(int(frame.jobs[i]))
	family.visible = frame.has("leading")
	family_heading.visible = family.visible
	if family.visible:
		var f: Dictionary = frame.leading
		family.text = "%s · %d คน · %d เหรียญ · หัวหน้าเป็น%s" % [
			f.name, f.members, f.coins, Text.JOBS[f.job] if f.job != "none" else "ผู้สูงอายุ",
		]
