extends GdUnitTestSuite
## F066 T048 (F066-AC-24, TC-SIM-005; SIMULATION_ENGINE §6): CI guard of the `physics.lever` v1 benchmark scene — the
## packaged template opens through the real SimulationRenderer within the cached load time (≤ 1 s), the Low preset
## takes the lite path, and the student loop of the benchmark only uses template actions (place, remove, reset).
## FPS on the Web export and on DEV-AND-MID1 are measured with a renderer (SimulationLeverBenchmark.tscn, quickstart
## F066 §5), not here.

const BENCHMARK: String = "res://tests/perf/SimulationLeverBenchmark.tscn"
const BenchmarkScript := preload("res://tests/perf/simulation_lever_benchmark.gd")
const PerfTiming := preload("res://tests/perf/perf_timing.gd")

var _preset: String = ""


func before_test() -> void:
	_preset = QualityManager.preset


func after_test() -> void:
	QualityManager.preset = _preset
	QualityManager.suspend_reasons.clear()


func test_template_loads_within_the_cached_budget() -> void:
	var samples: Array[float] = []
	for i: int in PerfTiming.SAMPLES:
		var runner: GdUnitSceneRunner = scene_runner(BENCHMARK)
		await runner.simulate_frames(1)
		var bench: Node = runner.scene()
		assert_bool(bool(bench.call("template_loaded"))).is_true()
		samples.append(float(bench.get("load_ms")))
		runner = null
	var best: float = PerfTiming.best(samples)
	prints("simulation_lever load_ms (best of %d):" % samples.size(), best)
	assert_float(best).is_less_equal(float(BenchmarkScript.CACHED_LOAD_MS))


func test_low_preset_opens_the_lite_template() -> void:
	QualityManager.preset = QualityPolicy.LOW
	var runner: GdUnitSceneRunner = scene_runner(BENCHMARK)
	await runner.simulate_frames(1)
	assert_bool(bool(runner.scene().get("lite"))).is_true()


func test_student_loop_moves_the_lever_and_resets() -> void:
	var runner: GdUnitSceneRunner = scene_runner(BENCHMARK)
	await runner.simulate_frames(1)
	var bench: Node = runner.scene()
	var lever: Node = (bench.get("renderer") as SimulationRenderer).host.template
	for i: int in 4:
		bench.call("act")
	assert_int(((lever.get("model") as RefCounted).get("state") as Dictionary).size()).is_equal(2)
	bench.call("act")
	bench.call("act")
	assert_int(((lever.get("model") as RefCounted).get("state") as Dictionary).size()).is_equal(0)
	assert_int(int(bench.get("actions_done"))).is_equal(6)
