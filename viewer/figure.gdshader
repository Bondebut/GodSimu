shader_type spatial;
render_mode cull_back, ambient_light_disabled;
// A god as an artist would draw it: two tones of one colour, a shine across the hair and a
// painted face.

uniform sampler2DArray covers : filter_linear_mipmap, repeat_enable;
uniform sampler2D face : filter_linear_mipmap, repeat_disable;
uniform vec4 tint : source_color = vec4(1.0);
uniform vec4 eyes : source_color = vec4(0.3, 0.6, 0.4, 1.0);
uniform float glow = 0.0;
uniform float there = 1.0;
uniform int painted = 0; // 1 a woman's face, 2 a man's
uniform bool hair = false;
uniform bool neck = false; // the head throws its shade on it

varying flat float layer;
varying float open;
varying vec3 at;
varying vec3 way;

void vertex() {
	layer = floor(UV2.x);
	open = UV2.y;
	at = VERTEX;
	way = NORMAL;
}

void fragment() {
	if (there < 0.99) { // comes and goes grain by grain
		float grain = fract(52.98 * fract(dot(FRAGCOORD.xy, vec2(0.0671, 0.00584))));
		if (grain > there) {
			discard;
		}
	}
	vec4 c = texture(covers, vec3(UV * (layer == 8.0 ? 5.0 : 2.2), layer));
	vec3 color = tint.rgb * mix(vec3(1.0), COLOR.rgb, 0.5) * mix(1.0, c.r * 1.3, layer == 10.0 ? 0.0 : 0.4);
	if (hair) { // a ring of light, broken by the locks
		float ring = way.y + 0.10 * sin(at.x * 160.0) - 0.42;
		color = mix(color, min(color * 1.9 + 0.12, vec3(1.0)), smoothstep(0.10, 0.05, abs(ring)) * step(1.6, at.y) * 0.75);
		color *= mix(0.80, 1.0, smoothstep(1.2, 1.62, at.y));
	}
	if (painted > 0 && at.z > 0.0) {
		vec2 spot = vec2(0.5 + at.x / 0.200, 0.5 - (at.y - 1.655) / 0.232);
		float side = float(painted - 1) * 0.5;
		vec4 ink = texture(face, vec2(side + clamp(spot.x, 0.002, 0.998) * 0.25, spot.y));
		vec4 iris = texture(face, vec2(side + 0.25 + clamp(spot.x, 0.002, 0.998) * 0.25, spot.y));
		color = mix(color, pow(ink.rgb, vec3(2.2)), ink.a);
		color = mix(color, eyes.rgb * pow(iris.r, 1.6) * 1.9, iris.a * step(ink.g, 1.1));
	}
	if (neck && at.y > 1.40) {
		color *= vec3(0.78, 0.62, 0.68);
	}
	ALBEDO = color;
	METALLIC = 0.0;
	ROUGHNESS = layer == 9.0 ? 0.35 : 0.8;
	SPECULAR = layer == 9.0 ? 0.8 : 0.1;
	float rim = smoothstep(0.62, 0.80, 1.0 - clamp(dot(NORMAL, VIEW), 0.0, 1.0));
	EMISSION = tint.rgb * glow * 0.8 + color * rim * 0.22;
	if (painted > 0) { // a face is lit as one flat thing
		NORMAL = normalize(mix(NORMAL, normalize((VIEW_MATRIX * MODEL_MATRIX * vec4(0.0, 0.25, 1.0, 0.0)).xyz), 0.72));
	}
}

void light() {
	float facing = smoothstep(0.02, 0.10, dot(NORMAL, LIGHT)) * mix(0.55, 1.0, smoothstep(0.35, 0.7, open));
	vec3 warm = LIGHT_COLOR / max(max(LIGHT_COLOR.r, LIGHT_COLOR.g), max(LIGHT_COLOR.b, 0.001));
	DIFFUSE_LIGHT += (LIGHT_IS_DIRECTIONAL ? warm : LIGHT_COLOR / PI * 0.3) * mix(vec3(0.62, 0.50, 0.70), vec3(1.0), facing * ATTENUATION);
	if (layer == 9.0) {
		SPECULAR_LIGHT += warm * smoothstep(0.90, 0.95, dot(normalize(LIGHT + VIEW), NORMAL)) * 0.5;
	}
}
