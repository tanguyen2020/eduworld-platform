class_name AwaitUntil
extends RefCounted
## TEST-ONLY (AGENTS R17): bounded waits for GdUnit tests (TEST_STRATEGY §3). GdUnit `await_millis(n)` and
## `get_tree().create_timer(s)` count the frame delta, not the wall clock: after one slow frame (a loaded machine running
## the whole suite) such a wait runs out in the very frame of the action, before a FakeHttp reply (next frame), a
## threaded load or a live backend has answered. Wait on the result itself instead, with a cap so a broken flow
## still fails (the test keeps asserting the result after the wait).

## Frame cap of `frames` (FakeHttp, deferred calls and scene signals settle within a few frames).
const MAX_FRAMES: int = 120
## Physics ticks in which a moved body is reported by every Area3D it entered or left (the step after the move finds the
## overlap, the next tick emits the signals), with room for scripts that follow in their own `_physics_process`.
const OVERLAP_TICKS: int = 5


## Awaits frames until `done` returns true or `max_frames` frames went by; returns whether `done` held. For results that
## move with frames (FakeHttp answers on a later frame, deferred calls, signals of the scene).
static func frames(done: Callable, max_frames: int = MAX_FRAMES) -> bool:
	var tree: SceneTree = Engine.get_main_loop() as SceneTree
	for i: int in max_frames:
		if bool(done.call()):
			return true
		await tree.process_frame
	return bool(done.call())


## Awaits frames until `done` returns true or `timeout_ms` of wall-clock time went by; returns whether `done` held. For
## results of another thread or process (threaded resource load, a live backend) that do not follow the frame count.
static func wall(done: Callable, timeout_ms: int) -> bool:
	var tree: SceneTree = Engine.get_main_loop() as SceneTree
	var deadline: int = Time.get_ticks_msec() + timeout_ms
	while not bool(done.call()):
		if Time.get_ticks_msec() >= deadline:
			return false
		await tree.process_frame
	return true


## Awaits `count` physics ticks. For results of the physics step (Area3D enter/exit, `_physics_process`, SpringArm3D): a
## headless run does not cap its process frames, so on a fast machine ten of them can end before one physics tick.
static func physics_ticks(count: int) -> void:
	var tree: SceneTree = Engine.get_main_loop() as SceneTree
	for i: int in count:
		await tree.physics_frame

