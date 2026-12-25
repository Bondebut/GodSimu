shader_type canvas_item;
// The ground of one region. UV counts tiles, and the red of a corner is its height.

uniform sampler2D wet : filter_linear, repeat_disable; // water, sea, woods, desert
uniform sampler2D used : filter_linear, repeat_disable; // swamp, tundra, fields, ploughed
uniform sampler2D lived : filter_linear, repeat_disable; // town, trees, ruins, mountains
uniform sampler2D relief : filter_linear, repeat_disable; // slope along x and y, sunlight, height
uniform sampler2D grass : filter_linear_mipmap, repeat_enable;
uniform sampler2D leaves : filter_linear_mipmap, repeat_enable;
uniform sampler2D rock : filter_linear_mipmap, repeat_enable;
uniform sampler2D soil : filter_linear_mipmap, repeat_enable;
uniform sampler2D sand : filter_linear_mipmap, repeat_enable;
uniform sampler2D cobble : filter_linear_mipmap, repeat_enable;
uniform sampler2D noise : filter_linear_mipmap, repeat_enable;
uniform vec2 size = vec2(64.0);
uniform vec3 land = vec3(1.0);
uniform vec4 crop = vec4(0.5, 0.75, 0.3, 0.9);
uniform float snow = 0.0;
uniform float steepest = 6.0;

const vec3 SUN = vec3(-0.292, 0.504, 0.813);

varying vec2 spot; // on the map, in tiles

void vertex() {
	spot = VERTEX / 45.0;
}

float chance(vec2 p) {
	return fract(sin(dot(p, vec2(12.99, 78.23))) * 43758.55);
}

// A border that is ragged rather than straight.
float edge(float much, float rough, float at, float soft) {
	return smoothstep(at - soft, at + soft, much + rough);
}

