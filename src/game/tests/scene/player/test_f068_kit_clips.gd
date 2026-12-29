extends GdUnitTestSuite
## F138 hybrid — coordinator decision 2026-12-03 [Confirmed — owner giao quyết định] (CHARACTER_SYSTEM §4, §4.1, §4.2):
## the release avatar keeps the F068 code bodies, hair and outfits, and adopts the good parts of F138 —
## - the 22 clips of `anim_kid_a.glb` on the F068 `kid_base` rig (same bone names, rest rotation identity): rotations
##   as authored, the root offsets scaled by the hip height of the F068 rest so the soles stay on the ground, walk / run
##   time scale = real speed / (`ground_speed` × the same ratio × body proportion) so the feet do not slide;
## - the face timeline of the clips (`extras.face` → `set_expression` / blink) on the F068 face meshes;
## - the AnimationTree cross-fades of `chr_anim_blend_time`, never a rest-pose flash between clips;
## - the clip set ships in release builds by the manifest flag `review.release_adopted` (the textured models keep the
##   `owner_approved` gate);
## - the ink outline pass is dropped past the first LOD distance (F138-4, `chr_lod_distances`).

const PLAYER: String = "res://scenes/character/Player.tscn"
const RIG: String = "res://scenes/character/AvatarRig.tscn"
const ZoneBench := preload("res://tests/perf/zone_benchmark.gd")
const ALL_CLIPS: PackedStringArray = ["idle", "walk", "run", "jump", "fall", "land", "sit", "wave", "celebrate", "cheer",
	"clap", "dance", "thank", "apologize", "nod", "shake_head", "think", "sad_gentle", "interact", "pick_up", "open",
	"touch_board"]


func before_test() -> void:
	TexturedKit.enabled = false
	TexturedKit.unavailable = PackedStringArray()


func after_test() -> void:
	TexturedKit.enabled = true
	TexturedKit.unavailable = PackedStringArray()


func _player() -> PlayerController:
	var runner: GdUnitSceneRunner = scene_runner(PLAYER)
	await runner.simulate_frames(1)
	return runner.scene() as PlayerController


func _library(p: PlayerController) -> AnimationLibrary:
	return ((p.avatar as AvatarBuilder).get_node("AnimationPlayer") as AnimationPlayer).get_animation_library(AnimDriver.LIBRARY)


func _root_track(anim: Animation) -> int:
	for t: int in anim.get_track_count():
		if anim.track_get_type(t) == Animation.TYPE_POSITION_3D \
				and String(anim.track_get_path(t).get_concatenated_subnames()) == "root":
			return t
	return -1


func test_f068_avatar_plays_the_22_kit_clips() -> void:
	var p: PlayerController = await _player()
	var rig: AvatarBuilder = p.avatar as AvatarBuilder
	assert_bool(rig.textured).override_failure_message("release look = F068 code avatar").is_false()
	var driver: AnimDriver = p.anim_driver
	assert_bool(driver.kit_clips).is_true()
	var library: AnimationLibrary = _library(p)
	var kit: Dictionary = TexturedKit.clips()
	for clip: String in ALL_CLIPS:
		var s: StringName = StringName(clip)
		if s in AnimDriver.STATES + AnimDriver.EXTRA_STATES + AnimDriver.ACTIONS:
			assert_bool(library.has_animation(s)).override_failure_message(clip).is_true()
			var anim: Animation = library.get_animation(s)
			assert_float(anim.length).override_failure_message(clip).is_equal_approx((kit[s] as Animation).length, 0.001)
			# The full track set on every clip: blending never falls back to the rest pose (no T-pose flash).
			assert_int(anim.get_track_count()).override_failure_message(clip).is_equal(11)
	# Every state and action has its node in the machine.
	var machine: AnimationNodeStateMachine = (p.get_node("AnimationTree") as AnimationTree).tree_root as AnimationNodeStateMachine
	for s: StringName in AnimDriver.STATES + AnimDriver.EXTRA_STATES + AnimDriver.ACTIONS:
		assert_bool(machine.has_node(s)).override_failure_message(String(s)).is_true()


