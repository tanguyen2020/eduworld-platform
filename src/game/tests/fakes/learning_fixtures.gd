class_name LearningFixtures
extends RefCounted
## TEST-ONLY (AGENTS R17): activity player bodies for F063 tests, built from the contract fixtures generated from the
## OpenAPI examples (`tests/fixtures/contract/openapi/{Attempt,ActivityResponseResult,HintResult,AttemptReview}.json`,
## src/game/tools/gen_fixtures.mjs) so they never drift from the contract. Variants (no feedback, other mode,
## deadline, unknown type…) are derived from those samples.

const FIXTURES: String = "res://tests/fixtures/contract/openapi"
const MATH_SVG_PATH: String = "res://tests/fixtures/learning/math_three_quarters.svg.txt"
## Real MathJax 4 SVGs (rendered as the CMS does: `fontCache: 'none'`, no inline line break; `data-latex` dropped —
## the game never gets LaTeX): sha256 → `[file under tests/fixtures/learning, speech text]`.
const MATHJAX_SVGS: Dictionary = {
	"3ca06b902a01c44d24216b5a51e7b25a944a4c6a7ff395d5f76bbe1d7ce578c8": ["math_mul_4x6.svg.txt", "4 nhân 6"],
	"214a5db43e0fb0fef373ddf3b2768c4b8ec810f91dee4776b8d1170e8409c477": ["math_mul_5x5.svg.txt", "5 nhân 5"],
	"30202a11a6d7fc1a389a67e8f6a77f9636d050568aaeb343b1b427f1f2bfe71f": ["math_mul_3x9.svg.txt", "3 nhân 9"],
	"978a92315472437129e9b96abd96035dafec9bac664ba2e3d7c010c963863a9f": ["math_mul_6x4.svg.txt", "6 nhân 4"],
	"b29faac266df1e07d7228486bb4303e2d557575b22ab4527ba485a467ed4479f":
			["math_6x3_eq_18.svg.txt", "sáu nhân ba bằng mười tám"],
	"96586f4ce855d459305f353af84f88e7d67646469e22def30170b43066413064": ["math_frac_1_4.svg.txt", "một phần tư"],
	"5de1fba8accec64426ec30af95f0c0e51a8353ea02c8cba99ddea5ec9e85d0b9":
			["math_12_div_4_eq_3.svg.txt", "12 chia 4 bằng 3"],
	"0c4e960debd799d8a9bff06d8ac1602a7b555a454b1e4c0b6d21adb24cffaf6c":
			["math_12_div_2_eq_6.svg.txt", "12 chia 2 bằng 6"],
}
const FRAC_1_4_SHA: String = "96586f4ce855d459305f353af84f88e7d67646469e22def30170b43066413064"
const DIV_12_4_SHA: String = "5de1fba8accec64426ec30af95f0c0e51a8353ea02c8cba99ddea5ec9e85d0b9"
const DIV_12_2_SHA: String = "0c4e960debd799d8a9bff06d8ac1602a7b555a454b1e4c0b6d21adb24cffaf6c"
const MUL_4X6_SHA: String = "3ca06b902a01c44d24216b5a51e7b25a944a4c6a7ff395d5f76bbe1d7ce578c8"
const MUL_5X5_SHA: String = "214a5db43e0fb0fef373ddf3b2768c4b8ec810f91dee4776b8d1170e8409c477"
const MUL_3X9_SHA: String = "30202a11a6d7fc1a389a67e8f6a77f9636d050568aaeb343b1b427f1f2bfe71f"
const MUL_6X4_SHA: String = "978a92315472437129e9b96abd96035dafec9bac664ba2e3d7c010c963863a9f"
const MUL_6X3_EQ_18_SHA: String = "b29faac266df1e07d7228486bb4303e2d557575b22ab4527ba485a467ed4479f"
const ATTEMPT_ID: String = "0f630000-0000-7000-8000-000000000001"
const ACTIVITY_ID: String = "0f630000-0000-4000-8000-0000000000a1"
const OTHER_ATTEMPT_ID: String = "0f630000-0000-7000-8000-0000000000ff"
const ASSIGNMENT_ID: String = "0f630000-0000-4000-8000-0000000000b1"
const QUESTION_SET_ID: String = "0f630000-0000-4000-8000-0000000000f1"
const LESSON_ID: String = "0f630000-0000-4000-8000-0000000000d1"
const MATH_SHA: String = "a5099375262cf82eb71a0aa9ecc4c61135a9e3f7fbbf335f0ee4527fcc2bf5e1"
const ROUTE_START: String = "POST /learning/activities/*/attempts"
const ROUTE_ADHOC: String = "POST /learning/activity-attempts"
const ROUTE_GET: String = "GET /learning/activity-attempts/" + ATTEMPT_ID
const ROUTE_RESPOND: String = "POST /learning/activity-attempts/*/responses"
const ROUTE_HINT: String = "POST /learning/activity-attempts/*/items/*/hints:next"
const ROUTE_PAUSE: String = "POST /learning/activity-attempts/*:pause"
const ROUTE_SUBMIT: String = "POST /learning/activity-attempts/*:submit"
const ROUTE_REVIEW: String = "GET /learning/activity-attempts/*/review"
const ROUTE_LESSON: String = "GET /learning/lessons/*"
## The formula SVGs of the CDN — by key (`math/<sha256>.svg`) or by the public-bucket `svg_url` of the contract examples.
const ROUTE_MATH: String = "GET https://cdn.example.invalid/*math/*"


