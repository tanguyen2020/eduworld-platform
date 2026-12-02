class_name TenantWording
extends RefCounted
## F141 US4 (MULTITENANCY §8.3, FR-ORG-019, F141-AC-18 … F141-AC-20): the tenant `common` is never shown as a "Trường".
## - `is_common(player)`: the bootstrap says the session is the tenant `common` (`is_common_tenant`) or its school is the
##   virtual one (`school.is_virtual`, ADR-0063) — the backend keeps both as they are (F141-AC-21).
## - `school_name(player, locale)`: the only way a screen after login may show the school name; "" for the tenant
##   `common` / a virtual school, so "EduWorld chung" never shows (F141-AC-19, AGENTS R16).
## - `apply(common)`: for a common-tenant session every key of COMMON_VARIANTS reads its neutral variant (`<key>.common`,
##   the chat tab `ui.chat.hub.tab.community`) on every screen — scripts, scene labels and composed keys alike — through a
##   session copy of each loaded catalog that replaces it; another tenant or the end of the session puts the catalog
##   back. Strings shown before login (PRE_LOGIN_KEYS: S01, tenant choice, the refusals S01 shows) keep their wording: the
##   tenant is not known yet. tests/unit/locale/test_common_tenant_wording.gd scans `locale/*.po` so a new key saying
##   "trường" / "school" without a variant or a pre-login entry fails (F141-AC-20).
## Display only: no rule, no network (AGENTS R1).

## Base key → neutral key read by a student of the tenant `common` after login (keys literal: extract_pot finds them).
const COMMON_VARIANTS: Dictionary = {
	"ui.activity_player.results_later": "ui.activity_player.results_later.common",
	"ui.arena.mode.tournament.hint": "ui.arena.mode.tournament.hint.common",
	"ui.challenge.locked.school_disabled": "ui.challenge.locked.school_disabled.common",
	"ui.chat.feedback.kind_not_allowed": "ui.chat.feedback.kind_not_allowed.common",
	"ui.chat.hub.tab.world": "ui.chat.hub.tab.community",
	"ui.club.created_pending": "ui.club.created_pending.common",
	"ui.club.form.approval_note": "ui.club.form.approval_note.common",
	"ui.club.manage.not_approved": "ui.club.manage.not_approved.common",
	"ui.club.not_enabled": "ui.club.not_enabled.common",
	"ui.club.pending_approval": "ui.club.pending_approval.common",
	"ui.club.status.pending_approval": "ui.club.status.pending_approval.common",
	"ui.club.type.school_club": "ui.club.type.school_club.common",
	"ui.error.CLUB_NOT_APPROVED": "ui.error.CLUB_NOT_APPROVED.common",
	"ui.error.EXAM_RESULTS_NOT_RELEASED": "ui.error.EXAM_RESULTS_NOT_RELEASED.common",
	"ui.error.SOCIAL_SCOPE_VIOLATION": "ui.error.SOCIAL_SCOPE_VIOLATION.common",
	"ui.events.community_goal.school": "ui.events.community_goal.school.common",
	"ui.exam.results_pending": "ui.exam.results_pending.common",
	"ui.exam.rules_release_manual": "ui.exam.rules_release_manual.common",
	"ui.hub.assignments": "ui.hub.assignments.common",
	"ui.hub.assignments_count": "ui.hub.assignments_count.common",
	"ui.hub.board.school_assignments": "ui.hub.board.school_assignments.common",
	"ui.inventory.reason.adjustment": "ui.inventory.reason.adjustment.common",
	"ui.journey.not_a_grade": "ui.journey.not_a_grade.common",
	"ui.next_step.assignments": "ui.next_step.assignments.common",
	"ui.notification.assignment.new": "ui.notification.assignment.new.common",
	"ui.notification.assignments_new_count": "ui.notification.assignments_new_count.common",
	"ui.notification.assignments_pending": "ui.notification.assignments_pending.common",
	"ui.notification.club.approved": "ui.notification.club.approved.common",
	"ui.notification.inbox.empty": "ui.notification.inbox.empty.common",
	"ui.onboarding.step_assignments": "ui.onboarding.step_assignments.common",
	"ui.quest.empty": "ui.quest.empty.common",
	"ui.quest.empty_explore": "ui.quest.empty_explore.common",
	"ui.quest.tab.assigned": "ui.quest.tab.assigned.common",
}
## Strings with "trường" / "school" shown only before login or after the session ended (S01 and its refusals, the
## tenant choice): the tenant is not known there, so they keep their wording (spec Ngoài phạm vi).
const PRE_LOGIN_KEYS: PackedStringArray = [
	"ui.error.ACCOUNT_LOCKED", "ui.error.ACCOUNT_NOT_PROVISIONED", "ui.error.GAME_ACCESS_STUDENT_ONLY",
	"ui.error.LOGIN_TICKET_INVALID", "ui.error.NO_ACTIVE_ENROLLMENT", "ui.error.TENANT_ACCESS_DISABLED",
	"ui.error.TENANT_NOT_SELECTED", "ui.login.forgot_password_dialog", "ui.login.mascot_greeting",
	"ui.login.not_provisioned", "ui.login.replaced.body", "ui.login.staff_account", "ui.login.tenant_choice.title",
	"ui.login.ticket_expired",
]

