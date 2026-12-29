class_name AnimDriver
extends Node
## One animation state machine for an avatar (F062-AC-03, CHARACTER_SYSTEM §4): states chosen from the body's
## velocity and floor contact only (no input or game logic) — Idle / Walk / Run on the ground, Jump while going up,
## Fall when coming down (or after a few frames off a ledge), Land on touching the ground again — plus Sit and the
## one-shot Emote (F070-AC-20) and actions (Interact, PickUp, Open, TouchBoard, Cheer, Think, SadGentle, Nod,
## ShakeHead): a one-shot plays once, then the driver returns to Locomotion when the clip ends or the body moves.
## Builds the AnimationTree state machine in code; every transition cross-fades `chr_anim_blend_time`
## (`CharacterDefaults`: 0.15 s, 0.1 s along jump → fall → land).
## Clips (F138, CHARACTER_SYSTEM §4.2): every `kid_base` avatar plays the 22 clips of `anim_kid_a.glb` — the textured
## avatar (AvatarBuilder.textured) as solved (TexturedKit.clips), the F068 code avatar of the release adapted to its
## rest (TexturedKit.clips_for_rig: F138 hybrid, coordinator decision 2026-12-03 [Confirmed — owner giao quyết định]).
## Walk / run play at time scale = real speed / (`extras.ground_speed` × body proportion along Z) so the feet do not
## slide; one-shots follow their `extras.face` expression timeline. Without the clip set on the client: the F068 baked
## clips of the `kid_base` rig (KidSkeleton.clip_path; new states borrow the closest F068 clip), and a body without
## that rig keeps the PLACEHOLDER bob clips (AGENTS R17). Each state shows a facial expression on the AvatarBuilder
## (EXPRESSION_FOR_STATE; an emote shows its ItemVisual.expression, default happy). Used by the Player, remote players
## and the previews.
## Life (CHARACTER_SYSTEM §4.3): after standing still `chr_idle_fidget` seconds the character looks around once (never
## with "Giảm chuyển động"); `talk` loops while an NPC speaks (NpcAnchor). Both are baked F068 clips of the `kid_base`
## rig beside the clip set.

signal emote_started(emote_id: String)
signal emote_finished(emote_id: String)

const IDLE: StringName = &"idle"
const WALK: StringName = &"walk"
const RUN: StringName = &"run"
const JUMP: StringName = &"jump"
const FALL: StringName = &"fall"
const LAND: StringName = &"land"
const SIT: StringName = &"sit"
const EMOTE: StringName = &"emote"
## Locomotion states sent by the server for remote players (`hub.snapshot.updated` `a`).
const STATES: Array[StringName] = [&"idle", &"walk", &"run", &"jump"]
## F138 states of CHARACTER_SYSTEM §4 beyond the F062 locomotion.
const EXTRA_STATES: Array[StringName] = [&"fall", &"land", &"sit"]
## F138 one-shot actions (CHARACTER_SYSTEM §4.2 clip table).
const ACTIONS: Array[StringName] = [&"interact", &"pick_up", &"open", &"touch_board", &"cheer", &"think", &"sad_gentle",
	&"nod", &"shake_head"]
