extends Node
## Autoload #10 `AudioDirector` (GODOT_ARCHITECTURE §4, §10.3; F060 frame, F137) — the one place that plays sound:
## - Settings volumes (0–1) → the buses of `res://resources/audio/bus_layout.tres`, at once (F137-AC-10); a bus at 0 %
##   starts nothing new and decodes nothing.
## - Music by context (F137-AC-02…AC-04): the zone `music_id` (a zone without its own track → `hub`), `menu` on
##   S01/S02 (on the Web only after the first tap/key, F137-AC-03), layers pushed over it (`learning` of the activity
##   player, `boss`, `arena`, a mini-game `background_music_id`) and popped back; two players on the `Music` bus
##   crossfade over `audio_music_crossfade`; the same id never restarts. Ambience of the zone `ambience_id` the same way.
## - Streams per bundle (F137-AC-05): a track is loaded when it starts and released when its zone is left (the `core`
##   bundle stays); a file of a zone pack not on the device yet, or that fails to decode, is skipped silently (WARN +
##   a `client_error` count `audio_missing_<kind>` / `audio_decode_failed_<kind>` — no file name, no PII, R14).
## - DuckStack (F137-AC-07…AC-09, AC-11): voice / stinger lower music + ambience by `audio_voice_duck_db` within 0.25 s,
##   listening / exam / timed / app in background pause them; the deepest reason wins, the last one released restores.
## - Short sounds through a pool of `audio_sfx_max_voices` (F137-AC-18, AC-19): UI (`ui_*`, a tap of every enabled
##   button, open/close of a screen, a tab), learning feedback (`correct` / `try_again` / `saved`, `streak` once per run
##   of 3; MiniGameFeedbackSfx when the catalog file is missing, F137-AC-26), event stingers with their short quiet
##   variant under "Giảm chuyển động" (F137-AC-24), the notification chime once (F137-AC-20). During an exam or a timed
##   question only the minimum UI sounds play (F137-AC-08); in the background nothing plays (F137-AC-11).
## Scenes only declare ids and send intents (`EventBus.audio_requested`, these methods) — no AudioStreamPlayer of their
## own (F137-AC-06). Every event of the catalog has a visual cue on screen (F137-AC-23).

signal music_changed(music_id: String)
signal ambience_changed(ambience_id: String)
signal ducking_changed(level_db: float)
## A short sound was started (event id) — tests and the accessibility log.
signal sound_played(event: StringName)

## Settings volume key → bus name in bus_layout.tres.
const BUS_BY_KEY: Dictionary = {"music": "Music", "sfx": "SFX", "voice": "Voice"}
const REASON_VOICE: StringName = &"voice"
const REASON_LISTENING: StringName = &"listening"
const REASON_EXAM: StringName = &"exam"
const REASON_TIMED: StringName = &"timed"
const REASON_STINGER: StringName = &"stinger"
const REASON_BACKGROUND: StringName = &"background"
const SILENT_DB: float = AudioDuckStack.SILENT_DB
## F137-AC-07: the duck reaches its level within 0.3 s.
const DUCK_SECONDS: float = 0.25
## Edge case of the spec: a stinger cut by an exam fades out in 0.2 s.
const CUT_SECONDS: float = 0.2
const FEEDBACK_EVENTS: Array[StringName] = [&"correct", &"try_again", &"saved"]
## Sounds kept during an exam / timed question (F137-AC-08: the minimum UI).
const QUIET_EVENTS: Array[StringName] = [&"ui_tap", &"ui_open", &"ui_close", &"ui_tab", &"ui_error", &"saved"]
## F137-AC-24: big stingers softened under "Giảm chuyển động".
const LOUD_STINGERS: Array[StringName] = [&"level_up", &"boss_defeated", &"match_win", &"quest_complete", &"reward"]
## F137-AC-21: `streak` once for a run of this many right answers.
const STREAK_RUN: int = 3
## MiniGameFeedbackSfx kinds of the learning events (fallback, F137-AC-26).
const FALLBACK_KIND: Dictionary = {&"correct": "correct", &"try_again": "incorrect", &"saved": "saved"}
const CATALOG_PATH: String = AudioCatalog.PATH

