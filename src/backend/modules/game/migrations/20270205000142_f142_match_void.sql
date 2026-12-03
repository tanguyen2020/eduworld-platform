-- F142 T009 — compensation of a voided match in module game (specs/142-match-void-review: data-model §2; ADR-0109 §8;
-- PROGRESSION_SYSTEM §3.3; DATABASE_DESIGN §2.8c). Applied by `migrate --module=game` as game_migrator. Expand only (R12):
-- one new T table game.match_void_compensations (the mark of idempotency of consumer game.match_void_compensation and the
-- source of facade getMatchVoidCompensation), the XP ledger accepts source_type match_void, and the season / event point
-- ledgers accept the negative compensating entries of match.voided (every other source stays positive). Nothing is
-- dropped or rewritten; the existing rows satisfy every new CHECK.

-- BEGIN entddl
CREATE TABLE game.match_void_compensations (
  compensation_id uuid NOT NULL,
  tenant_id uuid NOT NULL,
  created_at timestamptz NOT NULL,
  created_by uuid,
  updated_at timestamptz NOT NULL,
  updated_by uuid,
  deleted_at timestamptz,
  deleted_by uuid,
  delete_reason varchar(64),
  version bigint NOT NULL DEFAULT 1,
  void_id uuid NOT NULL,
  match_id uuid NOT NULL,
  student_id uuid NOT NULL,
  xp_entries bigint NOT NULL DEFAULT 0,
  season_point_entries bigint NOT NULL DEFAULT 0,
  event_point_entries bigint NOT NULL DEFAULT 0,
  processed_at timestamptz NOT NULL,
  PRIMARY KEY (compensation_id)
);
CREATE INDEX match_void_compensations_tenant_void_idx ON game.match_void_compensations (tenant_id, void_id);
CREATE UNIQUE INDEX match_void_compensations_void_student_uq ON game.match_void_compensations (void_id, student_id) WHERE deleted_at IS NULL;
-- END entddl

ALTER TABLE game.match_void_compensations
  ADD CONSTRAINT match_void_compensations_tenant_fk FOREIGN KEY (tenant_id) REFERENCES ref.tenants (tenant_id),
  ADD CONSTRAINT match_void_compensations_counts_chk CHECK (xp_entries >= 0 AND season_point_entries >= 0 AND event_point_entries >= 0);
ALTER TABLE game.match_void_compensations ENABLE ROW LEVEL SECURITY;
ALTER TABLE game.match_void_compensations FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_read ON game.match_void_compensations FOR SELECT USING (tenant_id = infra.current_tenant_id());
CREATE POLICY tenant_insert ON game.match_void_compensations FOR INSERT WITH CHECK (tenant_id = infra.current_tenant_id());
CREATE POLICY tenant_update ON game.match_void_compensations FOR UPDATE USING (tenant_id = infra.current_tenant_id())
  WITH CHECK (tenant_id = infra.current_tenant_id());
REVOKE DELETE, TRUNCATE ON game.match_void_compensations FROM game_app, game_platform;

-- The XP ledger accepts the compensation of a voided match (reason adjustment, source_id = void_id).
ALTER TABLE gamification.xp_ledger DROP CONSTRAINT xp_ledger_source_type_chk,
  ADD CONSTRAINT xp_ledger_source_type_chk CHECK (source_type IN ('activity','quest','minigame','lesson','objective','world','merge',
    'adjustment','challenge','boss','match_void'));

-- Season / event points: a credit is positive; only the compensation of match.voided is negative (source_event_id = the
-- event id of match.voided, one entry per season / run and student through the existing unique keys).
ALTER TABLE game.season_point_ledger DROP CONSTRAINT season_point_ledger_delta_chk,
  ADD CONSTRAINT season_point_ledger_delta_chk CHECK (delta > 0 OR (delta < 0 AND source_code = 'match.voided'));
ALTER TABLE game.event_point_ledger DROP CONSTRAINT event_point_ledger_delta_chk,
  ADD CONSTRAINT event_point_ledger_delta_chk CHECK (delta > 0 OR (delta < 0 AND source_code = 'match.voided'));

-- ---------- _live view for the readonly role (R27) ----------
CREATE OR REPLACE VIEW game.match_void_compensations_live WITH (security_barrier = true) AS
  SELECT * FROM game.match_void_compensations WHERE deleted_at IS NULL;
GRANT SELECT ON game.match_void_compensations_live TO game_readonly;
