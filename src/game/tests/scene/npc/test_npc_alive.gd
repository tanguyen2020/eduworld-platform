extends GdUnitTestSuite
## Owner 2026-12-29 "nhân vật phải có animation và model 3D" (CHARACTER_SYSTEM §4.3): an NPC lives. It turns to the
## student who comes near, stepping while it turns, waves once (not again within `npc_greet_cooldown`), goes back to its
## place when the student leaves, moves its mouth and hands while its dialogue lines are shown, and fidgets when alone.
## With "Giảm chuyển động" it only faces the student and moves its mouth. Bone poses are compared, not states alone.

const NPC: String = "res://scenes/npc/NPC.tscn"
const STEP: float = 1.0 / 30.0

var _reduce: bool = false
var player: Node3D = null


func before_test() -> void:
	_reduce = Settings.reduce_motion
	Settings.reduce_motion = false
	TexturedKit.enabled = true
	TexturedKit.unavailable = PackedStringArray()
	player = auto_free(Node3D.new()) as Node3D
	player.add_to_group(Interactable.PLAYER_GROUP)
	add_child(player)
	player.global_position = Vector3(0, 0, 20)


func after_test() -> void:
	Settings.reduce_motion = _reduce


func _npc(id: String = "npc.postie") -> NpcAnchor:
	var npc: NpcAnchor = (load(NPC) as PackedScene).instantiate() as NpcAnchor
	npc.npc_id = id
	npc.interactable_id = id
	add_child(npc)
	auto_free(npc)
	await get_tree().process_frame
	await get_tree().process_frame
	npc.set_process(false)
	npc.anim_driver.set_process(false)
	(npc.get_node("AnimationTree") as AnimationTree).callback_mode_process = AnimationMixer.ANIMATION_CALLBACK_MODE_PROCESS_MANUAL
	return npc


## `seconds` of the NPC's life with a fixed clock; returns the states it went through, in order.
func _live(npc: NpcAnchor, seconds: float) -> PackedStringArray:
	var states: PackedStringArray = []
	for i: int in int(ceilf(seconds / STEP)):
		npc.advance(STEP)
		npc.anim_driver.advance(STEP)
		npc.rig.advance_blink(STEP)
		(npc.get_node("AnimationTree") as AnimationTree).advance(STEP)
		if states.is_empty() or states[states.size() - 1] != String(npc.anim_driver.state):
			states.append(String(npc.anim_driver.state))
	return states


## Angle (rad) between where the NPC looks and the student.
func _off_target(npc: NpcAnchor) -> float:
	var look: Vector3 = -npc.rig.global_basis.z
	var to: Vector3 = player.global_position - npc.global_position
	return absf(Vector2(look.x, look.z).angle_to(Vector2(to.x, to.z)))


func _arm(npc: NpcAnchor) -> Quaternion:
	return npc.rig.skeleton.get_bone_pose_rotation(KidSkeleton.ARM_R)


func test_turns_to_the_student_with_steps_then_waves_once() -> void:
	var npc: NpcAnchor = await _npc()
	_live(npc, 0.5)
	player.global_position = Vector3(-2.0, 0, -1.0)
	assert_float(_off_target(npc)).is_greater(deg_to_rad(90.0))
	var arm: Quaternion = _arm(npc)
	var states: PackedStringArray = []
	var raised: float = 0.0
	for i: int in 6:
		states.append_array(_live(npc, 0.5))
		raised = maxf(raised, rad_to_deg(arm.angle_to(_arm(npc))))
	assert_float(_off_target(npc)).is_less(deg_to_rad(5.0))
	assert_bool("walk" in states).override_failure_message("steps while turning: %s" % states).is_true()
	assert_int(states.count("emote")).override_failure_message("%s" % states).is_greater(0)
	assert_float(raised).override_failure_message("the waving arm").is_greater(60.0)
	_live(npc, 3.0)
	assert_str(String(npc.anim_driver.state)).is_equal("idle")
	# Out and back in at once: turns, but no second wave.
	player.global_position = Vector3(0, 0, 9)
	_live(npc, 2.0)
	player.global_position = Vector3(2.0, 0, 0)
	assert_bool("emote" in _live(npc, 3.0)).is_false()


func test_goes_back_to_its_place_when_the_student_leaves() -> void:
	var npc: NpcAnchor = await _npc()
	var home: float = npc.rig.rotation.y
	player.global_position = Vector3(-2.0, 0, -1.0)
	_live(npc, 4.0)
	assert_float(absf(angle_difference(npc.rig.rotation.y, home))).is_greater(1.0)
	player.global_position = Vector3(0, 0, 12)
	_live(npc, 3.0)
	assert_float(absf(angle_difference(npc.rig.rotation.y, home))).is_less(0.05)
	assert_str(String(npc.anim_driver.state)).is_equal("idle")


