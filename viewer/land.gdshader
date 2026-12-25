shader_type spatial;
// The ground: a grid whose corners are lifted by the height field. Everything on it is
// blended here from what lies on every tile.

uniform sampler2D heights : filter_linear, repeat_disable;
uniform sampler2D wet : filter_linear, repeat_disable; // water, sea, woods, desert
uniform sampler2D used : filter_linear, repeat_disable; // swamp, tundra, fields, ploughed
uniform sampler2D lived : filter_linear, repeat_disable; // town, trees, ruins, mountains
uniform sampler2D grass : filter_linear_mipmap_anisotropic, repeat_enable;
uniform sampler2D leaves : filter_linear_mipmap_anisotropic, repeat_enable;
uniform sampler2D rock : filter_linear_mipmap_anisotropic, repeat_enable;
uniform sampler2D soil : filter_linear_mipmap_anisotropic, repeat_enable;
uniform sampler2D sand : filter_linear_mipmap_anisotropic, repeat_enable;
uniform sampler2D cobble : filter_linear_mipmap_anisotropic, repeat_enable;
uniform sampler2D noise : filter_linear_mipmap, repeat_enable;
#include "res://sky.gdshaderinc"

uniform float across = 160.0; // tiles in the height field
uniform float margin = 48.0; // tiles before the region begins
uniform float fine = 3.0; // corners of the height field to a tile
uniform vec3 land = vec3(1.0);
uniform vec4 crop = vec4(0.5, 0.75, 0.3, 0.9);
uniform vec4 aim = vec4(-1.0, -1.0, 0.0, 0.0); // the tile aimed at, how far it works, whether aiming
uniform vec3 reach = vec3(0.0); // the middle of the town and how far a god can reach from it
global uniform float snow;

varying vec2 tile;
varying float high;

float chance(vec2 p) {
	return fract(sin(dot(p, vec2(12.99, 78.23))) * 43758.55);
}

float edge(float much, float rough, float at, float soft) {
	return smoothstep(at - soft, at + soft, much + rough);
}

// The estimate of distance that the simulation uses, in tiles.
float steps(vec2 a, vec2 b) {
	vec2 d = abs(a - b);
	return max(d.x, d.y) + 0.4 * min(d.x, d.y);
}

float lift(ivec2 p) {
	return texelFetch(heights, clamp(p, ivec2(0), textureSize(heights, 0) - 1), 0).r;
}

// A surface at two sizes, so that it does not seem to repeat, with its contrast softened.
vec3 cover(sampler2D from, vec2 p, float big, float small, vec3 mean) {
	vec3 c = mix(texture(from, p / big).rgb, texture(from, p.yx / small).rgb, 0.45);
	return mix(mean, c, 0.7);
}

void vertex() {
	vec3 at = (MODEL_MATRIX * vec4(VERTEX.x, 0.0, VERTEX.z, 1.0)).xyz;
	tile = at.xz;
	ivec2 p = ivec2(floor((at.xz + margin + 0.5) * fine + 0.5));
	high = lift(p);
	VERTEX.y = high + VERTEX.y; // skirts hang down
	float by = fine * 0.5;
	NORMAL = normalize(vec3((lift(p - ivec2(1, 0)) - lift(p + ivec2(1, 0))) * by, 1.0, (lift(p - ivec2(0, 1)) - lift(p + ivec2(0, 1))) * by));
}