static func _json(name: String) -> Dictionary:
	return JSON.parse_string(FileAccess.get_file_as_string("%s/%s.json" % [FIXTURES, name])) as Dictionary


## The OpenAPI example: practice quiz, immediate feedback, 11 items (one per QuestionType), item 1 answered.
static func attempt() -> Dictionary:
	return _json("Attempt")


## The example with no saved answer (starts at item 1).
static func fresh_attempt() -> Dictionary:
	var a: Dictionary = attempt()
	a["saved_responses"] = []
	return a


## Only the items of the given types (keeps their positions renumbered from 1).
static func attempt_with_types(types: PackedStringArray) -> Dictionary:
	var a: Dictionary = fresh_attempt()
	var kept: Array = []
	for item: Variant in (a["items"] as Array):
		if String((item as Dictionary)["type"]) in types:
			var copy: Dictionary = (item as Dictionary).duplicate(true)
			copy["position"] = kept.size() + 1
			kept.append(copy)
	a["items"] = kept
	return a


## The `balance_scale` question of the live run 2026-12-06 (seed `devseed-pl-t7`): a two-line stem, three 7 g weights
## on the left plate, five weights in the tray (10/8/5/2/1, two tray rows on a PC), eight moves and one hint — the
## tallest balance board the seed has. 10 + 8 + 2 + 1 (tray slots 0, 1, 3, 4) balances it.
static func balance_live_attempt() -> Dictionary:
	var a: Dictionary = attempt_with_types(PackedStringArray(["interactive"]))
	var item: Dictionary = (a["items"] as Array)[0] as Dictionary
	item["hint_count"] = 1
	var payload: Dictionary = item["render_payload"] as Dictionary
	payload["stem"] = {"blocks": [{"type": "paragraph",
		"text": "Đĩa cân bên trái có 3 quả cân, mỗi quả 7 g. Đặt các quả cân lên đĩa bên phải để cân thăng bằng."}]}
	payload["config"] = {"left_weights": [7, 7, 7], "available_weights": [10, 8, 5, 2, 1], "max_moves": 8}
	return a


## A `single_choice` "Phép nhân nào có kết quả bằng 24?" with answers that are one formula (a formula block, a formula
## written alone) and `long_count` (1–4) last options of words with a formula ("Lấy 6 bốn lần: 6 × 4", live run
## 2026-12-06): one long tile fits a phone row at its own width; four make the row two columns. Not shuffled.
static func formula_options_attempt(long_count: int = 1) -> Dictionary:
	var a: Dictionary = attempt_with_types(PackedStringArray(["single_choice"]))
	var payload: Dictionary = ((a["items"] as Array)[0] as Dictionary)["render_payload"] as Dictionary
	payload["stem"] = {"blocks": [{"type": "paragraph", "text": "Phép nhân nào có kết quả bằng 24?"}]}
	payload["shuffle_options"] = false
	var block: Dictionary = mathjax_ref(MUL_4X6_SHA)
	block["type"] = "math"
	var contents: Array = [{"blocks": [block]}]
	for sha: String in [MUL_5X5_SHA, MUL_3X9_SHA]:
		contents.append({"blocks": [{"type": "paragraph", "text": "[[math:%s]]" % sha}], "math_assets": [mathjax_ref(sha)]})
	var long_options: Array = []
	var words: PackedStringArray = ["Lấy 6 bốn lần: ", "Lấy 4 sáu lần: ", "Lấy 5 năm lần: ", "Lấy 3 chín lần: "]
	var shas: PackedStringArray = [MUL_6X4_SHA, MUL_4X6_SHA, MUL_5X5_SHA, MUL_3X9_SHA]
	for i: int in clampi(long_count, 1, 4):
		long_options.append({"blocks": [{"type": "paragraph", "text": "%s[[math:%s]]" % [words[i], shas[i]]}],
			"math_assets": [mathjax_ref(shas[i])]})
	contents = contents.slice(0, 4 - long_options.size()) + long_options
	var options: Array = payload["options"] as Array
	for i: int in mini(options.size(), contents.size()):
		(options[i] as Dictionary)["content"] = contents[i]
	return a


