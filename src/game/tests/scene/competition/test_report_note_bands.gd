extends GdUnitTestSuite
## T049 (F109-AC-16; F098-AC-09, F125, TC-UI-003, TC-I18N-006): the arena report sheet with its optional note — on the
## result (a reason chosen, a sample note typed) and on a past match (empty note, the placeholder) — is built for EVERY
## grade band at 1280×720, 1024×600 and the compact phones 844×390 / 740×360 (text ≥ 12 CSS px, touch targets ≥ 40 CSS
## px), and BandLayoutProbe finds nothing too small, cut, outside the view, overlapping (`overlapping_controls`, any
## parents) or with a hidden icon (`hidden_icons`); "Gửi báo cáo" / "Hủy" are seen at rest, nothing is half-hidden
## above them, and once a reason is chosen the note field and its counter are in view (the sheet scrolls to them). The same in English and in the pseudo-locale (+35–40 %). Only the sheet is probed (the screen behind its scrim
## is covered by the other matrices). FakeHttp + contract fixtures (TEST-ONLY, AGENTS R17).

const SETTLE_FRAMES: int = 6
const VIEWS: PackedStringArray = ["result_report", "history_report"]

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
		print("f109-note-matrix ", line)
	_seen.clear()
	Settings.set_locale(_locale, false)
	s.dispose()
	AppState.set_compact(false)


func _sheet_of(view: String, screen: Control) -> ChatSheet:
	if view == "result_report":
		return (screen as BattleArena).result_view().dialogs().sheet
	return (screen as ArenaScreen).history().dialogs().sheet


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
			var root: Control = Control.new()
			root.theme = AppState.theme_service.current_theme
			vp.add_child(root)
			root.size = Vector2(vp.size)
			var screen: Control = await CompetitionScreens.build(view, root, s.services, s.h.http)
			for i: int in SETTLE_FRAMES:
				await await_idle_frame()
			var label: String = "%s %s %s %s" % [view, window, band, String(Settings.locale)]
			var sheet: ChatSheet = _sheet_of(view, screen)
			if sheet == null or not sheet.visible:
				failures.append("%s: the report sheet is not open" % label)
			else:
				failures.append_array(BandLayoutProbe.check(sheet, vp, band, label, compact,
						BandLayoutProbe.css_scale_of(window) if compact else 0.0))
				if BandLayoutProbe.last_texts == 0:
					failures.append("%s: no visible text checked" % label)
				for line: String in BandLayoutProbe.overlapping_controls(sheet, vp):
					failures.append("%s: %s" % [label, line])
				for line: String in BandLayoutProbe.hidden_icons(sheet, vp):
					failures.append("%s: %s" % [label, line])
				var wanted: PackedStringArray = ["Send", "Cancel"]
				if view == "result_report":
					wanted.append_array(["Note", "NoteCounter"])
				failures.append_array(_seen_at_rest(sheet, vp, label, wanted))
				var note: String = ""
				if compact:
					note = ", smallest text %.1f CSS px, smallest touch target %.1f CSS px" % [BandLayoutProbe.last_min_text_px,
							BandLayoutProbe.last_min_touch_px]
				_seen.append("%s: %d buttons, %d texts%s" % [label, BandLayoutProbe.last_buttons, BandLayoutProbe.last_texts, note])
			vp.queue_free()
			await await_idle_frame()
	AppState.set_compact(false)
	return failures


## The `names` controls are inside the view (and their scroll box) as the sheet is shown.
func _seen_at_rest(sheet: ChatSheet, vp: SubViewport, label: String, names: PackedStringArray) -> PackedStringArray:
	var out: PackedStringArray = []
	var view_rect: Rect2 = Rect2(Vector2.ZERO, Vector2(vp.size))
	for n: String in names:
		var c: Control = sheet.find_child(n, true, false) as Control
		if c == null or not c.is_visible_in_tree():
			out.append("%s: %s not visible" % [label, n])
			continue
		var r: Rect2 = c.get_global_rect()
		var clip: Rect2 = view_rect
		var p: Node = c.get_parent()
		while p != null and p != sheet.get_parent():
			if p is ScrollContainer:
				clip = clip.intersection((p as Control).get_global_rect())
			p = p.get_parent()
		if not clip.grow(1.0).encloses(r):
			out.append("%s: %s %s outside the visible area %s" % [label, n, r, clip])
	return out


func test_report_note_sheet_fits_every_band() -> void:
	var failures: PackedStringArray = []
	for view: String in VIEWS:
		failures.append_array(await _run(view))
	assert_array(failures).override_failure_message("\n".join(failures)).is_empty()


func test_report_note_sheet_fits_in_english_and_the_pseudo_locale() -> void:
	var failures: PackedStringArray = []
	for locale: String in ["en-US", L10n.pseudo_locale()]:
		Settings.set_locale(locale, false)
		for view: String in VIEWS:
			failures.append_array(await _run(view, {"1280x720": Vector2i(1280, 720), "740x360": Vector2i(1110, 540)},
					PackedStringArray(["g1_3", "g8_9"])))
	assert_array(failures).override_failure_message("\n".join(failures)).is_empty()


## F109-AC-16: every note key has vi and en (no sentence built in code).
func test_every_note_key_has_vi_and_en() -> void:
	var vi: String = FileAccess.get_file_as_string("res://locale/vi.po")
	var en: String = FileAccess.get_file_as_string("res://locale/en.po")
	for key: String in ["ui.report.note.label", "ui.report.note.placeholder", "ui.report.note.counter"]:
		assert_bool(vi.contains("msgid \"%s\"" % key)).override_failure_message(key + " missing in vi.po").is_true()
		assert_bool(en.contains("msgid \"%s\"" % key)).override_failure_message(key + " missing in en.po").is_true()