## Life clips of CHARACTER_SYSTEM §4.3 (baked F068 clips, KidSkeleton.clip_path): the loop of a speaking NPC and the
## one-shot fidget of a long idle.
const TALK: StringName = &"talk"
const LOOK_AROUND: StringName = &"look_around"
const LIFE: Array[StringName] = [&"talk", &"look_around"]
## States a remote player may be put in (`set_locomotion`).
const REMOTE_STATES: Array[StringName] = [&"idle", &"walk", &"run", &"jump", &"fall", &"sit"]
const LIBRARY: StringName = &"avatar"
## F068: facial expression per state (display only) and of an emote without its own.
const EXPRESSION_FOR_STATE: Dictionary = {
	&"idle": "neutral", &"walk": "neutral", &"run": "trying", &"jump": "surprised", &"fall": "surprised",
	&"land": "trying", &"sit": "neutral", &"emote": "happy",
}
const EMOTE_EXPRESSION: String = "happy"
## Airborne frames (vertical speed ≤ 0) before a walk off a ledge becomes Fall (a step down stays on its feet).
const FALL_AFTER_FRAMES: int = 4
## Transitions cross-faded with the short air blend (`chr_anim_blend_time` "nhảy → rơi → tiếp đất 0,1").
const AIR_TRANSITIONS: Array = [[&"jump", &"fall"], [&"fall", &"land"], [&"jump", &"land"]]
## Walk / run time scale limits (very slow joystick speeds keep a readable gait).
const TIME_SCALE_MIN: float = 0.35
const TIME_SCALE_MAX: float = 1.6
## F068 clip borrowed by a new state when the textured clip set is not on the client.
const FALLBACK_CLIPS: Dictionary = {
	&"fall": &"jump", &"land": &"idle", &"sit": &"idle", &"interact": &"wave", &"pick_up": &"thank", &"open": &"wave",
	&"touch_board": &"wave", &"cheer": &"celebrate", &"think": &"idle", &"sad_gentle": &"apologize", &"nod": &"thank",
	&"shake_head": &"apologize",
}
## Length of a borrowed one-shot (s) when the F068 clip is a loop (land / think on the idle clip).
const FALLBACK_ONE_SHOT: float = 0.4
## PLACEHOLDER clips: [length s, bob height m, loop].
const PLACEHOLDER_CLIPS: Dictionary = {
	&"idle": [1.6, 0.02, true], &"walk": [0.6, 0.06, true], &"run": [0.4, 0.1, true], &"jump": [0.5, 0.15, false],
}
## PLACEHOLDER emote clip (R17): three hops of the greybox body until the OQ-16 emote set ships.
const PLACEHOLDER_EMOTE_LENGTH: float = 1.2
const PLACEHOLDER_EMOTE_HOPS: int = 3
const PLACEHOLDER_EMOTE_HEIGHT: float = 0.12

## Horizontal speeds (m/s) separating idle/walk and walk/run.
@export var walk_threshold: float = 0.2
@export var run_threshold: float = 3.5
@export var animation_player: AnimationPlayer = null
@export var animation_tree: AnimationTree = null
## Node animated by the placeholder clips (relative to the AnimationPlayer root).
@export var bob_track: String = "Bob:position:y"
## A long idle plays `look_around` (off for a character whose owner chooses its gestures).
@export var fidgets: bool = true

var state: StringName = IDLE
## Emote being played ("" when in Locomotion) and the time left of its clip.
var emote_id: String = ""
var emote_time_left: float = 0.0
## Time left of the one-shot being played (emote, action, land).
var action_time_left: float = 0.0
## Avatar whose face follows the state (the AnimationPlayer root when it is an AvatarBuilder).
var face: AvatarBuilder = null
## True when the clips are the rig clips (F068 baked or F138 kit clips), not the placeholders.
var rig_clips: bool = false
## F138: true when the clips are the clip set `anim_kid_a` (textured or F068 code avatar).
var kit_clips: bool = false
## clip name → Animation of the clip set used by this avatar (as solved, or adapted to the F068 rest); empty otherwise.
var kit: Dictionary = {}
var _airborne_frames: int = 0
var _face_events: Array = []
var _clip_time: float = 0.0
var _idle_time: float = 0.0
var _fidget_at: float = 0.0


func _ready() -> void:
	_fidget_at = next_fidget()
	if animation_player != null:
		face = animation_player.get_node_or_null(animation_player.root_node) as AvatarBuilder
	if animation_player != null and not animation_player.has_animation_library(LIBRARY):
		var rig: Node = animation_player.get_node_or_null(animation_player.root_node)
		var library: AnimationLibrary = null
		if rig != null and rig.get_node_or_null(KidSkeleton.SKELETON_PATH) is Skeleton3D:
			kit = TexturedKit.clips() if face != null and face.textured else TexturedKit.clips_for_rig(KidSkeleton.BONE_REST,
					KidSkeleton.ARM_REST_SPREAD_DEG)
			library = build_kit_library(kit, bob_track)
			kit_clips = library != null
			if library == null:
				kit = {}
				library = build_rig_library(bob_track)
		rig_clips = library != null
		animation_player.add_animation_library(LIBRARY, library if library != null else build_placeholder_library(bob_track))
	if animation_tree != null and animation_player != null:
		animation_tree.anim_player = animation_tree.get_path_to(animation_player)
		animation_tree.tree_root = build_state_machine()
		animation_tree.active = true