void fragment() {
	vec2 spot = tile + 0.5;
	vec3 up = normalize((INV_VIEW_MATRIX * vec4(NORMAL, 0.0)).xyz);
	vec4 wide = texture(noise, spot / 23.0);
	vec4 near = texture(noise, spot / 5.0);
	vec4 tiny = texture(noise, spot / 0.9);
	vec2 bent = spot + (near.rg - 0.5) * 0.9;
	vec2 at = (bent + margin) / across;
	vec4 w = texture(wet, at);
	vec4 u = texture(used, (spot + margin + (near.rg - 0.5) * 0.12) / across);
	vec4 l = texture(lived, at);
	float rough = (near.b - 0.5) * 0.7;

	// Grass, lusher here and drier there.
	vec3 blades = cover(grass, spot, 3.7, 0.83, vec3(0.37, 0.42, 0.20));
	float blade = dot(blades, vec3(0.3, 0.59, 0.11)) / 0.38;
	vec3 lush = mix(vec3(0.41, 0.60, 0.33), vec3(0.60, 0.71, 0.38), smoothstep(0.32, 0.68, wide.r));
	lush = mix(lush, vec3(0.78, 0.76, 0.42), smoothstep(0.55, 0.75, near.a) * 0.45);
	lush = mix(lush, lush * vec3(0.72, 0.92, 0.98), smoothstep(0.52, 0.40, wide.b + (near.r - 0.5) * 0.25) * 0.75); // cool hollows
	lush = mix(lush, lush * vec3(1.16, 1.09, 0.78), smoothstep(0.54, 0.60, wide.g + (near.b - 0.5) * 0.30) * 0.6); // and sunny rises
	vec3 meadow = lush * mix(1.0, blade, 0.22) * mix(0.93, 1.07, tiny.b);
	vec3 earth_ = cover(soil, spot, 2.9, 0.7, vec3(0.43, 0.37, 0.29)) * vec3(0.92, 1.0, 1.08);
	vec3 tundra = mix(meadow * vec3(0.95, 0.88, 0.85), earth_ * 1.15, smoothstep(0.4, 0.62, near.r));
	vec3 color = mix(meadow, tundra, edge(u.g, rough, 0.5, 0.2));
	vec3 floor_ = cover(leaves, spot, 3.1, 0.8, vec3(0.30, 0.30, 0.17)) * 1.2;
	color = mix(color, mix(meadow * 0.85, floor_ * 1.1, 0.18), edge(w.b, rough, 0.5, 0.25));
	color *= mix(1.0, 0.90, smoothstep(0.15, 0.9, l.g)); // the shade under trees
	color = mix(color, mix(floor_ * 1.1, vec3(0.16, 0.2, 0.13), smoothstep(0.5, 0.62, near.r)), edge(u.r, rough, 0.5, 0.2) * 0.85);
	color *= land * vec3(1.02, 0.94, 0.98);
	color = mix(color, texture(sand, spot / 4.3).rgb * mix(0.92, 1.08, tiny.b), edge(w.a, rough, 0.5, 0.2));

	// Fields: strips of their own, each with rows its own way.
	float field = u.b + u.a;
	if (field > 0.02) {
		vec2 strip = floor(spot * vec2(1.0, 0.5) + 0.001);
		float own = chance(strip);
		float other = chance(strip + 7.3);
		float along = own < 0.5 ? spot.x : spot.y;
		along += (near.r - 0.5) * 0.03;
		float furrows = along * 9.0;
		float clear_ = 1.0 - smoothstep(0.25, 0.7, fwidth(furrows));
		float row = mix(0.5, 0.5 + 0.5 * cos(furrows * TAU), clear_);
		vec3 earth = earth_ * mix(0.80, 1.10, row) * vec3(1.12, 1.0, 0.90);
		vec3 plants = crop.rgb * mix(vec3(0.58, 0.56, 0.50), vec3(0.80, 0.66, 0.70), other);
		plants *= mix(0.36, texture(grass, spot / 0.9).g, 0.8) * 2.5 * mix(0.82, 1.10, row);
		float grown = u.b / max(field, 0.01) * crop.a * smoothstep(0.1, 0.6, row + 0.55 + (tiny.b - 0.5) * 0.8);
		vec3 tilled = mix(earth, plants, grown);
		vec2 to = abs(fract(spot * vec2(1.0, 0.5)) - 0.5);
		float side = max(to.x, 0.5 - (0.5 - to.y) * 2.0);
		tilled = mix(tilled, meadow * land * 0.72, smoothstep(0.455, 0.485, side + (near.b - 0.5) * 0.05)); // grass between them
		color = mix(color, tilled, smoothstep(0.42, 0.58, field + (near.b - 0.5) * 0.25));
	}

	// Trodden earth and stones where people live.
	vec3 street = mix(earth_ * vec3(1.75, 1.70, 1.62), mix(vec3(0.70, 0.66, 0.62), texture(cobble, spot / 0.8).rgb * 1.25, 0.55), smoothstep(0.42, 0.56, near.r));
	color = mix(color, street, edge(l.r, rough * 0.9, 0.5, 0.18) * smoothstep(0.80, 0.50, near.g + (wide.b - 0.5) * 0.4) * 0.92);
	vec3 stone = cover(rock, spot, 3.0, 0.9, vec3(0.45, 0.43, 0.40));
	color = mix(color, stone * 0.95, edge(l.b, rough, 0.55, 0.2) * 0.35);

	// Mountains. Steep faces are covered from the side.
	float bare = smoothstep(0.10, 0.45, high + (near.b - 0.5) * 0.4 - 0.22) * smoothstep(0.02, 0.3, l.a + 0.1);
	if (bare > 0.0) {
		float wall = smoothstep(0.82, 0.6, up.y);
		vec2 side = abs(up.x) > abs(up.z) ? vec2(spot.y, high) : vec2(spot.x, high);
		vec3 cliff = mix(stone, cover(rock, side, 2.1, 0.8, vec3(0.45, 0.43, 0.40)), wall);
		cliff = mix(cliff, texture(rock, spot / 9.0).rgb, 0.3) * mix(vec3(0.90, 0.86, 0.80), vec3(1.08, 1.06, 1.04), wide.g);
		cliff = mix(vec3(0.62, 0.61, 0.63), cliff, 0.28) * vec3(1.20, 1.17, 1.20);
		cliff *= 0.93 + 0.07 * sin(high * 15.0 + near.r * 7.0 + wide.r * 9.0); // layers
		cliff = mix(cliff, meadow * land * 0.85, smoothstep(0.74, 0.92, up.y + (near.r - 0.5) * 0.3) * smoothstep(1.7, 0.5, high));
		color = mix(color, cliff, bare);
	}
	float line = 2.5 - snow * 2.1;
	float cap = smoothstep(line, line + 0.35, high + (near.a - 0.5) * 1.2 + (near.b - 0.5) * 0.9) * smoothstep(0.42, 0.66, up.y + (near.b - 0.5) * 0.25);
	float white = cap * bare;

	// Snow lies in patches before it covers everything.
	float cover = smoothstep(0.70 - snow * 0.75, 0.76 - snow * 0.75, near.a * 0.6 + wide.b * 0.4 + (tiny.b - 0.5) * 0.06) * step(0.001, snow);
	white = max(white, cover * 0.95 * smoothstep(0.4, 0.62, up.y));
	color = mix(color, vec3(0.69, 0.715, 0.75) * mix(0.94, 1.03, tiny.b), white);

	// The bank and the bed of the water.
	float low = smoothstep(-0.02, -0.07, high + (near.b - 0.5) * 0.05);
	color = mix(color, mix(earth_, stone, 0.45) * vec3(1.02, 1.0, 0.92) * mix(1.0, 0.45, smoothstep(-0.05, -0.3, high)), low);

	// Beyond the region it is a little further away.
	vec2 out_ = max(max(-spot, spot - (across - 2.0 * margin)), 0.0);
	color = mix(color, vec3(dot(color, vec3(0.33))), min(max(out_.x, out_.y) * 0.05, 0.25));

	// What is light stands out a little.
	float bright = dot(color, vec3(0.33)) * 0.016 * (1.0 + bare * 0.6) * (1.0 - white * 0.8);
	vec3 right = dFdx(VERTEX);
	vec3 above = dFdy(VERTEX);
	vec3 one = cross(above, NORMAL);
	vec3 two = cross(NORMAL, right);
	float turn = dot(right, one);
	vec3 slope = sign(turn) * (dFdx(bright) * one + dFdy(bright) * two);
	NORMAL = normalize(abs(turn) * NORMAL - slope * smoothstep(45.0, 6.0, -VERTEX.z));

	ALBEDO = pow(color, vec3(2.2)) * under_clouds(tile);
	ROUGHNESS = mix(0.95, 0.6, white);
	SPECULAR = 0.25;
	if (aim.w > 0.5) {
		vec2 here = floor(spot);
		vec2 cell = abs(fract(spot) - 0.5);
		if (steps(here, reach.xy) <= reach.z) {
			EMISSION = vec3(0.10, 0.10, 0.08) + vec3(0.12) * smoothstep(0.46, 0.5, max(cell.x, cell.y));
			if (aim.x >= 0.0 && steps(here, aim.xy) <= aim.z) {
				ALBEDO = mix(ALBEDO, vec3(0.75, 0.42, 0.06), 0.45);
				EMISSION += vec3(0.12, 0.07, 0.01) * (0.8 + 0.2 * sin(TIME * 4.0));
			}
		} else {
			ALBEDO *= 0.55;
		}
	}
}

#include "res://paint.gdshaderinc"
