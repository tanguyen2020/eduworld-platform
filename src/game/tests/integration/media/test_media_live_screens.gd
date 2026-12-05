extends GdUnitTestSuite
## F065 T041 / F066 T051 — the Godot steps of the quickstarts ("chờ Godot", quickstart §5) on the backend compose: the
## real ActivityHost + renderers of the game, wired to a real ServiceLocator on the live ApiClient (real start, real
## Theora/Ogg files from the signed URLs, real heartbeats, server grading), driven like a student and saved as PNG for
## the owner's review:
##   F065: video playing with the caption (#3, #4), seek past the watched edge refused + toast (#5), the resume prompt
##         "Xem tiếp từ…" after closing (#8), the video stopped at its question + the server feedback (#7), the finish
##         screen (#10), the branch prompt of the interactive video and the chosen segment (#13);
##   F066: listening lesson before the first play (plays 0/N, transcript hidden — #2), the play button dimmed once the
##         plays are used (#3), reopened before submit with the saved answers (#5), the finish screen; lever simulation
##         with its goals (#9), "Đạt mục tiêu!" after the verified run (#10), "Thí nghiệm chưa ghi đúng" after a log the
##         server rejects (#12).
## TEST-ONLY (AGENTS R17): needs a renderer (run without --headless), EDUWORLD_IT_API_BASE_URL (LiveBackend; with
## EDUWORLD_IT_SESSION_DIR the stored session is resumed, no password), EDUWORLD_IT_SCREENSHOT_DIR (a folder outside
## the repository) and the seed ids (EDUWORLD_IT_VIDEO_ACTIVITY_ID, EDUWORLD_IT_BRANCH_VIDEO_ACTIVITY_ID,
## EDUWORLD_IT_AUDIO_ACTIVITY_ID, EDUWORLD_IT_SIMULATION_ACTIVITY_ID). Each case runs only when its ids are set.

const ActivityFlow := preload("res://tests/integration/learning/test_activity_flow.gd")
const ENV_SHOTS: String = "EDUWORLD_IT_SCREENSHOT_DIR"
const ENV_VIDEO: String = "EDUWORLD_IT_VIDEO_ACTIVITY_ID"
const ENV_BRANCH: String = "EDUWORLD_IT_BRANCH_VIDEO_ACTIVITY_ID"
const ENV_AUDIO: String = "EDUWORLD_IT_AUDIO_ACTIVITY_ID"
const ENV_SIM: String = "EDUWORLD_IT_SIMULATION_ACTIVITY_ID"
const SKIP_REASON: String = "needs a renderer, the backend compose and the seeded media lessons (EDUWORLD_IT_API_BASE_URL, EDUWORLD_IT_SCREENSHOT_DIR, activity ids)"
const SIZE: Vector2i = Vector2i(1280, 720)
## answer_rate (CONFIG_DEFAULTS: at least 1 s between two answers).
const ANSWER_GAP_SEC: float = 1.1
## ActivityHost.State (the scene script has no class_name).
const ST_PRESENTING: int = 2
const ST_FEEDBACK: int = 4
const ST_RESULT: int = 6
const ST_RESULTS_LATER: int = 7

var live: LiveBackend = null
var services: ServiceLocator = null
var host: Control = null
var denied: Array[String] = []
var _autostart: bool = true


static func _skip(ids: Array) -> bool:
	if LiveBackend.skip() or OS.get_environment(ENV_SHOTS).is_empty() or DisplayServer.get_name() == "headless":
		return true
	for id: Variant in ids:
		if OS.get_environment(String(id)).is_empty():
			return true
	return false


func before() -> void:
	_autostart = AuthService.autostart
	AuthService.autostart = false
	# GdUnitCmdTool minimizes the window, and a minimized window is never drawn (no frame_post_draw): show it.
	DisplayServer.window_set_mode(DisplayServer.WINDOW_MODE_WINDOWED)
	get_window().size = SIZE


func after() -> void:
	AuthService.autostart = _autostart
	DisplayServer.window_set_mode(DisplayServer.WINDOW_MODE_MINIMIZED)


func before_test() -> void:
	denied.clear()


func after_test() -> void:
	_close_host()
	if live != null:
		await live.sign_out()
		live = null
	services = null


# ---------- helpers ----------

