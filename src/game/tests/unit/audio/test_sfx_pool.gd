extends GdUnitTestSuite
## F137-AC-19 (TC-UI-016): the SFX pool — the same event never twice within 80 ms, never more than
## `audio_sfx_max_voices` at once, UI sounds give way to learning feedback, and a sound of lower priority than every
## busy voice is dropped.


func test_twenty_taps_in_a_row_never_overlap_within_80_ms() -> void:
	var pool: AudioSfxPool = AudioSfxPool.new(8, 80)
	var started: int = 0
	for i: int in 20:
		if pool.claim(&"ui_tap", 1, i * 20, 100) >= 0:
			started += 1
	# 20 taps 20 ms apart = 400 ms → one sound per 80 ms window.
	assert_int(started).is_equal(5)
	assert_int(pool.busy(380)).is_less_equal(8)


func test_never_more_than_max_voices_and_feedback_wins_over_ui() -> void:
	var pool: AudioSfxPool = AudioSfxPool.new(3, 80)
	assert_int(pool.claim(&"a", 1, 0, 1000)).is_greater_equal(0)
	assert_int(pool.claim(&"b", 1, 0, 1000)).is_greater_equal(0)
	assert_int(pool.claim(&"c", 1, 0, 1000)).is_greater_equal(0)
	assert_int(pool.busy(10)).is_equal(3)
	# Full: a learning feedback sound takes the place of a UI sound.
	assert_int(pool.claim(&"correct", 3, 10, 500)).is_greater_equal(0)
	assert_int(pool.busy(20)).is_equal(3)
	# Full of feedback/UI: a world sound (footstep) is dropped.
	assert_int(pool.claim(&"step", 0, 20, 100)).is_less(0)


func test_a_voice_is_free_again_when_its_sound_ended() -> void:
	var pool: AudioSfxPool = AudioSfxPool.new(1, 80)
	assert_int(pool.claim(&"x", 3, 0, 100)).is_equal(0)
	assert_int(pool.claim(&"y", 0, 50, 100)).is_less(0)
	assert_int(pool.claim(&"y", 0, 150, 100)).is_equal(0)