func _process(delta: float) -> void:
	advance(delta)


## One frame of the driver (called by `_process`; tests call it directly): the one-shot clock, then the fidget clock.
func advance(delta: float) -> void:
	advance_action(delta)
	if state != IDLE or not fidgets or not rig_clips or Settings.reduce_motion:
		_idle_time = 0.0
		return
	_idle_time += delta
	if _idle_time >= _fidget_at:
		_idle_time = 0.0
		_fidget_at = next_fidget()
		play_action(LOOK_AROUND)


## Seconds of idle before the next fidget: a new value each time, so characters side by side do not move in step.
static func next_fidget() -> float:
	return randf_range(CharacterDefaults.IDLE_FIDGET_MIN, CharacterDefaults.IDLE_FIDGET_MAX)


## F062-AC-03: pure mapping velocity → state.
static func state_for(velocity: Vector3, on_floor: bool, walk_speed: float, run_speed: float) -> StringName:
	if not on_floor:
		return JUMP
	var speed: float = Vector2(velocity.x, velocity.z).length()
	if speed >= run_speed:
		return RUN
	if speed >= walk_speed:
		return WALK
	return IDLE


## AnimationTree parameter of the time scale of a locomotion state (walk / run).
static func time_scale_param(s: StringName) -> String:
	return "parameters/%s/speed/scale" % s


## Called every physics frame by the controller; switches the state machine when the state changes. A one-shot
## (emote, action, landing) keeps playing while the body stands still and is interrupted as soon as it moves or
## leaves the floor.
func update(velocity: Vector3, on_floor: bool) -> StringName:
	var speed: float = Vector2(velocity.x, velocity.z).length()
	_set_time_scales(speed)
	var ground: StringName = state_for(velocity, true, walk_threshold, run_threshold)
	var next: StringName = state
	if not on_floor:
		if velocity.y > 0.0 and state != FALL:
			next = JUMP
			_airborne_frames = 0
		else:
			_airborne_frames += 1
			if state == JUMP or state == FALL or _airborne_frames >= FALL_AFTER_FRAMES:
				next = FALL
	else:
		_airborne_frames = 0
		if state == JUMP or state == FALL:
			next = LAND if ground == IDLE and kit_clips else ground
		elif _is_one_shot(state) or state == SIT:
			next = state if ground == IDLE else ground
		else:
			next = ground
	if next == state:
		return state
	if state == EMOTE:
		_end_emote(next)
		return state
	_travel(next)
	return state


## F092: a remote player's locomotion state as sent by the server (`idle`, `walk`, `run`, `jump`; F138 also `fall`,
## `sit`; anything else → idle). A one-shot keeps playing until it ends or the player moves, as for the local player.
func set_locomotion(anim_name: String) -> StringName:
	var next: StringName = StringName(anim_name) if StringName(anim_name) in REMOTE_STATES else IDLE
	if state == EMOTE:
		if next != IDLE:
			_end_emote(next)
		return state
	if _is_one_shot(state) and next == IDLE:
		return state
	if (state == JUMP or state == FALL) and next == IDLE and kit_clips:
		next = LAND  # as `update` does for the local player
	if next != state:
		_travel(next)
	return state


## Real speed over the ground of a character moved from outside (remote player, turning NPC): the walk / run time scale
## of the next frames, so its feet do not slide. `update` does it for the local player.
func set_ground_speed(speed: float) -> void:
	_set_time_scales(speed)


## §4.3: the speaking loop of an NPC; ends with `stop_talking` or any other state.
func start_talking() -> void:
	if state == EMOTE:
		_end_emote(TALK)
	elif state != TALK:
		_travel(TALK)


func stop_talking() -> void:
	if state == TALK:
		_travel(IDLE)


