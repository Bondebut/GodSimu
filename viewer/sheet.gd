extends PanelContainer
## The window on the right: one category of the game at a time, with its pages side by
## side at the top and what to do about the page at the bottom. A page that is wide, such
## as the map, takes the whole screen.

signal turned # to another page, or closed

const Ui := preload("res://ui.gd")
const WIDTH := 420.0

## A category has a key, a name, a picture, a colour and pages. A page has a name and a
## panel. Where one panel has several pages it is told which by turn(). It may have a foot,
## which stays in sight while the rest scrolls.
var categories: Array = []
var category := -1 # -1 while closed
var page := 0

var picture := Ui.icon("god", 24)
var heading := Ui.label("", 19)
var head := Ui.row(10)
var tabs := Ui.row(4)
var close_button: Button
var body := Ui.column(0)
var inside := Ui.column(0)
var fit := Ui.Fit.new(inside)
var foot := Ui.column(6)
var space := 600.0
var solid := false


func _init() -> void:
	heading.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	close_button = Ui.button("", close, 40, 14, "Plain")
	close_button.icon = Ui.picture("close")
	close_button.add_theme_constant_override("icon_max_width", 20)
	close_button.custom_minimum_size.x = 40
	close_button.tooltip_text = "ปิด"
	for part: Control in [picture, heading, close_button]:
		head.add_child(part)
	body.add_theme_constant_override("separation", 8)
	for part: Control in [head, tabs, fit, foot]:
		body.add_child(part)
	add_child(body)
	foot.minimum_size_changed.connect(_fit)
	mouse_filter = Control.MOUSE_FILTER_STOP # or a tap here would also reach the land behind
	hide()


func add_category(key: String, name_: String, color: Color, pages: Array) -> void:
	categories.append({"key": key, "name": name_, "color": color, "pages": pages})
	for one: Dictionary in pages:
		var panel: Control = one.panel
		if panel.get_parent() == null:
			(body if one.get("wide", false) else inside).add_child(panel)
			if one.has("foot"):
				foot.add_child(one.foot)
				one.foot.hide()
		panel.hide()


func number(key: String) -> int:
	for i in categories.size():
		if categories[i].key == key:
			return i
	return -1


func is_open(key: String, page_ := -1) -> bool:
	return category >= 0 and categories[category].key == key and page_ in [-1, page]


func open(key: String, page_ := 0) -> void:
	var now := number(key)
	if now != category:
		for old in tabs.get_children():
			tabs.remove_child(old)
			old.queue_free()
		for i in categories[now].pages.size():
			var tab := Ui.button(categories[now].pages[i].name, open.bind(key, i), 40, 14, "Choice")
			tab.toggle_mode = true
			tab.size_flags_horizontal = Control.SIZE_EXPAND_FILL
			tabs.add_child(tab)
	_hide_pages()
	category = now
	page = page_
	var chosen: Dictionary = categories[now]
	var one: Dictionary = chosen.pages[page]
	var wide: bool = one.get("wide", false)
	picture.texture = Ui.picture(key)
	picture.modulate = chosen.color
	heading.text = chosen.name
	for i in tabs.get_child_count():
		(tabs.get_child(i) as Button).set_pressed_no_signal(i == page)
	# Beside the name there is room for the tabs when the whole screen is taken.
	heading.size_flags_horizontal = Control.SIZE_FILL if wide else Control.SIZE_EXPAND_FILL
	heading.custom_minimum_size.x = 60 if wide else 0
	if (tabs.get_parent() == head) != wide:
		tabs.reparent(head if wide else body, false)
		if wide:
			head.move_child(tabs, 2)
		else:
			body.move_child(tabs, 1)
	tabs.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	size_flags_horizontal = Control.SIZE_FILL if wide else Control.SIZE_SHRINK_END
	size_flags_vertical = Control.SIZE_FILL if wide else Control.SIZE_SHRINK_BEGIN
	custom_minimum_size.x = 0.0 if wide else WIDTH
	fit.visible = not wide
	if one.has("turn"):
		one.panel.turn(one.turn)
	one.panel.show()
	foot.visible = one.has("foot")
	if foot.visible:
		one.foot.show()
	fit.scroll_vertical = 0
	show()
	_fit()
	turned.emit()


func close() -> void:
	if category < 0:
		return
	_hide_pages()
	category = -1
	hide()
	turned.emit()


func toggle(key: String) -> void:
	if is_open(key):
		close()
	else:
		open(key)


## Writes how much there is to see to behind the name of a page.
func count(key: String, page_: int, how_many: int) -> void:
	if is_open(key):
		(tabs.get_child(page_) as Button).text = categories[category].pages[page_].name + (" (%d)" % how_many if how_many > 0 else "")


func tab(page_: int) -> Button:
	return tabs.get_child(page_)


## Nothing may shine through where it lies over other parts of the interface.
func layout(height: float, over_others: bool) -> void:
	if over_others != solid:
		solid = over_others
		if solid:
			var back: StyleBoxFlat = get_theme_stylebox("panel").duplicate()
			back.bg_color.a = 1
			add_theme_stylebox_override("panel", back)
		else:
			remove_theme_stylebox_override("panel")
	space = height
	_fit()


func _hide_pages() -> void:
	for one: Dictionary in categories.reduce(func(all, c): return all + c.pages, []):
		one.panel.hide()
		if one.has("foot"):
			one.foot.hide()


## What scrolls gets the height that the rest leaves.
func _fit() -> void:
	var taken := 28.0 + head.get_combined_minimum_size().y + 8
	if tabs.get_parent() == body:
		taken += tabs.get_combined_minimum_size().y + 8
	if foot.visible:
		taken += foot.get_combined_minimum_size().y + 8
	fit.limit = space - taken
	fit.fit()
