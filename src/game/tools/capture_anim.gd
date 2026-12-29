extends SceneTree
## Animation audit (F138, CHARACTER_SYSTEM §4): films characters in the real zones as numbered frames and one contact
## sheet per sequence, and prints how much every bone moved, so a static character is found by its pose and not by eye.
## Needs a renderer (not --headless) and a fixed clock, so frame n is always the same moment:
##   godot --path src/game --rendering-method gl_compatibility --fixed-fps 60 -s res://tools/capture_anim.gd -- \
##         --out=<dir> [--tag=after] [--only=player,remote,seat,npc,lineup] [--kit=code] [--frames=on]
## The work is done by tools/lib/anim_capture.gd, loaded once the autoloads exist. Display only: no network.


func _initialize() -> void:
	_run.call_deferred()


func _run() -> void:
	if DisplayServer.get_name() == "headless":
		printerr("capture_anim: needs a renderer (run without --headless)")
		quit(2)
		return
	var runner: Node = (load("res://tools/lib/anim_capture.gd") as GDScript).new() as Node
	root.add_child(runner)
	var code: int = await runner.call("run", OS.get_cmdline_user_args())
	runner.queue_free()
	quit(code)