## Catalogs swapped while a common-tenant session is on: [loaded catalog, session copy with the neutral wording].
static var _swaps: Array = []


## The bootstrap `player` is the tenant `common` or a virtual school.
static func is_common(player: Dictionary) -> bool:
	if player.get("is_common_tenant") is bool and bool(player["is_common_tenant"]):
		return true
	var school: Variant = player.get("school")
	return school is Dictionary and (school as Dictionary).get("is_virtual") is bool \
			and bool((school as Dictionary)["is_virtual"])


## The school name a screen may show after login: "" for the tenant `common` or a virtual school (F141-AC-19).
static func school_name(player: Dictionary, locale: String = "") -> String:
	if is_common(player) or not player.get("school") is Dictionary:
		return ""
	var name: Variant = (player["school"] as Dictionary).get("name")
	if name is Dictionary:
		return L10n.pick(name as Dictionary, locale)
	return String(name) if name is String else ""


static func applied() -> bool:
	return not _swaps.is_empty()


## Turns the neutral wording of the tenant `common` on (`common` true) or off for the session; no-op when unchanged.
## Each loaded catalog is replaced by a copy whose base keys read their variants (one catalog per locale, so the answer
## does not depend on the order TranslationServer walks catalogs — an exact locale stops at the first match, a regional
## one such as `vi_VN` keeps the last); the end of the session puts the loaded catalogs back.
static func apply(common: bool) -> void:
	if common == applied():
		return
	if not common:
		for swap: Array in _swaps:
			TranslationServer.remove_translation(swap[1] as Translation)
			TranslationServer.add_translation(swap[0] as Translation)
		_swaps.clear()
	else:
		for locale: String in TranslationServer.get_loaded_locales():
			var base: Translation = TranslationServer.get_translation_object(locale)
			if base == null:
				continue
			var copy: Translation = Translation.new()
			copy.locale = base.locale
			for key: String in base.get_message_list():
				copy.add_message(StringName(key), base.get_message(StringName(key)))
			for key: String in COMMON_VARIANTS.keys():
				var text: StringName = base.get_message(StringName(COMMON_VARIANTS[key]))
				if not String(text).is_empty():
					copy.add_message(StringName(key), text)
			TranslationServer.remove_translation(base)
			TranslationServer.add_translation(copy)
			_swaps.append([base, copy])
	var tree: SceneTree = Engine.get_main_loop() as SceneTree
	if tree != null and tree.root != null:
		tree.root.propagate_notification(Node.NOTIFICATION_TRANSLATION_CHANGED)
