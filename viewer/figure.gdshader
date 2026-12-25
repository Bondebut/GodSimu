shader_type spatial;
render_mode cull_back, ambient_light_disabled;
// A god as an artist would paint it: light, half shade and shade each in a clear shape, cloth
// with needlework at its hem, metal that mirrors a painted sky, and a painted face.

uniform sampler2DArray covers : filter_linear_mipmap, repeat_enable;
uniform sampler2D face : filter_linear_mipmap, repeat_disable;
uniform vec4 tint : source_color = vec4(1.0);
uniform vec4 lining : source_color = vec4(1.0); // the inside of capes, skirts and coats
uniform vec4 thread : source_color = vec4(0.91, 0.74, 0.35, 1.0); // needlework
uniform vec4 eyes : source_color = vec4(0.3, 0.6, 0.4, 1.0);
uniform float glow = 0.0;
uniform bool outdoors = false; // where the air and the glow would wash it out
uniform float there = 1.0;
uniform int painted = 0; // 1 a woman's face, 2 a man's
uniform int stuff = 0; // 0 cloth, 1 hair, 2 skin, 3 gold, 4 a gem
uniform bool neck = false; // the head throws its shade on it
#include "res://pose.gdshaderinc"

varying flat float layer;
varying float open;
varying vec3 at;
varying vec3 way;

void vertex() {
	layer = floor(UV2.x);
	open = UV2.y;
	at = VERTEX;
	way = NORMAL;
	VERTEX = posed(VERTEX, UV);
}

float line(float from, float wide, float blur) {
	return 1.0 - smoothstep(wide - blur, wide + blur, abs(from));
}

// A vine with leaves in a band one high, repeating along it.
float vine(vec2 p, float blur) {
	float x = fract(p.x);
	float much = line(p.y - 0.5 - 0.22 * sin(x * TAU), 0.055, blur);
	for (int k = 0; k < 2; k++) {
		vec2 d = vec2(x - 0.25 - 0.5 * float(k), p.y - (k == 0 ? 0.36 : 0.64));
		d = vec2(d.x + d.y * (k == 0 ? 0.6 : -0.6), d.y) / vec2(0.15, 0.20);
		much = max(much, 1.0 - smoothstep(1.0 - blur * 5.0, 1.0 + blur * 5.0, length(d)));
	}
	return much * step(0.0, p.y) * step(p.y, 1.0);
}

