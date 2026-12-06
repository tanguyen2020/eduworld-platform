extends GdUnitTestSuite
## AwaitUntil (TEST-ONLY helper, TEST_STRATEGY §3): bounded waits on a result instead of frame-delta timers. A wait
## returns as soon as its condition holds and gives up at its cap (frames or wall clock) so a broken flow still fails;
## a result that arrives on the frame after a slow frame is still awaited (the hazard of `await_millis`).

## A frame longer than the former fixed waits (a loaded machine running the whole suite).
const SLOW_FRAME_MS: int = 250


func test_frames_returns_once_the_condition_holds() -> void:
	var start: int = Engine.get_process_frames()
	var held: bool = await AwaitUntil.frames(func() -> bool: return Engine.get_process_frames() >= start + 3)
	assert_bool(held).is_true()
	assert_int(Engine.get_process_frames() - start).is_between(3, 4)


func test_frames_gives_up_after_the_cap() -> void:
	var start: int = Engine.get_process_frames()
	var held: bool = await AwaitUntil.frames(func() -> bool: return false, 5)
	assert_bool(held).is_false()
	assert_int(Engine.get_process_frames() - start).is_equal(5)


func test_wall_follows_the_wall_clock() -> void:
	var start: int = Time.get_ticks_msec()
	var held: bool = await AwaitUntil.wall(func() -> bool: return Time.get_ticks_msec() >= start + 30, 5000)
	assert_bool(held).is_true()
	assert_int(Time.get_ticks_msec() - start).is_between(30, 4999)


func test_wall_gives_up_after_the_timeout() -> void:
	var start: int = Time.get_ticks_msec()
	var held: bool = await AwaitUntil.wall(func() -> bool: return false, 50)
	assert_bool(held).is_false()
	assert_int(Time.get_ticks_msec() - start).is_greater_equal(50)


func test_frames_waits_for_a_reply_after_a_slow_frame() -> void:
	# Like FakeHttp: the reply arrives on the next frame. A slow frame before the action used to end a fixed
	# `await_millis` in the very frame of the action, before the reply.
	var replied: Array[bool] = [false]
	await get_tree().process_frame
	OS.delay_msec(SLOW_FRAME_MS)
	await get_tree().process_frame
	get_tree().process_frame.connect(func() -> void: replied[0] = true, CONNECT_ONE_SHOT)
	var held: bool = await AwaitUntil.frames(func() -> bool: return replied[0])
	assert_bool(held).is_true()
