extends Control
## TEST-ONLY benchmark of the `physics.lever` v1 template (F066 T048, F066-AC-24, TC-SIM-005, TC-PERF-020;
## SIMULATION_ENGINE §6): the real SimulationRenderer (SimulationHost + packaged template, the Web/Low "lite" path when
## `OS.has_feature("web")` or the Low preset) opened with the contract fixture of a simulation attempt.
## - Headless (CI, `tests/perf/test_simulation_lever_benchmark.gd`): template load time ≤ 1 s cached (SIMULATION_ENGINE
##   §6 "đã cache thì ≤ 1 giây"); the network part of "≤ 3 s on 10 Mbps" is the template pack size, measured by the
##   export check.
## - With a renderer (`godot --path src/game res://tests/perf/SimulationLeverBenchmark.tscn -- --seconds=10`, or the Web
##   export of the lab/bench build with this scene as the first engine argument): a student-like loop (pick a mass, place
##   it, take it off) every `ACTION_EVERY_SEC`, frame times recorded, one JSON line prefixed `SIM_BENCH ` printed (the
##   browser console of the Web build) and the app quits.
## Data: SimulationFixtures (TEST-ONLY contract fixture, AGENTS R17); no network.

const RENDERER: String = "res://scenes/learning/activity_renderers/simulation/SimulationRenderer.tscn"
const DEFAULT_SECONDS: float = 10.0
const ACTION_EVERY_SEC: float = 0.5
## SIMULATION_ENGINE §6: ≥ 30 FPS (mid-range device), template load ≤ 1 s once cached.
const TARGET_FPS: float = 30.0
const CACHED_LOAD_MS: int = 1000
const PREFIX: String = "SIM_BENCH "

var renderer: SimulationRenderer = null
var seconds: float = DEFAULT_SECONDS
var load_ms: float = 0.0
var lite: bool = false
var actions_done: int = 0
var _frames: PackedFloat32Array = PackedFloat32Array()
var _elapsed: float = 0.0
var _next_action: float = ACTION_EVERY_SEC
var _step: int = 0


func _ready() -> void:
	set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	for arg: String in OS.get_cmdline_user_args() + OS.get_cmdline_args():
		if arg.begins_with("--seconds="):
			seconds = arg.trim_prefix("--seconds=").to_float()
	var started: int = Time.get_ticks_usec()
	renderer = (load(RENDERER) as PackedScene).instantiate() as SimulationRenderer
	add_child(renderer)
	renderer.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	var ctx: RendererContext = RendererContext.new()
	ctx.content_language = "vi"
	renderer.setup(AttemptModel.from_dict(SimulationFixtures.attempt()), ctx)
	load_ms = float(Time.get_ticks_usec() - started) / 1000.0
	lite = renderer.host != null and renderer.host.template != null and bool(renderer.host.template.get("lite"))
	set_process(DisplayServer.get_name() != "headless" and get_tree().current_scene == self)


## True when the packaged template opened (no "update required").
func template_loaded() -> bool:
	return renderer != null and renderer.host != null and renderer.host.template != null


## One student step: select mass 0 → place it on the left slot 2 → select mass 1 → place it right slot 4 → take both off.
func act() -> void:
	var lever: Node = renderer.host.template
	match _step % 6:
		0:
			lever.call("pick_mass", 0)
		1:
			lever.call("pick_slot", "left", 2)
		2:
			lever.call("pick_mass", 1)
		3:
			lever.call("pick_slot", "right", 4)
		4:
			lever.call("pick_mass", 0)
			lever.call("pick_mass", 0)
		5:
			lever.call("reset_run")
	_step += 1
	actions_done += 1


func _process(delta: float) -> void:
	_elapsed += delta
	_frames.append(delta * 1000.0)
	if _elapsed >= _next_action and template_loaded():
		_next_action += ACTION_EVERY_SEC
		act()
	if _elapsed >= seconds:
		set_process(false)
		print(PREFIX + JSON.stringify(report()))
		get_tree().quit()


func report() -> Dictionary:
	return {
		"scene": "simulation_lever", "template": "physics.lever@1", "loaded": template_loaded(), "lite": lite,
		"load_ms": snappedf(load_ms, 0.01), "frames": _frames.size(), "actions": actions_done,
		"fps_p50": QualityPolicy.fps_p50(_frames), "fps_p10": QualityPolicy.fps_p10(_frames),
		"frame_ms_p95": QualityPolicy.percentile(_frames, 95.0),
		"web": OS.has_feature("web"), "renderer": RenderingServer.get_current_rendering_method(),
		"adapter": RenderingServer.get_video_adapter_name(), "preset": QualityManager.preset,
	}
