// SPDX-License-Identifier: MIT — EduWorld first-party asset (ADR-0102, assets/LICENSES.md).
// Cel shader of the textured characters (F138, ADR-0107; CHARACTER_SYSTEM §4.2, DESIGN_SYSTEM §5.3): the same light
// bands as `toon.gdshader` (toon_steps, band_softness, shadow_tint, rim) on the colour of the shared atlas
// `chr_kit_a_albedo.png`. The atlas alpha is the paint mask: 1 = multiply by the avatar's colour, 0 = keep the
// atlas colour (eyes, highlights, blush, mouth). `tint_mode` of the preset says which colour: 0 = none (`chr_cloth`),
// 1 = skin tone (`chr_skin`), 2 = hair colour (`chr_hair`). The colours are per-instance parameters set by
// AvatarBuilder from the `avatar.*` tokens, so 40 avatars share the three materials (PERFORMANCE_BUDGET §8).
// No screen/depth texture, SSAO/SSR or specular: Mobile and Compatibility (Web) look the same (§4). The avatar does
// not receive the sun shadow (`shadows_disabled`): the layered parts (sleeves over arms, hair over head) striped
// themselves with shadow acne, and Compatibility has no sun shadow at all; it still casts one (blob shadow on Web).
// Every value comes
// from a generated preset (resources/art/generated/mat_chr_*.tres) or an instance parameter: no colour here (R32).
shader_type spatial;
render_mode cull_back, depth_draw_opaque, specular_disabled, shadows_disabled;

uniform sampler2D atlas : source_color, filter_linear_mipmap, repeat_disable;
uniform int tint_mode;
uniform float toon_steps;
uniform vec4 shadow_tint : source_color;
uniform float rim_strength;
uniform float band_softness;
instance uniform vec4 skin_tint : source_color, instance_index(0);
instance uniform vec4 hair_tint : source_color, instance_index(1);
// Lift of the expression face decal along its normal (m, per instance; 0 elsewhere): keeps the decal above the
// smoothed head at every LOD and distance (no depth fighting).
instance uniform float decal_lift : instance_index(3);

void vertex() {
	VERTEX += NORMAL * decal_lift;
}

void fragment() {
	vec4 texel = texture(atlas, UV);
	vec3 tint = tint_mode == 1 ? skin_tint.rgb : (tint_mode == 2 ? hair_tint.rgb : vec3(1.0));
	ALBEDO = texel.rgb * mix(vec3(1.0), tint, texel.a);
	ROUGHNESS = 1.0;
	SPECULAR = 0.0;
}

void light() {
	float steps = max(toon_steps, 1.0);
	float lit = clamp(dot(NORMAL, LIGHT), 0.0, 1.0) * ATTENUATION;
	float scaled = lit * steps;
	float soft = clamp(band_softness, 0.001, 0.5);
	float band = (floor(scaled) + smoothstep(0.5 - soft, 0.5 + soft, fract(scaled))) / steps;
	vec3 shade = mix(shadow_tint.rgb, vec3(1.0), clamp(band, 0.0, 1.0));
	float rim = pow(1.0 - clamp(dot(NORMAL, VIEW), 0.0, 1.0), 4.0) * rim_strength * smoothstep(0.0, 0.3, lit);
	DIFFUSE_LIGHT += LIGHT_COLOR * (shade + vec3(rim)) / PI;
}
