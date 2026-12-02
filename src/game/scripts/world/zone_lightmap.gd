@tool
class_name ZoneLightmap
extends LightmapGI
## Baked light of a zone's static pieces (F140 T025; WORLD_RENDERING §7, `lightmap_texel_size` at import): the sun stays
## realtime (bake mode dynamic: its toon bands and the character shadows), the lightmap keeps the indirect light. The
## bake environment is the zone's ambient token (`light.ambient.*`, Art3dTokens) instead of the procedural sky — the
## zone's ambient has no sky contribution, so a sky-lit bake made the lightmapped pieces darker than the rest of the
## zone. Set in the editor too (@tool) because the bake runs there (LightmapGI "Bake Lightmaps", output `Zone.lmbake`).


func _ready() -> void:
	environment_mode = LightmapGI.ENVIRONMENT_MODE_CUSTOM_COLOR
	environment_custom_color = Art3dTokens.LIGHT_AMBIENT_COLOR
	environment_custom_energy = Art3dTokens.LIGHT_AMBIENT_ENERGY