func test_root_offsets_follow_the_f068_hip_height() -> void:
	var ratio: float = TexturedKit.rig_ratio(KidSkeleton.BONE_REST)
	assert_float(ratio).is_equal_approx(KidSkeleton.BONE_REST[KidSkeleton.HIPS].y / TexturedKit.clip_rest_origins()[KidSkeleton.HIPS].y, 0.0001)
	assert_float(ratio).is_between(0.8, 1.2)
	var kit: Dictionary = TexturedKit.clips()
	var spread: float = KidSkeleton.ARM_REST_SPREAD_DEG
	var adapted: Dictionary = TexturedKit.clips_for_rig(KidSkeleton.BONE_REST, spread)
	for clip: String in ["walk", "run", "jump", "sit", "celebrate"]:
		var a: Animation = kit[StringName(clip)] as Animation
		var b: Animation = adapted[StringName(clip)] as Animation
		var ta: int = _root_track(a)
		var tb: int = _root_track(b)
		assert_int(tb).override_failure_message(clip).is_greater_equal(0)
		for k: int in a.track_get_key_count(ta):
			var va: Vector3 = a.track_get_key_value(ta, k) as Vector3
			var vb: Vector3 = b.track_get_key_value(tb, k) as Vector3
			assert_vector(vb).override_failure_message("%s key %d" % [clip, k]).is_equal_approx(va * ratio, Vector3.ONE * 0.0001)
		# Rotations are kept as authored (same rest rotation identity on both rigs); the arms are rolled outward by the
		# F068 spread so they hang beside the round body instead of inside it.
		for t: int in a.get_track_count():
			if a.track_get_type(t) != Animation.TYPE_ROTATION_3D:
				continue
			var bone: String = String(a.track_get_path(t).get_concatenated_subnames())
			var qa: Quaternion = a.track_get_key_value(t, 0) as Quaternion
			var qb: Quaternion = b.track_get_key_value(t, 0) as Quaternion
			if bone == "arm_r" or bone == "arm_l":
				var side: float = 1.0 if bone == "arm_r" else -1.0
				var roll: Quaternion = Quaternion.from_euler(Vector3(0, 0, side * deg_to_rad(spread)))
				assert_bool((roll * qa).is_equal_approx(qb)).override_failure_message("%s %s" % [clip, bone]).is_true()
			else:
				assert_bool(qa.is_equal_approx(qb)).override_failure_message("%s %s" % [clip, bone]).is_true()
	# The kit's own clips are not modified (textured avatars keep them).
	assert_object(kit[&"walk"]).is_not_same(adapted[&"walk"])


func test_walk_and_run_time_scale_follow_the_f068_legs() -> void:
	var p: PlayerController = await _player()
	var driver: AnimDriver = p.anim_driver
	var tree: AnimationTree = p.get_node("AnimationTree") as AnimationTree
	var scale_z: float = (p.avatar as AvatarBuilder).proportions.scale.z
	var factor: float = TexturedKit.rig_ratio(KidSkeleton.BONE_REST) * scale_z
	driver.update(Vector3(0.0, 0.0, -CharacterDefaults.WALK_SPEED), true)
	assert_float(float(tree.get(AnimDriver.time_scale_param(&"walk")))).is_equal_approx(1.0 / factor, 0.001)
	driver.update(Vector3(0.0, 0.0, -CharacterDefaults.RUN_SPEED), true)
	assert_float(float(tree.get(AnimDriver.time_scale_param(&"run")))).is_equal_approx(1.0 / factor, 0.001)
	driver.update(Vector3(0.0, 0.0, -4.4), true)
	assert_float(float(tree.get(AnimDriver.time_scale_param(&"run")))).is_equal_approx(4.4 / (CharacterDefaults.RUN_SPEED * factor), 0.001)


