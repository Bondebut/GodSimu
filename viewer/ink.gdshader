shader_type spatial;
render_mode cull_front, unshaded, shadows_disabled;
// The dark line round a figure: the same shape, a little larger, seen from inside.

uniform vec4 tint : source_color = vec4(1.0);
uniform float there = 1.0;

void vertex() {
	float far = length((MODELVIEW_MATRIX * vec4(VERTEX, 1.0)).xyz) / length(MODEL_MATRIX[1].xyz);
	VERTEX += NORMAL * clamp(far * 0.0007, 0.0022, 0.0075);
}

void fragment() {
	if (there < 0.99) {
		discard;
	}
	ALBEDO = tint.rgb * 0.22 + vec3(0.012, 0.006, 0.016);
}
