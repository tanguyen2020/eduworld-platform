extends GdUnitTestSuite
## F149-AC-11 (T015): the worked example overlay reuses VoiceOverPlayer. In `g1_3` (auto-read) the clip of what just
## appeared plays by itself — the problem on opening, then step 1, then each new step; a new step stops the old clip,
## closing stops it. Older bands do not auto-play but have the "Đọc to" button when there is a clip. Text is always on
## screen; muted or without a file only the text and the muted speaker icon show. The clips come from a TEST FAKE
## MediaLoader (AGENTS R17) that answers every audio URL with a short silent tone.

const OVERLAY_SCENE: String = "res://scenes/learning/WorkedExampleOverlay.tscn"
const PROBLEM_AUDIO: String = "0f630000-0000-4000-8000-0000000000c2"
const STEP1_AUDIO: String = "0f630000-0000-4000-8000-0000000000c3"

var _voice_bus: int = -1


## TEST FAKE: a MediaLoader that never touches the network; every audio URL is the same short tone.
class ToneMediaLoader:
	extends MediaLoader
	var asked: PackedStringArray = []

	func _init() -> void:
		super(null)

	func audio(url: String) -> AudioStream:
		asked.append(url)
		var wav: AudioStreamWAV = AudioStreamWAV.new()
		wav.format = AudioStreamWAV.FORMAT_8_BITS
		wav.mix_rate = 8000
		var data: PackedByteArray = PackedByteArray()
		data.resize(16000)
		wav.data = data
		return wav


func before_test() -> void:
	_voice_bus = AudioServer.get_bus_index(&"Voice")


func after_test() -> void:
	AudioServer.set_bus_mute(_voice_bus, false)


func _ctx(auto_voice: bool) -> RendererContext:
	var ctx: RendererContext = RendererContext.new()
	ctx.media = ToneMediaLoader.new()
	ctx.auto_voice = auto_voice
	ctx.grade_band = "g1_3" if auto_voice else "g8_9"
	return ctx


func _overlay() -> Control:
	var overlay: Control = auto_free((load(OVERLAY_SCENE) as PackedScene).instantiate()) as Control
	add_child(overlay)
	return overlay


## The fixture with a clip on step 2 as well (problem c2, step 1 c3, step 2 c2).
func _lesson_with_step2_audio() -> Dictionary:
	var lesson: Dictionary = LearningFixtures.lesson_with_examples()
	var ex: Dictionary = (lesson["worked_examples"] as Array)[0] as Dictionary
	((ex["steps"] as Array)[1] as Dictionary)["audio_ref"] = PROBLEM_AUDIO
	return lesson


func _settle() -> void:
	for i: int in 5:
		await await_idle_frame()


func test_g1_3_plays_the_problem_then_each_new_step() -> void:
	var overlay: Control = _overlay()
	overlay.call("open_lesson", _lesson_with_step2_audio(), _ctx(true), "we_mul_bags")
	await _settle()
	assert_bool(bool(overlay.call("is_voice_playing"))).is_true()
	assert_str(String(overlay.call("current_voice_ref"))).is_equal(PROBLEM_AUDIO)
	assert_str(String(overlay.call("speaker_icon"))).is_equal("sound_on")
	# The problem clip ends: step 1 (already on screen) is read next.
	(overlay.get_node("%Voice") as Node).emit_signal("playback_finished")
	await _settle()
	assert_str(String(overlay.call("current_voice_ref"))).is_equal(STEP1_AUDIO)
	assert_bool(bool(overlay.call("is_voice_playing"))).is_true()
	overlay.call("next_step")
	await _settle()
	assert_str(String(overlay.call("current_voice_ref"))).is_equal(PROBLEM_AUDIO)
	assert_bool(bool(overlay.call("is_voice_playing"))).is_true()
	# Step 3 has no clip: the old one stops, the text stays, the muted icon shows.
	overlay.call("next_step")
	await _settle()
	assert_bool(bool(overlay.call("is_voice_playing"))).is_false()
	assert_str(String(overlay.call("speaker_icon"))).is_equal("sound_off")
	assert_bool((overlay.get_node("%ReadAloud") as Control).visible).is_false()


func test_closing_stops_the_voice() -> void:
	var overlay: Control = _overlay()
	overlay.call("open_lesson", _lesson_with_step2_audio(), _ctx(true), "we_mul_bags")
	await _settle()
	assert_bool(bool(overlay.call("is_voice_playing"))).is_true()
	overlay.call("close")
	assert_bool(bool(overlay.call("is_voice_playing"))).is_false()


func test_older_bands_do_not_autoplay_but_can_replay() -> void:
	var overlay: Control = _overlay()
	overlay.call("open_lesson", _lesson_with_step2_audio(), _ctx(false), "we_mul_bags")
	await _settle()
	assert_bool(bool(overlay.call("is_voice_playing"))).is_false()
	var read: Button = overlay.get_node("%ReadAloud") as Button
	assert_bool(read.is_visible_in_tree()).is_true()
	read.pressed.emit()
	assert_bool(bool(overlay.call("is_voice_playing"))).is_true()


func test_muted_shows_text_and_the_muted_icon() -> void:
	AudioServer.set_bus_mute(_voice_bus, true)
	var overlay: Control = _overlay()
	overlay.call("open_lesson", _lesson_with_step2_audio(), _ctx(true), "we_mul_bags")
	await _settle()
	assert_bool(bool(overlay.call("is_voice_playing"))).is_false()
	assert_str(String(overlay.call("speaker_icon"))).is_equal("sound_off")
	assert_bool((overlay.get_node("%ReadAloud") as Control).visible).is_false()
	assert_int(int(overlay.call("shown_step_count"))).is_equal(1)


func test_no_clip_means_text_only() -> void:
	var lesson: Dictionary = LearningFixtures.lesson_with_examples()
	var ex: Dictionary = (lesson["worked_examples"] as Array)[0] as Dictionary
	ex.erase("media")
	var overlay: Control = _overlay()
	var ctx: RendererContext = _ctx(true)
	overlay.call("open_lesson", lesson, ctx, "we_mul_bags")
	await _settle()
	assert_bool(bool(overlay.call("is_voice_playing"))).is_false()
	assert_str(String(overlay.call("speaker_icon"))).is_equal("sound_off")
	assert_bool((overlay.get_node("%ReadAloud") as Control).visible).is_false()
	assert_int((ctx.media as ToneMediaLoader).asked.size()).is_equal(0)
