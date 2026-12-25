shader_type spatial;
render_mode cull_back;
// Whatever is solid. The second pair of coordinates tells which surface covers it and how
// much of the sky it sees, and the colour's alpha how little it glows.

uniform sampler2DArray covers : filter_linear_mipmap_anisotropic, repeat_enable;
#include "res://sky.gdshaderinc"

uniform vec4 tint : source_color = vec4(1.0); // of what is made of cloth
uniform float still = 1.0; // 0 for what walks, or waves
uniform float flag = 0.0;
uniform bool folk = false; // each in cloth of its own colour
global uniform float snow;

varying flat float layer;
varying float open;
varying float own;
varying vec3 way;
varying flat vec3 cloth;
varying vec2 place;

const float REPEAT[11] = float[](0.9, 0.42, 0.42, 0.36, 0.36, 0.25, 0.9, 0.7, 0.16, 0.5, 0.2);

void vertex() {
	layer = floor(UV2.x);
	open = UV2.y;
	own = fract(sin(dot(MODEL_MATRIX[3].xz, vec2(12.99, 78.23))) * 437.58);
	cloth = folk ? pow(INSTANCE_CUSTOM.rgb, vec3(2.2)) : tint.rgb;
	if (still < 0.5) { // legs swing with the time in the first number, as far as the second says
		float leg = clamp(1.0 - VERTEX.y / 0.10, 0.0, 1.0);
		vec2 on = normalize(vec2(1.0, -1.0));
		float along = dot(VERTEX.xz, on);
		float side = dot(VERTEX.xz, vec2(-on.y, on.x));
		VERTEX.xz += on * sin(INSTANCE_CUSTOM.x + sign(along) * 1.2 + sign(side) * 1.57) * leg * 0.035 * INSTANCE_CUSTOM.y;
	}
	if (flag > 0.5 && layer == 10.0) {
		VERTEX.z += sin(TIME * 5.0 - VERTEX.x * 14.0) * VERTEX.x * 0.16;
	}
	place = (MODEL_MATRIX * vec4(VERTEX, 1.0)).xz;
	way = normalize((MODEL_MATRIX * vec4(NORMAL, 0.0)).xyz);
}

void fragment() {
	vec4 c = texture(covers, vec3(UV / REPEAT[int(layer)], layer));
	vec3 color = mix(vec3(dot(COLOR.rgb, vec3(0.3, 0.59, 0.11))), COLOR.rgb, 1.0) * mix(1.0, c.r * 1.5, 0.42) * (layer == 10.0 ? 0.85 : 1.25);
	color *= under_clouds(place) * mix(vec3(0.88, 0.84, 0.82), vec3(1.10, 1.08, 1.02), own); // no two alike
	if (layer == 10.0) {
		color *= cloth;
	}
	float white = smoothstep(0.35, 0.75, way.y) * smoothstep(0.05, 0.5, snow) * smoothstep(0.35, 0.7, open) * still;
	ALBEDO = mix(color * mix(vec3(0.60, 0.62, 0.82), vec3(1.0), open), vec3(0.42, 0.45, 0.50), white * 0.9);
	NORMAL_MAP = vec3(c.g, 1.0 - c.b, 1.0);
	NORMAL_MAP_DEPTH = mix(0.5, 0.2, white);
	ROUGHNESS = c.a;
	METALLIC = layer == 9.0 ? 0.75 : 0.0;
	SPECULAR = 0.35;
	AO = open;
	AO_LIGHT_AFFECT = 0.0;
	EMISSION = COLOR.rgb * (1.0 - COLOR.a) * 1.5 * (0.88 + 0.12 * sin(TIME * 9.0) * sin(TIME * 5.3));
}

#include "res://paint.gdshaderinc"
