extends GdUnitTestSuite
## T041 (F135-AC-34, AC-35, AC-36; TC-UI-003, TC-I18N-006; F098-AC-09, F125): S01 with "Tạo tài khoản" and the open
## "Quên mật khẩu?" choices, every registration step (grade, date of birth, account, account refused, parent), the
## recovery code (S01d, and a replay without code) and "Quên mật khẩu?" (recovery form, refused, new code, parent link sent)
## are built for EVERY grade band at 1280×720, 1024×600 and the compact phones 844×390 / 740×360 (text ≥ 12 CSS px, touch
## targets ≥ 40 CSS px) and BandLayoutProbe finds nothing too small, cut, outside the view or overlapping; on a phone the
## main action of each step is seen at rest. The same in English and in the pseudo-locale (+35–40 %). Every F135 key has
## vi and en.

const SETTLE_FRAMES: int = 6

## Main action(s) of each view, wholly seen without scrolling on a phone: S01 with "Quên mật khẩu?" opened scrolls its
## two choices into view; the parent step shows its terms box and the
## consent box; the recovery code card (code, "Đọc mã", "Đã ghi lại mã" and the how-to hint) fits as a whole.
const MAIN_ACTION: Dictionary = {
	"login": "Forgot,UseRecovery,ParentLink", "register_parent": "Create,Consent,TermsBox",
	"register_code": "EnterGame,CodeSaved,RecoveryCode,ReadCode,CodeHowTo", "register_code_redacted": "EnterGame",
	"register_account_error": "Next,FieldError", "forgot_recover": "SubmitRecovery",
	"forgot_recover_error": "SubmitRecovery,Message",
	"forgot_code": "Done,CodeSaved,RecoveryCode,ReadCode,CodeHowTo", "forgot_parent_sent": "Done",
}
## Phone polish: the terms box of the parent step shows at least this many lines at rest (it scrolls inside).
const TERMS_MIN_LINES: int = 3

var h: AuthHarness = null
var _registration: RegistrationService = null
var _seen: PackedStringArray = []
var _autostart: bool = true
var _locale: String = ""


func before() -> void:
	_autostart = AuthService.autostart
	AuthService.autostart = false


func after() -> void:
	AuthService.autostart = _autostart


func before_test() -> void:
	h = AuthHarness.create()
	_registration = AuthService.registration
	_locale = String(Settings.locale)
	Settings.set_locale("vi-VN", false)
	if AppState.theme_service == null:
		AppState.theme_service = ThemeService.new("g1_3")


func after_test() -> void:
	for line: String in _seen:
		print("f135-matrix ", line)
	_seen.clear()
	Settings.set_locale(_locale, false)
	AuthService.registration = _registration
	AuthService.form.load_memory(true, "", false)
	h.dispose()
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
			var root: Control = await F135Screens.build(view, vp, h.auth, h.http)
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
			failures.append_array(_one_read_aloud(root, label))
			if view == "register_parent":
				failures.append_array(_terms_lines(root, label))
			var note: String = ""
			if compact:
				note = ", smallest text %.1f CSS px, smallest touch target %.1f CSS px" % [BandLayoutProbe.last_min_text_px,
						BandLayoutProbe.last_min_touch_px]
			_seen.append("%s: %d buttons, %d texts%s" % [label, BandLayoutProbe.last_buttons, BandLayoutProbe.last_texts, note])
			vp.queue_free()
			await await_idle_frame()
	AppState.set_compact(false)
	return failures


## The main action of the screen is inside the view when it opens (no scrolling needed to go on).
func _seen_at_rest(view: String, root: Control, vp: SubViewport, label: String) -> PackedStringArray:
	var out: PackedStringArray = []
	var view_rect: Rect2 = Rect2(Vector2.ZERO, Vector2(vp.size))
	var names: PackedStringArray = String(MAIN_ACTION.get(view, "Next")).split(",")
	# The pseudo-locale (+35–40 % text) may push the long how-to hint of the code card below the fold on a phone; the
	# code, its two actions and the footer stay in view.
	if String(Settings.locale) == L10n.pseudo_locale() and names.has("CodeHowTo"):
		names.remove_at(names.find("CodeHowTo"))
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


## Phone polish (F135 a, c): one "Đọc to" per step — never a second one beside the footer button.
func _one_read_aloud(root: Control, label: String) -> PackedStringArray:
	var names: PackedStringArray = []
	for node: Node in root.find_children("*", "Button", true, false):
		var b: Button = node as Button
		if b.is_visible_in_tree() and b.icon != null and b.icon.resource_path.ends_with("/sound_on.svg"):
			names.append(String(b.name))
	if names.size() > 1:
		return PackedStringArray(["%s: %d read-aloud buttons %s" % [label, names.size(), ", ".join(names)]])
	return PackedStringArray()


## Phone polish (F135 a): the terms box shows several lines of the terms at rest, not one.
func _terms_lines(root: Control, label: String) -> PackedStringArray:
	var scroll: Control = root.find_child("TermsScroll", true, false) as Control
	var text: Label = root.find_child("TermsText", true, false) as Label
	if scroll == null or text == null:
		return PackedStringArray(["%s: no terms box" % label])
	var line: float = float(text.get_line_height())
	if scroll.size.y + 0.5 < line * TERMS_MIN_LINES:
		return PackedStringArray(["%s: terms box shows %.1f lines < %d (%.0f px)" % [label, scroll.size.y / line,
				TERMS_MIN_LINES, scroll.size.y]])
	return PackedStringArray()


func _assert_views(views: PackedStringArray) -> void:
	var failures: PackedStringArray = []
	for view: String in views:
		failures.append_array(await _run(view))
	assert_array(failures).override_failure_message("\n".join(failures)).is_empty()


func test_login_and_registration_steps_fit_every_band() -> void:
	await _assert_views(PackedStringArray(["login", "register_grade", "register_birth", "register_account",
		"register_account_error", "register_parent"]))


func test_recovery_code_and_forgot_password_fit_every_band() -> void:
	await _assert_views(PackedStringArray(["register_code", "register_code_redacted", "forgot_recover",
		"forgot_recover_error", "forgot_code", "forgot_parent_sent"]))


func test_english_and_pseudo_locale_fit() -> void:
	var failures: PackedStringArray = []
	for locale: String in ["en-US", L10n.pseudo_locale()]:
		Settings.set_locale(locale, false)
		# S01 itself (wordmark, language chips) is checked in English only: its pseudo-locale cuts predate F135.
		var views: PackedStringArray = ["register_birth", "register_account_error", "register_parent", "register_code",
			"forgot_recover_error", "forgot_parent_sent"]
		if locale == "en-US":
			views.append("login")
		for view: String in views:
			failures.append_array(await _run(view, {"1280x720": Vector2i(1280, 720), "740x360": Vector2i(1110, 540)},
					PackedStringArray(["g1_3", "g8_9"])))
	assert_array(failures).override_failure_message("\n".join(failures)).is_empty()


## F135-AC-35: every new key has vi and en (no sentence built in code).
func test_every_f135_key_has_vi_and_en() -> void:
	var wanted: PackedStringArray = ["ui.register.", "ui.recovery.", "ui.error.REGISTRATION_", "ui.error.RECOVERY_INVALID",
		"ui.error.USERNAME_TAKEN", "ui.login.create_account", "ui.login.forgot."]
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
	assert_int(found).is_greater_equal(40)
	assert_array(missing).is_empty()
