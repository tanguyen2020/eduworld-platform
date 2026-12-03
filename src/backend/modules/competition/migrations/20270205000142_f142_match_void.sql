-- F142 T008 — match integrity review, void of a match result and recompute of the rating chains in module competition
-- (specs/142-match-void-review: data-model §1; ADR-0109; ANTI_CHEAT §9.1; COMPETITION_SYSTEM §7.5; DATABASE_DESIGN §2.10).
-- Applied by `migrate --module=competition` as competition_migrator. Expand only (R12): five new tables
-- (integrity_reviews, match_voids, rating_recomputes = T; rating_recompute_steps, bracket_node_annotations = TA), one nullable
-- column match_results.completed_event_id (NULL for the results recorded before F142), and wider CHECKs on the Points ledger
-- (source match_void, reason void, a negative compensation) and the contributions (xp_void). Nothing is dropped or
-- rewritten; every existing row satisfies the new CHECKs. rating_changes, match_results rows, bracket_nodes and
-- leaderboard_snapshots are never changed by F142.

-- BEGIN entddl
CREATE TABLE competition.integrity_reviews (
  review_id uuid NOT NULL,
  tenant_id uuid NOT NULL,
  created_at timestamptz NOT NULL,
  created_by uuid,
  updated_at timestamptz NOT NULL,
  updated_by uuid,
  deleted_at timestamptz,
  deleted_by uuid,
  delete_reason varchar(64),
  version bigint NOT NULL DEFAULT 1,
  match_id uuid NOT NULL,
  mode varchar(64) NOT NULL,
  ranked boolean NOT NULL,
  tournament_id uuid,
  subject_id uuid NOT NULL,
  season_id uuid NOT NULL,
  grade_level smallint NOT NULL,
  match_ended_at timestamptz NOT NULL,
  source varchar(16) NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'open',
  signal_count bigint NOT NULL DEFAULT 0,
  score_total numeric(7,2) NOT NULL DEFAULT 0,
  last_signal_at timestamptz,
  void_id uuid,
  opened_by uuid,
  resolution_note varchar(1000),
  resolved_by uuid,
  resolved_at timestamptz,
  PRIMARY KEY (review_id)
);
CREATE INDEX integrity_reviews_match_idx ON competition.integrity_reviews (tenant_id, match_id);
CREATE UNIQUE INDEX integrity_reviews_match_open_uq ON competition.integrity_reviews (match_id) WHERE status IN ('open','void_requested') AND deleted_at IS NULL;
CREATE INDEX integrity_reviews_queue_idx ON competition.integrity_reviews (tenant_id, status, created_at);

CREATE TABLE competition.match_voids (
  void_id uuid NOT NULL,
  tenant_id uuid NOT NULL,
  created_at timestamptz NOT NULL,
  created_by uuid,
  updated_at timestamptz NOT NULL,
  updated_by uuid,
  deleted_at timestamptz,
  deleted_by uuid,
  delete_reason varchar(64),
  version bigint NOT NULL DEFAULT 1,
  match_id uuid NOT NULL,
  review_id uuid,
  mode varchar(64) NOT NULL,
  ranked boolean NOT NULL,
  rated boolean NOT NULL,
  season_id uuid NOT NULL,
  subject_id uuid NOT NULL,
  grade_level smallint NOT NULL,
  tournament_id uuid,
  tournament_node_id uuid,
  match_ended_at timestamptz NOT NULL,
  completed_event_id uuid,
  reason_code varchar(64) NOT NULL,
  reason_note varchar(1000) NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'pending_approval',
  requested_by uuid NOT NULL,
  requested_at timestamptz NOT NULL,
  decided_by uuid,
  decided_at timestamptz,
  decision_note varchar(1000),
  points_entries bigint NOT NULL DEFAULT 0,
  bracket_annotated boolean NOT NULL DEFAULT false,
  PRIMARY KEY (void_id)
);
CREATE UNIQUE INDEX match_voids_match_live_uq ON competition.match_voids (match_id) WHERE status IN ('pending_approval','approved') AND deleted_at IS NULL;
CREATE INDEX match_voids_queue_idx ON competition.match_voids (tenant_id, status, requested_at);

