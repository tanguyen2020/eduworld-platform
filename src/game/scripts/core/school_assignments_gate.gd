class_name SchoolAssignmentsGate
extends RefCounted
## F141 (SCHOOL_LMS §4.6, FR-LMS-014, CONFIG_DEFAULTS `learning.school_assignments_in_game`): whether the game shows
## "Nhà trường giao" for the tenant of the session. The server decides — `PlayerBootstrap.feature_flags` always carries
## the key (tenant override, else platform default, `false` without a row) — and only an explicit `true` shows it:
## absent (an older server), `false` or not a bool hides every way in (HUD button, school-work toasts and notifications,
## "Việc tiếp theo", the journal tab, the Hub board, Mây's step) and the client never calls `listMyAssignments`.
## Display only: the learning module keeps creating, publishing and scoring school work (AGENTS R1, R5).

const FLAG: String = "learning.school_assignments_in_game"


## `flags`: `AppState.feature_flags` (the bootstrap `feature_flags`).
static func enabled(flags: Variant) -> bool:
	if not flags is Dictionary:
		return false
	var value: Variant = (flags as Dictionary).get(FLAG)
	return value is bool and bool(value)
