// How a god stands: the weight on one leg, the feet apart, and cloth that stirs.
uniform bool stands = false;

vec3 posed(vec3 p, vec2 cloth) {
	if (!stands) {
		return p;
	}
	float hip = exp(-pow((p.y - 0.92) / 0.22, 2.0));
	float down = smoothstep(1.0, 0.1, p.y);
	p.x += sign(p.x) * smoothstep(0.0, 0.03, abs(p.x)) * 0.024 * down + 0.026 * hip - 0.030 * down;
	p.z += 0.045 * down * smoothstep(0.02, 0.10, p.x) - 0.020 * hip;
	float hem = cloth.y >= 20.0 && cloth.y < 34.0 ? fract(cloth.y / 10.0 - 0.0) * 10.0 : 0.0;
	hem = hem >= 2.0 ? hem - 2.0 : 0.0; // only capes and coats
	p.z -= hem * hem * (0.05 + 0.02 * sin(TIME * 1.7 + p.x * 7.0)) * step(p.z, 0.0);
	p.x += hem * hem * 0.018 * sin(TIME * 1.3 + p.y * 4.0) * step(p.z, 0.0);
	return p;
}