CREATE TABLE competition.rating_recomputes (
  recompute_id uuid NOT NULL,
  tenant_id uuid NOT NULL,
  created_at timestamptz NOT NULL,
  created_by uuid,
  updated_at timestamptz NOT NULL,
  updated_by uuid,
  deleted_at timestamptz,
  deleted_by uuid,
  delete_reason varchar(64),
  version bigint NOT NULL DEFAULT 1,
  school_id uuid NOT NULL,
  void_id uuid NOT NULL,
  student_id uuid NOT NULL,
  subject_id uuid NOT NULL,
  season_id uuid NOT NULL,
  mode varchar(64) NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'pending',
  from_match_id uuid,
  matches_replayed bigint NOT NULL DEFAULT 0,
  before jsonb,
  after jsonb,
  attempts smallint NOT NULL DEFAULT 0,
  next_attempt_at timestamptz,
  last_error varchar(255),
  completed_at timestamptz,
  PRIMARY KEY (recompute_id)
);
CREATE UNIQUE INDEX rating_recomputes_key_uq ON competition.rating_recomputes (void_id, student_id, mode, subject_id, season_id) WHERE deleted_at IS NULL;
CREATE INDEX rating_recomputes_retry_idx ON competition.rating_recomputes (status, next_attempt_at);
CREATE INDEX rating_recomputes_void_idx ON competition.rating_recomputes (tenant_id, void_id);

CREATE TABLE competition.rating_recompute_steps (
  step_id uuid NOT NULL,
  tenant_id uuid NOT NULL,
  created_at timestamptz NOT NULL,
  created_by uuid,
  recompute_id uuid NOT NULL,
  seq bigint NOT NULL,
  student_id uuid NOT NULL,
  match_id uuid NOT NULL,
  rd_idle_steps smallint NOT NULL,
  opponent jsonb NOT NULL,
  outcome numeric(2,1) NOT NULL,
  rule_version_id uuid NOT NULL,
  before jsonb NOT NULL,
  after jsonb NOT NULL,
  PRIMARY KEY (step_id)
);
CREATE UNIQUE INDEX rating_recompute_steps_seq_uq ON competition.rating_recompute_steps (recompute_id, seq);

CREATE TABLE competition.bracket_node_annotations (
  annotation_id uuid NOT NULL,
  tenant_id uuid NOT NULL,
  created_at timestamptz NOT NULL,
  created_by uuid,
  tournament_id uuid NOT NULL,
  node_id uuid NOT NULL,
  kind varchar(32) NOT NULL,
  void_id uuid NOT NULL,
  reason_code varchar(64) NOT NULL,
  PRIMARY KEY (annotation_id)
);
CREATE UNIQUE INDEX bracket_node_annotations_node_void_uq ON competition.bracket_node_annotations (node_id, void_id);
CREATE INDEX bracket_node_annotations_tournament_idx ON competition.bracket_node_annotations (tenant_id, tournament_id);
ALTER TABLE competition.match_results ADD COLUMN completed_event_id uuid;
-- END entddl

