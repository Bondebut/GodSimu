shader_type spatial;
render_mode cull_disabled;
// Leaves and needles. They turn with the seasons and move in the wind.

uniform sampler2D leaves : filter_linear_mipmap, repeat_disable;
#include "res://sky.gdshaderinc"

uniform bool tree = false; // or something small whose leaves have a colour of their own
global uniform float snow;
global uniform vec4 leaf_one;
global uniform vec4 leaf_two;
global uniform float leaf_fallen; // how much of them

varying float open;
varying float own;
varying vec3 way;
varying vec2 place;

void vertex() {
	vec3 at = (MODEL_MATRIX * vec4(VERTEX, 1.0)).xyz;
	open = UV2.y;
	place = at.xz;
	own = fract(sin(dot(MODEL_MATRIX[3].xz, vec2(12.99, 78.23))) * 437.58);
	float bend = VERTEX.y * VERTEX.y * 0.06;
	VERTEX.x += sin(TIME * 1.3 + at.x * 1.7 + at.z) * bend + sin(TIME * 4.1 + dot(at, vec3(31.0))) * 0.0022;
	VERTEX.z += cos(TIME * 1.1 + at.z * 1.9) * bend;
	way = normalize((MODEL_MATRIX * vec4(NORMAL, 0.0)).xyz);
}

void fragment() {
	vec4 c = texture(leaves, UV);
	bool needles = UV.x > 0.5 || UV.x < -0.5;
	if (UV.x < 0.0) { // what fills the crown
		float lump = fract(sin(dot(floor(place * 90.0), vec2(12.99, 78.23))) * 437.58);
		c = vec4(vec3(0.62 + 0.14 * lump), 1.0);
	}
	vec3 color = COLOR.rgb;
	float gone = 0.0;
	if (tree) {
		color = needles ? mix(vec3(0.045, 0.200, 0.130), vec3(0.090, 0.270, 0.130), own) : mix(leaf_one.rgb, leaf_two.rgb, own);
		gone = needles ? 0.0 : leaf_fallen;
		if (!needles) { // in deep winter bare crowns stand full of rime
			float rime = smoothstep(0.35, 0.5, snow);
			gone *= 1.0 - rime;
			color = mix(color, mix(vec3(0.36, 0.46, 0.66), vec3(0.50, 0.56, 0.70), own), rime);
		}
	}
	if (UV.x < 0.0 && gone > 0.4) {
		discard;
	}
	ALPHA = c.a * mix(1.0, 0.62 + 0.3 * c.r, gone);
	ALPHA_SCISSOR_THRESHOLD = 0.42 + gone * 0.22;
	// Cool and dark inside, warm and light where the sun reaches.
	float light = open * open;
	color *= mix(vec3(0.34, 0.56, 0.78), vec3(1.46, 1.34, 0.88), light) * mix(0.66, 1.24, smoothstep(0.25, 0.92, c.r)) * under_clouds(place);
	float white = smoothstep(0.1, 0.8, way.y) * smoothstep(0.05, 0.6, snow) * smoothstep(0.35, 0.7, c.r + (open - 0.7) * 0.6);
	ALBEDO = mix(color, vec3(0.42, 0.45, 0.50), white * 0.85);
	NORMAL = normalize((VIEW_MATRIX * vec4(way, 0.0)).xyz); // both sides are lit as the crown is
	
	ROUGHNESS = 0.9;
	SPECULAR = 0.12;
}

#include "res://paint.gdshaderinc"
