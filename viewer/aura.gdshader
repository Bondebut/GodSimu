shader_type spatial;
render_mode unshaded, blend_mix, shadows_disabled, depth_draw_never;
// Soft light round what a god holds, and behind its head. It always faces who looks.

uniform vec4 tint : source_color = vec4(1.0);
uniform float there = 1.0;
uniform float strong = 0.6;

void vertex() {
	float size = length(MODEL_MATRIX[0].xyz);
	MODELVIEW_MATRIX = VIEW_MATRIX * mat4(INV_VIEW_MATRIX[0] * size, INV_VIEW_MATRIX[1] * size, INV_VIEW_MATRIX[2] * size, MODEL_MATRIX[3]);
}

void fragment() {
	float r = length(UV - 0.5) * 2.0;
	ALBEDO = mix(tint.rgb, vec3(1.0), smoothstep(0.35, 0.0, r) * 0.6);
	ALPHA = pow(clamp(1.0 - r, 0.0, 1.0), 1.8) * strong * there;
}
