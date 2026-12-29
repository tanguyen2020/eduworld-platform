-- F108 T034 + F078 T040 (learning side, OQ F054-3 settled 2026-11-20) — where learning content is used by module game
-- (quest, mini-game, challenge) and module competition (competition configs): the projection content.external_usages
-- read by getContentUsages (FR-CNT-008). Applied by `migrate --module=learning` as learning_migrator. Hand-written like
-- the other projections (no ent schema: DATABASE_DESIGN §2.17 minimal columns). Expand only (AGENTS R12).
--   * content.external_usages: the learning content (activity, question set, lesson) one released version of a game or
--     competition config references (content_refs[] of game content.published, competition competition_config.published).
--     Insert-only per referrer version (ON CONFLICT DO NOTHING): a version is immutable once published (ADR-0015).
--   * content.external_usage_heads: the released version of each referrer (publish and rollback move it, unpublish
--     empties it); an older event never overwrites a newer one (source_version = release time in microseconds).
-- Platform data of other modules (G): no tenant_id, no deleted_at (projection, DATABASE_DESIGN §2.17 rule 2). Written only
-- by the consumers learning.external_usages_game and learning.external_usages_competition (learning_platform);
-- learning_app only reads.

CREATE TABLE content.external_usages (
  ref_type        varchar(64) NOT NULL,
  ref_id          uuid        NOT NULL,
  ref_version_id  uuid        NOT NULL,
  content_type    varchar(64) NOT NULL,
  content_id      uuid        NOT NULL,
  content_version integer,
  recorded_at     timestamptz NOT NULL,
  PRIMARY KEY (ref_type, ref_id, ref_version_id, content_type, content_id),
  CONSTRAINT external_usages_ref_type_ck CHECK (ref_type IN ('quest', 'minigame', 'challenge', 'competition')),
  CONSTRAINT external_usages_content_type_ck CHECK (content_type IN ('activity', 'question_set', 'lesson')),
  CONSTRAINT external_usages_content_version_ck CHECK (content_version IS NULL OR content_version >= 1)
);
CREATE INDEX external_usages_content_idx ON content.external_usages (content_type, content_id, ref_type, ref_id, ref_version_id);

CREATE TABLE content.external_usage_heads (
  ref_type       varchar(64)  NOT NULL,
  ref_id         uuid         NOT NULL,
  ref_version_id uuid,
  ref_version    integer,
  title          varchar(255),
  source_version bigint       NOT NULL,
  updated_at     timestamptz  NOT NULL,
  PRIMARY KEY (ref_type, ref_id),
  CONSTRAINT external_usage_heads_ref_type_ck CHECK (ref_type IN ('quest', 'minigame', 'challenge', 'competition')),
  CONSTRAINT external_usage_heads_version_ck CHECK (ref_version IS NULL OR ref_version >= 1)
);

REVOKE INSERT, UPDATE, DELETE, TRUNCATE ON content.external_usages, content.external_usage_heads FROM learning_app;
REVOKE DELETE, TRUNCATE ON content.external_usages, content.external_usage_heads FROM learning_platform;
REVOKE UPDATE ON content.external_usages FROM learning_platform;
GRANT SELECT ON content.external_usages, content.external_usage_heads TO learning_app;
GRANT SELECT, INSERT ON content.external_usages TO learning_platform;
GRANT SELECT, INSERT, UPDATE ON content.external_usage_heads TO learning_platform;