## The catalog (tests set a fixture before `setup`).
var catalog: AudioCatalog = null
var duck: AudioDuckStack = AudioDuckStack.new()
var pool: AudioSfxPool = null
## `func(path: String) -> AudioStream` (tests give generated MIT streams); default: ResourceLoader.
var loader: Callable = Callable()
## Web: music waits for the first tap/key (autoplay policy, F137-AC-03).
var require_interaction: bool = false
var music_id: String = ""
var ambience_id: String = ""
var zone_area: String = ""
var zone_music: String = ""
var zone_ambience: String = ""
## Recent short sounds (newest last, at most 64) and the counts of missing / undecodable files by kind.
var played: Array[StringName] = []
var missing_counts: Dictionary = {}
var decode_failed_counts: Dictionary = {}
## Seconds of a crossfade (`eduworld/audio/music_crossfade`).
var crossfade_seconds: float = 1.5
var voice_duck_db: float = -12.0
var reduced_motion_gain_db: float = -6.0
## Footsteps are very quiet (`eduworld/audio/footstep_gain_db`, STUDENT_GAME_UX §8a).
var footstep_gain_db: float = -10.0

var _base_music: String = ""
## Layers over the base music: [{key, id}] (top = last).
var _layers: Array[Dictionary] = []
var _interacted: bool = false
var _music_players: Array[AudioStreamPlayer] = []
var _music_active: int = 0
var _ambience_players: Array[AudioStreamPlayer] = []
var _ambience_active: int = 0
var _sfx_players: Array[AudioStreamPlayer] = []
var _fades: Dictionary = {}
var _duck_db: float = 0.0
var _duck_tween: Tween = null
var _streams: Dictionary = {}
var _right_run: int = 0
var _blocking: StringName = &""
var _timed: Dictionary = {}
var _voices: Dictionary = {}
var _ready_done: bool = false
## path → kind of the tracks loading on a worker thread; paths that failed to load.
var _pending: Dictionary = {}
var _failed: Dictionary = {}
var _last_pending: bool = false
## False on a test instance: it does not follow Settings / EventBus / AppState / every button (the autoload does).
var follow_settings: bool = true


func _ready() -> void:
	process_mode = Node.PROCESS_MODE_ALWAYS
	crossfade_seconds = float(ProjectSettings.get_setting("eduworld/audio/music_crossfade", 1.5))
	voice_duck_db = float(ProjectSettings.get_setting("eduworld/audio/voice_duck_db", -12.0))
	reduced_motion_gain_db = float(ProjectSettings.get_setting("eduworld/audio/reduced_motion_stinger_gain", -6.0))
	footstep_gain_db = float(ProjectSettings.get_setting("eduworld/audio/footstep_gain_db", -10.0))
	require_interaction = OS.has_feature("web")
	setup(AudioCatalog.load_file(CATALOG_PATH), int(ProjectSettings.get_setting("eduworld/audio/sfx_max_voices", 8)))
	# The core tracks (menu, hub) start loading at once on a worker thread.
	for id: String in [AudioContextResolver.MUSIC_MENU, AudioContextResolver.MUSIC_HUB]:
		if catalog.available(id):
			_request(catalog.file_of(id), "music")
	# Settings is autoload #11 (after this one): bind once every autoload is in the tree.
	_bind_settings.call_deferred()


## (Re)builds the players for `next` catalog (tests call it with a fixture catalog).
func setup(next: AudioCatalog, voices: int = 8) -> void:
	catalog = next if next != null else AudioCatalog.new()
	pool = AudioSfxPool.new(voices)
	for p: AudioStreamPlayer in _music_players + _ambience_players + _sfx_players:
		remove_child(p)
		p.queue_free()
	_music_players = [_player("Music0", &"Music"), _player("Music1", &"Music")]
	_ambience_players = [_player("Ambience0", &"SFX"), _player("Ambience1", &"SFX")]
	_sfx_players.clear()
	for i: int in pool.size:
		_sfx_players.append(_player("Sfx%d" % i, &"SFX"))
	_fades.clear()
	_streams.clear()
	_failed.clear()
	duck = AudioDuckStack.new()
	_duck_db = 0.0
	music_id = ""
	ambience_id = ""
	_base_music = ""
	_layers.clear()
	played.clear()
	_right_run = 0
	_ready_done = true


