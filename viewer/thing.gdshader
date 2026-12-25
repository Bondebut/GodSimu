shader_type spatial;
render_mode cull_back;
// Whatever is solid. The second pair of coordinates tells which surface covers it and how
// much of the sky it sees, and the colour's alpha how little it glows.

uniform sampler2DArray covers : filter_linear_mipmap_anisotropic, repeat_enable;
uniform vec4 tint : source_color = vec4(1.0); // of what is made of cloth
uniform float still = 1.0; // 0 for what walks, or waves
uniform float flag = 0.0;
global uniform float snow;

varying flat float layer;
varying float open;
varying vec3 way;

const float REPEAT[11] = float[](0.9, 0.42, 0.42, 0.36, 0.36, 0.25, 0.9, 0.7, 0.16, 0.5, 0.2);

void vertex() {
	layer = floor(UV2.x);
	open = UV2.y;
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
	way = normalize((MODEL_MATRIX * vec4(NORMAL, 0.0)).xyz);
}

void fragment() {
	vec4 c = texture(covers, vec3(UV / REPEAT[int(layer)], layer));
	vec3 color = mix(vec3(dot(COLOR.rgb, vec3(0.3, 0.59, 0.11))), COLOR.rgb, 0.76) * c.r * (layer == 10.0 ? 1.1 : 1.9); // sun and rain have bleached it
	if (layer == 10.0) {
		color *= tint.rgb;
	}
	float white = smoothstep(0.35, 0.75, way.y) * smoothstep(0.05, 0.5, snow) * smoothstep(0.35, 0.7, open) * still;
	ALBEDO = mix(color * mix(0.45, 1.0, open), vec3(0.42, 0.45, 0.50), white * 0.9);
	NORMAL_MAP = vec3(c.g, 1.0 - c.b, 1.0);
	NORMAL_MAP_DEPTH = mix(1.0, 0.3, white);
	ROUGHNESS = c.a;
	METALLIC = layer == 9.0 ? 0.75 : 0.0;
	SPECULAR = 0.35;
	AO = open;
	AO_LIGHT_AFFECT = 0.35;
	EMISSION = COLOR.rgb * (1.0 - COLOR.a) * 1.5 * (0.88 + 0.12 * sin(TIME * 9.0) * sin(TIME * 5.3));
}
