extends GdUnitTestSuite
## T037 (F136-AC-24, AC-25, AC-26; TC-UI-003, TC-I18N-006; F098-AC-09, F125): the S02 name step in every state (empty,
## typing, hint, a chip, `NICKNAME_NOT_ALLOWED`, `503`, after a reset) and "Hồ sơ của em" → Nickname (one change left,
## locked with a date) are built for EVERY grade band at 1280×720, 1024×600 and the compact phones 844×390 / 740×360 (text
## ≥ 12 CSS px, touch targets ≥ 40 CSS px) and BandLayoutProbe finds nothing too small, cut, outside the view or
## overlapping; on a phone the name field and the confirm button are seen at rest. The same in English and in the
## pseudo-locale (+35–40 %). Every F136 key has vi and en.

const SETTLE_FRAMES: int = 6

var s: F069SceneHarness = null
var _seen: PackedStringArray = []
var _autostart: bool = true
var _locale: String = ""


func before() -> void:
	_autostart = AuthService.autostart
	AuthService.autostart = false


func after() -> void:
	AuthService.autostart = _autostart


func before_test() -> void:
	s = F069SceneHarness.new()
	await s.start("g1_3")
	_locale = String(Settings.locale)


func after_test() -> void:
	for line: String in _seen:
		print("f136-matrix ", line)
	_seen.clear()
	Settings.set_locale(_locale, false)
	s.dispose()
	AppState.set_compact(false)


func _run(view: String, sizes: Dictionary = BandLayoutProbe.SIZES,
		bands: PackedStringArray = UiTokens.DENSITY_BANDS) -> PackedStringArray:
	var failures: PackedStringArray = []
	for band: String in bands:
		for window: String in sizes.keys():
			AppState.set_grade_band(band)
			var compact: bool = BandLayoutProbe.compact_of(window)
			AppState.set_compact(compact)
			var vp: SubViewport = SubViewport.new()
			vp.size = sizes[window] as Vector2i
			vp.render_target_update_mode = SubViewport.UPDATE_DISABLED
			add_child(vp)
			var root: Control = await F136Screens.build(view, vp, s.services, s.h.http)
			for i: int in SETTLE_FRAMES:
				await await_idle_frame()
			var label: String = "%s %s %s %s" % [view, window, band, String(Settings.locale)]
			failures.append_array(BandLayoutProbe.check(root, vp, band, label, compact,
					BandLayoutProbe.css_scale_of(window) if compact else 0.0))
			if BandLayoutProbe.last_texts == 0:
				failures.append("%s: no visible text checked" % label)
			# Phone polish: no two controls overlap (any parents) and every button with words shows its icon.
			for line: String in BandLayoutProbe.overlapping_controls(root, vp):
				failures.append("%s: %s" % [label, line])
			for line: String in BandLayoutProbe.hidden_icons(root, vp):
				failures.append("%s: %s" % [label, line])
			failures.append_array(_seen_at_rest(view, root, vp, label))
			var note: String = ""
			if compact:
				note = ", smallest text %.1f CSS px, smallest touch target %.1f CSS px" % [BandLayoutProbe.last_min_text_px,
						BandLayoutProbe.last_min_touch_px]
			_seen.append("%s: %d buttons, %d texts%s" % [label, BandLayoutProbe.last_buttons, BandLayoutProbe.last_texts, note])
			vp.queue_free()
			await await_idle_frame()
	AppState.set_compact(false)
	return failures


## The name field and the confirm action are inside the view when the screen opens (no scrolling needed to start).
func _seen_at_rest(view: String, root: Control, vp: SubViewport, label: String) -> PackedStringArray:
	var out: PackedStringArray = []
	var view_rect: Rect2 = Rect2(Vector2.ZERO, Vector2(vp.size))
	var names: PackedStringArray = ["NicknameInput"]
	if view.begins_with("name_"):
		names.append("Confirm" if (root.find_child("Confirm", true, false) as Control).visible else "Next")
	else:
		names.append("SaveNickname")
	for n: String in names:
		var c: Control = root.find_child(n, true, false) as Control
		if c == null or not c.is_visible_in_tree():
			out.append("%s: %s not visible" % [label, n])
			continue
		var r: Rect2 = c.get_global_rect()
		var clip: Rect2 = view_rect
		var p: Node = c.get_parent()
		while p != null and p != root.get_parent():
			if p is ScrollContainer:
				clip = clip.intersection((p as Control).get_global_rect())
			p = p.get_parent()
		if not clip.grow(1.0).encloses(r):
			out.append("%s: %s %s outside the visible area %s" % [label, n, r, clip])
	return out


func _assert_views(views: PackedStringArray) -> void:
	var failures: PackedStringArray = []
	for view: String in views:
		failures.append_array(await _run(view))
	assert_array(failures).override_failure_message("\n".join(failures)).is_empty()


func test_name_step_states_fit_every_band() -> void:
	await _assert_views(PackedStringArray(["name_empty", "name_typing", "name_hint", "name_suggest"]))


func test_name_step_refusals_and_reset_fit_every_band() -> void:
	await _assert_views(PackedStringArray(["name_not_allowed", "name_unavailable", "name_reset"]))


func test_profile_nickname_fits_every_band() -> void:
	await _assert_views(PackedStringArray(["profile_left", "profile_locked"]))


func test_english_and_pseudo_locale_fit() -> void:
	var failures: PackedStringArray = []
	for locale: String in ["en-US", L10n.pseudo_locale()]:
		Settings.set_locale(locale, false)
		for view: String in ["name_typing", "name_not_allowed", "name_reset", "profile_left", "profile_locked"]:
			failures.append_array(await _run(view, {"1280x720": Vector2i(1280, 720), "740x360": Vector2i(1110, 540)},
					PackedStringArray(["g1_3", "g8_9"])))
	assert_array(failures).override_failure_message("\n".join(failures)).is_empty()


## F136-AC-24: every new key has vi and en (no sentence built in code).
func test_every_f136_key_has_vi_and_en() -> void:
	var wanted: PackedStringArray = ["ui.avatar.nickname.", "ui.profile.nickname.", "ui.player.unnamed",
		"ui.report.reason.nickname", "ui.error.NICKNAME_NOT_ALLOWED", "ui.settings.tab.profile"]
	var vi: String = FileAccess.get_file_as_string("res://locale/vi.po")
	var en: String = FileAccess.get_file_as_string("res://locale/en.po")
	var found: int = 0
	var missing: PackedStringArray = []
	for line: String in vi.split("\n"):
		if not line.begins_with("msgid \""):
			continue
		var key: String = line.trim_prefix("msgid \"").trim_suffix("\"")
		for p: String in wanted:
			if key.begins_with(p):
				found += 1
				if not en.contains("msgid \"%s\"" % key):
					missing.append(key)
	assert_int(found).is_greater_equal(16)
	assert_array(missing).is_empty()