func _player(player_name: String, bus: StringName) -> AudioStreamPlayer:
	var p: AudioStreamPlayer = AudioStreamPlayer.new()
	p.name = player_name
	p.bus = bus if AudioServer.get_bus_index(bus) >= 0 else &"Master"
	add_child(p)
	return p


func _bind_settings() -> void:
	if not follow_settings:
		return
	var settings: Node = get_node_or_null("/root/Settings")
	if settings != null:
		if not settings.is_connected("volume_changed", apply_volume):
			settings.connect("volume_changed", apply_volume)
		for key: String in BUS_BY_KEY.keys():
			apply_volume(key, float(settings.call("get_volume", key)))
	var bus: Node = get_node_or_null("/root/EventBus")
	if bus != null:
		_connect(bus, "audio_requested", _on_audio_requested)
		_connect(bus, "ui_requested", _on_ui_requested)
		_connect(bus, "ui_closed", _on_ui_closed)
		_connect(bus, "level_up_shown", _on_level_up_shown)
	var state: Node = get_node_or_null("/root/AppState")
	if state != null:
		_connect(state, "blocking_activity_changed", set_blocking_activity)
	if not get_tree().node_added.is_connected(_on_node_added):
		get_tree().node_added.connect(_on_node_added)


static func _connect(source: Object, sig: String, target: Callable) -> void:
	if source.has_signal(sig) and not source.is_connected(sig, target):
		source.connect(sig, target)


# ---------- volumes (F060, F137-AC-10) ----------

func apply_volume(key: String, value: float) -> void:
	if not BUS_BY_KEY.has(key):
		return
	var index: int = AudioServer.get_bus_index(String(BUS_BY_KEY[key]))
	if index < 0:
		return
	var linear: float = clampf(value, 0.0, 1.0)
	AudioServer.set_bus_mute(index, linear <= 0.0)
	AudioServer.set_bus_volume_db(index, linear_to_db(maxf(linear, 0.0001)))
	if key == "music" and _ready_done:
		_refresh_music.call_deferred()


func bus_volume(key: String) -> float:
	var index: int = AudioServer.get_bus_index(String(BUS_BY_KEY.get(key, "")))
	if index < 0:
		return -1.0
	return db_to_linear(AudioServer.get_bus_volume_db(index))


## True when bus `bus` is at 0 % (Settings) — nothing new starts on it.
func bus_silent(bus: StringName) -> bool:
	var index: int = AudioServer.get_bus_index(bus)
	return index >= 0 and AudioServer.is_bus_mute(index)


# ---------- ducking (F137-AC-07, AC-09, AC-11) ----------

## Mutes music + ambience while `reason` holds (F066 listening lesson: `listening`); kept API of F066.
func duck_music(reason: StringName, on: bool) -> void:
	if on:
		duck.push(reason, SILENT_DB)
	else:
		duck.release(reason)
	_apply_duck()


## Voice on the `Voice` bus (lồng tiếng, "Đọc to", NPC, Mây): music + ambience lower by `audio_voice_duck_db`.
## `source` tells voices apart so two of them overlap safely.
func voice_started(source: Object) -> void:
	_voices[source.get_instance_id() if source != null else 0] = true
	duck.push(REASON_VOICE, voice_duck_db)
	_apply_duck()


func voice_finished(source: Object) -> void:
	_voices.erase(source.get_instance_id() if source != null else 0)
	if _voices.is_empty():
		duck.release(REASON_VOICE)
	_apply_duck()