## F070-AC-20: plays the emote `id` once — its kit clip (ItemVisual.textured_clip) when the avatar plays the clip set,
## else `clip` (or the placeholder) — then Locomotion. False for an empty id.
func play_emote(id: String, clip: Animation = null) -> bool:
	if id.is_empty():
		return false
	var visual: ItemVisual = ItemVisual.load_item(id)
	var source: Animation = clip
	if kit_clips and visual != null and not String(visual.textured_clip).is_empty():
		var from_kit: Animation = kit.get(visual.textured_clip) as Animation
		if from_kit != null:
			source = from_kit
	var anim: Animation = source.duplicate() as Animation if source != null else build_placeholder_emote(bob_track)
	if source != null and source.has_meta(&"face"):
		anim.set_meta(&"face", source.get_meta(&"face"))
	anim.loop_mode = Animation.LOOP_NONE
	if animation_player != null and animation_player.has_animation_library(LIBRARY):
		var library: AnimationLibrary = animation_player.get_animation_library(LIBRARY)
		if library.has_animation(EMOTE):
			library.remove_animation(EMOTE)
		library.add_animation(EMOTE, anim)
	emote_id = id
	emote_time_left = maxf(anim.length, 0.01)
	action_time_left = emote_time_left
	state = EMOTE
	var machine_playback: AnimationNodeStateMachinePlayback = playback()
	if machine_playback != null:
		machine_playback.start(EMOTE, true)
	var expression: String = visual.expression if visual != null and not visual.expression.is_empty() else EMOTE_EXPRESSION
	_start_face(anim, expression)
	emote_started.emit(id)
	return true


## F138: plays the one-shot action `action` (ACTIONS, the fidget, the landing squash) once, then Locomotion. False for an unknown action.
func play_action(action: StringName) -> bool:
	if not (action in ACTIONS or action == LOOK_AROUND or action == LAND) or _clip(action) == null:
		return false
	if state == EMOTE:
		_end_emote(action)
	else:
		_travel(action)
	return true


## Advances the one-shot clock and its face timeline (called from `_process`; tests call it directly); the end of the
## clip returns to Locomotion.
func advance_action(delta: float) -> void:
	if not _is_one_shot(state):
		return
	_clip_time += delta
	_play_face_events()
	action_time_left -= delta
	if state == EMOTE:
		emote_time_left = action_time_left
	if action_time_left <= 0.0:
		if state == EMOTE:
			_end_emote(IDLE)
		else:
			_travel(IDLE)


## F070: the emote clock (kept for callers of F070/F092).
func advance_emote(delta: float) -> void:
	if state == EMOTE:
		advance_action(delta)


func playback() -> AnimationNodeStateMachinePlayback:
	if animation_tree == null or not animation_tree.active:
		return null
	return animation_tree.get("parameters/playback") as AnimationNodeStateMachinePlayback


func _is_one_shot(s: StringName) -> bool:
	return s == EMOTE or s == LAND or s == LOOK_AROUND or s in ACTIONS


func _clip(s: StringName) -> Animation:
	if animation_player == null or not animation_player.has_animation_library(LIBRARY):
		return null
	var library: AnimationLibrary = animation_player.get_animation_library(LIBRARY)
	return library.get_animation(s) if library.has_animation(s) else null


func _travel(next: StringName) -> void:
	state = next
	var machine_playback: AnimationNodeStateMachinePlayback = playback()
	if machine_playback != null:
		if _is_one_shot(next):
			machine_playback.start(next, true)
		else:
			machine_playback.travel(next)
	if _is_one_shot(next):
		var anim: Animation = _clip(next)
		action_time_left = maxf(anim.length if anim != null else FALLBACK_ONE_SHOT, 0.01)
		var fallback: String = String(EXPRESSION_FOR_STATE.get(next, EMOTE_EXPRESSION if next in ACTIONS else "neutral"))
		_start_face(anim, fallback)
	else:
		action_time_left = 0.0
		_face_events = []
		_show_expression(String(EXPRESSION_FOR_STATE.get(next, "neutral")))


