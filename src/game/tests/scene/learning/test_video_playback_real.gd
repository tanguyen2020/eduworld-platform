extends GdUnitTestSuite
## VideoPlayback on a real `VideoStreamPlayer` (F065-AC-15, AC-24, AC-08) — the renderer tests use a scripted fake, so
## these check the engine behaviour the fake cannot: a segment loaded while the player is paused (branch prompt, cue)
## must play, and a seek before play (resume "Xem tiếp từ …") must hold. Fixture: a synthetic 4 s 64×36 Theora clip
## made by Godot's Movie Maker (`--write-movie`, hue sweep, no real content) — tests/fixtures/media.

const CLIP: String = "res://tests/fixtures/media/synthetic_hue_4s_64x36.ogv"
const WAIT_SEC: float = 5.0

var player: VideoStreamPlayer = null
var playback: VideoPlayback = null


func before_test() -> void:
	player = VideoStreamPlayer.new()
	add_child(player)
	playback = VideoPlayback.new(player)


func after_test() -> void:
	player.stop()
	player.queue_free()


func _until(condition: Callable, seconds: float = WAIT_SEC) -> bool:
	var end: int = Time.get_ticks_msec() + int(seconds * 1000.0)
	while Time.get_ticks_msec() < end:
		if bool(condition.call()):
			return true
		await get_tree().process_frame
	return bool(condition.call())


func test_plays_the_clip() -> void:
	assert_bool(playback.load_file(CLIP)).is_true()
	playback.play()
	assert_bool(playback.is_playing()).is_true()
	assert_bool(await _until(func() -> bool: return playback.position_ms() > 300)).override_failure_message(
			"position %d" % playback.position_ms()).is_true()


## The branch prompt pauses the player, then the chosen segment is loaded and played from 0 (renderer `_branch_chosen`).
func test_a_segment_loaded_while_paused_plays() -> void:
	assert_bool(playback.load_file(CLIP)).is_true()
	playback.play()
	assert_bool(await _until(func() -> bool: return playback.position_ms() > 300)).is_true()
	playback.pause()
	assert_bool(playback.is_playing()).is_false()
	assert_bool(playback.load_file(CLIP)).is_true()
	playback.seek(0)
	playback.play()
	assert_bool(playback.is_playing()).override_failure_message("still paused after play()").is_true()
	assert_bool(await _until(func() -> bool: return playback.position_ms() > 300)).override_failure_message(
			"segment stuck at %d ms" % playback.position_ms()).is_true()


## "Xem tiếp từ …": a fresh stream is sought before play and starts there, not at 0.
func test_seek_before_play_holds() -> void:
	assert_bool(playback.load_file(CLIP)).is_true()
	playback.seek(2000)
	playback.play()
	assert_bool(await _until(func() -> bool: return playback.position_ms() > 0, 2.0)).is_true()
	assert_int(playback.position_ms()).override_failure_message("started at %d ms" % playback.position_ms()).is_greater_equal(1900)
