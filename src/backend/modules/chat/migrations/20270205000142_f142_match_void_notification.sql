-- F142 T038 — notification kind of a voided match (specs/142-match-void-review: data-model §3; ADR-0109 §9; SOCIAL_SYSTEM
-- §8). Applied by `migrate --module=chat` as chat_migrator. Widening only (expand, R12): every existing value stays allowed;
-- consumer chat.notify_match_void creates match_result_adjusted (NotificationKind of specs/schemas/common/enums.schema.json).
ALTER TABLE social.notifications DROP CONSTRAINT notifications_kind_check;
ALTER TABLE social.notifications ADD CONSTRAINT notifications_kind_check CHECK (kind IN ('assignment_new','assignment_due',
  'party_invitation','friend_request','quest_available','reward_granted','tournament_update','moderation_notice','system',
  'assignment_results_released','level_reached','achievement_unlocked','club_invitation','club_join_request','club_approved',
  'match_result_adjusted'));
