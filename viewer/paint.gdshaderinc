// Light as a painter would lay it on: what faces the sun is light all over, and what
// turns away falls into a soft shade in one short step.
void light() {
	float facing = smoothstep(-0.12, 0.38, dot(NORMAL, LIGHT));
	DIFFUSE_LIGHT += LIGHT_COLOR / PI * ATTENUATION * facing;
}
