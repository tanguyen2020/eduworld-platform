extends SceneTree
## TEST-ONLY live run of the real game against the backend compose (quickstart §2 steps of F071, F137, F138, F140,
## F141 that need "client Godot nối stack"): boots the real Boot → Splash → resume/login → WorldRoot with the real
## autoloads (ApiClient, AuthService, AppState services, RealtimeClient, AudioDirector), then runs the checks of the
## requested steps, prints one `LIVE_CHECK` line per check and saves screenshots for the reviewer. Needs a renderer:
##   godot --path src/game --rendering-method gl_compatibility --rendering-driver opengl3 --audio-driver Dummy \
##         --device-id=<uuid> -s res://tools/live_world.gd -- --env=local --user=<username> --out=<dir outside repo> \
##         --steps=hub,f141_hidden,f137,f138,f140,f071
## Session: EDUWORLD_IT_SESSION_DIR (outside the repository, same `<username>.json` records as LiveBackend) — resumed
## with the stored refresh token (no password); a password login only when no valid record exists, the password from
## EDUWORLD_IT_STUDENT_PASSWORD (never printed). The rotated refresh token is written back at the end; the folder holds
## live tokens and is deleted after the run (AGENTS R4). Exit 0 when every check passed, 1 otherwise, 2 on a setup error.
## The work is done by tools/lib/live_world_runner.gd, loaded once the autoloads exist.


func _initialize() -> void:
	_run.call_deferred()


func _run() -> void:
	if DisplayServer.get_name() == "headless":
		printerr("live_world: needs a renderer (run without --headless)")
		quit(2)
		return
	var script: GDScript = load("res://tools/lib/live_world_runner.gd") as GDScript
	if script == null or not script.can_instantiate():
		printerr("live_world: tools/lib/live_world_runner.gd does not compile")
		quit(2)
		return
	var runner: Node = script.new() as Node
	runner.name = "LiveWorldRunner"
	root.add_child(runner)
	var code: int = await runner.call("run", OS.get_cmdline_user_args())
	quit(code)
