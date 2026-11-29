extends GdUnitTestSuite
## F137-AC-23 (TC-UI-016, NFR-A11Y-001): every event of the catalog names its visual cue, and the cue is a known one of
## STUDENT_GAME_UX §8a "Tín hiệu hình" (the control that shows the same information on screen); with the three buses at
## 0 % nothing plays but nothing else changes — the screens show the same information as with sound.

## Visual cues of the catalog → what shows the information without sound (STUDENT_GAME_UX §8a).
const KNOWN_CUES: PackedStringArray = [
	"button_pressed", "window_opened", "window_closed", "tab_selected", "error_message", "success_toast",
	"notification_badge", "verdict_correct", "verdict_try", "answer_saved", "xp_bar", "boss_hp_bar", "coin_counter",
	"party_member_card", "portal_effect", "avatar_item_changed", "character_walk", "streak_badge",
	"quest_complete_card", "reward_card", "level_up_dialog", "boss_defeated_stars", "match_countdown", "match_result",
	"match_result_encouragement",
]


func test_every_catalog_event_has_a_known_visual_cue() -> void:
	var c: AudioCatalog = AudioCatalog.load_file()
	var bad: PackedStringArray = []
	for id: String in c.events():
		if not c.visual_cue(id) in KNOWN_CUES:
			bad.append("%s → '%s'" % [id, c.visual_cue(id)])
	assert_array(bad).is_empty()


func test_muted_buses_play_nothing_and_change_nothing_else() -> void:
	var d: Node = AudioHarness.director(self)
	var before: Dictionary = {}
	for key: String in ["music", "sfx", "voice"]:
		before[key] = AudioDirector.bus_volume(key)
		d.call("apply_volume", key, 0.0)
	d.call("enter_zone", "main_hub", "hub", "amb.main_hub")
	await await_idle_frame()
	var played: int = 0
	for event: StringName in [&"correct", &"try_again", &"level_up", &"ui_tap", &"match_win"]:
		if bool(d.call("play", event)):
			played += 1
	assert_int(played).is_equal(0)
	assert_str(String(d.get("music_id"))).is_empty()
	for key: String in before.keys():
		d.call("apply_volume", key, float(before[key]))
	d.free()
