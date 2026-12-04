extends GdUnitTestSuite
## F137-AC-30 (TC-PERF-026, TC-PERF-009 part): with music + ambience + short sounds running, a zone change (load the new
## tracks, start the crossfade, release the old zone) and a burst of short sounds never take a frame budget: each call
## stays far under 50 ms on the CI machine (the device FPS on the mid-range Android is measured in the lab, quickstart §2).
## The worst call of a run is load-sensitive on a shared CI machine (PERFORMANCE_BUDGET §15 step 8, `perf_timing_samples`):
## the whole run (2 passes over the 5 zones) repeats PerfTiming.SAMPLES times, each on a NEW AudioDirector so every zone
## change really loads its tracks on the worker thread and every short sound really loads (nothing served from the cache
## of an earlier run), and the worst call of the best run is compared with the unchanged threshold.

const PerfTiming := preload("res://tests/perf/perf_timing.gd")

const ZONES: Array = [
	["main_hub", "hub", "amb.main_hub"], ["learning_zone.math", "zone.learning_zone.math", "amb.learning_zone.math"],
	["learning_zone.science", "zone.learning_zone.science", "amb.learning_zone.science"],
	["social_zone", "zone.social_zone", "amb.social_zone"], ["arena", "arena", "amb.arena"],
]
const SOUNDS: Array[StringName] = [&"ui_tap", &"correct", &"xp_tick", &"reward", &"footstep_grass_a"]
const MAX_MS: float = 50.0


func test_zone_changes_and_sound_bursts_stay_under_50_ms() -> void:
	var worsts: Array[float] = []
	for run: int in PerfTiming.SAMPLES:
		worsts.append(await _worst_call_ms())
	var worst: float = PerfTiming.best(worsts)
	prints("f137-perf worst audio call per run ms:", worsts)
	print("f137-perf worst audio call %.2f ms (best of %d runs)" % [worst, PerfTiming.SAMPLES])
	assert_float(worst).override_failure_message("worst audio call %.2f ms (runs %s)" % [worst, worsts]).is_less(MAX_MS)


## Coroutine: one run on a fresh AudioDirector; returns its slowest call (ms). Every run measures the same work: each
## zone change waits on a worker-thread load and ends with the zone music + ambience playing, each burst plays sounds.
func _worst_call_ms() -> float:
	var d: Node = (load("res://scripts/core/audio_director.gd") as GDScript).new() as Node
	d.set("follow_settings", false)
	add_child(d)
	d.set("require_interaction", false)
	var worst: float = 0.0
	var loads: int = 0
	var played: int = 0
	for pass_no: int in 2:
		for z: Array in ZONES:
			var t0: int = Time.get_ticks_usec()
			d.call("enter_zone", String(z[0]), String(z[1]), String(z[2]))
			worst = maxf(worst, float(Time.get_ticks_usec() - t0) / 1000.0)
			# The frame that takes the loaded track (worker thread) and starts the crossfade.
			if bool(d.call("loading")):
				loads += 1
			while bool(d.call("loading")):
				await await_idle_frame()
				var t2: int = Time.get_ticks_usec()
				d.call("_process", 0.0)
				worst = maxf(worst, float(Time.get_ticks_usec() - t2) / 1000.0)
			assert_str(String(d.get("music_id"))).is_equal(String(d.get("zone_music")))
			assert_str(String(d.get("ambience_id"))).is_equal(String(d.get("zone_ambience")))
			var t1: int = Time.get_ticks_usec()
			for event: StringName in SOUNDS:
				if bool(d.call("play", event)):
					played += 1
			worst = maxf(worst, float(Time.get_ticks_usec() - t1) / 1000.0)
	# Not a cached no-op: the run loaded tracks on the worker thread and played its sounds.
	assert_int(loads).is_greater(0)
	assert_int(played).is_greater(0)
	d.free()
	return worst
