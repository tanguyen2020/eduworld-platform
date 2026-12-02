extends GdUnitTestSuite
## F141-AC-20 (T018; MULTITENANCY §8.3, FR-ORG-019, NFR-I18N-001): for a student of the tenant `common` no string shown
## after login says "Trường" / "Cả trường" / "Nhà trường" (vi) or "school" (en). The scan of `locale/*.po` lists every key
## whose text has the word: each one has a neutral variant (`<key>.common`, or the named key of the chat tab) in
## TenantWording.COMMON_VARIANTS, or is a pre-login string (S01, tenant choice: the tenant is not known yet). A new key
## with the word and neither fails this test. While the session is a common tenant TenantWording swaps the base keys for
## their variants (every screen, scene labels included); another tenant or the end of the session restores them.

const PoFile := preload("res://tools/lib/po_file.gd")
const CATALOGS: Dictionary = {"vi": "res://locale/vi.po", "en": "res://locale/en.po"}
## "trường" as the word school, matched on the lower-cased text: not inside "Quảng trường" (plaza) or "Đấu trường"
## (arena).
const VI_SCHOOL: String = "(?<!quảng )(?<!đấu )\\btrường\\b"
const EN_SCHOOL: String = "\\bschools?\\b"

var _locale: String = ""


func before_test() -> void:
	_locale = TranslationServer.get_locale()


func after_test() -> void:
	TenantWording.apply(false)
	AppState.clear_player()
	TranslationServer.set_locale(_locale)


static func _catalog(lang: String) -> Dictionary:
	return PoFile.parse(FileAccess.get_file_as_string(String(CATALOGS[lang])))


static func _says_school(vi: String, en: String) -> bool:
	return RegEx.create_from_string(VI_SCHOOL).search(vi.to_lower()) != null \
			or RegEx.create_from_string(EN_SCHOOL).search(en.to_lower()) != null


## Keys of the catalogs whose text says school (variants themselves excluded).
static func _school_keys() -> PackedStringArray:
	var vi: Dictionary = _catalog("vi")
	var en: Dictionary = _catalog("en")
	var out: PackedStringArray = []
	for key: String in vi.keys():
		if key.is_empty() or key in TenantWording.COMMON_VARIANTS.values():
			continue
		if _says_school(String(vi[key]), String(en.get(key, ""))):
			out.append(key)
	out.sort()
	return out


func test_the_scan_finds_the_known_school_strings() -> void:
	var keys: PackedStringArray = _school_keys()
	# Guards the scan itself: it sees these and not the plaza / arena.
	for expected: String in ["ui.chat.hub.tab.world", "ui.hub.assignments", "ui.club.type.school_club",
			"ui.events.community_goal.school", "ui.login.tenant_choice.title"]:
		assert_bool(expected in keys).override_failure_message(expected).is_true()
	for plain: String in ["ui.hub.home", "ui.arena.title", "ui.menu.arena"]:
		assert_bool(plain in keys).override_failure_message(plain).is_false()


func test_every_post_login_school_string_has_a_neutral_variant() -> void:
	var vi: Dictionary = _catalog("vi")
	var en: Dictionary = _catalog("en")
	var missing: PackedStringArray = []
	for key: String in _school_keys():
		if key in TenantWording.PRE_LOGIN_KEYS:
			continue
		if not TenantWording.COMMON_VARIANTS.has(key):
			missing.append(key)
	assert_array(Array(missing)).override_failure_message("no neutral variant: %s" % ", ".join(missing)).is_empty()
	for base: String in TenantWording.COMMON_VARIANTS.keys():
		var variant: String = String(TenantWording.COMMON_VARIANTS[base])
		assert_bool(vi.has(base)).override_failure_message(base).is_true()
		for lang: String in ["vi", "en"]:
			var catalog: Dictionary = vi if lang == "vi" else en
			assert_bool(catalog.has(variant)).override_failure_message("%s %s" % [lang, variant]).is_true()
			assert_bool(_says_school(String(catalog.get(variant, "")) if lang == "vi" else "",
					String(catalog.get(variant, "")) if lang == "en" else "")) \
					.override_failure_message("%s %s" % [lang, variant]).is_false()
	# The chat tab uses the key named in the spec.
	assert_str(String(TenantWording.COMMON_VARIANTS["ui.chat.hub.tab.world"])).is_equal("ui.chat.hub.tab.community")


func test_pre_login_keys_are_only_pre_login_strings() -> void:
	for key: String in TenantWording.PRE_LOGIN_KEYS:
		assert_bool(key.begins_with("ui.login.") or key.begins_with("ui.error.")) \
				.override_failure_message(key).is_true()
		assert_bool(TenantWording.COMMON_VARIANTS.has(key)).override_failure_message(key).is_false()


## The game runs in a regional locale ("vi-VN", "en-US" — Settings): TranslationServer keeps the last matching catalog
## there and the first one for an exact locale, so both kinds are checked.
func test_a_common_session_shows_the_variants_everywhere_and_restores_them() -> void:
	for locale: String in ["vi", "en", "vi_VN", "en_US"]:
		TranslationServer.set_locale(locale)
		var before: Dictionary = {}
		for base: String in TenantWording.COMMON_VARIANTS.keys():
			before[base] = tr(base)
		TenantWording.apply(true)
		assert_bool(TenantWording.applied()).is_true()
		for base: String in TenantWording.COMMON_VARIANTS.keys():
			var variant: String = String(TenantWording.COMMON_VARIANTS[base])
			assert_str(tr(base)).override_failure_message("%s %s" % [locale, base]).is_equal(tr(variant))
			var vi: bool = locale.begins_with("vi")
			assert_bool(_says_school(tr(base) if vi else "", "" if vi else tr(base))) \
					.override_failure_message("%s %s" % [locale, base]).is_false()
		# Keys without a variant are untouched.
		assert_str(tr("ui.hub.home")).is_not_equal("ui.hub.home")
		TenantWording.apply(false)
		for base: String in TenantWording.COMMON_VARIANTS.keys():
			assert_str(tr(base)).override_failure_message("%s %s" % [locale, base]).is_equal(String(before[base]))


func test_the_bootstrap_of_the_session_decides() -> void:
	TranslationServer.set_locale("vi_VN")
	var common: Dictionary = AuthHarness.bootstrap()
	common["is_common_tenant"] = true
	(common["school"] as Dictionary)["is_virtual"] = true
	AppState.set_player(common)
	assert_str(tr("ui.chat.hub.tab.world")).is_equal("Cộng đồng")
	assert_str(tr("ui.club.type.school_club")).is_equal("Club cộng đồng")
	assert_str(tr("ui.events.community_goal.school")).is_equal("Mục tiêu cộng đồng")
	assert_str(tr("ui.hub.assignments")).is_equal("Bài được giao")
	AppState.set_player(AuthHarness.bootstrap())
	assert_str(tr("ui.chat.hub.tab.world")).is_equal("Cả trường")
	AppState.set_player(common)
	AppState.clear_player()
	assert_bool(TenantWording.applied()).is_false()
	assert_str(tr("ui.club.type.school_club")).is_equal("Club của trường")
