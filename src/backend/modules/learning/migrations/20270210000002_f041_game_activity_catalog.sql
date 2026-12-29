-- F041 T049 (OQ F041-2 settled 2026-11-20; payloads F078 T006/T034 and F045 present) — the school catalog of the quests and
-- mini-games of module game (listGameActivities, F041-AC-30). Applied by `migrate --module=learning` as learning_migrator.
-- Hand-written like the other projections. Expand only (AGENTS R12): one new table, one NOT NULL relaxed.
--   * ref.game_activity_catalog (new, G): the released version and catalog block (title, grades, objectives, subject,
--     estimated minutes, thumbnail) of each quest / mini-game config, from content.published / content.rolled_back
--     (catalog block) and content.unpublished of module game. Platform data: no tenant_id, no deleted_at; written only
--     by the consumer learning.game_activity_catalog (learning_platform); an older event never overwrites a newer one
--     (source_version = release time in microseconds).
--   * ref.game_activities (F041, T): from now on the assignment of an item to a tenant, from tenant_data.assigned /
--     tenant_data.unassigned (owner_module game) — consumer learning.game_activity_assignments in the tenant scope
--     (RLS). status 'published' = assigned, 'unassigned' = assignment removed. The catalog columns of this table
--     (current_version_id, title_i18n, objective_ids, grade_levels, thumbnail_key) are no longer written: the catalog
--     is read from ref.game_activity_catalog (contract step later, R12). current_version_id becomes nullable so an
--     assignment can arrive before the release.

CREATE TABLE ref.game_activity_catalog (
  item_type          varchar(64)   NOT NULL,
  item_id            uuid          NOT NULL,
  current_version_id uuid,
  current_version    integer,
  title_i18n         jsonb         NOT NULL DEFAULT '{}',
  objective_ids      uuid[]        NOT NULL DEFAULT '{}',
  grade_levels       smallint[]    NOT NULL DEFAULT '{}',
  subject_id         uuid,
  estimated_minutes  smallint,
  thumbnail_url      varchar(2048),
  status             varchar(64)   NOT NULL,
  source_version     bigint        NOT NULL,
  updated_at         timestamptz   NOT NULL,
  PRIMARY KEY (item_type, item_id),
  CONSTRAINT game_activity_catalog_type_ck CHECK (item_type IN ('quest', 'minigame_config')),
  CONSTRAINT game_activity_catalog_status_ck CHECK (status IN ('published', 'unpublished')),
  CONSTRAINT game_activity_catalog_title_ck CHECK (octet_length(title_i18n::text) <= 2048),
  CONSTRAINT game_activity_catalog_objectives_ck CHECK (cardinality(objective_ids) <= 50),
  CONSTRAINT game_activity_catalog_grades_ck CHECK (cardinality(grade_levels) <= 9),
  CONSTRAINT game_activity_catalog_minutes_ck CHECK (estimated_minutes IS NULL OR estimated_minutes BETWEEN 1 AND 600),
  CONSTRAINT game_activity_catalog_version_ck CHECK (current_version IS NULL OR current_version >= 1),
  CONSTRAINT game_activity_catalog_published_ck CHECK (status <> 'published' OR current_version_id IS NOT NULL)
);
REVOKE INSERT, UPDATE, DELETE, TRUNCATE ON ref.game_activity_catalog FROM learning_app;
REVOKE DELETE, TRUNCATE ON ref.game_activity_catalog FROM learning_platform;
GRANT SELECT ON ref.game_activity_catalog TO learning_app;
GRANT SELECT, INSERT, UPDATE ON ref.game_activity_catalog TO learning_platform;

ALTER TABLE ref.game_activities ALTER COLUMN current_version_id DROP NOT NULL;