## The inline-formula `single_choice` of the live run 2026-12-08 (seed `devseed-pl-i1`): a two-sentence stem in two
## paragraphs with a fraction inside the first ("Mẹ có 12 quả cam. Mẹ biếu bà ¼ số cam đó." / "Hỏi mẹ đã biếu bà bao
## nhiêu quả cam?"), no recorded stem, tiles of words around a formula ("3 quả, vì 12 : 4 = 3") — the real MathJax SVGs
## of the seed. `option_count` 3 (the seed) or 4 (+ "12 quả"); `extra_sentences` more stem paragraphs (a stem too long
## for a phone). Not shuffled; `o_a` is right.
static func inline_fraction_attempt(option_count: int = 3, extra_sentences: int = 0) -> Dictionary:
	var a: Dictionary = attempt_with_types(PackedStringArray(["single_choice"]))
	var payload: Dictionary = ((a["items"] as Array)[0] as Dictionary)["render_payload"] as Dictionary
	var paragraphs: Array = [
		{"type": "paragraph", "text": "Mẹ có 12 quả cam. Mẹ biếu bà [[math:%s]] số cam đó." % FRAC_1_4_SHA},
		{"type": "paragraph", "text": "Hỏi mẹ đã biếu bà bao nhiêu quả cam?"},
	]
	for i: int in extra_sentences:
		paragraphs.insert(1, {"type": "paragraph",
			"text": "Bà chia số cam được biếu cho các cháu, mỗi cháu một phần bằng nhau, phần còn lại để dành ăn dần."})
	payload["stem"] = {"blocks": paragraphs, "math_assets": [mathjax_ref(FRAC_1_4_SHA)]}
	payload["shuffle_options"] = false
	var texts: PackedStringArray = ["3 quả, vì [[math:%s]]" % DIV_12_4_SHA, "6 quả, vì [[math:%s]]" % DIV_12_2_SHA,
		"4 quả", "12 quả"]
	var options: Array = []
	for i: int in clampi(option_count, 2, 4):
		options.append({"id": "o_%s" % "abcd"[i], "content": {"blocks": [{"type": "paragraph", "text": texts[i]}],
			"math_assets": [mathjax_ref(DIV_12_4_SHA), mathjax_ref(DIV_12_2_SHA)]}})
	payload["options"] = options
	return a


## The server's grading of `o_b` ("6 quả, vì 12 : 2 = 6") for `inline_fraction_attempt`: not yet right, the option
## feedback with a fraction in the line, the explanation with a block formula, and the right answer `o_a` (the attempts
## of the item are used up).
static func inline_fraction_result() -> Dictionary:
	var r: Dictionary = response_result()
	r["is_correct"] = false
	r["feedback"] = {"option_id": "o_b",
		"text": "Chưa đúng: 6 quả là một nửa số cam. Đề hỏi [[math:%s]] số cam nhé." % FRAC_1_4_SHA,
		"math_assets": [mathjax_ref(FRAC_1_4_SHA)]}
	r["explanation"] = "Chia 12 quả cam thành 4 phần bằng nhau: [[math-block:%s]] Vậy [[math:%s]] của 12 quả cam là 3 quả." % [
			DIV_12_4_SHA, FRAC_1_4_SHA]
	r["explanation_math_assets"] = [mathjax_ref(DIV_12_4_SHA), mathjax_ref(FRAC_1_4_SHA)]
	r["correct_response"] = {"option_id": "o_a"}
	return r


