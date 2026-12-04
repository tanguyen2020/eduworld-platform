@tool
extends EditorPlugin
## Unattended LightmapGI bake (WORLD_RENDERING §7; PERFORMANCE_BUDGET §5 "Bóng" — static sun shadows in the shadowmask).
## Godot 4.7 bakes lightmaps only in the editor (no script/headless API), so tools/world/bake_lightmaps.sh starts the
## editor (not headless) with this plugin enabled for that run only and the scenes as user arguments:
##   godot -e --path src/game -- --bake-lightmaps=res://scenes/world/zones/main_hub/Zone.tscn,res://…/social_zone/Zone.tscn
## For each scene: open it, select its LightmapGI, press the editor's own "Bake Lightmaps" button (LightmapGIEditorPlugin:
## it writes `<scene>.lmbake`, `<scene>.exr` and the shadowmask `<scene>_shadow.png` next to the scene); then quit the
## editor. The scene is NOT saved (the editor would rewrite the whole hand-made file): its LightmapGI must already point
## at `<scene>.lmbake` (`light_data = ExtResource(…)`), which is checked. Prints one `lightmap_bake:` line per scene and
## exits with code 1 when a scene could not be baked.

const ARG: String = "--bake-lightmaps="
const SETTLE_FRAMES: int = 90
const OPEN_ATTEMPTS: int = 10
const BAKE_TIMEOUT_MS: int = 900000

var _failed: int = 0


func _enter_tree() -> void:
	var scenes: PackedStringArray = _scenes()
	print("lightmap_bake: plugin loaded, %d scene(s)" % scenes.size())
	if not scenes.is_empty():
		# The editor window is usually not focused during an unattended run: without this it sleeps between frames.
		OS.low_processor_usage_mode = false
		_run.call_deferred(scenes)


func _scenes() -> PackedStringArray:
	for arg: String in OS.get_cmdline_user_args():
		if arg.begins_with(ARG):
			return arg.trim_prefix(ARG).split(",", false)
	return PackedStringArray()


func _frames(count: int) -> void:
	for i: int in count:
		await get_tree().process_frame


func _run(scenes: PackedStringArray) -> void:
	await _frames(SETTLE_FRAMES)
	print("lightmap_bake: editor ready")
	for path: String in scenes:
		await _bake(path)
	print("lightmap_bake: done, %d failed" % _failed)
	get_tree().quit(1 if _failed > 0 else 0)


func _bake(path: String) -> void:
	if not ResourceLoader.exists(path):
		_fail(path, "no such scene")
		return
	# The editor may still be importing (first start, changed meshes): retry the open for a while.
	var root: Node = null
	for attempt: int in OPEN_ATTEMPTS:
		EditorInterface.open_scene_from_path(path)
		await _frames(SETTLE_FRAMES)
		root = EditorInterface.get_edited_scene_root()
		if root != null and root.scene_file_path == path:
			break
	if root == null or root.scene_file_path != path:
		_fail(path, "scene did not open")
		return
	var found: Array[Node] = root.find_children("*", "LightmapGI", true, false)
	if found.is_empty():
		_fail(path, "no LightmapGI")
		return
	var lightmap: LightmapGI = found[0] as LightmapGI
	EditorInterface.get_selection().clear()
	EditorInterface.get_selection().add_node(lightmap)
	EditorInterface.edit_node(lightmap)
	await _frames(10)
	var button: Button = _bake_button(EditorInterface.get_base_control())
	if button == null:
		_fail(path, "Bake Lightmaps button not found")
		return
	var data_path: String = path.get_basename() + ".lmbake"
	var before: int = FileAccess.get_modified_time(data_path) if FileAccess.file_exists(data_path) else 0
	if lightmap.light_data == null:
		# First bake of the scene: without data the editor asks for a file in a dialog; the data path is the default one.
		var data: LightmapGIData = LightmapGIData.new()
		data.take_over_path(data_path)
		lightmap.light_data = data
	var started: int = Time.get_ticks_msec()
	button.pressed.emit()
	while Time.get_ticks_msec() - started < BAKE_TIMEOUT_MS:
		await _frames(5)
		if FileAccess.file_exists(data_path) and FileAccess.get_modified_time(data_path) > before and lightmap.light_data != null:
			break
	if lightmap.light_data == null or not FileAccess.file_exists(data_path) or FileAccess.get_modified_time(data_path) <= before:
		_fail(path, "bake did not finish")
		return
	await _frames(20)
	if not FileAccess.get_file_as_string(path).contains("path=\"%s\"" % data_path):
		_fail(path, "baked, but the scene does not reference %s: add it as the LightmapGI light_data by hand" % data_path)
		return
	print("lightmap_bake: baked %s in %d ms (%d lightmap, %d shadowmask texture(s))" % [path, Time.get_ticks_msec() - started,
		lightmap.light_data.get_lightmap_textures().size(), lightmap.light_data.get_shadowmask_textures().size()])


## The editor's "Bake Lightmaps" button: the Button whose `pressed` goes to the LightmapGIEditorPlugin (any UI language).
func _bake_button(node: Node) -> Button:
	if node is Button:
		for c: Dictionary in (node as Button).pressed.get_connections():
			var target: Object = (c["callable"] as Callable).get_object()
			if target != null and target.get_class() == "LightmapGIEditorPlugin":
				return node as Button
	for child: Node in node.get_children():
		var found: Button = _bake_button(child)
		if found != null:
			return found
	return null


func _fail(path: String, why: String) -> void:
	_failed += 1
	printerr("lightmap_bake: FAILED %s: %s" % [path, why])
