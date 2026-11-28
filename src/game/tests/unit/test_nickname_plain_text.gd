extends GdUnitTestSuite
## F136-AC-27 (T037; TC-CHAT-010, AGENTS R1, R15): a typed nickname is shown as plain text everywhere (hub label, cards,
## chat, friends, leaderboards, boss, party). The scan fails when any scene or script of the game turns BBCode on
## (`bbcode_enabled`, `append_text`, `parse_bbcode`, `push_meta` links); a name field or a remote player label
## is never a RichTextLabel: a nickname such as "[b]An[/b]" (refused by the server anyway) could never render as markup.

const ROOTS: PackedStringArray = ["res://scenes", "res://scripts"]
## (`push_bold()` + `add_text()` of the chat search excerpt stay allowed: `add_text` never parses markup.)
const FORBIDDEN: PackedStringArray = ["bbcode_enabled = true", "bbcode_enabled=true", "append_text(", "parse_bbcode(",
	"push_meta"]


func _files(dir: String, out: PackedStringArray) -> void:
	for sub: String in DirAccess.get_directories_at(dir):
		_files(dir.path_join(sub), out)
	for f: String in DirAccess.get_files_at(dir):
		if f.ends_with(".gd") or f.ends_with(".tscn"):
			out.append(dir.path_join(f))


func test_no_bbcode_anywhere_a_nickname_is_shown() -> void:
	var files: PackedStringArray = []
	for root: String in ROOTS:
		_files(root, files)
	assert_int(files.size()).is_greater(300)
	var hits: PackedStringArray = []
	for path: String in files:
		var text: String = FileAccess.get_file_as_string(path)
		for needle: String in FORBIDDEN:
			if text.contains(needle):
				hits.append("%s: %s" % [path, needle])
	assert_array(hits).override_failure_message("\n".join(hits)).is_empty()


## A RichTextLabel built anywhere keeps BBCode off by default (Godot 4: `bbcode_enabled = false`).
func test_rich_text_label_default_is_plain() -> void:
	var r: RichTextLabel = auto_free(RichTextLabel.new()) as RichTextLabel
	assert_bool(r.bbcode_enabled).is_false()
	r.text = "[b]An[/b] Vui"
	assert_str(r.get_parsed_text()).is_equal("[b]An[/b] Vui")


## The name field of S02 / "Hồ sơ của em" and the label of a remote player are plain controls.
func test_name_controls_are_plain_labels() -> void:
	var creation: String = FileAccess.get_file_as_string("res://scenes/character/CharacterCreation.tscn")
	assert_bool(creation.contains("[node name=\"NicknameInput\" type=\"LineEdit\"")).is_true()
	assert_bool(creation.contains("RichTextLabel")).is_false()
	var remote: String = FileAccess.get_file_as_string("res://scripts/world/remote_player.gd")
	assert_bool(remote.contains("RichTextLabel")).is_false()
