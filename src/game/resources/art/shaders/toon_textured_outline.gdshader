// SPDX-License-Identifier: MIT — EduWorld first-party asset (ADR-0102, assets/LICENSES.md).
// Ink outline of the textured characters (F138; next pass of the `mat_chr_*` presets, DESIGN_SYSTEM §5.3): an
// inverted hull pushed along the skinned NORMAL (the vertex shader sees the posed mesh), as wide as the token width
// and growing a little with distance like `toon_outline.gdshader`; the global `outline_fade_distance` of the quality
// preset fades it out (PERFORMANCE_BUDGET §5 "Outline toon"). The per-instance `outline_scale` is 0 on the
// expression face (a decal 2.5 mm above the head: a hull there would draw a dark ring), 1 elsewhere. Explicit
// instance_index: the base pass of the same instance holds skin_tint (0) and hair_tint (1).
shader_type spatial;
render_mode unshaded, cull_front, depth_draw_opaque, shadows_disabled;

uniform vec4 outline_color : source_color;
uniform float outline_width;
global uniform float outline_fade_distance;
instance uniform float outline_scale : instance_index(2) = 1.0;

void vertex() {
	vec3 world = (MODEL_MATRIX * vec4(VERTEX, 1.0)).xyz;
	float dist = length(world - CAMERA_POSITION_WORLD);
	float width = outline_width * outline_scale * clamp(dist * 0.09, 0.7, 2.2);
	if (outline_fade_distance > 0.0) {
		width *= 1.0 - smoothstep(outline_fade_distance * 0.75, outline_fade_distance, dist);
	}
	VERTEX += normalize(NORMAL) * width;
}

void fragment() {
	ALBEDO = outline_color.rgb;
}