static func item_of(type: String) -> Dictionary:
	for item: Variant in (attempt()["items"] as Array):
		if String((item as Dictionary)["type"]) == type:
			return item as Dictionary
	return {}


static func question(type: String) -> QuestionRenderModel:
	return QuestionRenderModel.from_dict(item_of(type))


static func submitted(status: String = "graded", release: String = "immediate") -> Dictionary:
	var a: Dictionary = attempt()
	a["status"] = status
	a["result_release"] = release
	a["submitted_at"] = "2026-11-20T02:20:00Z"
	return a


static func response_result() -> Dictionary:
	return _json("ActivityResponseResult")


## Grading hidden by FeedbackTiming (`after_submit`): every verdict field null.
static func response_result_hidden() -> Dictionary:
	var r: Dictionary = response_result()
	r["is_correct"] = null
	r["score"] = null
	r["feedback"] = null
	r.erase("explanation")
	r["explanation_math_assets"] = []
	return r


static func response_result_correct() -> Dictionary:
	var r: Dictionary = response_result()
	r["is_correct"] = true
	r["score"] = 1
	r["feedback"] = null
	return r


static func hint(level: int = 1, total: int = 2) -> Dictionary:
	var h: Dictionary = _json("HintResult")
	h["level"] = level
	h["total_levels"] = total
	return h


static func review() -> Dictionary:
	return _json("AttemptReview")


static func lesson() -> Dictionary:
	return {
		"lesson_id": LESSON_ID, "version": 1, "activities": [],
		"title": {"vi": "Ví dụ: nhân 3 túi cam", "en": "Example: three bags of oranges"},
		"summary": {"vi": "Có 3 túi, mỗi túi 6 quả: 6 × 3 = 18."},
	}


## F149: the `getLesson` example of the contract (openapi/Lesson.json): one worked example "we_mul_bags" with the
## problem, 3 steps (step 2 has a formula), a self-explain prompt and the signed audio of the problem and step 1.
## The example's `math_ref` carries a placeholder hash, so the formula points at the committed test SVG (MATH_SHA)
## for MathSvgCache's hash check.
## `sha` (optional): another committed SVG for the formula (e.g. MUL_6X3_EQ_18_SHA, served at its own CDN route).
static func lesson_with_examples(sha: String = MATH_SHA) -> Dictionary:
	var lesson: Dictionary = _json("Lesson")
	for ex: Variant in lesson.get("worked_examples", []):
		for step: Variant in (ex as Dictionary).get("steps", []):
			for block: Variant in ((step as Dictionary).get("content", {}) as Dictionary).get("blocks", []):
				if String((block as Dictionary).get("type", "")) == "math":
					(block as Dictionary)["math_ref"] = "math/%s.svg" % sha
					if sha != MATH_SHA:
						(block as Dictionary)["svg_url"] = "https://cdn.example.invalid/math/%s.svg" % sha
	return lesson


static func math_svg() -> PackedByteArray:
	return FileAccess.get_file_as_bytes(MATH_SVG_PATH)


## The MathJax SVG of `MATHJAX_SVGS[sha]` (empty when unknown).
static func mathjax_svg(sha: String) -> PackedByteArray:
	var entry: Array = MATHJAX_SVGS.get(sha, []) as Array
	if entry.is_empty():
		return PackedByteArray()
	return FileAccess.get_file_as_bytes("res://tests/fixtures/learning/%s" % String(entry[0]))


## `MathAssetRef` of `MATHJAX_SVGS[sha]` on `cdn`, as sent next to a text or as a formula block.
static func mathjax_ref(sha: String, cdn: String = "https://cdn.example.invalid") -> Dictionary:
	var entry: Array = MATHJAX_SVGS.get(sha, ["", ""]) as Array
	return {"math_id": sha, "sha256": sha, "svg_url": "%s/math/%s.svg" % [cdn, sha], "speech_text": String(entry[1])}


## Queues every MathJax fixture SVG on `http` under `cdn` (exact routes: add them before any `math/*` glob route).
static func serve_mathjax(http: FakeHttp, cdn: String = "https://cdn.example.invalid") -> void:
	for sha: String in MATHJAX_SVGS:
		http.reply_bytes("GET %s/math/%s.svg" % [cdn, sha], 200, mathjax_svg(sha))


static func problem(status: int, code: String) -> Dictionary:
	return AuthHarness.problem(status, code)
