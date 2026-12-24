extends RefCounted
## What the player has chosen for this device.

const PATH := "user://settings.cfg"
const SIZES := [["ปกติ", 1.0], ["ใหญ่", 1.2], ["ใหญ่มาก", 1.4]]
## A button is 48 units high. On a touch screen it should be about 7 mm.
const UNIT := 0.146 # mm
const LARGEST := 2.0

static var file := ConfigFile.new()
static var loaded := false
static var forced := 0.0 # to see on a computer what a small screen would show


static func read(key: String, otherwise: Variant) -> Variant:
	if not loaded:
		loaded = true
		file.load(PATH) # without the file everything is as it comes
	return file.get_value("viewer", key, otherwise)


static func write(key: String, value: Variant) -> void:
	read(key, value)
	file.set_value("viewer", key, value)
	if file.save(PATH) != OK:
		push_warning("cannot keep the settings in %s" % PATH)


static func size_name() -> String:
	return SIZES[_size()][0]


static func next_size() -> void:
	write("size", (_size() + 1) % SIZES.size())


static func _size() -> int:
	return clampi(int(read("size", 0)), 0, SIZES.size() - 1)


## How much larger than designed everything on the interface has to be.
static func scale(window: Window) -> float:
	if forced > 0:
		return forced
	var device := 1.0
	if OS.has_feature("mobile"):
		var unit := window.size.y / float(DisplayServer.screen_get_dpi()) * 25.4 / window.content_scale_size.y
		device = maxf(UNIT / unit, 1.0)
	return minf(device * SIZES[_size()][1], LARGEST)
