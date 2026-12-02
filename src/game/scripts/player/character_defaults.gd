class_name CharacterDefaults
extends RefCounted
## The one client source of the character tuning (R33): the code-scoped CONFIG_DEFAULTS entries read by the
## controller (`PlayerController`), the animation driver (`AnimDriver`) and the avatar (`AvatarBuilder`). Every value
## is the owner document's — checked against CONFIG_DEFAULTS.md by `tests/unit/player/test_character_defaults.gd`:
## - `walk_speed` / `run_speed` (CHARACTER_SYSTEM §2, [Confirmed]): the textured `walk` / `run` clips are solved
##   without foot sliding at exactly these speeds (`extras.ground_speed` of `anim_kid_a.glb`, F138);
## - `chr_anim_blend_time` (CHARACTER_SYSTEM §4, §4.2): cross-fade between clips, shorter along jump → fall → land;
## - `avatar_blink` (CHARACTER_SYSTEM §4.1): blink of the neutral face;
## - `chr_lod_distances` (CHARACTER_SYSTEM §4.2, PERFORMANCE_BUDGET §8): LOD0 → LOD1 → LOD2 → impostor of a textured
##   avatar (m from the camera).

const WALK_SPEED: float = 3.0
const RUN_SPEED: float = 5.5
const ANIM_BLEND_TIME: float = 0.15
const ANIM_BLEND_AIR: float = 0.1
const BLINK_EVERY: float = 3.4
const BLINK_TIME: float = 0.12
const LOD_DISTANCES: Array[float] = [8.0, 18.0, 30.0]
