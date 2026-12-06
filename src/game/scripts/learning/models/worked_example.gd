class_name WorkedExample
extends RefCounted
## One display-safe worked example of a lesson (`Lesson.worked_examples[]` = `WorkedExampleView`, CONTENT_MODEL §9.2,
## F149): the problem, 1–8 steps shown one by one, an optional self-explain prompt and the signed URLs of its audio
## and images. Formulas are already `{type: math, math_ref, speech_text}` (ADR-0055: no LaTeX reaches the game).
## Read-only: nothing here is sent back to the server and it is never evidence of learning.

## `WorkedExampleView.id` pattern and `steps` bounds (specs/openapi, lesson.schema.json).
const ID_PATTERN: String = "^we_[a-z0-9_]{1,40}$"
const STEPS_MAX: int = 8
const EXAMPLES_MAX: int = 100
const MEDIA_MAX: int = 50
const URL_MAX_LENGTH: int = 2048

var id: String = ""
## i18nText (plain string or `{vi, en}`), null when absent.
var title: Variant = null
## Rich content `{blocks, audio_ref?}`.
var problem: Dictionary = {}
## `[{content: rich content, audio_ref?}]`, in order.
var steps: Array[Dictionary] = []
## Rich content, {} when absent.
var self_explain_prompt: Dictionary = {}
## `[{asset_id, url, kind}]`.
var media: Array[Dictionary] = []


## The valid examples of a decoded `Lesson`, in order (entries that do not match the contract are skipped).
static func list_from(lesson: Dictionary) -> Array[WorkedExample]:
	var out: Array[WorkedExample] = []
	var raw: Variant = lesson.get("worked_examples")
	if not raw is Array:
		return out
	for entry: Variant in (raw as Array).slice(0, EXAMPLES_MAX):
		if entry is Dictionary:
			var ex: WorkedExample = from_dict(entry as Dictionary)
			if ex != null:
				out.append(ex)
	return out


## Parses one `WorkedExampleView`; null when it has no valid id, no problem or no step.
static func from_dict(data: Dictionary) -> WorkedExample:
	var raw_id: Variant = data.get("id")
	if not raw_id is String or RegEx.create_from_string(ID_PATTERN).search(raw_id as String) == null:
		return null
	if not data.get("problem") is Dictionary or not data.get("steps") is Array:
		return null
	var ex: WorkedExample = WorkedExample.new()
	ex.id = raw_id as String
	ex.title = data.get("title") if data.get("title") is String or data.get("title") is Dictionary else null
	ex.problem = data["problem"] as Dictionary
	for step: Variant in (data["steps"] as Array).slice(0, STEPS_MAX):
		if step is Dictionary and (step as Dictionary).get("content") is Dictionary:
			ex.steps.append(step as Dictionary)
	if ex.steps.is_empty():
		return null
	if data.get("self_explain_prompt") is Dictionary:
		ex.self_explain_prompt = data["self_explain_prompt"] as Dictionary
	if data.get("media") is Array:
		for m: Variant in (data["media"] as Array).slice(0, MEDIA_MAX):
			if m is Dictionary and Uuid.is_valid(String((m as Dictionary).get("asset_id", ""))) \
					and (m as Dictionary).get("url") is String:
				ex.media.append(m as Dictionary)
	return ex


## The example the question points at (`feedback.worked_example_block_id`); the first one when none matches or the id
## is empty; null when the lesson has no example (F149-AC-08).
static func pick(list: Array, block_id: String) -> WorkedExample:
	if list.is_empty():
		return null
	for ex: Variant in list:
		if ex is WorkedExample and (ex as WorkedExample).id == block_id and not block_id.is_empty():
			return ex as WorkedExample
	return list[0] as WorkedExample


## Signed URL of a media asset of this example (empty when unknown or not ready on the server).
func media_url(asset_id: String) -> String:
	if asset_id.is_empty():
		return ""
	for m: Dictionary in media:
		if String(m.get("asset_id", "")) == asset_id:
			return String(m.get("url", "")).left(URL_MAX_LENGTH)
	return ""


## Audio asset id of the problem, empty when none.
func problem_audio_ref() -> String:
	var ref: Variant = problem.get("audio_ref")
	return ref as String if ref is String else ""


## Audio asset id of step `index` (0-based), empty when none.
func step_audio_ref(index: int) -> String:
	if index < 0 or index >= steps.size():
		return ""
	var ref: Variant = steps[index].get("audio_ref")
	return ref as String if ref is String else ""


func step_content(index: int) -> Dictionary:
	return steps[index]["content"] as Dictionary if index >= 0 and index < steps.size() else {}


func has_self_explain() -> bool:
	return not RichText.blocks_of(self_explain_prompt).is_empty()
