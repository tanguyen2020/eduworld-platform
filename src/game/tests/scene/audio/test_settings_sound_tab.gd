extends GdUnitTestSuite
## F137-AC-28, AC-31 (TC-I18N-006, TC-UI-003): Cài đặt → Âm thanh has the "Tiếng bước chân" switch (ToggleSwitch with
## its Bật/Tắt word) under the three volume rows — it shows the preset default, saves locally and applies at once —
## and moving a volume plays a sample of that bus. Strings are translation keys with vi and en. Settings writes to a temp
## file here (never the player's settings.cfg).

const SCENE: String = "res://scenes/ui/settings/SettingsPanel.tscn"
const SETTINGS_PATH: String = "user://test_f137_settings.cfg"

var _path: String = ""
var _footsteps: int = -1
var _volumes: Dictionary = {}


func before_test() -> void:
	_path = Settings.path
	_footsteps = Settings.footsteps
	_volumes = Settings.volumes.duplicate()
	Settings.path = SETTINGS_PATH


func after_test() -> void:
	Settings.footsteps = _footsteps
	Settings.volumes = _volumes
	for key: String in _volumes.keys():
		AudioDirector.apply_volume(key, float(_volumes[key]))
	Settings.path = _path
	DirAccess.remove_absolute(ProjectSettings.globalize_path(SETTINGS_PATH))


func test_footsteps_switch_shows_saves_and_applies() -> void:
	Settings.footsteps = -1
	var panel: Node = auto_free((load(SCENE) as PackedScene).instantiate())
	add_child(panel)
	panel.call("show_tab", "sound")
	await await_idle_frame()
	var toggle: ToggleSwitch = panel.find_child("Footsteps", true, false) as ToggleSwitch
	assert_object(toggle).is_not_null()
	assert_bool(toggle.is_visible_in_tree()).is_true()
	assert_bool(toggle.button_pressed).is_equal(Settings.footsteps_enabled())
	assert_str(toggle.setting_key).is_equal("ui.settings.sound.footsteps")
	var state: bool = toggle.button_pressed
	toggle.button_pressed = not state
	assert_bool(Settings.footsteps_enabled()).is_equal(not state)
	var cfg: ConfigFile = ConfigFile.new()
	assert_int(cfg.load(SETTINGS_PATH)).is_equal(OK)
	assert_int(int(cfg.get_value("audio", "footsteps", -1))).is_equal(0 if state else 1)


func test_moving_a_volume_plays_a_sample() -> void:
	var panel: Node = auto_free((load(SCENE) as PackedScene).instantiate())
	add_child(panel)
	panel.call("show_tab", "sound")
	await await_idle_frame()
	var row: VolumeRow = panel.call("volume_row", "sfx") as VolumeRow
	var before: int = AudioDirector.played.size()
	row.slider.value = 0.6
	assert_int(AudioDirector.played.size()).is_greater(before)


func test_keys_have_vi_and_en() -> void:
	var vi: String = FileAccess.get_file_as_string("res://locale/vi.po")
	var en: String = FileAccess.get_file_as_string("res://locale/en.po")
	for key: String in ["ui.settings.sound.footsteps", "ui.settings.sound.footsteps_hint", "ui.settings.licenses.audio"]:
		assert_str(vi).contains("msgid \"%s\"" % key)
		assert_str(en).contains("msgid \"%s\"" % key)
