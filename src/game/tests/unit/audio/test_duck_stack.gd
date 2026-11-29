extends GdUnitTestSuite
## F137-AC-07, AC-09 (TC-UI-015): DuckStack — reasons add up, the deepest level is in effect, the music comes back to the
## Settings level only when no reason is left; listening/exam silence.


func test_reasons_add_up_and_the_deepest_wins() -> void:
	var d: AudioDuckStack = AudioDuckStack.new()
	assert_float(d.level_db()).is_equal(0.0)
	d.push(&"voice", -12.0)
	assert_float(d.level_db()).is_equal(-12.0)
	assert_bool(d.silenced()).is_false()
	d.push(&"exam", AudioDuckStack.SILENT_DB)
	assert_float(d.level_db()).is_equal(AudioDuckStack.SILENT_DB)
	assert_bool(d.silenced()).is_true()
	d.release(&"exam")
	assert_float(d.level_db()).is_equal(-12.0)
	d.release(&"voice")
	assert_bool(d.is_empty()).is_true()
	assert_float(d.level_db()).is_equal(0.0)


func test_levels_are_clamped_and_a_reason_updates_in_place() -> void:
	var d: AudioDuckStack = AudioDuckStack.new()
	d.push(&"voice", -200.0)
	assert_float(d.level_db()).is_equal(AudioDuckStack.SILENT_DB)
	d.push(&"voice", 5.0)
	assert_float(d.level_db()).is_equal(0.0)
	assert_int(d.reasons().size()).is_equal(1)
