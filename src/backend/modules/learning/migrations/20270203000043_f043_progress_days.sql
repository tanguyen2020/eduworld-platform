-- F043 T029 (F043-AC-22, TC-DASH-010/TC-PERF-025) — distinct active students of the dashboards without a scan of
-- progress_daily (DASHBOARD_DATA §6, DATABASE_DESIGN §2.7). Applied by `migrate --module=learning` as learning_migrator.
-- Expand only (AGENTS R12): one derived table, its backfill from progress_daily, RLS and grants.
--
-- The load test of T029 (src/backend/modules/learning/tests/perf/analytics, 50,000 synthetic students × 730 days) measured
-- the distinct counts of active students on progress_daily (LEARNING_ANALYTICS §7: active_cells of the tenant/platform
-- summary, active_students/active_by_grade of the school dashboard) as the slowest statements of the catalog: their cost
-- grows with the progress rows of the period, so every tenant/platform summary over 1–2 years passed
-- dashboard_statement_timeout (5 s) and a whole-school count over 2 years took up to 2 s.
--
-- progress_days keeps one row per student × subject × school × grade (the grade recorded on the progress row, 0 = none)
-- with the days that have a progress_daily row (metric_version 1) as a bitmap: bit n (counted from the left from 0) is the
-- day first_day + n; last_day is the last day of the bitmap, n_days the number of days set. A grade lasts about a school
-- year, so a row spans at most a few hundred days and the table grows with the students, not with how many days they
-- learn. A student is active in [from, to] when its row has a day in that period: rows lying inside the period need no
-- bit test (n_days > 0), rows overlapping it test the bits of the overlap. Same definition as before (LEARNING_ANALYTICS §7).
--
-- Hand-written like progress_daily (explicit SQL only, no ent entity). Derived, no deleted_at (DATABASE_DESIGN §2.7);
-- written in the statement of every progress_daily upsert (MasteryRepo.AddDaily: day set in the row of the school and
-- grade stored on the progress row; the day of grade 0 is cleared when that grade becomes known). Days are only set,
-- never removed otherwise, like the progress rows they mirror (no DELETE, R21).

CREATE TABLE learning.progress_days (
  tenant_id uuid NOT NULL,
  grade_level smallint NOT NULL DEFAULT 0,
  subject_id uuid NOT NULL,
  school_id uuid NOT NULL,
  student_id uuid NOT NULL,
  metric_version smallint NOT NULL DEFAULT 1,
  first_day date NOT NULL,
  last_day date NOT NULL,
  days bit varying NOT NULL,
  n_days integer GENERATED ALWAYS AS (bit_count(days)) STORED,
  computed_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, grade_level, subject_id, school_id, student_id, metric_version),
  CHECK (grade_level BETWEEN 0 AND 9),
  CHECK (length(days) = last_day - first_day + 1)
);
COMMENT ON TABLE learning.progress_days IS 'F043 T029: days with a progress_daily row per student x subject x school x grade (bit n = first_day + n); source of active_cells, active_students, active_by_grade';
-- The PK leads with the cell of a platform summary (tenant, grade, subject); the cells of a tenant summary and the school
-- dashboards read one school.
CREATE INDEX progress_days_school_idx ON learning.progress_days (tenant_id, school_id, grade_level, subject_id);

-- BEGIN f043-progress-days-backfill
-- progress_daily has FORCE ROW LEVEL SECURITY: a read policy for learning_migrator only, dropped in this migration.
CREATE POLICY f043_backfill_read ON learning.progress_daily FOR SELECT TO learning_migrator USING (true);

-- tenancyguard:ok one-off backfill as learning_migrator over every tenant; derived progress_daily (no deleted_at)
INSERT INTO learning.progress_days (tenant_id, grade_level, subject_id, school_id, student_id, metric_version, first_day, last_day, days)
SELECT x.tenant_id, x.grade_level, x.subject_id, x.school_id, x.student_id, x.metric_version, x.first_day, x.last_day,
       bit_or(set_bit(repeat('0', x.last_day - x.first_day + 1)::varbit, x.bucket_date - x.first_day, 1))
  FROM (SELECT p.tenant_id, COALESCE(p.grade_level, 0) AS grade_level, p.subject_id, p.school_id, p.student_id, p.metric_version,
               p.bucket_date, min(p.bucket_date) OVER w AS first_day, max(p.bucket_date) OVER w AS last_day
          FROM learning.progress_daily p
        WINDOW w AS (PARTITION BY p.tenant_id, COALESCE(p.grade_level, 0), p.subject_id, p.school_id, p.student_id, p.metric_version)) x
 GROUP BY 1, 2, 3, 4, 5, 6, 7, 8;

DROP POLICY f043_backfill_read ON learning.progress_daily;
-- END f043-progress-days-backfill

ALTER TABLE learning.progress_days ENABLE ROW LEVEL SECURITY;
ALTER TABLE learning.progress_days FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_read ON learning.progress_days FOR SELECT USING (tenant_id = infra.current_tenant_id());
CREATE POLICY tenant_insert ON learning.progress_days FOR INSERT WITH CHECK (tenant_id = infra.current_tenant_id());
CREATE POLICY tenant_update ON learning.progress_days FOR UPDATE USING (tenant_id = infra.current_tenant_id())
  WITH CHECK (tenant_id = infra.current_tenant_id());

REVOKE DELETE, TRUNCATE ON learning.progress_days FROM learning_app, learning_platform;
GRANT SELECT, INSERT, UPDATE ON learning.progress_days TO learning_app, learning_platform;
-- learning_dashboard reads the derived tables of DASHBOARD_DATA §2 only (read-only role of the dashboard pool).
GRANT SELECT ON learning.progress_days TO learning_dashboard;
