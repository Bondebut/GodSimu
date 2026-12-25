shader_type spatial;
render_mode cull_front, unshaded, shadows_disabled;
// The dark line round a figure: the same shape, a little larger, seen from inside.

uniform vec4 tint : source_color = vec4(1.0);
uniform float there = 1.0;
#include "res://pose.gdshaderinc"

void vertex() {
	float far = length((MODELVIEW_MATRIX * vec4(VERTEX, 1.0)).xyz) / length(MODEL_MATRIX[1].xyz);
	if (UV.y >= 40.0) { // leaves are too thin to have one
		VERTEX = vec3(0.0);
	} else {
		VERTEX = posed(VERTEX, UV) + NORMAL * clamp(far * 0.00045, 0.0015, 0.0060);
	}
}

void fragment() {
	if (there < 0.99) {
		discard;
	}
	ALBEDO = tint.rgb * tint.rgb * 0.30 + vec3(0.018, 0.008, 0.024);
}
