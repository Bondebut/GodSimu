shader_type spatial;
render_mode unshaded, cull_disabled, depth_draw_never, blend_add, shadows_disabled, fog_disabled;
// The shield over a town: hardly there in the middle, bright at the rim.

varying vec3 at;

void vertex() {
	at = VERTEX;
}

void fragment() {
	float rim = pow(1.0 - abs(dot(NORMAL, VIEW)), 2.6);
	float band = 0.5 + 0.5 * sin(at.y * 9.0 - TIME * 1.6 + sin(at.x * 3.0 + TIME) + sin(at.z * 3.0));
	ALBEDO = vec3(0.45, 0.72, 1.0) * (0.012 + rim * (0.4 + 0.25 * band));
	ALPHA = 1.0;
}