## A timed question / challenge is open (`time_limit_seconds` > 0) under `key` — music + ambience off, no learning
## feedback, no chime (F137-AC-08).
func set_timed(key: StringName, on: bool) -> void:
	if on:
		_timed[key] = true
	else:
		_timed.erase(key)
	if _timed.is_empty():
		duck.release(REASON_TIMED)
	else:
		duck.push(REASON_TIMED, SILENT_DB)
	_apply_duck()


## `AppState.blocking_activity` changed: `exam` silences; `boss` / `battle` play their music over the zone.
func set_blocking_activity(activity: StringName) -> void:
	var before: StringName = _blocking
	_blocking = activity
	if AudioContextResolver.silences(activity, false):
		duck.push(REASON_EXAM, SILENT_DB)
		_cut_stingers()
	else:
		duck.release(REASON_EXAM)
	var old_music: String = AudioContextResolver.blocking_music(before)
	if not old_music.is_empty():
		pop_music(&"blocking")
	var music: String = AudioContextResolver.blocking_music(activity)
	if not music.is_empty():
		push_music(&"blocking", music)
	_apply_duck()


## App in the background (tab hidden, Android/iOS pause): music + ambience pause and nothing plays; back → fade in.
func set_background(on: bool) -> void:
	if on:
		duck.push(REASON_BACKGROUND, SILENT_DB)
	else:
		duck.release(REASON_BACKGROUND)
	_apply_duck()


## Drops every duck / quiet reason (sign-out back to S01; test suites that share the autoload start clean).
func reset_reasons() -> void:
	duck = AudioDuckStack.new()
	_timed.clear()
	_voices.clear()
	_blocking = &""
	_layers.clear()
	_apply_duck()


func music_ducked() -> bool:
	return duck.silenced()


## True during an exam or a timed question (only the minimum UI sounds).
func quiet() -> bool:
	return duck.has(REASON_EXAM) or duck.has(REASON_TIMED)


func _notification(what: int) -> void:
	match what:
		NOTIFICATION_APPLICATION_PAUSED, NOTIFICATION_APPLICATION_FOCUS_OUT:
			if _ready_done:
				set_background(true)
		NOTIFICATION_APPLICATION_RESUMED, NOTIFICATION_APPLICATION_FOCUS_IN:
			if _ready_done:
				set_background(false)


func _apply_duck() -> void:
	var target: float = duck.level_db()
	ducking_changed.emit(target)
	if _duck_tween != null and _duck_tween.is_valid():
		_duck_tween.kill()
	var silenced: bool = duck.silenced()
	if silenced:
		# Fade down, then pause the streams (nothing decodes while silenced).
		if is_inside_tree():
			_duck_tween = create_tween()
			_duck_tween.tween_method(_set_duck_db, _duck_db, SILENT_DB, CUT_SECONDS)
			_duck_tween.tween_callback(_pause_streams.bind(true))
		else:
			_set_duck_db(SILENT_DB)
			_pause_streams(true)
		return
	_pause_streams(false)
	_refresh_music()
	if is_inside_tree():
		_duck_tween = create_tween()
		_duck_tween.tween_method(_set_duck_db, maxf(_duck_db, SILENT_DB), target, DUCK_SECONDS)
	else:
		_set_duck_db(target)


func _set_duck_db(value: float) -> void:
	_duck_db = value
	for p: AudioStreamPlayer in _music_players + _ambience_players:
		_mix(p)


func _pause_streams(on: bool) -> void:
	for p: AudioStreamPlayer in _music_players + _ambience_players:
		if p.stream != null:
			p.stream_paused = on


## Duck level now (dB, 0 = Settings level).
func duck_db() -> float:
	return _duck_db


# ---------- music + ambience (F137-AC-02…AC-05, AC-27) ----------

## A zone scene was entered with its declared ids (ZoneRoot; F137-AC-02, AC-27).
func enter_zone(area_id: String, declared_music: String, declared_ambience: String) -> void:
	var previous: String = zone_area
	zone_area = area_id
	zone_music = AudioContextResolver.zone_music(declared_music, catalog)
	zone_ambience = AudioContextResolver.zone_ambience(declared_ambience, catalog)
	_base_music = zone_music
	if previous != area_id:
		_release_zone_streams(previous)
	_refresh_music()
	_play_ambience(zone_ambience)


