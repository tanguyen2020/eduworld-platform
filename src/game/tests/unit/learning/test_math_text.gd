extends GdUnitTestSuite
## ADR-0111 (CONTENT_MODEL §9.1): a formula written inside a student text arrives as `[[math:<sha256>]]` /
## `[[math-block:<sha256>]]` at its place with a `math_assets` table; MathText cuts the text at its placeholders,
## reads a formula as its speech text where only words fit, finds the tables of a content and draws each SVG at its
## place in a RichTextLabel. A placeholder without a table entry is dropped; no LaTeX ever reaches the client.

const CACHE_DIR: String = "user://test_math_text"
const SHA: String = LearningFixtures.MATH_SHA
const OTHER: String = "b5099375262cf82eb71a0aa9ecc4c61135a9e3f7fbbf335f0ee4527fcc2bf5e1"

var http: FakeHttp = null
var cache: MathSvgCache = null


func before_test() -> void:
	http = FakeHttp.new()
	http.reply_bytes(LearningFixtures.ROUTE_MATH, 200, LearningFixtures.math_svg())
	cache = MathSvgCache.new(http, "https://cdn.example.invalid")
	cache.cache_dir = CACHE_DIR


func after_test() -> void:
	DirAccess.remove_absolute(CACHE_DIR.path_join("%s.svg" % SHA))
	DirAccess.remove_absolute(CACHE_DIR)


static func entry(sha: String = SHA, speech: String = "ba phần tư") -> Dictionary:
	return {"math_id": sha, "sha256": sha, "speech_text": speech,
		"svg_url": "https://cdn.example.invalid/math/%s.svg" % sha}


func _lookup() -> Dictionary:
	return MathText.lookup_of([entry()])


func test_segments_keep_the_formula_at_its_place() -> void:
	var text: String = "Tính [[math:%s]] của 8.[[math-block:%s]]" % [SHA, SHA]
	assert_bool(MathText.has_placeholder(text)).is_true()
	assert_bool(MathText.has_placeholder("Tính 3/4 của 8 [[math:abc]]")).is_false()
	var parts: Array[Dictionary] = MathText.segments(text)
	assert_int(parts.size()).is_equal(4)
	assert_str(String(parts[0]["text"])).is_equal("Tính ")
	assert_str(String(parts[1]["math_id"])).is_equal(SHA)
	assert_bool(bool(parts[1]["block"])).is_false()
	assert_str(String(parts[2]["text"])).is_equal(" của 8.")
	assert_bool(bool(parts[3]["block"])).is_true()


func test_plain_reads_formulas_as_speech_and_drops_unknown_ones() -> void:
	var text: String = "Tính [[math:%s]] của 8, bỏ [[math:%s]] đi." % [SHA, OTHER]
	assert_str(MathText.plain(text, _lookup())).is_equal("Tính ba phần tư của 8, bỏ đi.")
	assert_str(MathText.plain("Không có công thức.", {})).is_equal("Không có công thức.")
	assert_str(MathText.plain("[[math:%s]]" % OTHER, _lookup())).is_empty()


func test_only_formula_and_collect() -> void:
	var lookup: Dictionary = {}
	MathText.collect({"stem": {"blocks": [], "math_assets": [entry()]},
		"options": [{"content": {"blocks": [], "math_assets": [entry(OTHER, "một nửa")]}}]}, lookup)
	assert_int(lookup.size()).is_equal(2)
	assert_str((lookup[OTHER] as MathAssetRefModel).speech_text).is_equal("một nửa")
	assert_object(MathText.only_formula(" [[math:%s]] " % SHA, lookup)).is_not_null()
	assert_object(MathText.only_formula("Lấy [[math:%s]]" % SHA, lookup)).is_null()