func _sign_in() -> void:
	live = await LiveBackend.sign_in(self, LiveBackend.student_username())
	assert_bool(live.auth.signed_in).override_failure_message("sign in").is_true()
	services = ServiceLocator.new(live.api, AppState, live.api.clock)
	services.access_denied_handler = func(code: String) -> void: denied.append(code)


func _open(activity_id: String) -> void:
	_close_host()
	host = (load("res://scenes/learning/ActivityHost.tscn") as PackedScene).instantiate() as Control
	host.set("services", services)
	host.set("grade_band", "g1_3")
	get_tree().root.add_child(host)
	await host.call("open", {"activity_id": activity_id, "mode": "practice", "context_type": "free_play"})
	await _frames(30)


func _close_host() -> void:
	if host != null and is_instance_valid(host):
		host.call("close")
		host.queue_free()
	host = null


## Leaves like the student ("Thoát" → pause): the final heartbeat goes out first (F065-AC-19), then the player closes.
func _exit_like_student() -> void:
	if host != null and is_instance_valid(host):
		await host.call("_on_pause_pressed")
	_close_host()


func _renderer() -> ActivityRendererBase:
	return host.get("renderer") as ActivityRendererBase if host != null else null


func _state() -> int:
	return int(host.get("state")) if host != null else -1


func _frames(n: int) -> void:
	for i: int in n:
		await get_tree().process_frame


## Waits up to `seconds` (real time) for `condition`; true when it held.
func _until(condition: Callable, seconds: float) -> bool:
	var end: int = Time.get_ticks_msec() + int(seconds * 1000.0)
	while Time.get_ticks_msec() < end:
		if bool(condition.call()):
			return true
		await get_tree().process_frame
	return bool(condition.call())


func _shot(name: String) -> void:
	if DisplayServer.window_get_mode() == DisplayServer.WINDOW_MODE_MINIMIZED:
		DisplayServer.window_set_mode(DisplayServer.WINDOW_MODE_WINDOWED)
	await _frames(8)
	var drawn: Array[bool] = [false]
	var on_draw: Callable = func() -> void: drawn[0] = true
	RenderingServer.frame_post_draw.connect(on_draw, CONNECT_ONE_SHOT)
	var drew: bool = await _until(func() -> bool: return drawn[0], 5.0)
	if not drew and RenderingServer.frame_post_draw.is_connected(on_draw):
		RenderingServer.frame_post_draw.disconnect(on_draw)
	assert_bool(drew).override_failure_message("no frame drawn for %s (window minimized?)" % name).is_true()
	var img: Image = get_tree().root.get_texture().get_image()
	var path: String = OS.get_environment(ENV_SHOTS).path_join("%s-live-%dx%d.png" % [name, SIZE.x, SIZE.y])
	assert_int(img.save_png(path)).override_failure_message("save %s" % path).is_equal(OK)
	print("live-screens: saved %s" % path)


func _overlay_open(r: Variant) -> bool:
	if r == null or not is_instance_valid(r):
		return false
	var o: Control = (r as Node).get_node_or_null("%Overlay") as Control
	return o != null and o.visible


## Answers the question open in the renderer overlay like the question widget would (any well-formed answer, graded by
## the server), waits for the feedback, optionally saves it, then "Tiếp".
func _answer_open(shot_name: String = "") -> void:
	var r: ActivityRendererBase = _renderer()
	var item: QuestionRenderModel = r.current_item()
	assert_object(item).override_failure_message("open question").is_not_null()
	if item == null:
		return
	await get_tree().create_timer(ANSWER_GAP_SEC).timeout
	r.call("_on_response_prepared", item.position, ActivityFlow.any_answer(item))
	assert_bool(await _until(func() -> bool: return _state() == ST_FEEDBACK, 15.0)).override_failure_message(
			"feedback after answer (state %d)" % _state()).is_true()
	if not shot_name.is_empty():
		await _shot(shot_name)
	host.call("press_primary")
	await _frames(10)


func _finished() -> bool:
	return _state() in [ST_RESULT, ST_RESULTS_LATER]