## S01/S02: `menu` (or another context id of the catalog) as the base music; ambience off.
func set_context(context: String) -> void:
	_base_music = context
	zone_area = ""
	_play_ambience("")
	_refresh_music()


## Plays `id` over the current music under `key` (the activity player `learning`, a mini-game `background_music_id`,
## the boss / arena music) until `pop_music(key)`; an id the catalog does not have keeps the music (F137-AC-04).
func push_music(key: StringName, id: String) -> bool:
	pop_music(key, false)
	if catalog.kind_of(id) != "music":
		return false
	_layers.append({"key": key, "id": id})
	_refresh_music()
	return true


func pop_music(key: StringName, refresh: bool = true) -> void:
	for i: int in range(_layers.size() - 1, -1, -1):
		if StringName(_layers[i]["key"]) == key:
			_layers.remove_at(i)
	if refresh:
		_refresh_music()


## The music id the context asks for now ("" = silence).
func wanted_music() -> String:
	if not _layers.is_empty():
		return String(_layers[_layers.size() - 1]["id"])
	return _base_music


func _refresh_music() -> void:
	if not _ready_done:
		return
	var id: String = wanted_music()
	if require_interaction and not _interacted:
		return
	if bus_silent(&"Music") or duck.silenced():
		# Nothing decodes while the bus is at 0 % or the music is off; the id is kept for later.
		if bus_silent(&"Music"):
			_stop_all(_music_players)
			music_id = ""
		return
	_play_music(id)


func _play_music(id: String) -> void:
	if id == music_id and (id.is_empty() or _playing(_music_players[_music_active])):
		return
	var stream: AudioStream = _stream_of(id, "music") if not id.is_empty() else null
	if _last_pending:
		# Still loading: the current music goes on; `_process` starts the new one when it is ready.
		return
	if not id.is_empty() and stream == null and id != AudioContextResolver.MUSIC_HUB:
		# A zone track that is not on the device yet: the hub track instead (never silence, F137-AC-02/05).
		id = AudioContextResolver.MUSIC_HUB
		stream = _stream_of(id, "music")
		if _last_pending or id == music_id and _playing(_music_players[_music_active]):
			return
	_crossfade(_music_players, true, stream, id)
	var old: String = music_id
	music_id = id if stream != null else ""
	if old != music_id:
		_release_if_zone(old)
		music_changed.emit(music_id)


func _play_ambience(id: String) -> void:
	if id == ambience_id:
		return
	var stream: AudioStream = _stream_of(id, "ambience") if not id.is_empty() else null
	if _last_pending:
		return
	_crossfade(_ambience_players, false, stream, id)
	var old: String = ambience_id
	ambience_id = id if stream != null else ""
	_release_if_zone(old)
	ambience_changed.emit(ambience_id)


func _crossfade(players: Array[AudioStreamPlayer], music: bool, stream: AudioStream, _id: String) -> void:
	var active: int = _music_active if music else _ambience_active
	var out: AudioStreamPlayer = players[active]
	var next_index: int = 1 - active
	var into: AudioStreamPlayer = players[next_index]
	var seconds: float = crossfade_seconds
	if out.stream != null:
		_fade(out, 0.0, seconds, true)
	if stream != null:
		into.stream = stream
		_fades[into.get_instance_id()] = 0.0
		_mix(into)
		if is_inside_tree():
			into.play()
			into.stream_paused = duck.silenced()
		_fade(into, 1.0, seconds, false)
	if music:
		_music_active = next_index
	else:
		_ambience_active = next_index


func _fade(p: AudioStreamPlayer, to: float, seconds: float, stop_after: bool) -> void:
	var from: float = float(_fades.get(p.get_instance_id(), 1.0))
	if not is_inside_tree() or seconds <= 0.0:
		_set_fade(to, p)
		if stop_after:
			_stop(p)
		return
	var t: Tween = create_tween()
	t.tween_method(_set_fade.bind(p), from, to, seconds)
	if stop_after:
		t.tween_callback(_stop.bind(p))