func test_talks_with_mouth_and_hands_while_a_line_is_shown() -> void:
	var npc: NpcAnchor = await _npc()
	player.global_position = Vector3(0, 0, 2)
	_live(npc, 4.0)
	npc.say(40)
	var faces: Dictionary = {}
	var arm: Quaternion = _arm(npc)
	var gesture: float = 0.0
	for i: int in 30:
		_live(npc, STEP)
		faces[npc.rig.face_mesh.mesh.resource_path] = true
		gesture = maxf(gesture, rad_to_deg(arm.angle_to(_arm(npc))))
	assert_str(String(npc.anim_driver.state)).is_equal("talk")
	assert_int(faces.size()).override_failure_message("mouth open and closed: %s" % [faces.keys()]).is_greater_equal(2)
	assert_float(gesture).is_greater(15.0)
	# The line is read: the NPC stops talking by itself, mouth closed.
	_live(npc, 12.0)
	assert_bool(npc.is_talking()).is_false()
	assert_str(String(npc.anim_driver.state)).is_not_equal("talk")
	assert_bool(npc.rig.speaking).is_false()


func test_closing_the_dialogue_stops_the_talk() -> void:
	var npc: NpcAnchor = await _npc()
	npc.say(200)
	_live(npc, 0.5)
	assert_bool(npc.is_talking()).is_true()
	npc.stop_talking()
	_live(npc, 0.5)
	assert_bool(npc.is_talking()).is_false()
	assert_str(String(npc.anim_driver.state)).is_equal("idle")


func test_the_dialogue_reaches_the_npc_by_its_id() -> void:
	var npc: NpcAnchor = await _npc("npc.postie")
	var other: NpcAnchor = await _npc("npc.cotton")
	NpcAnchor.speak(get_tree(), "npc.postie", 30)
	assert_bool(npc.is_talking()).is_true()
	assert_bool(other.is_talking()).is_false()
	NpcAnchor.speak(get_tree(), "npc.postie", 0)
	assert_bool(npc.is_talking()).is_false()


func test_fidgets_when_the_student_is_in_view_but_not_near() -> void:
	var npc: NpcAnchor = await _npc()
	player.global_position = Vector3(0, 0, 10)
	assert_bool("look_around" in _live(npc, CharacterDefaults.IDLE_FIDGET_MAX * 2.0)).is_true()


func test_reduced_motion_only_faces_the_student_and_moves_the_mouth() -> void:
	Settings.reduce_motion = true
	var npc: NpcAnchor = await _npc()
	player.global_position = Vector3(-2.0, 0, -1.0)
	assert_array(Array(_live(npc, CharacterDefaults.IDLE_FIDGET_MAX * 2.0))).is_equal(["idle"])
	assert_float(_off_target(npc)).is_less(deg_to_rad(5.0))
	npc.say(40)
	assert_array(Array(_live(npc, 0.3))).is_equal(["idle"])
	assert_bool(npc.rig.speaking).is_true()


func test_far_npc_runs_no_logic() -> void:
	# WORLD_RENDERING §9: NPC logic only within 25 m of the student.
	var npc: NpcAnchor = await _npc()
	player.global_position = Vector3(0, 0, NpcAnchor.ACTIVE_DISTANCE + 5.0)
	assert_array(Array(_live(npc, CharacterDefaults.IDLE_FIDGET_MAX * 2.0))).is_equal(["idle"])


func test_the_dialogue_bubble_makes_its_npc_speak() -> void:
	var npc: NpcAnchor = await _npc("npc.mr_numbers")
	var runner: GdUnitSceneRunner = scene_runner("res://scenes/npc/DialogueBubble.tscn")
	await runner.simulate_frames(1)
	var bubble: Control = runner.scene() as Control
	bubble.set("npc_id", "npc.mr_numbers")
	bubble.set("_npc_name", {"vi": "Ông Số", "en": "Mr. Numbers"})
	var dialogue: DialogueRunner = bubble.get("runner") as DialogueRunner
	assert_bool(dialogue.load_graph(WorldFixtures.dialogue())).is_true()
	bubble.show()
	await dialogue.start()
	assert_bool(npc.is_talking()).is_true()
	bubble.call("close")
	assert_bool(npc.is_talking()).is_false()
