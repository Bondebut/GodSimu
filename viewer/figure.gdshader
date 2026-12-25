shader_type spatial;
render_mode cull_back;
// A god: cloth, metal, hair or skin of one colour, with light around the edge.

uniform sampler2DArray covers : filter_linear_mipmap, repeat_enable;
uniform vec4 tint : source_color = vec4(1.0);
uniform float glow = 0.0;
uniform float there = 1.0;

varying flat float layer;
varying float open;

void vertex() {
	layer = floor(UV2.x);
	open = UV2.y;
}

void fragment() {
	if (there < 0.99) { // comes and goes grain by grain
		float grain = fract(52.98 * fract(dot(FRAGCOORD.xy, vec2(0.0671, 0.00584))));
		if (grain > there) {
			discard;
		}
	}
	vec4 c = texture(covers, vec3(UV * (layer == 8.0 ? 5.0 : 2.2), layer));
	vec3 color = tint.rgb * COLOR.rgb * mix(1.0, c.r * 1.4, layer == 10.0 ? 0.25 : 0.7);
	ALBEDO = color * mix(0.5, 1.0, open);
	AO = open;
	AO_LIGHT_AFFECT = 0.4;
	METALLIC = layer == 9.0 ? 0.6 : 0.0;
	ROUGHNESS = layer == 9.0 ? 0.35 : 0.7;
	float rim = pow(1.0 - clamp(dot(NORMAL, VIEW), 0.0, 1.0), 3.0);
	EMISSION = tint.rgb * (glow * 0.55 + rim * 0.25);
}