func _set_fade(value: float, p: AudioStreamPlayer) -> void:
	_fades[p.get_instance_id()] = value
	_mix(p)


func _mix(p: AudioStreamPlayer) -> void:
	var fade: float = float(_fades.get(p.get_instance_id(), 1.0))
	p.volume_db = linear_to_db(maxf(fade, 0.0001)) + _duck_db


func _stop(p: AudioStreamPlayer) -> void:
	if float(_fades.get(p.get_instance_id(), 1.0)) > 0.01:
		return
	p.stop()
	p.stream = null


func _stop_all(players: Array[AudioStreamPlayer]) -> void:
	for p: AudioStreamPlayer in players:
		p.stop()
		p.stream = null


static func _playing(p: AudioStreamPlayer) -> bool:
	return p.stream != null


## The stream of `id` (loaded once; null + WARN + count when the file is not there or does not decode).
func _stream_of(id: String, kind: String, reduced: bool = false) -> AudioStream:
	_last_pending = false
	var path: String = catalog.file_of(id, reduced)
	if path.is_empty() or not catalog.has(id):
		catalog.entry(id)
		_count(missing_counts, "audio_missing", kind)
		return null
	if _streams.has(path):
		return _streams[path] as AudioStream
	if _failed.has(path):
		return null
	if not catalog.available(id, reduced):
		# A file of a zone pack that is not on the device yet: silence for this source (F137-AC-05).
		_count(missing_counts, "audio_missing", kind)
		return null
	var stream: AudioStream = null
	if loader.is_valid():
		stream = loader.call(path) as AudioStream
	elif kind in ["music", "ambience"]:
		# F137-AC-30: a track loads on a worker thread (no frame spent on decoding the file); it starts when ready.
		var status: ResourceLoader.ThreadLoadStatus = ResourceLoader.load_threaded_get_status(path)
		if status == ResourceLoader.THREAD_LOAD_LOADED:
			stream = ResourceLoader.load_threaded_get(path) as AudioStream
			_pending.erase(path)
		elif status == ResourceLoader.THREAD_LOAD_IN_PROGRESS or _request(path, kind):
			_last_pending = true
			return null
	else:
		stream = load(path) as AudioStream
	if stream == null:
		_count(decode_failed_counts, "audio_decode_failed", kind)
		return null
	if stream is AudioStreamOggVorbis and kind in ["music", "ambience"]:
		(stream as AudioStreamOggVorbis).loop = catalog.loops(id)
	_streams[path] = stream
	return stream


## Starts a worker-thread load of `path`; false when it cannot start (then the file is treated as not decodable).
func _request(path: String, kind: String) -> bool:
	if _pending.has(path):
		return true
	if ResourceLoader.load_threaded_request(path, "AudioStream") != OK:
		return false
	_pending[path] = kind
	set_process(true)
	return true


## Polls the tracks loading on a worker thread; a ready one goes to the cache and the music/ambience is asked again.
func _process(_delta: float) -> void:
	if _pending.is_empty():
		set_process(false)
		return
	var changed: bool = false
	for path: String in _pending.keys():
		var status: ResourceLoader.ThreadLoadStatus = ResourceLoader.load_threaded_get_status(path)
		if status == ResourceLoader.THREAD_LOAD_IN_PROGRESS:
			continue
		var kind: String = String(_pending[path])
		_pending.erase(path)
		changed = true
		var stream: AudioStream = ResourceLoader.load_threaded_get(path) as AudioStream 				if status == ResourceLoader.THREAD_LOAD_LOADED else null
		if stream == null:
			_count(decode_failed_counts, "audio_decode_failed", kind)
			_failed[path] = true
			continue
		for id: String in catalog.entries.keys():
			if catalog.file_of(id) == path and stream is AudioStreamOggVorbis:
				(stream as AudioStreamOggVorbis).loop = catalog.loops(id)
		_streams[path] = stream
	if changed:
		_refresh_music()
		_play_ambience(zone_ambience if not zone_area.is_empty() else "")


