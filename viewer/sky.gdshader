shader_type sky;
// A blue sky with heaps of white cloud, painted in two tones, over a sea that goes on.

uniform float gloom = 0.0;

float roll(float n) {
	return fract(sin(n * 127.1) * 43758.5453);
}

// One bank of heaped clouds round the sky: how much there is here, and how light it is.
vec2 bank(vec2 at, float many, float seed, float low, float high) {
	vec2 found = vec2(0.0);
	float cell = floor(at.x);
	for (float side = -1.0; side <= 1.0; side += 1.0) {
		float who = mod(cell + side, many) + seed;
		vec2 foot = vec2(cell + side + 0.5 + (roll(who) - 0.5) * 0.7, mix(low, high, roll(who + 3.7)));
		float size = mix(0.45, 1.0, roll(who + 9.1));
		vec2 p = (at - foot) / size;
		if (abs(p.x) > 1.1 || p.y > 0.9 || p.y < -0.12) {
			continue;
		}
		for (float k = 0.0; k < 9.0; k += 1.0) {
			float x = (k - 4.0) * 0.19;
			float r = (0.12 + 0.22 * roll(who * 3.0 + k)) * (1.0 - 0.75 * x * x);
			vec2 off = p - vec2(x, r * 0.55 + 0.22 * roll(who + k * 5.0) * (1.0 - abs(x)));
			float in_ = smoothstep(r, r - 0.025, length(off)) * smoothstep(-0.05, 0.05, p.y + 0.02 * sin(p.x * 21.0));
			float light = smoothstep(-0.30, -0.05, dot(off / r, vec2(-0.42, 0.90)));
			light = mix(light * 0.8, 1.0, smoothstep(0.55, 0.62, dot(off / r, vec2(-0.42, 0.90))));
			found = mix(found, vec2(1.0, light), in_);
		}
	}
	return found;
}

void sky() {
	float up = max(EYEDIR.y, 0.0);
	vec3 haze = vec3(0.66, 0.90, 0.98);
	vec3 color = mix(vec3(0.40, 0.78, 1.0), vec3(0.06, 0.32, 0.86), pow(up, 0.6));
	color = mix(haze, color, smoothstep(0.0, 0.16, up));
	float around = atan(EYEDIR.x, EYEDIR.z) / TAU + 0.5;
	vec2 far = bank(vec2(around * 28.0, up * 4.4), 28.0, 31.0, 0.08, 0.35);
	vec2 near = bank(vec2(around * 14.0 + 0.4, up * 2.2), 14.0, 7.0, 0.26, 0.85);
	color = mix(color, mix(vec3(0.62, 0.82, 0.98), vec3(0.95, 0.99, 1.0), far.y), far.x * 0.75);
	color = mix(color, mix(vec3(0.72, 0.84, 1.02), vec3(1.12, 1.10, 1.06), near.y), near.x);
	if (EYEDIR.y < 0.0) {
		color = mix(haze, vec3(0.10, 0.50, 0.70), smoothstep(0.0, -0.10, EYEDIR.y));
	}
	COLOR = mix(color * 1.25, vec3(0.42, 0.48, 0.55), gloom * 0.8);
}