## An attempt left open by an earlier run: "Xem tiếp" (the button), play it to its end — questions answered on the way
## — so it is submitted and this run starts a fresh attempt; then open the activity again.
func _finish_earlier(activity_id: String, shot_name: String, seconds: float) -> VideoLessonRenderer:
	var r: VideoLessonRenderer = _renderer() as VideoLessonRenderer
	print("live-screens: earlier attempt %s open at %d ms (segment '%s')" % [r.attempt.attempt_id, r.attempt.resume_position_ms,
			r.segment_id])
	(r.get_node("%ResumeYes") as Button).pressed.emit()
	assert_bool(await _until(func() -> bool: return r.playback.is_playing(), 20.0)).override_failure_message(
			"earlier attempt plays after Xem tiếp").is_true()
	if not shot_name.is_empty():
		await get_tree().create_timer(3.0).timeout
		await _shot(shot_name)
	var end: int = Time.get_ticks_msec() + int(seconds * 1000.0)
	while not _finished() and Time.get_ticks_msec() < end:
		if _overlay_open(_renderer()) and _state() == ST_PRESENTING:
			await _answer_open()
		await get_tree().process_frame
	assert_bool(_finished()).override_failure_message("earlier attempt finished (state %d)" % _state()).is_true()
	await _open(activity_id)
	return _renderer() as VideoLessonRenderer


# ---------- F065 ----------

func test_video_lesson_screens(timeout: int = 600000, do_skip: bool = _skip([ENV_VIDEO]),
		skip_reason: String = SKIP_REASON) -> void:
	await _sign_in()
	await _open(OS.get_environment(ENV_VIDEO))
	var r: VideoLessonRenderer = _renderer() as VideoLessonRenderer
	assert_object(r).override_failure_message("video renderer (state %d)" % _state()).is_not_null()
	if r == null:
		return
	if (r.get_node("%Resume") as Control).visible:
		# An attempt of an earlier run is open: its resume prompt is scenario 8 already; finished first.
		await _shot("f065-08-resume_prompt-earlier")
		r = await _finish_earlier(OS.get_environment(ENV_VIDEO), "", 260.0)
		assert_bool((r.get_node("%Resume") as Control).visible).override_failure_message("fresh attempt").is_false()
	# #3, #4: real playback with the caption of the default track.
	assert_bool(await _until(func() -> bool: return r.playback.position_ms() > 6500, 30.0)).override_failure_message(
			"video playing").is_true()
	await _shot("f065-03-video_playing_caption")
	# #5: a seek past the watched edge stays where it is and shows the toast.
	var before_ms: int = r.playback.position_ms()
	var landed: int = r.request_seek(r.duration_ms - 5000)
	assert_int(landed).is_less(r.duration_ms - 5000)
	await _shot("f065-05-seek_locked_toast")
	assert_int(r.playback.position_ms()).is_less(before_ms + 5000)
	# #8: close (heartbeat on the way out), open again → "Xem tiếp từ…".
	assert_bool(await _until(func() -> bool: return r.playback.position_ms() > 12000, 30.0)).is_true()
	var left_at: int = r.playback.position_ms()
	await _exit_like_student()
	await get_tree().create_timer(1.5).timeout
	await _open(OS.get_environment(ENV_VIDEO))
	r = _renderer() as VideoLessonRenderer
	assert_object(r).is_not_null()
	if r == null:
		return
	assert_bool((r.get_node("%Resume") as Control).visible).override_failure_message("resume prompt").is_true()
	print("live-screens: left the video at %d ms, resume_position_ms %d" % [left_at, r.attempt.resume_position_ms])
	assert_int(r.attempt.resume_position_ms).is_greater_equal(left_at - 1000)
	await _shot("f065-08-resume_prompt")
	(r.get_node("%ResumeYes") as Button).pressed.emit()
	# #7: the video stops at its question (01:30); the server grades the answer.
	assert_bool(await _until(func() -> bool: return _overlay_open(_renderer()), 150.0)).override_failure_message(
			"cue overlay").is_true()
	await _shot("f065-07-cue_open")
	await _answer_open("f065-07-cue_feedback")
	# #10: to the end → submit → finish screen.
	var question_or_done: Callable = func() -> bool:
		return (_overlay_open(_renderer()) and _state() == ST_PRESENTING) or _finished()
	assert_bool(await _until(question_or_done, 200.0)).override_failure_message(
			"end of the video (state %d)" % _state()).is_true()
	while _overlay_open(_renderer()) and not _finished():
		await _answer_open()
		await _until(_finished, 60.0)
	assert_bool(await _until(_finished, 30.0)).override_failure_message("finish screen").is_true()
	await _shot("f065-10-finished")
	assert_array(denied).is_empty()