## True while a track is still loading (tests wait on it).
func loading() -> bool:
	return not _pending.is_empty()


## A track of a zone pack is dropped from memory once it stops playing (the `core` bundle stays).
func _release_if_zone(id: String) -> void:
	if id.is_empty() or catalog.bundle_of(id) == AudioCatalog.CORE_BUNDLE:
		return
	_streams.erase(catalog.file_of(id))


func _release_zone_streams(area_id: String) -> void:
	if area_id.is_empty():
		return
	for id: String in catalog.entries.keys():
		if catalog.bundle_of(id) == "zone." + area_id and id != music_id and id != ambience_id:
			_streams.erase(catalog.file_of(id))


## Paths of the streams held in memory now (tests: zone tracks are released when the zone is left).
func loaded_paths() -> PackedStringArray:
	return PackedStringArray(_streams.keys())


func _count(counts: Dictionary, event: String, kind: String) -> void:
	counts[kind] = int(counts.get(kind, 0)) + 1
	var state: Node = get_node_or_null("/root/AppState")
	if state != null and state.has_method("queue_telemetry"):
		state.call("queue_telemetry", "%s_%s" % [event, kind])


func _input(event: InputEvent) -> void:
	if _interacted:
		return
	if (event is InputEventMouseButton or event is InputEventScreenTouch or event is InputEventKey) and event.is_pressed():
		note_interaction()


## The first tap/key of the session (the Web may play sound from now on, F137-AC-03).
func note_interaction() -> void:
	if _interacted:
		return
	_interacted = true
	_refresh_music()


# ---------- short sounds (F137-AC-18…AC-26) ----------

## Plays the short sound of catalog event `event` (UI, feedback, stinger); false when it must not or cannot play.
func play(event: StringName) -> bool:
	if not _ready_done or duck.has(REASON_BACKGROUND):
		return false
	if quiet() and not event in QUIET_EVENTS:
		return false
	var id: String = String(event)
	var kind: String = catalog.kind_of(id)
	var reduced: bool = kind == "stinger" and _reduced_motion() and event in LOUD_STINGERS
	var bus: StringName = catalog.bus_of(id) if catalog.has(id) else &"SFX"
	if bus_silent(bus):
		return false
	var stream: AudioStream = _stream_of(id, kind if not kind.is_empty() else "sfx", reduced) if catalog.has(id) else null
	if stream == null and FALLBACK_KIND.has(event):
		stream = MiniGameFeedbackSfx.stream(String(FALLBACK_KIND[event]))
	if stream == null:
		if not catalog.has(id):
			catalog.entry(id)
		return false
	var world: bool = catalog.has(id) and catalog.priority_of(id) == int(AudioCatalog.PRIORITY_RANK["world"])
	var gain: float = reduced_motion_gain_db if reduced else (footstep_gain_db if world else 0.0)
	if not _start(event, stream, bus, catalog.priority_of(id) if catalog.has(id) else 3, gain):
		return false
	if kind == "stinger" and stream.get_length() > 0.0:
		_duck_for_stinger(stream.get_length())
	return true


## Starts `stream` for `event` on a free voice of the pool (false when the pool drops it).
func _start(event: StringName, stream: AudioStream, bus: StringName, priority: int, gain_db: float) -> bool:
	if stream == null or bus_silent(bus) or duck.has(REASON_BACKGROUND):
		return false
	var length_ms: int = int(maxf(stream.get_length(), 0.1) * 1000.0)
	var slot: int = pool.claim(event, priority, Time.get_ticks_msec(), length_ms)
	if slot < 0:
		return false
	var p: AudioStreamPlayer = _sfx_players[slot]
	p.stop()
	p.stream = stream
	p.bus = bus if AudioServer.get_bus_index(bus) >= 0 else &"Master"
	p.volume_db = gain_db
	if p.is_inside_tree():
		p.play()
	played.append(event)
	if played.size() > 64:
		played.remove_at(0)
	sound_played.emit(event)
	return true