-- ---------- competition.integrity_reviews (T) ----------
ALTER TABLE competition.integrity_reviews ADD COLUMN signal_types varchar(64)[] NOT NULL DEFAULT '{}';
ALTER TABLE competition.integrity_reviews
  ALTER COLUMN created_at SET DEFAULT now(), ALTER COLUMN updated_at SET DEFAULT now(),
  ADD CONSTRAINT integrity_reviews_mode_chk CHECK (mode IN ('battle_1v1','team_battle','coop_challenge','timed_quiz','tournament')),
  ADD CONSTRAINT integrity_reviews_grade_chk CHECK (grade_level BETWEEN 1 AND 9),
  ADD CONSTRAINT integrity_reviews_source_chk CHECK (source IN ('signals','manual')),
  ADD CONSTRAINT integrity_reviews_status_chk CHECK (status IN ('open','void_requested','voided','dismissed')),
  ADD CONSTRAINT integrity_reviews_counts_chk CHECK (signal_count >= 0 AND score_total >= 0),
  ADD CONSTRAINT integrity_reviews_types_chk CHECK (cardinality(signal_types) <= 20),
  ADD CONSTRAINT integrity_reviews_opened_chk CHECK ((source = 'manual') = (opened_by IS NOT NULL)),
  ADD CONSTRAINT integrity_reviews_note_chk CHECK (resolution_note IS NULL OR char_length(resolution_note) >= 10),
  ADD CONSTRAINT integrity_reviews_dismissed_chk CHECK (status <> 'dismissed' OR (resolution_note IS NOT NULL AND resolved_by IS NOT NULL)),
  ADD CONSTRAINT integrity_reviews_tenant_fk FOREIGN KEY (tenant_id) REFERENCES ref.tenants (tenant_id);
ALTER TABLE competition.integrity_reviews ENABLE ROW LEVEL SECURITY;
ALTER TABLE competition.integrity_reviews FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_read ON competition.integrity_reviews FOR SELECT USING (tenant_id = infra.current_tenant_id());
CREATE POLICY tenant_insert ON competition.integrity_reviews FOR INSERT WITH CHECK (tenant_id = infra.current_tenant_id());
CREATE POLICY tenant_update ON competition.integrity_reviews FOR UPDATE USING (tenant_id = infra.current_tenant_id())
  WITH CHECK (tenant_id = infra.current_tenant_id());
REVOKE DELETE, TRUNCATE ON competition.integrity_reviews FROM competition_app, competition_platform;

-- ---------- competition.match_voids (T): four-eyes in the database too ----------
ALTER TABLE competition.match_voids
  ALTER COLUMN created_at SET DEFAULT now(), ALTER COLUMN updated_at SET DEFAULT now(),
  ADD CONSTRAINT match_voids_mode_chk CHECK (mode IN ('battle_1v1','team_battle','coop_challenge','timed_quiz','tournament')),
  ADD CONSTRAINT match_voids_grade_chk CHECK (grade_level BETWEEN 1 AND 9),
  ADD CONSTRAINT match_voids_reason_chk CHECK (reason_code IN ('answer_timing','account_sharing','win_trading','tampered_client','other')),
  ADD CONSTRAINT match_voids_reason_note_chk CHECK (char_length(reason_note) >= 10),
  ADD CONSTRAINT match_voids_status_chk CHECK (status IN ('pending_approval','approved','rejected')),
  ADD CONSTRAINT match_voids_four_eyes_chk CHECK (decided_by IS NULL OR decided_by <> requested_by),
  ADD CONSTRAINT match_voids_decided_chk CHECK ((status = 'pending_approval') = (decided_by IS NULL AND decided_at IS NULL)),
  ADD CONSTRAINT match_voids_rejected_chk CHECK (status <> 'rejected' OR char_length(decision_note) >= 10),
  ADD CONSTRAINT match_voids_entries_chk CHECK (points_entries >= 0),
  ADD CONSTRAINT match_voids_tenant_fk FOREIGN KEY (tenant_id) REFERENCES ref.tenants (tenant_id);
ALTER TABLE competition.match_voids ENABLE ROW LEVEL SECURITY;
ALTER TABLE competition.match_voids FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_read ON competition.match_voids FOR SELECT USING (tenant_id = infra.current_tenant_id());
CREATE POLICY tenant_insert ON competition.match_voids FOR INSERT WITH CHECK (tenant_id = infra.current_tenant_id());
CREATE POLICY tenant_update ON competition.match_voids FOR UPDATE USING (tenant_id = infra.current_tenant_id())
  WITH CHECK (tenant_id = infra.current_tenant_id());
