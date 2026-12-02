class_name FootstepEmitter
extends Node
## F137 footsteps (F137-AC-28; STUDENT_GAME_UX §8a): very quiet steps of the student's OWN character only (added by
## PlayerController of the local player — never another player or an NPC), at the cadence of the `walk` / `run` clips
## while it moves on the ground, alternating three variants (grass in the zones, stone on the paved Hub/Exam/Arena).
## On by default at the Medium/High presets, off at Low; the "Tiếng bước chân" switch of Cài đặt → Âm thanh applies at
## once (Settings.footsteps_enabled). Plays through AudioDirector (volume, background, exam rules) — no player here.

## Seconds between two steps when walking / running (half a cycle of the `walk` / `run` clips).
const WALK_INTERVAL: float = 0.5
const RUN_INTERVAL: float = 0.32
## Below this horizontal speed (m/s) the character stands.
const MIN_SPEED: float = 0.3
## Areas paved with stone (the rest of the world is grass).
const STONE_AREAS: PackedStringArray = ["main_hub", "exam_zone", "arena"]
const GRASS: Array[StringName] = [&"footstep_grass_a", &"footstep_grass_b", &"footstep_grass_c"]
const STONE: Array[StringName] = [&"footstep_stone_a", &"footstep_stone_b", &"footstep_stone_c"]

## The body that walks (the parent CharacterBody3D by default).
var body: CharacterBody3D = null
## Run speed of the controller (m/s): at or above it the run cadence is used.
var run_speed: float = CharacterDefaults.RUN_SPEED
## Steps due at the cadence and steps actually played (tests).
var due: int = 0
var steps: int = 0
var _clock: float = 0.0
var _index: int = 0


func _ready() -> void:
	name = "FootstepEmitter"
	if body == null:
		body = get_parent() as CharacterBody3D


func _physics_process(delta: float) -> void:
	if body == null:
		return
	tick(delta, Vector2(body.velocity.x, body.velocity.z).length(), body.is_on_floor())


## One frame: `speed` m/s on the ground (`grounded`) — returns the step event played this frame, or &"".
func tick(delta: float, speed: float, grounded: bool) -> StringName:
	if not grounded or speed < MIN_SPEED or not enabled():
		_clock = 0.0
		return &""
	_clock += delta
	var interval: float = RUN_INTERVAL if speed >= run_speed * 0.9 else WALK_INTERVAL
	if _clock < interval:
		return &""
	_clock = 0.0
	due += 1
	var set_of: Array[StringName] = STONE if String(AppState.current_zone) in STONE_AREAS else GRASS
	var event: StringName = set_of[_index % set_of.size()]
	_index += 1
	if AudioDirector.play(event):
		steps += 1
		return event
	return &""


## The switch of Cài đặt (or the preset default when never set).
static func enabled() -> bool:
	return Settings.footsteps_enabled()
