class_name AudioContextResolver
extends RefCounted
## F137 `AudioContextResolver` (F137-AC-02, F137-AC-03, F137-AC-08; STUDENT_GAME_UX §8a): pure rules from where the
## student is to what plays — the zone music/ambience ids (a zone without its own track plays `hub`, never silence),
## the per-screen table S01–S18 of STUDENT_GAME_UX §8a as data, and when music + ambience must be off (an exam, a timed
## question or challenge). No Node.

const MUSIC_HUB: String = "hub"
const MUSIC_MENU: String = "menu"
const MUSIC_LEARNING: String = "learning"
const MUSIC_BOSS: String = "boss"
const MUSIC_ARENA: String = "arena"
## Table value: keep what plays (zone music / ambience).
const KEEP: String = "keep"
## Table value: nothing (ambience off; music off while video/listening plays).
const OFF: String = "off"

## STUDENT_GAME_UX §8a "Bảng âm thanh theo màn": screen → {music, ambience}. `keep` = the zone sound goes on; an id =
## that context; `off` = silent. Checked against the owner table by tests/scene/audio/test_screen_sound_table.gd.
const SCREEN_TABLE: Dictionary = {
	"S01": {"music": MUSIC_MENU, "ambience": OFF},
	"S02": {"music": MUSIC_MENU, "ambience": OFF},
	"S03": {"music": MUSIC_HUB, "ambience": KEEP},
	"S04": {"music": KEEP, "ambience": KEEP},
	"S05": {"music": KEEP, "ambience": KEEP},
	"S06": {"music": MUSIC_BOSS, "ambience": OFF},
	"S07": {"music": KEEP, "ambience": OFF},
	"S08": {"music": KEEP, "ambience": KEEP},
	"S09": {"music": KEEP, "ambience": KEEP},
	"S10": {"music": KEEP, "ambience": KEEP},
	"S11": {"music": KEEP, "ambience": KEEP},
	"S12": {"music": KEEP, "ambience": KEEP},
	"S13": {"music": MUSIC_ARENA, "ambience": KEEP},
	"S14": {"music": KEEP, "ambience": KEEP},
	"S15": {"music": KEEP, "ambience": KEEP},
	"S16": {"music": MUSIC_LEARNING, "ambience": OFF},
	"S17": {"music": OFF, "ambience": OFF},
	"S18": {"music": MUSIC_LEARNING, "ambience": OFF},
	"exam": {"music": OFF, "ambience": OFF},
}
## `AppState.blocking_activity` → the music it plays over the zone (`exam` silences, see `silences`).
const BLOCKING_MUSIC: Dictionary = {"boss": MUSIC_BOSS, "battle": MUSIC_ARENA}
## Blocking activities that silence music + ambience and every learning/notification sound (F137-AC-08).
const SILENT_ACTIVITIES: PackedStringArray = ["exam"]


## Music id of a zone: its `music_id` when the catalog has it, else `hub` (F137-AC-02: no silent zone).
static func zone_music(music_id: String, catalog: AudioCatalog) -> String:
	if not music_id.is_empty() and catalog != null and catalog.kind_of(music_id) == "music":
		return music_id
	return MUSIC_HUB


## Ambience id of a zone: its `ambience_id` when the catalog has it, else none.
static func zone_ambience(ambience_id: String, catalog: AudioCatalog) -> String:
	if not ambience_id.is_empty() and catalog != null and catalog.kind_of(ambience_id) == "ambience":
		return ambience_id
	return ""


## Music of screen `screen` given the zone music `zone_id` ("" = keep / off as the table says).
static func screen_music(screen: String, zone_id: String) -> String:
	var row: Dictionary = SCREEN_TABLE.get(screen, {}) as Dictionary
	var music: String = String(row.get("music", KEEP))
	if music == KEEP:
		return zone_id
	return "" if music == OFF else music


## Whether ambience plays on screen `screen`.
static func screen_ambience(screen: String) -> bool:
	return String((SCREEN_TABLE.get(screen, {}) as Dictionary).get("ambience", KEEP)) == KEEP


## True when `activity` (AppState.blocking_activity) or a timed question/challenge silences music + ambience and the
## learning / notification sounds (F137-AC-08).
static func silences(activity: StringName, timed: bool) -> bool:
	return timed or String(activity) in SILENT_ACTIVITIES


## Music an activity plays over the zone (`boss`, `arena`), else "".
static func blocking_music(activity: StringName) -> String:
	return String(BLOCKING_MUSIC.get(String(activity), ""))