REVOKE DELETE, TRUNCATE ON competition.match_voids FROM competition_app, competition_platform;

-- ---------- competition.rating_recomputes (T) ----------
ALTER TABLE competition.rating_recomputes
  ALTER COLUMN created_at SET DEFAULT now(), ALTER COLUMN updated_at SET DEFAULT now(),
  ADD CONSTRAINT rating_recomputes_mode_chk CHECK (mode IN ('battle_1v1','team_battle','timed_quiz')),
  ADD CONSTRAINT rating_recomputes_status_chk CHECK (status IN ('pending','done','not_applicable','failed')),
  ADD CONSTRAINT rating_recomputes_counts_chk CHECK (matches_replayed >= 0 AND attempts >= 0),
  ADD CONSTRAINT rating_recomputes_before_chk CHECK (before IS NULL OR (jsonb_typeof(before) = 'object' AND octet_length(before::text) <= 2048)),
  ADD CONSTRAINT rating_recomputes_after_chk CHECK (after IS NULL OR (jsonb_typeof(after) = 'object' AND octet_length(after::text) <= 2048)),
  ADD CONSTRAINT rating_recomputes_done_chk CHECK ((status IN ('done','not_applicable')) = (completed_at IS NOT NULL)),
  ADD CONSTRAINT rating_recomputes_tenant_fk FOREIGN KEY (tenant_id) REFERENCES ref.tenants (tenant_id);
ALTER TABLE competition.rating_recomputes ENABLE ROW LEVEL SECURITY;
ALTER TABLE competition.rating_recomputes FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_read ON competition.rating_recomputes FOR SELECT USING (tenant_id = infra.current_tenant_id());
CREATE POLICY tenant_insert ON competition.rating_recomputes FOR INSERT WITH CHECK (tenant_id = infra.current_tenant_id());
CREATE POLICY tenant_update ON competition.rating_recomputes FOR UPDATE USING (tenant_id = infra.current_tenant_id())
  WITH CHECK (tenant_id = infra.current_tenant_id());
REVOKE DELETE, TRUNCATE ON competition.rating_recomputes FROM competition_app, competition_platform;

-- ---------- append-only tenant tables (TA): no UPDATE, no DELETE for any application role ----------
ALTER TABLE competition.rating_recompute_steps
  ALTER COLUMN created_at SET DEFAULT now(),
  ADD CONSTRAINT rating_recompute_steps_seq_chk CHECK (seq >= 1 AND rd_idle_steps >= 0),
  ADD CONSTRAINT rating_recompute_steps_outcome_chk CHECK (outcome IN (0, 0.5, 1)),
  ADD CONSTRAINT rating_recompute_steps_opponent_chk CHECK (jsonb_typeof(opponent) = 'object' AND octet_length(opponent::text) <= 1024),
  ADD CONSTRAINT rating_recompute_steps_before_chk CHECK (jsonb_typeof(before) = 'object' AND octet_length(before::text) <= 2048),
  ADD CONSTRAINT rating_recompute_steps_after_chk CHECK (jsonb_typeof(after) = 'object' AND octet_length(after::text) <= 2048),
  ADD CONSTRAINT rating_recompute_steps_recompute_fk FOREIGN KEY (recompute_id) REFERENCES competition.rating_recomputes (recompute_id),
  ADD CONSTRAINT rating_recompute_steps_tenant_fk FOREIGN KEY (tenant_id) REFERENCES ref.tenants (tenant_id);
ALTER TABLE competition.bracket_node_annotations
  ALTER COLUMN created_at SET DEFAULT now(),
  ADD CONSTRAINT bracket_node_annotations_kind_chk CHECK (kind IN ('match_voided')),
  ADD CONSTRAINT bracket_node_annotations_reason_chk CHECK (reason_code IN ('answer_timing','account_sharing','win_trading','tampered_client','other')),
  ADD CONSTRAINT bracket_node_annotations_tenant_fk FOREIGN KEY (tenant_id) REFERENCES ref.tenants (tenant_id);