## Starts the face of a one-shot: its `extras.face` timeline on the kit clips, else `fallback`.
func _start_face(anim: Animation, fallback: String) -> void:
	_clip_time = 0.0
	_face_events = TexturedKit.face_timeline(anim) if kit_clips else []
	if _face_events.is_empty():
		_show_expression(fallback)
	else:
		_play_face_events()


func _play_face_events() -> void:
	while not _face_events.is_empty() and float((_face_events[0] as Array)[0]) <= _clip_time + 0.0001:
		var event: Array = _face_events.pop_front() as Array
		var expression: String = String(event[1])
		if expression == KidSkeleton.BLINK:
			if face != null:
				face.hold_blink()
		else:
			_show_expression(expression)


func _set_time_scales(speed: float) -> void:
	if animation_tree == null or not kit_clips:
		return
	# Body proportions (ItemVisual.body_scale on the rig's `proportions` node) stretch the stride along Z.
	var stride: float = face.proportions.scale.z if face != null and face.proportions != null else 1.0
	for s: StringName in [WALK, RUN]:
		var ground: float = TexturedKit.ground_speed(_clip(s)) * stride
		if ground > 0.0:
			animation_tree.set(time_scale_param(s), clampf(speed / ground, TIME_SCALE_MIN, TIME_SCALE_MAX))


func _end_emote(next: StringName) -> void:
	var finished: String = emote_id
	emote_id = ""
	emote_time_left = 0.0
	action_time_left = 0.0
	_travel(next)
	emote_finished.emit(finished)


func _show_expression(expression: String) -> void:
	if face != null:
		face.set_expression(expression)


## State machine with one node per state (walk / run with a time scale), every transition allowed (cross-fade
## `chr_anim_blend_time`), from idle.
static func build_state_machine() -> AnimationNodeStateMachine:
	var machine: AnimationNodeStateMachine = AnimationNodeStateMachine.new()
	var x: float = 0.0
	var nodes: Array[StringName] = STATES.duplicate()
	nodes.append_array(EXTRA_STATES)
	nodes.append_array(ACTIONS)
	nodes.append_array(LIFE)
	nodes.append(EMOTE)
	for s: StringName in nodes:
		var clip: AnimationNodeAnimation = AnimationNodeAnimation.new()
		clip.animation = StringName("%s/%s" % [LIBRARY, s])
		if s == WALK or s == RUN:
			var tree: AnimationNodeBlendTree = AnimationNodeBlendTree.new()
			tree.add_node(&"clip", clip, Vector2(0, 0))
			tree.add_node(&"speed", AnimationNodeTimeScale.new(), Vector2(200, 0))
			tree.connect_node(&"speed", 0, &"clip")
			tree.connect_node(&"output", 0, &"speed")
			machine.add_node(s, tree, Vector2(x, 0.0))
		else:
			machine.add_node(s, clip, Vector2(x, 0.0))
		x += 200.0
	for from: StringName in nodes:
		for to: StringName in nodes:
			if from != to:
				var t: AnimationNodeStateMachineTransition = AnimationNodeStateMachineTransition.new()
				var air: bool = [from, to] in AIR_TRANSITIONS
				t.xfade_time = CharacterDefaults.ANIM_BLEND_AIR if air else CharacterDefaults.ANIM_BLEND_TIME
				machine.add_transition(from, to, t)
	var start: AnimationNodeStateMachineTransition = AnimationNodeStateMachineTransition.new()
	# By itself: a character nobody moves (preview, boss) would otherwise wait in "Start", frozen in its rest pose.
	start.advance_mode = AnimationNodeStateMachineTransition.ADVANCE_MODE_AUTO
	machine.add_transition(&"Start", IDLE, start)
	return machine


## F138: the clip set `clips` (TexturedKit.clips / clips_for_rig) for every state and action, plus the placeholder
## emote slot; null when a state clip is missing (the caller then keeps the F068 baked clips).
static func build_kit_library(clips: Dictionary, track_path: String) -> AnimationLibrary:
	if clips.is_empty():
		return null
	var library: AnimationLibrary = AnimationLibrary.new()
	for s: StringName in STATES + EXTRA_STATES + ACTIONS:
		if not clips.has(s):
			return null
		library.add_animation(s, clips[s] as Animation)
	_add_life(library)
	library.add_animation(EMOTE, build_placeholder_emote(track_path))
	return library


