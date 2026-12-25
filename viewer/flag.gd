extends RefCounted
## The flag of a god's soldiers, on the land and on the map of the world.


## Paints a flag of some height whose pole stands on a point. The wind moves it as
## time goes by.
static func paint(on: CanvasItem, at: Vector2, color: Color, height: float, time := 0.0) -> void:
	var ink := Color(0.07, 0.1, 0.14)
	var top := at - Vector2(0, height)
	var width := height * 0.62
	var cloth: PackedVector2Array = [top]
	var back: PackedVector2Array = []
	for k in range(1, 5):
		var wave := Vector2(0, sin(time * 4 - k * 1.3) * height * 0.04 * k)
		cloth.append(top + Vector2(width * k / 4.0, height * 0.02 * k) + wave)
		back.append(top + Vector2(width * k / 4.0, height * (0.46 - 0.02 * k)) + wave)
	back.reverse()
	cloth.append_array(back)
	cloth.append(top + Vector2(0, height * 0.46))
	on.draw_colored_polygon(cloth, color)
	cloth.append(top)
	on.draw_polyline(cloth, ink, 1.2, true)
	on.draw_line(at, top - Vector2(0, 2), ink, 3.2, true)
	on.draw_line(at, top - Vector2(0, 2), Color("d8c7a3"), 1.4, true)