ALTER TABLE competition.rating_recompute_steps ENABLE ROW LEVEL SECURITY;
ALTER TABLE competition.rating_recompute_steps FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_read ON competition.rating_recompute_steps FOR SELECT USING (tenant_id = infra.current_tenant_id());
CREATE POLICY tenant_insert ON competition.rating_recompute_steps FOR INSERT WITH CHECK (tenant_id = infra.current_tenant_id());
REVOKE UPDATE, DELETE, TRUNCATE ON competition.rating_recompute_steps FROM competition_app, competition_platform;
ALTER TABLE competition.bracket_node_annotations ENABLE ROW LEVEL SECURITY;
ALTER TABLE competition.bracket_node_annotations FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_read ON competition.bracket_node_annotations FOR SELECT USING (tenant_id = infra.current_tenant_id());
CREATE POLICY tenant_insert ON competition.bracket_node_annotations FOR INSERT WITH CHECK (tenant_id = infra.current_tenant_id());
REVOKE UPDATE, DELETE, TRUNCATE ON competition.bracket_node_annotations FROM competition_app, competition_platform;

-- ---------- Points ledger: the compensation of a voided match (source match_void, reason void, ≤ 0) ----------
-- source_id = void_id, day_key = the day (ICT) of the voided match; unique (source_type, source_id, student_id) keeps it
-- idempotent. The compensation never refunds the daily cap (PointDay ignores it).
ALTER TABLE competition.competition_point_ledger DROP CONSTRAINT competition_point_ledger_source_chk,
  ADD CONSTRAINT competition_point_ledger_source_chk CHECK (source_type IN ('match','tournament','match_void'));
ALTER TABLE competition.competition_point_ledger DROP CONSTRAINT competition_point_ledger_reason_chk,
  ADD CONSTRAINT competition_point_ledger_reason_chk CHECK (reason IN ('completed','win','draw','correct','upset','abandon','capped',
    'tournament','void'));
ALTER TABLE competition.competition_point_ledger DROP CONSTRAINT competition_point_ledger_amount_chk,
  ADD CONSTRAINT competition_point_ledger_amount_chk CHECK ((source_type <> 'match_void' AND amount BETWEEN -100 AND 1000)
    OR (source_type = 'match_void' AND reason = 'void' AND amount BETWEEN -1000 AND 0));

-- ---------- Contributions: the compensation of the XP of a voided match (friends_xp_weekly) ----------
ALTER TABLE competition.leaderboard_contributions DROP CONSTRAINT leaderboard_contributions_source_chk,
  ADD CONSTRAINT leaderboard_contributions_source_chk CHECK (source_type IN ('activity_completed','review_activity','active_day',
    'xp_awarded','quest_completed','team_match','xp_void'));
ALTER TABLE competition.leaderboard_contributions DROP CONSTRAINT leaderboard_contributions_amount_chk,
  ADD CONSTRAINT leaderboard_contributions_amount_chk CHECK (amount >= 0 OR (source_type = 'xp_void' AND metric = 'xp'));

-- ---------- _live views: reporting reads none of them (integrity data stays platform-internal); the views exist for
-- the readonly role convention (R27) without a GRANT ----------
CREATE VIEW competition.integrity_reviews_live WITH (security_barrier = true) AS
  SELECT * FROM competition.integrity_reviews WHERE deleted_at IS NULL;
CREATE VIEW competition.match_voids_live WITH (security_barrier = true) AS
  SELECT * FROM competition.match_voids WHERE deleted_at IS NULL;
CREATE VIEW competition.rating_recomputes_live WITH (security_barrier = true) AS
  SELECT * FROM competition.rating_recomputes WHERE deleted_at IS NULL;
