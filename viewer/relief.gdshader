shader_type canvas_item;
// A continent on the map of the world, as if the sun stood low in the north-west.

uniform sampler2D ground : source_color, filter_linear, repeat_disable; // alpha: how high
uniform sampler2D noise : filter_linear_mipmap, repeat_enable;
uniform vec2 cells;
uniform vec4 sea : source_color;

const float SHORE = 0.13;

// Without the straight creases that a plain blend has.
vec4 smooth_ground(vec2 at) {
	vec2 whole = floor(at - 0.5);
	vec2 part = at - 0.5 - whole;
	part = part * part * (3.0 - 2.0 * part);
	return texture(ground, (whole + 0.5 + part) / cells);
}

vec4 land(vec2 at) {
	vec2 bend = vec2(texture(noise, at / 23.0).r, texture(noise, at / 23.0 + 0.37).r) - 0.5;
	vec4 c = smooth_ground(at + bend * 1.6);
	float rough = texture(noise, at / 9.0).r - 0.5;
	float ridge = 1.0 - abs(texture(noise, at / 15.0 + 0.6).r * 2.0 - 1.0);
	c.a += rough * 0.10 * smoothstep(0.1, 0.3, c.a) + (ridge - 0.5) * 0.9 * smoothstep(0.4, 1.0, c.a);
	return c;
}

void fragment() {
	vec2 at = UV * cells;
	vec4 here = land(at);
	float step_ = 0.22;
	vec2 slope = vec2(land(at + vec2(step_, 0.0)).a, land(at + vec2(0.0, step_)).a) - here.a;
	float light = clamp(1.0 + (slope.x + slope.y) * 3.2, 0.35, 1.6);
	vec3 color = here.rgb * light * (0.86 + 0.28 * texture(noise, at / 4.0).r);
	color = mix(color, vec3(0.93, 0.95, 0.97) * light, smoothstep(1.0, 1.25, here.a));
	float deep = smoothstep(SHORE, 0.0, here.a);
	vec3 water = mix(sea.rgb * 1.5 + vec3(0.02, 0.05, 0.05), sea.rgb, deep);
	color = mix(color * mix(vec3(1.0), vec3(1.25, 1.18, 1.0), smoothstep(0.2, SHORE, here.a)), water, smoothstep(SHORE + 0.012, SHORE - 0.012, here.a));
	COLOR = vec4(color, 1.0);
}
