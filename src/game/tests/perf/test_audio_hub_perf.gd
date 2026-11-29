extends GdUnitTestSuite
## F137-AC-30 (TC-PERF-026, TC-PERF-009 part): with music + ambience + short sounds running, a zone change (load the new
## tracks, start the crossfade, release the old zone) and a burst of short sounds never take a frame budget: each call
## stays far under 50 ms on the CI machine (the device FPS on the mid-range Android is measured in the lab, quickstart §2).

const ZONES: Array = [
	["main_hub", "hub", "amb.main_hub"], ["learning_zone.math", "zone.learning_zone.math", "amb.learning_zone.math"],
	["learning_zone.science", "zone.learning_zone.science", "amb.learning_zone.science"],
	["social_zone", "zone.social_zone", "amb.social_zone"], ["arena", "arena", "amb.arena"],
]
const MAX_MS: float = 50.0


func test_zone_changes_and_sound_bursts_stay_under_50_ms() -> void:
	var d: Node = (load("res://scripts/core/audio_director.gd") as GDScript).new() as Node
	d.set("follow_settings", false)
	add_child(d)
	d.set("require_interaction", false)
	var worst: float = 0.0
	for pass_no: int in 2:
		for z: Array in ZONES:
			var t0: int = Time.get_ticks_usec()
			d.call("enter_zone", String(z[0]), String(z[1]), String(z[2]))
			worst = maxf(worst, float(Time.get_ticks_usec() - t0) / 1000.0)
			# The frame that takes the loaded track (worker thread) and starts the crossfade.
			while bool(d.call("loading")):
				await await_idle_frame()
				var t2: int = Time.get_ticks_usec()
				d.call("_process", 0.0)
				worst = maxf(worst, float(Time.get_ticks_usec() - t2) / 1000.0)
			var t1: int = Time.get_ticks_usec()
			for event: StringName in [&"ui_tap", &"correct", &"xp_tick", &"reward", &"footstep_grass_a"]:
				d.call("play", event)
			worst = maxf(worst, float(Time.get_ticks_usec() - t1) / 1000.0)
	print("f137-perf worst audio call %.2f ms" % worst)
	assert_float(worst).is_less(MAX_MS)
	d.free()
