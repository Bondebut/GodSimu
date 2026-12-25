shader_type spatial;
render_mode unshaded, cull_disabled, shadows_disabled;
// Petals and leaves on the wind, and snow: each turns as it falls.

uniform bool flake = false;
global uniform vec4 leaf_one;
global uniform vec4 leaf_two;

varying float own;

void vertex() {
	VERTEX *= flake ? 0.38 : 1.0;
	own = INSTANCE_CUSTOM.y + fract(float(INSTANCE_ID) * 0.618);
	float a = TIME * (1.5 + fract(own * 7.0) * 2.0) + own * 40.0;
	VERTEX.yz = mat2(vec2(cos(a), sin(a)), vec2(-sin(a), cos(a))) * VERTEX.yz;
	VERTEX.xy = mat2(vec2(cos(a * 0.6), sin(a * 0.6)), vec2(-sin(a * 0.6), cos(a * 0.6))) * VERTEX.xy;
}

void fragment() {
	vec2 p = UV * 2.0 - 1.0;
	float shape = flake ? length(p) : length(vec2(p.x * (1.7 + 0.6 * p.y), p.y));
	if (shape > 0.95) {
		discard;
	}
	vec3 color = flake ? vec3(2.6, 2.7, 2.9) : mix(leaf_one.rgb, leaf_two.rgb, step(0.5, fract(own * 3.0))) * 1.6;
	ALBEDO = color * (FRONT_FACING || flake ? 1.0 : 0.75);
}
