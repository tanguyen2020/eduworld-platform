-- F024 T042 (ADR-0113) — CMS full-text search under RLS. Applied by migrate --module=learning as learning_migrator.
-- Hand-written (ent cannot express a SECURITY DEFINER function, grants or a function owner). Expand only (AGENTS R12):
-- no table, column, index or policy changes; the RLS policies stay the only authority on what a session reads.
--
-- Why: under RLS the planner may only use a non-LEAKPROOF qual (search_tsv @@ tsquery, ts_match_vq) as an index
-- condition when no security qual of the policy sits below it, so for learning_app the GIN search_tsv index is never
-- used and every search reads the whole version table (T038: 1,3–3,2 s at 100.000 versions per tenant).
--
-- content.search_version_ids returns the ids of the live versions of one version table whose search_tsv matches
-- p_query and whose tenant is the session tenant (infra.current_tenant_id(), the GUC RLS uses — never a parameter) or
-- NULL (platform rows; RLS of the caller decides which are visible). It runs as learning_search_reader (NOLOGIN,
-- BYPASSRLS, created by deploy/postgres/init, SELECT on the id/tenant_id/deleted_at/search_tsv columns of the six
-- version tables only), so the GIN index serves it. The caller (learning_app) only feeds the ids into
-- `<id> = ANY(ARRAY(SELECT …))` of its own query, which keeps RLS, the ent interceptor (tenant + deleted_at IS NULL)
-- and the original search_tsv @@ predicate: the function narrows the candidates, it never widens what is returned.
-- Without a session tenant it returns platform rows only (fail-closed).

GRANT USAGE ON SCHEMA content, infra TO learning_search_reader;
GRANT EXECUTE ON FUNCTION infra.current_tenant_id() TO learning_search_reader;
GRANT SELECT (question_version_id, tenant_id, deleted_at, search_tsv) ON content.question_versions TO learning_search_reader;
GRANT SELECT (question_set_version_id, tenant_id, deleted_at, search_tsv) ON content.question_set_versions TO learning_search_reader;
GRANT SELECT (lesson_version_id, tenant_id, deleted_at, search_tsv) ON content.lesson_versions TO learning_search_reader;
GRANT SELECT (learning_material_version_id, tenant_id, deleted_at, search_tsv) ON content.learning_material_versions TO learning_search_reader;
GRANT SELECT (assessment_blueprint_version_id, tenant_id, deleted_at, search_tsv) ON content.assessment_blueprint_versions TO learning_search_reader;
GRANT SELECT (activity_version_id, tenant_id, deleted_at, search_tsv) ON content.activity_versions TO learning_search_reader;

CREATE FUNCTION content.search_version_ids(p_table text, p_query tsquery) RETURNS SETOF uuid
  LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = pg_catalog, pg_temp AS $$
DECLARE
  id_col text;
BEGIN
  -- Closed list: the table name only selects one of these constant identifiers.
  id_col := CASE p_table
    WHEN 'question_versions' THEN 'question_version_id'
    WHEN 'question_set_versions' THEN 'question_set_version_id'
    WHEN 'lesson_versions' THEN 'lesson_version_id'
    WHEN 'learning_material_versions' THEN 'learning_material_version_id'
    WHEN 'assessment_blueprint_versions' THEN 'assessment_blueprint_version_id'
    WHEN 'activity_versions' THEN 'activity_version_id'
  END;
  IF id_col IS NULL THEN
    RAISE EXCEPTION 'not a searchable content version table: %', p_table;
  END IF;
  RETURN QUERY EXECUTE format(
    'SELECT v.%I FROM content.%I v WHERE v.search_tsv @@ $1 AND v.deleted_at IS NULL
       AND (v.tenant_id = infra.current_tenant_id() OR v.tenant_id IS NULL)', id_col, p_table)
    USING p_query;
END $$;
-- Changing the owner needs CREATE on the schema at that moment only: granted and revoked around the ALTER.
GRANT CREATE ON SCHEMA content TO learning_search_reader;
ALTER FUNCTION content.search_version_ids(text, tsquery) OWNER TO learning_search_reader;
REVOKE CREATE ON SCHEMA content FROM learning_search_reader;
REVOKE ALL ON FUNCTION content.search_version_ids(text, tsquery) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION content.search_version_ids(text, tsquery) TO learning_app;