func test_f068_face_follows_the_clip_timeline() -> void:
	var p: PlayerController = await _player()
	var driver: AnimDriver = p.anim_driver
	var rig: AvatarBuilder = p.avatar as AvatarBuilder
	assert_bool(driver.play_action(&"sad_gentle")).is_true()
	# sad_gentle: "0 blink | 0.45 neutral | 1.3 happy" — the F068 face meshes follow it.
	assert_bool(rig.blinking).is_true()
	assert_str(rig.face_mesh.mesh.resource_path).is_equal(KidSkeleton.face_path(KidSkeleton.BLINK))
	driver.advance_action(0.5)
	assert_str(rig.expression).is_equal("neutral")
	assert_str(rig.face_mesh.mesh.resource_path).is_equal(KidSkeleton.face_path("neutral"))
	driver.advance_action(0.9)
	assert_str(rig.expression).is_equal("happy")
	assert_str(rig.face_mesh.mesh.resource_path).is_equal(KidSkeleton.face_path("happy"))
	# Jump → fall → land on the F068 avatar: Land now exists, with its own face timeline.
	driver.advance_action(5.0)
	driver.update(Vector3(0.0, 4.0, 0.0), false)
	assert_str(rig.expression).is_equal("surprised")
	for i: int in AnimDriver.FALL_AFTER_FRAMES:
		driver.update(Vector3(0.0, -2.0, 0.0), false)
	assert_str(String(driver.update(Vector3.ZERO, true))).is_equal("land")
	assert_str(rig.expression).is_equal("trying")


func test_emote_wheel_emotes_play_the_kit_clip_on_f068() -> void:
	var p: PlayerController = await _player()
	var driver: AnimDriver = p.anim_driver
	var rig: AvatarBuilder = p.avatar as AvatarBuilder
	var finished: Array[String] = []
	driver.emote_finished.connect(func(id: String) -> void: finished.append(id))
	for id: String in ["emote_wave", "emote_celebrate", "emote_clap", "emote_dance", "emote_thank", "emote_apologize"]:
		var visual: ItemVisual = ItemVisual.load_item(id)
		assert_bool(driver.play_emote(id, visual.emote_clip)).override_failure_message(id).is_true()
		var emote: Animation = _library(p).get_animation(AnimDriver.EMOTE)
		assert_float(emote.length).override_failure_message(id) \
				.is_equal_approx((TexturedKit.clips()[visual.textured_clip] as Animation).length, 0.001)
		assert_int(emote.get_track_count()).override_failure_message(id).is_equal(11)
		driver.advance_emote(emote.length + 0.1)
		assert_str(String(driver.state)).is_equal("idle")
	assert_array(finished).has_size(6)
	assert_str(rig.expression).is_equal("neutral")


func test_no_rest_pose_flash_between_clips() -> void:
	var p: PlayerController = await _player()
	var driver: AnimDriver = p.anim_driver
	var tree: AnimationTree = p.get_node("AnimationTree") as AnimationTree
	var skeleton: Skeleton3D = (p.avatar as AvatarBuilder).skeleton
	tree.callback_mode_process = AnimationMixer.ANIMATION_CALLBACK_MODE_PROCESS_MANUAL
	var arm_l: int = skeleton.find_bone("arm_l")
	var arm_r: int = skeleton.find_bone("arm_r")
	var leg_l: int = skeleton.find_bone("leg_l")
	var steps: Array = [[&"walk", Vector3(0, 0, -3), true], [&"run", Vector3(0, 0, -5.5), true],
		[&"idle", Vector3.ZERO, true], [&"jump", Vector3(0, 4, 0), false], [&"idle", Vector3.ZERO, true]]
	for step: Array in steps:
		driver.update(step[1] as Vector3, bool(step[2]))
		for i: int in 8:
			tree.advance(0.03)
			var rest: bool = skeleton.get_bone_pose_rotation(arm_l).is_equal_approx(Quaternion.IDENTITY) \
					and skeleton.get_bone_pose_rotation(arm_r).is_equal_approx(Quaternion.IDENTITY) \
					and skeleton.get_bone_pose_rotation(leg_l).is_equal_approx(Quaternion.IDENTITY)
			assert_bool(rest).override_failure_message("rest pose during %s" % step[0]).is_false()
	for action: StringName in AnimDriver.ACTIONS:
		driver.play_action(action)
		for i: int in 6:
			tree.advance(0.03)
			assert_bool(skeleton.get_bone_pose_rotation(arm_l).is_equal_approx(Quaternion.IDENTITY)
					and skeleton.get_bone_pose_rotation(arm_r).is_equal_approx(Quaternion.IDENTITY)) \
					.override_failure_message("rest pose during %s" % action).is_false()
		driver.advance_action(10.0)