void fragment() {
	if (there < 0.99) { // comes and goes grain by grain
		float grain = fract(52.98 * fract(dot(FRAGCOORD.xy, vec2(0.0671, 0.00584))));
		if (grain > there) {
			discard;
		}
	}
	vec3 color = tint.rgb * mix(vec3(1.0), COLOR.rgb, stuff == 2 ? 0.0 : 0.45);
	float sewn = 0.0;
	if (stuff == 0 && layer != 9.0) {
		color *= mix(0.93, 1.05, texture(covers, vec3(UV * (layer == 8.0 ? 5.0 : 2.2), layer)).r);
		color *= mix(vec3(0.74, 0.70, 0.86), vec3(1.06, 1.04, 1.0), smoothstep(0.25, 1.35, at.y)); // deeper to the ground
	}
	if (UV.y >= 40.0) { // a leaf: a rib, light at its tip and dark where the next one lies over it
		float along = UV.y - 40.0;
		color *= mix(0.50, 1.18, smoothstep(0.15, 0.95, along));
		color = mix(color, color * vec3(1.35, 1.25, 0.9), line(UV.x, 0.03, 0.03) * 0.8);
	} else if (UV.y >= 20.0) {
		bool inside = UV.y >= 30.0;
		float t = UV.y - (inside ? 30.0 : 20.0);
		bool wide = t >= 2.0;
		t -= wide ? 2.0 : 0.0;
		if (inside) {
			color = lining.rgb * mix(1.15, 0.55, smoothstep(0.85, 0.1, t));
			vec2 g = vec2(UV.x * 0.5, t * (wide ? 8.0 : 3.0));
			g.x += 0.5 * mod(floor(g.y), 2.0);
			vec2 c = abs(fract(g) - 0.5);
			float soft = clamp(fwidth(UV.x), 0.02, 0.3);
			color = mix(color, thread.rgb * 0.8, (1.0 - smoothstep(0.38 - soft, 0.38 + soft, pow(c.x, 0.5) + pow(c.y, 0.5))) * 0.55 * step(0.2, t));
		} else {
			float blur = clamp(fwidth(UV.x), 0.012, 0.5);
			float band = wide ? 0.085 : 0.15;
			float low = wide ? 0.885 : 0.74;
			float across = (t - low) / band;
			float soft = 1.0 - smoothstep(0.10, 0.45, blur);
			sewn = vine(vec2(UV.x, across), blur * 1.2) * soft;
			float edge = fwidth(across) + 0.02;
			sewn = max(sewn, line(across + 0.10, 0.05, edge));
			sewn = max(sewn, line(across - 1.10, 0.05, edge));
			vec2 d = vec2(abs(fract(UV.x) - 0.5) * 2.0, -0.22 - across); // points that rise from the band
			sewn = max(sewn, (1.0 - smoothstep(-blur, blur, d.x * 0.9 + abs(d.y - 0.35) * 1.5 - 0.42)) * soft);
			color = mix(color, color * 0.66, step(0.0, across + 0.10) * step(across, 1.10));
			// Flowers in the weave, seen only as the cloth's own sheen.
			vec2 g = vec2(UV.x, t * (wide ? 15.0 : 5.0));
			g.x += 0.5 * mod(floor(g.y), 2.0);
			vec2 c = abs(fract(g) - 0.5);
			float star = pow(c.x, 0.6) + pow(c.y, 0.6);
			color *= 1.0 + 0.20 * (1.0 - smoothstep(0.50 - blur, 0.50 + blur, star)) * soft * step(across, -0.6);
		}
	}
	if (stuff == 1) { // locks dark at the root and light at the tip, with a broken ring of light
		float around = atan(at.x, at.z + 0.02);
		float strand = 0.5 + 0.5 * sin(around * 46.0 + sin(at.y * 14.0) * 1.6);
		color *= mix(0.86, 1.05, strand);
		color *= mix(vec3(0.70, 0.62, 0.80), vec3(1.0), smoothstep(1.05, 1.60, at.y));
		color = mix(color, color * 1.25 + eyes.rgb * 0.10, smoothstep(1.50, 1.0, at.y));
		float ring = way.y + 0.13 * sin(around * 23.0) * sin(around * 9.0) - 0.45;
		float lit = smoothstep(0.13, 0.04, abs(ring)) * step(1.67, at.y);
		color = mix(color, min(color * 1.7 + vec3(0.16, 0.14, 0.15), vec3(1.0)), lit * 0.75);
		color = mix(color, vec3(1.0, 0.98, 0.95), smoothstep(0.045, 0.015, abs(ring - 0.01)) * step(1.67, at.y) * 0.55);
	}
	if (painted > 0 && at.z > 0.0) {
		vec2 spot = vec2(0.5 + at.x / 0.200, 0.5 - (at.y - 1.655) / 0.232);
		float side = float(painted - 1) * 0.5;
		vec2 to = vec2(side + clamp(spot.x, 0.002, 0.998) * 0.25, spot.y);
		vec4 ink = texture(face, to);
		vec4 iris = texture(face, to + vec2(0.25, 0.0));
		color *= mix(vec3(0.90, 0.74, 0.76), vec3(1.0), smoothstep(0.16, 0.42, spot.y)); // the shade of the fringe
		color = mix(color, pow(ink.rgb, vec3(2.2)), ink.a * mix(0.6, 1.0, step(0.45, ink.a)));
		color = mix(color, eyes.rgb * pow(iris.r, 1.6) * 1.9, iris.a * step(ink.g, 1.1));
	}
	if (neck && at.y > 1.36) {
		color *= mix(vec3(1.0), vec3(0.74, 0.55, 0.62), smoothstep(1.405, 1.425, at.y - abs(at.x) * 0.25));
	}
	if (stuff == 3 || layer == 9.0 && stuff == 0) { // a sky, a horizon and the ground, as metal shows them
		vec3 back = reflect(-VIEW, NORMAL);
		float h = back.y + 0.10 * back.x;
		vec3 dark = stuff == 3 ? vec3(0.55, 0.30, 0.13) : vec3(0.50, 0.53, 0.74);
		vec3 mirror = mix(dark * 1.5, dark, smoothstep(-0.75, -0.12, h));
		mirror = mix(mirror, stuff == 3 ? vec3(1.0, 0.86, 0.62) : vec3(0.80, 0.86, 1.0), smoothstep(-0.16, 0.06, h));
		mirror = mix(mirror, vec3(1.12), smoothstep(0.30, 0.55, h));
		float streak = NORMAL.x + 0.28; // light runs down what is round
		mirror += vec3(0.42) * smoothstep(0.16, 0.10, abs(streak)) * smoothstep(0.7, 0.3, abs(NORMAL.y));
		color = tint.rgb * mirror + vec3(1.0, 0.97, 0.90) * smoothstep(0.80, 0.90, h) * 0.45;
	}
	if (sewn > 0.0) {
		float shine = 0.75 + 0.45 * smoothstep(-0.2, 0.6, NORMAL.y + 0.3 * sin(at.x * 60.0 + at.y * 30.0));
		color = mix(color, thread.rgb * shine, clamp(sewn, 0.0, 1.0));
	}
	if (stuff == 4) {
		float deep = clamp(dot(NORMAL, VIEW), 0.0, 1.0);
		color = mix(tint.rgb * 0.45, tint.rgb * 1.3 + 0.15, pow(deep, 2.0));
		EMISSION = tint.rgb * 0.35;
	}
	if (outdoors) {
		color = pow(max(color, vec3(0.0)), vec3(1.25)) * 0.88;
	}
	ALBEDO = color;
	METALLIC = 0.0;
	ROUGHNESS = 0.8;
	SPECULAR = 0.1;
	float rim = 1.0 - clamp(dot(NORMAL, VIEW), 0.0, 1.0);
	rim = smoothstep(0.66, 0.74, rim) * smoothstep(-0.2, 0.5, NORMAL.y + abs(NORMAL.x) * 0.6);
	EMISSION += (color * 0.35 + eyes.rgb * 0.10) * rim * (painted > 0 ? 0.3 : 1.0);
	if (glow > 0.0) {
		ALBEDO = vec3(0.0);
		EMISSION = mix(tint.rgb * 1.15, vec3(1.0, 0.99, 0.95), pow(clamp(dot(NORMAL, VIEW), 0.0, 1.0), 2.0) * 0.55) * glow * (outdoors ? 2.0 : 1.0);
	}
	if (painted > 0) { // a face is lit as one flat thing
		NORMAL = normalize(mix(NORMAL, normalize((VIEW_MATRIX * MODEL_MATRIX * vec4(0.0, 0.25, 1.0, 0.0)).xyz), 0.72));
	}
}