func test_append_to_draws_the_svg_between_the_words() -> void:
	var label: RichTextLabel = auto_free(RichTextLabel.new()) as RichTextLabel
	label.fit_content = true
	add_child(label)
	var text: String = "Tính [[math:%s]] của 8." % SHA
	assert_bool(await MathText.append_to(label, text, _lookup(), cache)).is_true()
	var shown: String = label.get_parsed_text()
	assert_str(shown).starts_with("Tính ")
	assert_str(shown).ends_with(" của 8.")
	assert_str(shown).not_contains("[[math")
	assert_str(shown).not_contains("ba phần tư")


## Live run 2026-12-08 (F063 T036, 1280×720): a tile refilled while its first fill still waited for the SVG drew the
## formula twice ("6 quả, vì 12 : 2 = 612 : 2 = 6") — the stale fill added its image after the label was cleared — and
## its pop_all took the font of the new fill off the words after the formula.
func test_a_stale_fill_adds_no_formula_after_a_refill() -> void:
	var text: String = "6 quả, vì [[math:%s]] nhé." % SHA
	var style: Dictionary = {"font": ThemeDB.fallback_font, "size": 40, "color": Color.BLACK}
	var once: RichTextLabel = auto_free(RichTextLabel.new()) as RichTextLabel
	once.fit_content = true
	once.autowrap_mode = TextServer.AUTOWRAP_OFF
	add_child(once)
	assert_bool(await MathText.append_to(once, text, _lookup(), cache, Callable(), style)).is_true()
	var raced: RichTextLabel = auto_free(RichTextLabel.new()) as RichTextLabel
	raced.fit_content = true
	raced.autowrap_mode = TextServer.AUTOWRAP_OFF
	add_child(raced)
	var other: MathSvgCache = MathSvgCache.new(http, "https://cdn.example.invalid")
	other.cache_dir = CACHE_DIR + "_raced"
	var generation: Array[int] = [1]
	MathText.append_to(raced, text, _lookup(), other, func() -> bool: return generation[0] == 1, style)
	generation[0] = 2
	raced.clear()
	await MathText.append_to(raced, text, _lookup(), other, func() -> bool: return generation[0] == 2, style)
	for i: int in 5:
		await get_tree().process_frame
	assert_str(raced.get_parsed_text()).is_equal(once.get_parsed_text())
	assert_int(raced.get_content_width()).is_equal(once.get_content_width())
	DirAccess.remove_absolute(other.cache_dir.path_join("%s.svg" % SHA))
	DirAccess.remove_absolute(other.cache_dir)


func test_append_to_without_svg_reads_the_speech_text() -> void:
	var label: RichTextLabel = auto_free(RichTextLabel.new()) as RichTextLabel
	add_child(label)
	var text: String = "Tính [[math:%s]] của 8.[[math-block:%s]]Xong." % [SHA, OTHER]
	assert_bool(await MathText.append_to(label, text, _lookup(), null)).is_false()
	var shown: String = label.get_parsed_text()
	assert_str(shown).contains("ba phần tư")
	assert_str(shown).not_contains("[[math")
	assert_str(shown).ends_with("Xong.")


func test_activity_title_and_instructions_read_formulas_as_words() -> void:
	var r: ActivityRenderModel = ActivityRenderModel.from_dict({
		"title": "Lấy [[math:%s]] số cam" % SHA, "instructions": "Chọn [[math:%s]] đúng." % OTHER,
		"math_assets": [entry()]})
	assert_str(r.title).is_equal("Lấy ba phần tư số cam")
	assert_str(r.instructions).is_equal("Chọn đúng.")


func test_hint_contract_example_has_its_formula_at_its_place() -> void:
	var hint: HintResultModel = HintResultModel.from_dict(LearningFixtures.hint())
	assert_bool(MathText.has_placeholder(hint.text)).is_true()
	assert_int(hint.math_assets.size()).is_equal(1)
	assert_str(MathText.plain(hint.text, MathText.lookup_of(hint.math_assets))).contains("Lấy ba phần tư số túi")
