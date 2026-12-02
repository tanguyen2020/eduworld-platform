// SPDX-License-Identifier: MIT — EduWorld first-party asset (ADR-0102, assets/LICENSES.md).
// Cel shader of the imported environment kits (F140, ADR-0107; WORLD_RENDERING §7, §8.5, DESIGN_SYSTEM §5.3): the
// same light bands as `toon.gdshader` (toon_steps, band_softness, shadow_tint, rim) on the colour of the kit's zone
// atlas (`env_playground_a_albedo.png`: flat token cells and token gradients, drawn by build_playground.py). One
// shared material per kit, matched by glTF material name at import. Receives the realtime sun shadow (Mobile) and the
// baked LightmapGI light (the static parts; the lightmap is ambient/indirect light, so the toon bands of the sun stay).
// No screen/depth texture, SSAO/SSR or specular: Mobile and Compatibility (Web) look the same (PERFORMANCE_BUDGET §4).
// Every value comes from the generated preset (resources/art/generated/mat_env_*.tres): no colour here (R32).
shader_type spatial;
render_mode cull_back, depth_draw_opaque, specular_disabled;

uniform sampler2D atlas : source_color, filter_linear_mipmap, repeat_disable;
uniform float toon_steps;
uniform vec4 shadow_tint : source_color;
uniform float rim_strength;
uniform float band_softness;

void fragment() {
	ALBEDO = texture(atlas, UV).rgb;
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