void light() {
	float k = dot(NORMAL, LIGHT);
	float hidden = smoothstep(0.30, 0.62, open);
	float lit = smoothstep(0.03, 0.09, k) * mix(0.45, 1.0, hidden) * ATTENUATION;
	float half_ = smoothstep(-0.42, -0.30, k) * mix(0.6, 1.0, hidden);
	bool skin = stuff == 2;
	vec3 warm = LIGHT_COLOR / max(max(LIGHT_COLOR.r, LIGHT_COLOR.g), max(LIGHT_COLOR.b, 0.001));
	vec3 deep = layer == 9.0 ? vec3(0.52, 0.50, 0.70) : skin ? vec3(0.68, 0.44, 0.50) : vec3(0.36, 0.32, 0.56);
	bool steel = layer == 9.0 || stuff == 3;
	vec3 shade = steel ? vec3(0.74, 0.72, 0.86) : skin ? vec3(0.86, 0.62, 0.64) : vec3(0.56, 0.49, 0.72);
	vec3 much = mix(mix(deep, shade, half_), vec3(0.96 + 0.10 * k), lit);
	DIFFUSE_LIGHT += (LIGHT_IS_DIRECTIONAL ? warm : LIGHT_COLOR / PI * 0.3) * much;
	if (stuff == 0 && layer != 9.0) { // a sheen on satin
		SPECULAR_LIGHT += warm * ALBEDO * smoothstep(0.80, 0.96, dot(normalize(LIGHT + VIEW), NORMAL)) * lit * 0.30;
	} else if (stuff >= 3 || layer == 9.0) {
		SPECULAR_LIGHT += warm * smoothstep(0.955, 0.975, dot(normalize(LIGHT + VIEW), NORMAL)) * 0.8;
	}
}
