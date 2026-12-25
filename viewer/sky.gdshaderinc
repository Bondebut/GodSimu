// The shadows of clouds that drift over the land.
uniform sampler2D clouds : filter_linear_mipmap, repeat_enable;

float under_clouds(vec2 at) {
	vec2 drift = vec2(TIME * 0.0016, TIME * 0.0007);
	float thick = texture(clouds, at / 74.0 + drift).a * 0.7 + texture(clouds, at / 31.0 + drift * 1.6).a * 0.3;
	return mix(1.0, 0.80, smoothstep(0.53, 0.64, thick));
}