## F137-AC-31 (S15): the sample of a bus while its slider moves — a tap on SFX, a short soft note on Voice; the music
## plays already. Nothing at 0 %.
func play_sample(bus_key: String) -> bool:
	match bus_key:
		"sfx":
			return play(&"ui_tap")
		"voice":
			return _start(&"voice_sample", MiniGameFeedbackSfx.stream(MiniGameFeedbackSfx.KIND_SAVED), &"Voice", 1, 0.0)
	return false


## UI sound (`ui_tap`, `ui_open`, `ui_close`, `ui_tab`, `ui_error`, `ui_success`, `ui_notify`).
func play_ui(event: StringName) -> bool:
	return play(event)


## A graded answer from the server (F137-AC-21; R5: never a client verdict): `correct` / `try_again`, `streak` once
## for every run of STREAK_RUN right answers; `saved` for an answer without a verdict. Nothing during an exam.
func play_feedback(has_verdict: bool, is_correct: bool) -> bool:
	if not has_verdict:
		return play(&"saved")
	if not is_correct:
		_right_run = 0
		return play(&"try_again")
	_right_run += 1
	var ok: bool = play(&"correct")
	if _right_run == STREAK_RUN:
		play(&"streak")
	return ok


## The learning session ended (a new run of right answers starts from zero).
func reset_streak() -> void:
	_right_run = 0


## Mini-game verdict kind of MiniGameFeedbackSfx (`correct` / `incorrect` / `saved`) through the catalog.
func play_minigame(kind: String) -> bool:
	match kind:
		MiniGameFeedbackSfx.KIND_CORRECT:
			return play(&"correct")
		MiniGameFeedbackSfx.KIND_INCORRECT:
			return play(&"try_again")
	return play(&"saved")


func last_event() -> StringName:
	return played[played.size() - 1] if not played.is_empty() else &""


func _duck_for_stinger(seconds: float) -> void:
	duck.push(REASON_STINGER, voice_duck_db)
	_apply_duck()
	if is_inside_tree():
		get_tree().create_timer(seconds).timeout.connect(func() -> void:
			duck.release(REASON_STINGER)
			_apply_duck())


func _cut_stingers() -> void:
	for p: AudioStreamPlayer in _sfx_players:
		if p.stream != null and p.playing and is_inside_tree():
			var t: Tween = create_tween()
			t.tween_property(p, "volume_db", SILENT_DB, CUT_SECONDS)
			t.tween_callback(p.stop)
	duck.release(REASON_STINGER)


static func _reduced_motion() -> bool:
	var settings: Node = (Engine.get_main_loop() as SceneTree).root.get_node_or_null("Settings") \
			if Engine.get_main_loop() is SceneTree else null
	return settings != null and bool(settings.get("reduce_motion"))


# ---------- intents ----------

func _on_audio_requested(event: StringName) -> void:
	play(event)


func _on_ui_requested(_screen_id: StringName, _args: Dictionary) -> void:
	play(&"ui_open")


func _on_ui_closed(_screen_id: StringName) -> void:
	play(&"ui_close")


func _on_level_up_shown(_to_level: int) -> void:
	play(&"level_up")


## Every button of the game taps (F114 tier-1 buttons, F137-AC-18) — wired once here, never per scene; a disabled
## button emits nothing. Tabs click; the window "Đóng" button leaves its sound to `ui_close`.
func _on_node_added(node: Node) -> void:
	if node is BaseButton and not node.is_connected("pressed", _on_button_pressed):
		node.connect("pressed", _on_button_pressed.bind(node))


func _on_button_pressed(button: BaseButton) -> void:
	if button == null or not is_instance_valid(button) or button.disabled:
		return
	if String(button.name) == "Close":
		return
	var variation: String = String(button.theme_type_variation)
	play(&"ui_tab" if variation.contains("Tab") else &"ui_tap")
