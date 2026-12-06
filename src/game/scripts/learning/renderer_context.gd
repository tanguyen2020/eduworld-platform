class_name RendererContext
extends RefCounted
## What a renderer needs besides the attempt (plan F063 `ActivityHostApi`): the content language fixed by the
## attempt (ADR-0056 — a question keeps its language when the UI locale changes, F063-AC-13), the grade band skin,
## the formula and media loaders and the clock. Renderers read; they never call the network themselves.

var content_language: String = L10n.FALLBACK_LANGUAGE
var grade_band: String = ""
var math: MathSvgCache = null
var media: MediaLoader = null
## Theora files of video lessons (F065).
var video: VideoFileCache = null
var clock: ClientClock = null
## g1_3 reads the stem aloud automatically (STUDENT_GAME_UX_LEARNING §7).
var auto_voice: bool = false


## Formulas of the content being shown, by `math_id` (ADR-0111): the `math_assets` tables of the item's render payload
## and rich contents (`MathText.collect`), so a formula placeholder of any text can be drawn or read.
var math_lookup: Dictionary = {}


## Text of a content string (`i18nText`: a plain string in the content language, or `{vi, en}`) in the attempt's
## language — never the UI locale. Formula placeholders are read as their speech text (`MathText.plain`): for labels
## and buttons that only show words; `raw_text` keeps them for a view that draws the formulas at their place.
func text(value: Variant) -> String:
	return MathText.plain(raw_text(value), math_lookup)


## Text of a content string with its formula placeholders (`[[math:<sha256>]]`, ADR-0111).
func raw_text(value: Variant) -> String:
	if value is String:
		return value as String
	if value is Dictionary:
		return L10n.pick(value as Dictionary, content_language, content_language)
	return ""


func now_msec() -> int:
	return clock.now_msec() if clock != null else Time.get_ticks_msec()