void fragment() {
	vec4 wide = texture(noise, UV / 23.0);
	vec4 near = texture(noise, UV / 5.0);
	vec2 bent = UV + (near.rg - 0.5) * vec2(0.9, 0.9);
	vec2 at = bent / size;
	vec4 w = texture(wet, at);
	vec4 u = texture(used, UV / size + (near.rg - 0.5) * 0.12 / size);
	vec4 l = texture(lived, at);
	vec4 r = texture(relief, UV / size);
	float rough = (near.b - 0.5) * 0.7;

	// Grass, lusher here and drier there.
	vec3 blades = texture(grass, UV / 3.7).rgb;
	blades = mix(vec3(dot(blades, vec3(0.3, 0.59, 0.11))) * vec3(1.02, 1.0, 0.78), blades, 0.72);
	vec3 meadow = blades * mix(vec3(0.80, 0.90, 0.72), vec3(1.16, 1.06, 0.98), smoothstep(0.3, 0.7, wide.r));
	meadow *= mix(0.86, 1.1, near.a);
	vec3 tundra = mix(meadow * vec3(0.95, 0.88, 0.85), texture(soil, UV / 3.0).rgb * 1.15, smoothstep(0.4, 0.62, near.r));
	vec3 color = mix(meadow, tundra, edge(u.g, rough, 0.5, 0.2));
	vec3 floor_ = texture(leaves, UV / 3.1).rgb;
	color = mix(color, mix(meadow * 0.85, floor_ * 1.15, 0.5), edge(w.b, rough, 0.5, 0.25));
	color *= mix(1.0, 0.62, smoothstep(0.15, 0.9, l.g)); // the shade under trees
	color = mix(color, mix(floor_ * 1.1, vec3(0.16, 0.2, 0.13), smoothstep(0.5, 0.62, near.r)), edge(u.r, rough, 0.5, 0.2) * 0.85);
	color *= land;
	color = mix(color, texture(sand, UV / 4.3).rgb, edge(w.a, rough, 0.5, 0.2));

	// Fields: strips of their own, each with rows its own way.
	float field = u.b + u.a;
	if (field > 0.02) {
		vec2 strip = floor(UV * vec2(1.0, 0.5) + 0.001);
		float own = chance(strip);
		float other = chance(strip + 7.3);
		float along = own < 0.5 ? UV.x : UV.y;
		along += (near.r - 0.5) * 0.12;
		float furrows = along * 9.0;
		float clear_ = 1.0 - smoothstep(0.25, 0.7, fwidth(furrows));
		float row = mix(0.5, 0.5 + 0.5 * cos(furrows * TAU), clear_);
		vec3 earth = texture(soil, UV / 2.3).rgb * mix(0.72, 1.12, row) * mix(vec3(1.0), land, 0.4);
		vec3 plants = crop.rgb * mix(vec3(0.56, 0.54, 0.50), vec3(0.98, 0.70, 0.66), other);
		plants *= mix(0.36, texture(grass, UV / 1.7).g, 0.7) * 2.5 * mix(0.75, 1.1, row);
		float grown = u.b / max(field, 0.01) * crop.a * smoothstep(0.1, 0.6, row + 0.35 + (near.b - 0.5) * 0.8);
		vec3 tilled = mix(earth, plants, grown);
		vec2 to = abs(fract(UV * vec2(1.0, 0.5)) - 0.5);
		float side = max(to.x, 0.5 - (0.5 - to.y) * 2.0);
		tilled = mix(tilled, meadow * land * 0.72, smoothstep(0.455, 0.485, side + (near.b - 0.5) * 0.05)); // grass between them
		color = mix(color, tilled, smoothstep(0.42, 0.58, field + (near.b - 0.5) * 0.25));
	}

	// Trodden earth and stones where people live.
	vec3 street = mix(texture(soil, UV / 2.9).rgb * 1.25, texture(cobble, UV / 1.9).rgb, smoothstep(0.42, 0.56, near.r));
	color = mix(color, street, edge(l.r, rough * 0.9, 0.5, 0.18) * smoothstep(0.75, 0.45, near.g + (wide.b - 0.5) * 0.4) * 0.92);
	color = mix(color, texture(rock, UV / 3.0).rgb * 0.95, edge(l.b, rough, 0.55, 0.2) * 0.35);

	// Mountains.
	float high = r.a;
	vec2 slope = (r.rg - 0.5) * 2.0 * steepest;
	vec3 up = normalize(vec3(-slope, 1.0));
	float bare = smoothstep(0.03, 0.14, high + (near.b - 0.5) * 0.12);
	float steep = smoothstep(0.80, 0.55, up.z);
	vec2 turned = vec2(spot.x * 0.9 + spot.y * 0.3, spot.y - spot.x * 0.25);
	vec3 cliff = mix(mix(texture(rock, UV / 3.3).rgb, texture(rock, turned / 2.6).rgb, steep), texture(rock, turned.yx / 7.3).rgb, 0.4) * 1.05 * mix(vec3(0.88, 0.84, 0.78), vec3(1.06, 1.04, 1.02), wide.g);
	cliff = mix(cliff, meadow * land * 0.85, smoothstep(0.72, 0.9, up.z + (near.r - 0.5) * 0.25) * smoothstep(0.55, 0.2, high) * 0.8);
	color = mix(color, cliff, bare);
	float cap = smoothstep(0.56 - snow * 0.5, 0.70 - snow * 0.5, high + (near.a - 0.5) * 0.4 + (near.b - 0.5) * 0.3) * smoothstep(0.32, 0.55, up.z + (near.b - 0.5) * 0.25);
	color = mix(color, mix(cliff * 1.2, vec3(0.90, 0.92, 0.95), 0.86), cap);

	// Snow lies in patches before it covers everything.
	float cover = smoothstep(0.62 - snow * 0.75, 0.86 - snow * 0.75, near.a * 0.6 + wide.b * 0.4) * step(0.001, snow);
	color = mix(color, vec3(0.88, 0.91, 0.96) * mix(0.93, 1.03, near.b), cover * 0.93);

	// Sun and sky.
	float sun = max(dot(up, SUN), 0.0) / SUN.z * r.b;
	color *= vec3(0.36, 0.41, 0.50) + vec3(0.64, 0.59, 0.50) * sun;

	// Water: sand at the bank, then shallow, then deep.
	float water = (max(w.r, w.g) + (near.b - 0.5) * 0.04) * (1.0 - smoothstep(0.015, 0.05, high));
	if (water > 0.2) {
		float open = w.g / max(w.r + w.g, 0.01);
		vec3 bank = texture(sand, UV / 3.1).rgb * vec3(0.80, 0.78, 0.74);
		color = mix(color, bank * mix(0.55, 1.0, r.b), smoothstep(0.30, 0.40, water) * mix(0.75, 1.0, open));
		float deep = smoothstep(0.42, 0.85, water);
		vec2 drift = vec2(TIME * 0.035, TIME * 0.05);
		vec2 a = texture(noise, UV / 3.0 + drift).rb;
		vec2 b = texture(noise, UV.yx / 2.1 - drift.yx * 0.8).br;
		vec2 tip = (a + b - 1.0);
		vec3 body = mix(vec3(0.29, 0.40, 0.36), mix(vec3(0.085, 0.20, 0.25), vec3(0.05, 0.16, 0.25), open), deep);
		float sky = 0.45 + tip.x * 1.1 + tip.y * 0.7;
		body = mix(body, vec3(0.42, 0.55, 0.64), clamp(sky, 0.0, 1.0) * 0.26);
		body += vec3(1.0, 0.95, 0.82) * smoothstep(0.24, 0.62, tip.x + tip.y * 0.8) * 0.17 * r.b;
		body *= mix(0.6, 1.0, r.b);
		float line = smoothstep(0.40, 0.45, water);
		color = mix(color, body, line * mix(0.72, 1.0, deep));
		float foam = smoothstep(0.40, 0.45, water) * smoothstep(0.54, 0.45, water + (a.y - 0.5) * 0.12);
		color = mix(color, vec3(0.85, 0.9, 0.9), foam * mix(0.12, 0.55, open));
	}
	COLOR = vec4(color, 1.0);
}
