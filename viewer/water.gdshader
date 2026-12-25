shader_type spatial;
render_mode depth_draw_never, shadows_disabled;
// Rivers and the sea: clear at the bank and dark where it is deep.

uniform sampler2D heights : filter_linear, repeat_disable;
uniform sampler2D wet : filter_linear, repeat_disable;
uniform sampler2D noise : filter_linear_mipmap, repeat_enable;
#include "res://sky.gdshaderinc"

uniform float across = 160.0;
uniform float margin = 48.0;
uniform float level = -0.07;

varying vec2 spot;

// Threads of light, as the sun throws them through shallow water: where two cells meet.
float threads(vec2 p, float t) {
	vec2 cell = floor(p);
	float first = 9.0;
	float second = 9.0;
	for (int y = -1; y <= 1; y++) {
		for (int x = -1; x <= 1; x++) {
			vec2 c = vec2(float(x), float(y));
			vec2 own = fract(sin(vec2(dot(cell + c, vec2(127.1, 311.7)), dot(cell + c, vec2(269.5, 183.3)))) * 43758.5);
			float d = length(c + 0.5 + 0.38 * sin(t + own * TAU) - fract(p));
			second = min(second, max(first, d));
			first = min(first, d);
		}
	}
	return second - first;
}

void vertex() {
	spot = (MODEL_MATRIX * vec4(VERTEX, 1.0)).xz + 0.5;
}

void fragment() {
	vec2 at = (spot + margin) / across;
	float deep = level - texture(heights, at + 0.5 / vec2(textureSize(heights, 0))).r;
	if (deep <= 0.0) {
		discard;
	}
	float open = clamp(texture(wet, at).g * 1.5, 0.0, 1.0);
	vec2 drift = vec2(TIME * 0.022, TIME * 0.03);
	vec2 big = texture(noise, spot / 6.0 + drift).rb + texture(noise, spot.yx / 4.3 - drift.yx).br - 1.0;
	vec2 small = texture(noise, spot / 1.7 + drift * 2.6).rb + texture(noise, spot.yx / 1.3 - drift * 2.1).br - 1.0;
	float far = clamp(length(VERTEX) / 60.0, 0.0, 1.0);
	vec2 lean = (big * 0.22 + small * 0.30) * mix(0.8, 0.45, far) * mix(0.7, 1.1, open);
	NORMAL = normalize((VIEW_MATRIX * vec4(lean.x, 1.0, lean.y, 0.0)).xyz);
	vec3 river = mix(vec3(0.16, 0.62, 0.56), vec3(0.010, 0.270, 0.440), smoothstep(0.02, 0.42, deep));
	ALBEDO = mix(river, vec3(0.004, 0.170, 0.390), open * smoothstep(0.1, 0.5, deep));
	float wave = sin(deep * 60.0 + TIME * 1.1 + big.x * 9.0) * 0.5 + 0.5;
	float foam = smoothstep(0.045, 0.0, deep + small.x * 0.05) * 0.75 + smoothstep(0.75, 1.0, wave) * smoothstep(0.16, 0.04, deep) * smoothstep(-0.05, 0.2, small.y) * 0.5;
	// The sky lies on it the more, the flatter one looks.
	float flat_ = pow(1.0 - clamp(dot(NORMAL, VIEW), 0.0, 1.0), 3.0);
	ALBEDO *= 0.90 + 0.22 * smoothstep(-0.25, 0.25, big.x);
	float near_ = smoothstep(0.55, 0.12, far);
	float net = near_ > 0.0 ? threads(spot * vec2(2.1, 1.8) + big * 0.55, TIME * 0.7) : 1.0;
	float wide = fwidth(spot.x) * 2.5;
	ALBEDO += vec3(0.16, 0.34, 0.36) * smoothstep(0.10 + wide, 0.02, net) * near_ * mix(1.0, 0.35, smoothstep(0.1, 0.5, deep));
	ALBEDO = mix(ALBEDO, vec3(0.35, 0.70, 0.90), flat_ * 0.38);
	ALBEDO = mix(ALBEDO, vec3(0.85), clamp(foam, 0.0, 1.0)) * under_clouds(spot);
	ALPHA = clamp(mix(0.35, 0.95, smoothstep(0.0, 0.30, deep)) * smoothstep(0.0, 0.03, deep) + foam, 0.0, 0.97);
	ROUGHNESS = mix(0.09, 0.22, far) + foam * 0.5;
	SPECULAR = 0.42;
	float glint = smoothstep(0.80, 0.86, texture(noise, spot / 0.9 + drift * 3.0).r * 0.5 + texture(noise, spot.yx / 0.7 - drift * 2.0).b * 0.5 + big.y * 0.35);
	EMISSION = vec3(1.0, 0.96, 0.85) * glint * 0.8 * near_;
}