func test_without_the_clip_set_the_f068_baked_clips_stay() -> void:
	TexturedKit.unavailable = PackedStringArray([TexturedKit.CLIPS])
	TexturedKit.clear_cache()
	var p: PlayerController = await _player()
	assert_bool(p.anim_driver.kit_clips).is_false()
	assert_bool(p.anim_driver.rig_clips).is_true()
	assert_str(_library(p).get_animation(&"walk").resource_path).is_equal(KidSkeleton.clip_path("walk"))
	TexturedKit.unavailable = PackedStringArray()
	TexturedKit.clear_cache()


func test_release_gate_adopts_the_clip_set_only() -> void:
	var clip_record: Dictionary = {"kind": "character_clips",
		"review": {"agent_checked": true, "owner_approved": false, "release_adopted": true}}
	var body_record: Dictionary = {"kind": "character_part",
		"review": {"agent_checked": true, "owner_approved": false, "release_adopted": true}}
	var unchecked: Dictionary = {"kind": "character_clips",
		"review": {"agent_checked": false, "owner_approved": false, "release_adopted": true}}
	assert_bool(TexturedKit.record_approved(clip_record, false)).is_true()
	assert_bool(TexturedKit.record_approved(body_record, false)).override_failure_message("models keep owner_approved").is_false()
	assert_bool(TexturedKit.record_approved(body_record, true)).is_true()
	assert_bool(TexturedKit.record_approved(unchecked, true)).is_false()
	assert_bool(TexturedKit.record_approved({"kind": "character_part", "review": {"agent_checked": true,
		"owner_approved": true}}, false)).is_true()
	# The shipped manifest: only anim_kid_a is release-adopted; no textured model is owner-approved (T043 open).
	var data: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(TexturedKit.MANIFEST)) as Dictionary
	for raw: Variant in data["files"] as Array:
		var record: Dictionary = raw as Dictionary
		var review: Dictionary = record["review"] as Dictionary
		var path: String = String(record["path"])
		assert_bool(bool(review.get("release_adopted", false))).override_failure_message(path) \
				.is_equal(path == "assets/models/chr/textured/anim_kid_a.glb")
		if path.begins_with("assets/models/chr/"):
			assert_bool(bool(review["owner_approved"])).override_failure_message(path).is_false()


func test_outline_pass_is_dropped_past_the_first_lod_distance() -> void:
	var rig: AvatarBuilder = auto_free((load(RIG) as PackedScene).instantiate()) as AvatarBuilder
	add_child(rig)
	rig.apply(AvatarConfigModel.from_dict(ZoneBench.heavy_look(3)), null)
	assert_int(_outline_passes(rig)).is_greater(0)
	rig.set_outline(false)
	assert_int(_outline_passes(rig)).is_equal(0)
	rig.set_outline(true)
	assert_int(_outline_passes(rig)).is_greater(0)
	# A rebuild keeps the current outline state.
	rig.set_outline(false)
	rig.apply(AvatarConfigModel.from_dict(ZoneBench.heavy_look(4)), null)
	assert_int(_outline_passes(rig)).is_equal(0)


