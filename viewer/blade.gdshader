shader_type spatial;
render_mode cull_disabled, diffuse_burley;
// Corn in its rows, and the grass of the meadows. Both move in waves with the wind.

#include "res://sky.gdshaderinc"

uniform sampler2D blades : filter_linear_mipmap, repeat_disable;
uniform vec4 crop = vec4(0.5, 0.75, 0.3, 0.9); // its colour, and how far it has grown
uniform vec3 land = vec3(1.0);
uniform bool corn = false;
global uniform float snow;

varying vec2 place;
varying float open;
varying float other;

float chance(vec2 p) {
	return fract(sin(dot(p, vec2(12.99, 78.23))) * 43758.55);
}

void vertex() {
	vec2 at = MODEL_MATRIX[3].xz;
	open = UV2.y;
	float up = VERTEX.y;
	if (corn) { // the same strips as those on the ground
		vec2 strip = floor((at + 0.5) * vec2(1.0, 0.5) + 0.001);
		other = chance(strip + 7.3);
		if (chance(strip) < 0.5) {
			VERTEX.xz = VERTEX.zx;
		}
		VERTEX.y *= smoothstep(0.1, 0.9, crop.a);
	}
	place = at + VERTEX.xz;
	float gust = sin(TIME * 1.4 + place.x * 1.3 + place.y * 0.9) + 0.5 * sin(TIME * 2.7 + place.x * 3.1);
	VERTEX.xz += vec2(0.9, 0.5) * gust * up * 0.13;
}

void fragment() {
	vec4 c = texture(blades, UV);
	if (corn) { // every row a hedge of ears, each as tall as it likes
		vec2 on = place * 34.0;
		float ear = max(chance(floor(on.xx + 0.5)), chance(floor(on.yy * 1.3) + 5.1));
		float along = abs(fract((place.x + place.y) * 26.0) - 0.5) * 2.0;
		c.a = step(open, 0.62 + 0.40 * ear - 0.22 * along);
		c.r = mix(0.35, 1.0, chance(floor(vec2(place.x + place.y, place.x - place.y) * 26.0))) * mix(0.75, 1.0, along);
	}
	ALPHA = c.a * (1.0 - step(0.3, snow) * step(open, 2.0));
	ALPHA_SCISSOR_THRESHOLD = 0.4;
	vec3 color = pow(COLOR.rgb, vec3(1.0)) * land;
	if (corn) {
		if (crop.a < 0.2) {
			discard;
		}
		color = pow(crop.rgb * mix(vec3(0.80, 0.74, 0.95), vec3(0.98, 0.80, 1.05), other), vec3(2.2));
	}
	ALBEDO = color * (corn ? mix(0.25, 1.15, open * open) : mix(0.45, 1.2, open)) * mix(0.70, 1.2, c.r) * under_clouds(place);
	NORMAL = normalize((VIEW_MATRIX * vec4(0.0, 1.0, 0.0, 0.0)).xyz);
	BACKLIGHT = color * 0.3;
	ROUGHNESS = 0.9;
	SPECULAR = 0.1;
}