func test_branch_video_screens(timeout: int = 600000, do_skip: bool = _skip([ENV_BRANCH]), skip_reason: String = SKIP_REASON) -> void:
	await _sign_in()
	await _open(OS.get_environment(ENV_BRANCH))
	var r: VideoLessonRenderer = _renderer() as VideoLessonRenderer
	assert_object(r).override_failure_message("video renderer (state %d)" % _state()).is_not_null()
	if r == null:
		return
	if (r.get_node("%Resume") as Control).visible:
		# An attempt of an earlier run (branch already chosen): its segment plays after "Xem tiếp", then it ends.
		r = await _finish_earlier(OS.get_environment(ENV_BRANCH), "f065-13-branch_segment_resumed", 260.0)
		if r == null:
			return
		if (r.get_node("%Resume") as Control).visible:
			await r.start_at(0)
	# #13: the video stops at the branch point (00:10) and shows the choices.
	var branch: Control = r.get_node("%Branch") as Control
	assert_bool(await _until(func() -> bool: return branch.visible, 60.0)).override_failure_message("branch prompt").is_true()
	await _shot("f065-13-branch_prompt")
	var options: Node = r.get_node("%BranchOptions")
	assert_int(options.get_child_count()).is_greater(1)
	(options.get_child(0) as Button).pressed.emit()
	assert_bool(await _until(func() -> bool: return not branch.visible and not r.segment_id.is_empty(), 20.0)) \
			.override_failure_message("next segment").is_true()
	assert_bool(await _until(func() -> bool: return r.playback.position_ms() > 3000, 30.0)).is_true()
	await _shot("f065-13-branch_segment_playing")
	assert_array(denied).is_empty()


# ---------- F066 ----------

func test_audio_lesson_screens(timeout: int = 600000, do_skip: bool = _skip([ENV_AUDIO]),
		skip_reason: String = SKIP_REASON) -> void:
	await _sign_in()
	await _open(OS.get_environment(ENV_AUDIO))
	var r: AudioLessonRenderer = _renderer() as AudioLessonRenderer
	assert_object(r).override_failure_message("audio renderer (state %d)" % _state()).is_not_null()
	if r == null:
		return
	var checked_resume: bool = false
	assert_bool((r.get_node("%TranscriptPanel") as Control).visible).is_false()
	if r.plays.plays_used > 0:
		# #5: an attempt left open (API run of 2026-12-04: 1 play, 1 answer) resumes with its saved answers.
		checked_resume = true
		print("live-screens: resumed audio attempt %s saved=%d plays_used=%d resume_ms=%d" % [r.attempt.attempt_id,
				r.attempt.saved.size(), r.plays.plays_used, r.attempt.resume_position_ms])
		await _shot("f066-05-audio_resumed_saved")
		assert_int(r.attempt.saved.size()).override_failure_message(
				"saved_responses empty on resume (F066-AC-07)").is_greater(0)
	else:
		# #2: before the first play — plays 0/N, no transcript.
		await _shot("f066-02-audio_before_play")
	# A play: the server accepts `play_started`, the audio plays; seeking inside the play is free (research R1), so the
	# test jumps near the end — the timed questions it passes open on the way.
	if r.plays.needs_new_play(r.playback.position_ms()) and not r.plays.exhausted:
		r.press_play()
	elif not r.playback.is_playing():
		r.press_play()
	assert_bool(await _until(func() -> bool: return r.playback.is_playing(), 20.0)).override_failure_message(
			"audio playing (plays %d/%d)" % [r.plays.plays_used, r.plays.max_plays]).is_true()
	await get_tree().create_timer(3.0).timeout
	await _shot("f066-02-audio_playing")
	r.call("_seek_to", maxi(0, r.duration_ms - 2500))
	assert_bool(await _until(func() -> bool: return _overlay_open(r) or r.heard_once, 20.0)).is_true()
	if _overlay_open(r) and _state() == ST_PRESENTING:
		await _answer_open("f066-audio_question_feedback")
		if not checked_resume:
			# #5: close before submit and open again — the attempt resumes with the saved answer.
			checked_resume = true
			await _exit_like_student()
			await get_tree().create_timer(1.5).timeout
			await _open(OS.get_environment(ENV_AUDIO))
			r = _renderer() as AudioLessonRenderer
			assert_object(r).is_not_null()
			if r == null:
				return
			print("live-screens: reopened audio attempt saved=%d plays_used=%d" % [r.attempt.saved.size(), r.plays.plays_used])
			await _shot("f066-05-audio_reopened_saved")
			assert_int(r.attempt.saved.size()).override_failure_message(
					"saved_responses empty on resume (F066-AC-07)").is_greater(0)
	# #3: the other plays are used (as on another device, T040 style: `play_started` at 0 until the limit); opened
	# again, the play button is dimmed with its words and a press shows the toast.
	_close_host()
	for i: int in 4:
		var report: Dictionary = VideoProgressReporter.new().paused(0)
		report["play_started"] = true
		if (await services.learning.report_progress(report)).is_empty():
			break
	assert_str(services.learning.last_error_code).is_equal(LearningService.CODE_PLAY_LIMIT)
	await _open(OS.get_environment(ENV_AUDIO))
	r = _renderer() as AudioLessonRenderer
	assert_object(r).is_not_null()
	if r == null:
		return
	assert_bool(r.plays.exhausted).is_true()
	await _shot("f066-03-audio_plays_used")
	print("live-screens: plays used — play disabled=%s, exhausted label=%s, overlay=%s" % [(r.get_node("%Play") as Button).disabled,
			(r.get_node("%Exhausted") as Control).visible, _overlay_open(r)])
	r.press_play()
	await _frames(10)
	await _shot("f066-03-audio_plays_used_press")
	# The questions left open by themselves (plays used, F066-AC-19); answered one by one, then the host submits.
	assert_bool(_overlay_open(r)).override_failure_message("plays used: the next question opens by itself").is_true()
	var guard: int = 0
	while not _finished() and guard < 10:
		guard += 1
		if _overlay_open(_renderer()) and _state() == ST_PRESENTING:
			await _answer_open()
		await _until(func() -> bool: return _finished() or (_overlay_open(_renderer()) and _state() == ST_PRESENTING), 15.0)
	assert_bool(await _until(_finished, 30.0)).override_failure_message("finish screen (state %d)" % _state()).is_true()
	await _shot("f066-audio_finished")
	assert_array(denied).is_empty()