## F068: the baked kid_base clips (KidSkeleton.clip_path) — the F138 states borrow the closest one (FALLBACK_CLIPS) —
## plus the placeholder emote slot; null when a locomotion clip is missing on this client (the caller then keeps the
## placeholders).
static func build_rig_library(track_path: String) -> AnimationLibrary:
	var library: AnimationLibrary = AnimationLibrary.new()
	for s: StringName in STATES:
		var path: String = KidSkeleton.clip_path(String(s))
		if not ResourceLoader.exists(path):
			return null
		library.add_animation(s, load(path) as Animation)
	for s: StringName in EXTRA_STATES + ACTIONS:
		var path: String = KidSkeleton.clip_path(String(FALLBACK_CLIPS[s]))
		var anim: Animation = (load(path) as Animation).duplicate() as Animation if ResourceLoader.exists(path) \
				else build_placeholder_emote(track_path)
		if s != SIT and s != FALL and anim.loop_mode != Animation.LOOP_NONE:
			anim.loop_mode = Animation.LOOP_NONE
			anim.length = minf(anim.length, FALLBACK_ONE_SHOT)
		library.add_animation(s, anim)
	_add_life(library)
	library.add_animation(EMOTE, build_placeholder_emote(track_path))
	return library


## The life clips (§4.3) of a rig library; a missing file keeps the idle clip in its place.
static func _add_life(library: AnimationLibrary) -> void:
	for s: StringName in LIFE:
		var path: String = KidSkeleton.clip_path(String(s))
		library.add_animation(s, load(path) as Animation if ResourceLoader.exists(path) else library.get_animation(IDLE))


## PLACEHOLDER (R17): vertical bob of the greybox body per state, plus the placeholder emote.
static func build_placeholder_library(track_path: String) -> AnimationLibrary:
	var library: AnimationLibrary = AnimationLibrary.new()
	for s: StringName in STATES:
		var spec: Array = PLACEHOLDER_CLIPS[s] as Array
		var length: float = float(spec[0])
		var anim: Animation = Animation.new()
		anim.length = length
		anim.loop_mode = Animation.LOOP_LINEAR if bool(spec[2]) else Animation.LOOP_NONE
		var track: int = anim.add_track(Animation.TYPE_VALUE)
		anim.track_set_path(track, NodePath(track_path))
		anim.track_insert_key(track, 0.0, 0.0)
		anim.track_insert_key(track, length / 2.0, float(spec[1]))
		anim.track_insert_key(track, length, 0.0)
		library.add_animation(s, anim)
	for s: StringName in EXTRA_STATES + ACTIONS:
		if s == SIT:
			library.add_animation(s, library.get_animation(IDLE))
		elif s == FALL:
			library.add_animation(s, library.get_animation(JUMP))
		else:
			library.add_animation(s, build_placeholder_emote(track_path))
	for s: StringName in LIFE:
		library.add_animation(s, library.get_animation(IDLE))
	library.add_animation(EMOTE, build_placeholder_emote(track_path))
	return library


## PLACEHOLDER (R17): one-shot hops used for every emote until its clip exists (`ItemVisual.emote_clip`).
static func build_placeholder_emote(track_path: String) -> Animation:
	var anim: Animation = Animation.new()
	anim.length = PLACEHOLDER_EMOTE_LENGTH
	anim.loop_mode = Animation.LOOP_NONE
	var track: int = anim.add_track(Animation.TYPE_VALUE)
	anim.track_set_path(track, NodePath(track_path))
	var hop: float = PLACEHOLDER_EMOTE_LENGTH / float(PLACEHOLDER_EMOTE_HOPS)
	for i: int in PLACEHOLDER_EMOTE_HOPS:
		anim.track_insert_key(track, hop * float(i), 0.0)
		anim.track_insert_key(track, hop * (float(i) + 0.5), PLACEHOLDER_EMOTE_HEIGHT)
	anim.track_insert_key(track, PLACEHOLDER_EMOTE_LENGTH, 0.0)
	return anim
