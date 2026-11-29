class_name ReadAloud
extends RefCounted
## "Đọc to" of the screens without a recorded clip (F135: registration steps, the parent terms, the recovery code;
## F097 TTS): the system text-to-speech in the voice of the UI language, when the project allows TTS. Display only —
## a missing voice never fails; the words stay on the screen. Tests replace `speaker` (TEST seam, no audio in CI).

## `(text: String) -> bool`; empty = the system TTS.
static var speaker: Callable = Callable()


## Reads `text` aloud; false when nothing could speak (no TTS, no voice for the language).
static func speak(text: String) -> bool:
	if text.strip_edges().is_empty():
		return false
	if speaker.is_valid():
		return bool(speaker.call(text))
	if not bool(ProjectSettings.get_setting("audio/general/text_to_speech", false)):
		return false
	var voices: PackedStringArray = DisplayServer.tts_get_voices_for_language(L10n.data_language(TranslationServer.get_locale()))
	if voices.is_empty():
		return false
	DisplayServer.tts_stop()
	_watch_utterances()
	DisplayServer.tts_speak(text, voices[0])
	# F137-AC-07: the music lowers while the voice reads.
	AudioDirector.voice_started(null)
	return true


static func stop() -> void:
	if not speaker.is_valid() and bool(ProjectSettings.get_setting("audio/general/text_to_speech", false)):
		DisplayServer.tts_stop()
		AudioDirector.voice_finished(null)


static var _watching: bool = false


## TTS utterance end / cancel → the music comes back (F137-AC-07).
static func _watch_utterances() -> void:
	if _watching:
		return
	_watching = true
	var done: Callable = func(_id: int) -> void: AudioDirector.voice_finished(null)
	DisplayServer.tts_set_utterance_callback(DisplayServer.TTS_UTTERANCE_ENDED, done)
	DisplayServer.tts_set_utterance_callback(DisplayServer.TTS_UTTERANCE_CANCELED, done)