func test_simulation_screens(timeout: int = 300000, do_skip: bool = _skip([ENV_SIM]), skip_reason: String = SKIP_REASON) -> void:
	await _sign_in()
	await _open(OS.get_environment(ENV_SIM))
	var r: SimulationRenderer = _renderer() as SimulationRenderer
	assert_object(r).override_failure_message("simulation renderer (state %d)" % _state()).is_not_null()
	if r == null:
		return
	assert_object(r.host.template).override_failure_message("lever template").is_not_null()
	await _shot("f066-09-simulation_open")
	# #10: the balanced lever of T040 through the template buttons → "Thả" → verified by the server.
	var lever: Node = r.host.template
	lever.call("pick_mass", 0)
	lever.call("pick_slot", "left", 2)
	lever.call("pick_mass", 1)
	lever.call("pick_slot", "right", 4)
	await _frames(10)
	await _shot("f066-10-simulation_balanced")
	r.release()
	assert_bool(await _until(func() -> bool: return r.pending_run.is_empty() and r.runs_used > 0, 20.0)).is_true()
	assert_bool(r.goal_reached).override_failure_message("goal reached").is_true()
	await _shot("f066-10-simulation_goal_reached")
	# #12: a run whose action times go backwards → 422 SIMULATION_LOG_INVALID → "Thí nghiệm chưa ghi đúng".
	if not r.locked_runs:
		r.retry()
		lever.call("pick_mass", 0)
		lever.call("pick_slot", "left", 2)
		var run: Dictionary = r.host.release()
		var entries: Array = run.get("action_log", []) as Array
		if entries.size() >= 2:
			(entries[entries.size() - 1] as Dictionary)["t_ms"] = 0
			(entries[0] as Dictionary)["t_ms"] = 5000
		r.pending_run = run
		var used: int = r.runs_used
		r.release()
		assert_bool(await _until(func() -> bool: return r.runs_used > used, 20.0)).is_true()
		assert_str(String(services.learning.last_error_code)).is_equal(LearningService.CODE_LOG_INVALID)
		await _shot("f066-12-simulation_log_invalid")
	assert_array(denied).is_empty()
