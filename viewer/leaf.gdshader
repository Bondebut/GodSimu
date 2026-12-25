shader_type spatial;
render_mode cull_disabled, diffuse_burley;
// Leaves and needles. They turn with the seasons and move in the wind.

uniform sampler2D leaves : filter_linear_mipmap, repeat_disable;
uniform bool tree = false; // or something small whose leaves have a colour of their own
global uniform float snow;
global uniform vec4 leaf_one;
global uniform vec4 leaf_two;
global uniform float leaf_fallen; // how much of them

varying float open;
varying float own;
varying vec3 way;

void vertex() {
	vec3 at = (MODEL_MATRIX * vec4(VERTEX, 1.0)).xyz;
	open = UV2.y;
	own = fract(sin(dot(MODEL_MATRIX[3].xz, vec2(12.99, 78.23))) * 437.58);
	float bend = VERTEX.y * VERTEX.y * 0.06;
	VERTEX.x += sin(TIME * 1.3 + at.x * 1.7 + at.z) * bend + sin(TIME * 4.1 + dot(at, vec3(31.0))) * 0.0022;
	VERTEX.z += cos(TIME * 1.1 + at.z * 1.9) * bend;
	way = normalize((MODEL_MATRIX * vec4(NORMAL, 0.0)).xyz);
}

void fragment() {
	vec4 c = texture(leaves, UV);
	bool needles = UV.x > 0.5;
	vec3 color = COLOR.rgb;
	float gone = 0.0;
	if (tree) {
		color = needles ? mix(vec3(0.050, 0.105, 0.045), vec3(0.085, 0.140, 0.052), own) : mix(leaf_one.rgb, leaf_two.rgb, own);
		gone = needles ? 0.0 : leaf_fallen;
	}
	ALPHA = c.a * mix(1.0, 0.62 + 0.3 * c.r, gone);
	ALPHA_SCISSOR_THRESHOLD = 0.42 + gone * 0.22;
	color *= vec3(1.12, 0.92, 0.9) * mix(0.45, 1.35, c.r * c.r + 0.12) * mix(0.58, 1.12, open);
	float white = smoothstep(0.1, 0.8, way.y) * smoothstep(0.05, 0.6, snow) * smoothstep(0.35, 0.7, c.r + (open - 0.7) * 0.6);
	ALBEDO = mix(color, vec3(0.42, 0.45, 0.50), white * 0.85);
	NORMAL = normalize((VIEW_MATRIX * vec4(way, 0.0)).xyz); // both sides are lit as the crown is
	BACKLIGHT = color * 0.3;
	ROUGHNESS = 0.9;
	SPECULAR = 0.12;
}