func test_remote_lod_rule_drops_the_outline_past_the_first_lod_distance() -> void:
	var near: float = CharacterDefaults.LOD_DISTANCES[0]
	assert_bool(RemotePlayerSync.outline_at(near - 0.5)).is_true()
	assert_bool(RemotePlayerSync.outline_at(near + 0.5)).is_false()


func _outline_passes(rig: AvatarBuilder) -> int:
	var n: int = 0
	for node: Node in rig.find_children("*", "MeshInstance3D", true, false):
		var mi: MeshInstance3D = node as MeshInstance3D
		if not mi.is_visible_in_tree() or mi.mesh == null:
			continue
		var mat: Material = mi.material_override
		if mat != null and mat.next_pass != null:
			n += 1
	return n


## Owner round 2026-12-30: the wave goes out to the side. The short arm raised higher ended behind the big head and the
## hair, so from the game camera nobody saw it. Checked on the clip of this rig and on the baked F068 fallback: while the
## arm is up, the hand stays outside the head and any hair, seen from the front, and swings visibly.
func test_wave_hand_stays_clear_of_head_and_hair() -> void:
	# Widest hair beside the head, with room for the hand itself.
	const HAIR_SCALE: float = 1.2
	const HAND_RADIUS: float = 0.05
	var side: float = KidSkeleton.HEAD_RADII.x * HAIR_SCALE
	var clips: Dictionary = {
		"kit": TexturedKit.clips_for_rig(KidSkeleton.BONE_REST, KidSkeleton.ARM_REST_SPREAD_DEG)[&"wave"],
		"baked": load(KidSkeleton.clip_path("wave")),
	}
	for which: String in clips:
		var clip: Animation = clips[which] as Animation
		var low: float = INF
		var high: float = -INF
		var at: float = 0.45
		while at < clip.length - 0.45:
			var chest: Transform3D = _pose(clip, KidSkeleton.HIPS, at, KidSkeleton.rest_local(KidSkeleton.HIPS)) \
					* _pose(clip, KidSkeleton.CHEST, at, KidSkeleton.rest_local(KidSkeleton.CHEST))
			var hand: Vector3 = chest * _pose(clip, KidSkeleton.ARM_R, at, KidSkeleton.rest_local(KidSkeleton.ARM_R)) \
					* (KidSkeleton.ANCHORS["hand"][1] as Vector3)
			var head: Vector3 = chest * _pose(clip, KidSkeleton.HEAD, at, KidSkeleton.rest_local(KidSkeleton.HEAD)) \
					* (KidSkeleton.HEAD_CENTER - KidSkeleton.BONE_REST[KidSkeleton.HEAD])
			var away: Vector2 = Vector2((hand.x - head.x) / (side + HAND_RADIUS),
					(hand.y - head.y) / (KidSkeleton.HEAD_RADII.y * HAIR_SCALE + HAND_RADIUS))
			assert_float(away.length()).override_failure_message("%s at %.2f s: hand %s, head %s" % [which, at, hand, head]) \
					.is_greater(1.0)
			low = minf(low, hand.y)
			high = maxf(high, hand.y)
			at += 0.02
		assert_float(high).override_failure_message("%s: the hand rises to the shoulder" % which) \
				.is_greater(KidSkeleton.BONE_REST[KidSkeleton.ARM_R].y)
		assert_float(high - low).override_failure_message("%s: the wave is visible" % which).is_greater(0.12)


func _pose(clip: Animation, bone: int, at: float, rest: Transform3D) -> Transform3D:
	for t: int in clip.get_track_count():
		if clip.track_get_type(t) == Animation.TYPE_ROTATION_3D \
				and String(clip.track_get_path(t).get_concatenated_subnames()) == KidSkeleton.BONE_NAMES[bone]:
			return Transform3D(Basis(clip.rotation_track_interpolate(t, at)), rest.origin)
	return rest
