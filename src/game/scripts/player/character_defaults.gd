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
##   avatar (m from the camera);
## - `camera_distance` (CHARACTER_SYSTEM §3, [Confirmed]): distance the student chooses with the wheel, 4–8 m, default 6;
## - `camera_pitch` (CHARACTER_SYSTEM §3): pitch of the third-person camera, −10° … −55° (never from below);
## - `camera_collision_margin` (CHARACTER_SYSTEM §3, F148 [Proposed]): radius of the sphere the SpringArm3D sweeps on
##   `camera_block` (the camera centre keeps this distance from every visible surface) and of the touch test that hides
##   the local avatar — the `margin` the F062 SpringArm already had;
## - `chr_idle_fidget` (CHARACTER_SYSTEM §4.3): seconds standing still before a character looks around, picked in the range;
## - `npc_notice_distance`, `npc_turn_speed`, `npc_greet_cooldown` (CHARACTER_SYSTEM §4.3): an NPC turns to and greets
##   the student within the first distance and goes back to its place past the second.

const WALK_SPEED: float = 3.0
const RUN_SPEED: float = 5.5
const ANIM_BLEND_TIME: float = 0.15
const ANIM_BLEND_AIR: float = 0.1
const BLINK_EVERY: float = 3.4
const BLINK_TIME: float = 0.12
const LOD_DISTANCES: Array[float] = [8.0, 18.0, 30.0]
const CAMERA_DISTANCE_MIN: float = 4.0
const CAMERA_DISTANCE_MAX: float = 8.0
const CAMERA_DISTANCE_DEFAULT: float = 6.0
const CAMERA_PITCH_MIN_DEG: float = -55.0
const CAMERA_PITCH_MAX_DEG: float = -10.0
const CAMERA_COLLISION_MARGIN: float = 0.2
const IDLE_FIDGET_MIN: float = 7.0
const IDLE_FIDGET_MAX: float = 12.0
const NPC_NOTICE_DISTANCE: float = 4.0
const NPC_FORGET_DISTANCE: float = 6.0
const NPC_TURN_SPEED: float = 4.0
const NPC_GREET_COOLDOWN: float = 30.0
