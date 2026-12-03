//go:build integration && perf

package perf

import (
	"context"
	"crypto/md5"
	"database/sql"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/analytics"
	writerepo "github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/infrastructure/persistence/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/entx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/testkit"
)

// SYNTHETIC PERF-ONLY DATASET (R17): every row written here is generated for the load test of F043 T029 (TC-DASH-010,
// TC-PERF-025) on a throwaway PostgreSQL. It is never a seed, never loaded into a shared stack and never used by a binary.
// Every identifier is md5("perf043/<kind>/<n>") so that two runs build the same data (deterministic), and every random
// choice is hashint8 of the row coordinates (no random()).
//
// Shape (DASHBOARD_DATA §15 "Sinh dữ liệu tổng hợp 2 năm"): 5 tenants × 20 schools × 9 grades, 50,000 students (school sizes
// 300–700, mean 500), 5 subjects, 730 days ending at the fixed clock of the test. What the dashboard reads is generated:
//   - sources: ref.tenants/schools/students, a tenant curriculum (topics, objectives), learning.progress_daily and its day
//     bitmaps learning.progress_days (backfill block of its migration), learning.objective_masteries,
//     lms.assignments/assignment_target_students/assignment_submissions of the last weeks,
//     learning.rm_student_recommendations;
//   - derived tables through the production code: rollup_school_*/rollup_tenant_* by write.RollupRepo.Recompute (the
//     statements of the job dashboard-day-close) for every day, ISO week and month, then command.Dashboards.Refresh (the
//     job read-model-refresh: rm_school_grade_summary, rm_grade_objective_stats, rm_student_attention, the weekly mastery
//     snapshot) and the snapshots of the 7 previous weeks.
//
// Activity model (generator assumptions, labelled): DATABASE_DESIGN §8 [Confirmed — OQ-03] "60% học sinh hoạt động hằng
// tuần" and DASHBOARD_DATA §11 "2 môn/ngày, có hoạt động cả ngày nghỉ". A student is active on a school day (Monday–Friday
// outside June–August) with probability DayRate and on any other day with DayRate × OffDayFactor; DayRate solves
// 1 − (1 − r)^5 (1 − 0.3 r)^2 = 0.6 (60 % of the students active in a week). An active day has 2 subjects. The grade of a
// row is the grade at event time (ADR-0095): current grade − 1 in school year 2025–26, − 2 before 2025-09-05 (no row when
// that grade is below 1). DenseSchools schools (the first school of tenant 0) are generated at the full density of
// DASHBOARD_DATA §11 (every student, every day, 2 subjects): the worst case of a school/grade query. The full density for
// every student (≈ 73 million progress_daily rows) does not fit the 3 GB budget of a local run; the uniform rate keeps the
// per-school volume of a typical school and the dense school keeps the worst case.
type params struct {
	Tenants, SchoolsPerTenant, Students int
	Subjects, Grades, Days              int
	DayRate, OffDayFactor               float64
	SubjectsPerDay                      int
	DenseSchools                        int
	AssignmentWeeks                     int // weeks of assignments before the current one (plus the current and the next)
	TopicsPerSubjectGrade               int
	ObjectivesPerTopic                  int
	MasteriesPerSubject                 int // objectives with a mastery row per student and subject
	Now                                 time.Time
}

func defaultParams(now time.Time) params {
	return params{Tenants: 5, SchoolsPerTenant: 20, Students: 50000, Subjects: 5, Grades: 9, Days: 730,
		DayRate: 0.155, OffDayFactor: 0.3, SubjectsPerDay: 2, DenseSchools: 1, AssignmentWeeks: 6,
		TopicsPerSubjectGrade: 3, ObjectivesPerTopic: 5, MasteriesPerSubject: 2, Now: now}
}

// pid is the deterministic id of the n-th entity of a kind: md5("perf043/<kind>/<n>") read as a UUID, the same value as
// md5('perf043/<kind>/' || n)::uuid in SQL.
func pid(kind string, n int) uuid.UUID {
	return uuid.UUID(md5.Sum([]byte(fmt.Sprintf("perf043/%s/%d", kind, n))))
}

type school struct {
	Idx, Tenant, Size, FirstN int
	ID, TenantID              uuid.UUID
}

// dataset is what the scenarios need to address the synthetic data.
type dataset struct {
	P        params
	Tenants  []uuid.UUID
	Schools  []school
	Subjects []uuid.UUID
	Today    time.Time
	Rows     map[string]int64
}

// schoolSizes spreads Students over the schools: 300 + (137·i mod 401) then adjusted by ±1 to the exact total, within
// [300, 700].
func schoolSizes(p params) []int {
	n := p.Tenants * p.SchoolsPerTenant
	sizes := make([]int, n)
	sum := 0
	for i := range sizes {
		sizes[i] = 300 + (137*i)%401
		sum += sizes[i]
	}
	// scale to the total, then fix the rounding
	scale := float64(p.Students) / float64(sum)
	sum = 0
	for i := range sizes {
		sizes[i] = int(math.Round(float64(sizes[i]) * scale))
		sum += sizes[i]
	}
	for i := 0; sum != p.Students; i = (i + 1) % n {
		if sum < p.Students {
			sizes[i]++
			sum++
		} else if sizes[i] > 9 {
			sizes[i]--
			sum--
		}
	}
	return sizes
}

func newDataset(p params) *dataset {
	d := &dataset{P: p, Today: analytics.DateOf(p.Now.In(analytics.Zone)), Rows: map[string]int64{}}
	for t := 0; t < p.Tenants; t++ {
		d.Tenants = append(d.Tenants, pid("tenant", t))
	}
	for s := 0; s < p.Subjects; s++ {
		d.Subjects = append(d.Subjects, pid("subject", s))
	}
	first := 0
	for i, size := range schoolSizes(p) {
		t := i / p.SchoolsPerTenant
		d.Schools = append(d.Schools, school{Idx: i, Tenant: t, Size: size, FirstN: first, ID: pid("school", i), TenantID: pid("tenant", t)})
		first += size
	}
	return d
}

// studentOf returns the student n of a school (local index li) and its current grade.
func (d *dataset) studentOf(s school, li int) (uuid.UUID, int) {
	return pid("student", s.FirstN+li), li%d.P.Grades + 1
}

func (d *dataset) firstDay() time.Time { return d.Today.AddDate(0, 0, -(d.P.Days - 1)) }

// generate writes the synthetic sources as the PostgreSQL superuser (RLS does not apply to it; the dashboard reads go
// through learning_dashboard with RLS), on one connection (temporary tables).
func (d *dataset) generate(ctx context.Context, t *testing.T, su *sql.DB) {
	t.Helper()
	c, err := su.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	exec := func(what, q string, args ...any) int64 {
		t.Helper()
		start := time.Now()
		r, err := c.ExecContext(ctx, q, args...)
		if err != nil {
			t.Fatalf("generate %s: %v", what, err)
		}
		n, _ := r.RowsAffected()
		t.Logf("generate %-28s %10d rows %8.1fs", what, n, time.Since(start).Seconds())
		return n
	}
	exec("session", `SET synchronous_commit = off`)
	exec("session jit", `SET jit = off`)
	// one transaction: a failed generation leaves nothing behind (a reused cluster is generated again on the next run)
	exec("begin", `BEGIN`)
	defer func() { _, _ = c.ExecContext(context.Background(), `ROLLBACK`) }()
	first, today := d.firstDay(), d.Today
	// Partitions of [first month, today + 3 months) (DASHBOARD_DATA §6), 24 months per call at most.
	for m := time.Date(first.Year(), first.Month(), 1, 0, 0, 0, 0, time.UTC); !m.After(today.AddDate(0, 3, 0)); m = m.AddDate(2, 0, 0) {
		exec("partitions "+m.Format("2006-01"), `SELECT learning.ensure_monthly_partitions($1::date, 24), learning.ensure_rollup_partitions($1::date, 24)`,
			day(m))
	}

	idx, ten, size, firstN := []int32{}, []int32{}, []int32{}, []int32{}
	for _, s := range d.Schools {
		idx, ten, size, firstN = append(idx, int32(s.Idx)), append(ten, int32(s.Tenant)), append(size, int32(s.Size)), append(firstN, int32(s.FirstN))
	}
	exec("temp schools", `CREATE TEMP TABLE perf_school AS
		SELECT s.idx, s.tenant_idx, s.size, s.first_n, md5('perf043/school/' || s.idx)::uuid AS school_id,
			md5('perf043/tenant/' || s.tenant_idx)::uuid AS tenant_id
		FROM unnest($1::int[], $2::int[], $3::int[], $4::int[]) AS s(idx, tenant_idx, size, first_n)`, idx, ten, size, firstN)
	exec("temp students", `CREATE TEMP TABLE perf_student AS
		SELECT n, sc.tenant_idx, sc.tenant_id, sc.school_id, md5('perf043/student/' || n)::uuid AS student_id,
			((n - sc.first_n) % $1 + 1)::int AS grade, sc.idx < $2 AS dense
		FROM perf_school sc CROSS JOIN LATERAL generate_series(sc.first_n, sc.first_n + sc.size - 1) AS n`, d.P.Grades, d.P.DenseSchools)
	exec("temp subjects", `CREATE TEMP TABLE perf_subject AS
		SELECT i AS idx, md5('perf043/subject/' || i)::uuid AS subject_id FROM generate_series(0, $1 - 1) AS i`, d.P.Subjects)

	// ---- reference projections (identity → learning) ----
	exec("ref.tenants", `INSERT INTO ref.tenants (tenant_id, code, tenant_type, status, source_version)
		SELECT DISTINCT tenant_id, 'perf043-t' || tenant_idx, 'unit', 'active', 1 FROM perf_school`)
	exec("ref.schools", `INSERT INTO ref.schools (school_id, tenant_id, name, status, source_version)
		SELECT school_id, tenant_id, 'PERF043 synthetic school ' || idx, 'active', 1 FROM perf_school`)
	exec("ref.students", `INSERT INTO ref.students (student_id, tenant_id, school_id, grade_level, source_version)
		SELECT student_id, tenant_id, school_id, grade, 1 FROM perf_student`)

	// ---- curriculum of each tenant: subjects (platform), one published version, topics × objectives per subject × grade ----
	exec("curriculum.subjects", `INSERT INTO curriculum.subjects (subject_id, created_at, updated_at, code, name, grade_levels)
		SELECT subject_id, now(), now(), 'perf043_s' || idx, jsonb_build_object('vi', 'PERF043 môn ' || idx), '[1,2,3,4,5,6,7,8,9]'
		FROM perf_subject`)
	exec("curriculum.curricula", `INSERT INTO curriculum.curricula (curriculum_id, tenant_id, created_at, updated_at, owner_scope, code, name)
		SELECT DISTINCT md5('perf043/curriculum/' || tenant_idx)::uuid, tenant_id, now(), now(), 'tenant', 'PERF043_T' || tenant_idx,
			jsonb_build_object('vi', 'PERF043 curriculum')
		FROM perf_school`)
	exec("curriculum.versions", `INSERT INTO curriculum.curriculum_versions (curriculum_version_id, tenant_id, created_at, updated_at,
			owner_scope, curriculum_id, version_no, version_label, status, author_id)
		SELECT DISTINCT md5('perf043/cv/' || tenant_idx)::uuid, tenant_id, now(), now(), 'tenant', md5('perf043/curriculum/' || tenant_idx)::uuid,
			1, '1.0', 'draft', md5('perf043/author')::uuid
		FROM perf_school`)
	exec("temp topics", `CREATE TEMP TABLE perf_topic AS
		SELECT t.tenant_idx, t.tenant_id, s.idx AS subject_idx, s.subject_id, g AS grade, k,
			md5('perf043/topic/' || t.tenant_idx || '/' || s.idx || '/' || g || '/' || k)::uuid AS topic_id
		FROM (SELECT DISTINCT tenant_idx, tenant_id FROM perf_school) t CROSS JOIN perf_subject s
		CROSS JOIN generate_series(1, $1) AS g CROSS JOIN generate_series(0, $2 - 1) AS k`, d.P.Grades, d.P.TopicsPerSubjectGrade)
	exec("curriculum.topics", `INSERT INTO curriculum.topics (topic_id, tenant_id, created_at, updated_at, owner_scope, curriculum_id,
			curriculum_version_id, subject_id, grade_level, code, name, sort_order)
		SELECT topic_id, tenant_id, now(), now(), 'tenant', md5('perf043/curriculum/' || tenant_idx)::uuid, md5('perf043/cv/' || tenant_idx)::uuid,
			subject_id, grade, 'PF' || subject_idx || 'G' || grade || 'T' || k, 'PERF043 chủ đề ' || subject_idx || '.' || grade || '.' || k, k + 1
		FROM perf_topic`)
	// objective index within a subject × grade: oi = k × ObjectivesPerTopic + j
	exec("temp objectives", `CREATE TEMP TABLE perf_lo AS
		SELECT tp.*, j, tp.k * $1 + j AS oi,
			md5('perf043/lo/' || tp.tenant_idx || '/' || tp.subject_idx || '/' || tp.grade || '/' || tp.k || '/' || j)::uuid AS objective_id,
			'PF' || chr(65 + tp.subject_idx) || '.G' || tp.grade || '.T' || chr(65 + tp.k) || '.O' || j AS code
		FROM perf_topic tp CROSS JOIN generate_series(0, $1 - 1) AS j`, d.P.ObjectivesPerTopic)
	exec("curriculum.objectives", `INSERT INTO curriculum.learning_objectives (objective_id, tenant_id, created_at, updated_at, owner_scope,
			curriculum_id, curriculum_version_id, topic_id, code, stable_key, description, competency_ids, prerequisite_ids, sort_order)
		SELECT objective_id, tenant_id, now(), now(), 'tenant', md5('perf043/curriculum/' || tenant_idx)::uuid, md5('perf043/cv/' || tenant_idx)::uuid,
			topic_id, code, code, 'PERF043 synthetic objective', '[]', '[]', j + 1
		FROM perf_lo`)
	// children are written while the version is draft (curriculum.forbid_child_change_when_published), then it is published
	exec("curriculum.publish", `UPDATE curriculum.curriculum_versions SET status = 'published', updated_at = now()
		WHERE curriculum_version_id IN (SELECT DISTINCT md5('perf043/cv/' || tenant_idx)::uuid FROM perf_school)`)

	// ---- learning.progress_daily: one statement per month (one partition at a time) ----
	exec("temp days", `CREATE TEMP TABLE perf_day AS
		SELECT dd::date AS day, (dd::date - $1::date) AS di,
			(extract(isodow FROM dd) < 6 AND extract(month FROM dd) NOT IN (6, 7, 8)) AS school_day
		FROM generate_series($1::date, $2::date, interval '1 day') AS dd`, day(first), day(today))
	school := int64(math.Round(d.P.DayRate * 10000))
	off := int64(math.Round(d.P.DayRate * d.P.OffDayFactor * 10000))
	var total int64
	for m := time.Date(first.Year(), first.Month(), 1, 0, 0, 0, 0, time.UTC); !m.After(today); m = m.AddDate(0, 1, 0) {
		// h: hash of (student, day); subject pair from its bits; grade at event time (ADR-0095); counters from other bits.
		total += exec("progress_daily "+m.Format("2006-01"), `INSERT INTO learning.progress_daily (tenant_id, student_id, subject_id,
				bucket_date, metric_version, school_id, grade_level, activities_completed, items_answered, items_correct, items_rapid_guess,
				items_with_hint, active_seconds, lessons_completed, is_final, computed_at, items_correct_rapid_guess)
			SELECT st.tenant_id, st.student_id, sub.subject_id, pd.day, 1, st.school_id, gg.g, c.acts, c.ans,
				LEAST(c.ans * (50 + (x.h >> 13) % 45) / 100 + c.crg, c.ans), c.rg, (x.h >> 17) % 3, c.acts * (240 + (x.h >> 19) % 360),
				CASE WHEN (x.h >> 23) % 4 = 0 THEN 1 ELSE 0 END, pd.day < $5::date,
				CASE WHEN pd.day < $5::date THEN ((pd.day + 1) + time '03:00') AT TIME ZONE 'Asia/Ho_Chi_Minh' ELSE $6::timestamptz END, c.crg
			FROM perf_day pd
			CROSS JOIN perf_student st
			CROSS JOIN LATERAL (SELECT hashint8((st.n::bigint << 12) + pd.di) & 2147483647 AS h) x
			CROSS JOIN LATERAL (SELECT st.grade - CASE WHEN pd.day < date '2025-09-05' THEN 2 WHEN pd.day < date '2026-09-05' THEN 1
				ELSE 0 END AS g) gg
			CROSS JOIN LATERAL (SELECT 1 + (x.h >> 3) % 3 AS acts) a
			CROSS JOIN LATERAL (SELECT a.acts, a.acts * (4 + (x.h >> 5) % 4) AS ans,
				CASE WHEN (x.h >> 9) % 10 = 0 THEN 1 + (x.h >> 11) % 2 ELSE 0 END AS rg,
				CASE WHEN (x.h >> 9) % 20 = 0 THEN 1 ELSE 0 END AS crg) c
			CROSS JOIN LATERAL generate_series(0, $4 - 1) AS k
			JOIN perf_subject sub ON sub.idx = ((x.h >> 8) % $3 + k * (1 + (x.h >> 12) % ($3 - 1))) % $3
			WHERE pd.day >= $1::date AND pd.day < $2::date AND gg.g >= 1
				AND (st.dense OR (x.h % 10000) < CASE WHEN pd.school_day THEN $7::bigint ELSE $8::bigint END)`,
			day(m), day(m.AddDate(0, 1, 0)), d.P.Subjects, d.P.SubjectsPerDay, day(today), d.P.Now.UTC(), school, off)
	}
	d.Rows["progress_daily"] = total
	// ---- learning.progress_days: the day bitmaps of progress_daily, written by MasteryRepo.AddDaily in production; here the
	// backfill block of migration 20270203000043_f043_progress_days itself (one source of the statement) ----
	mig, err := os.ReadFile(filepath.Join(testkit.RepoRoot(t), "src", "backend", "modules", "learning", "migrations",
		"20270203000043_f043_progress_days.sql"))
	if err != nil {
		t.Fatal(err)
	}
	i, j := strings.Index(string(mig), "-- BEGIN f043-progress-days-backfill"), strings.Index(string(mig), "-- END f043-progress-days-backfill")
	if i < 0 || j < i {
		t.Fatal("backfill markers of 20270203000043_f043_progress_days not found")
	}
	exec("progress_days (migration backfill)", string(mig[i:j]))
	if err := c.QueryRowContext(ctx, `SELECT count(*) FROM learning.progress_days`).Scan(&total); err != nil {
		t.Fatal(err)
	}
	d.Rows["progress_days"] = total

	// ---- learning.objective_masteries: MasteriesPerSubject objectives of the current grade per student and subject ----
	d.Rows["objective_masteries"] = exec("objective_masteries", `INSERT INTO learning.objective_masteries (objective_mastery_id, tenant_id,
			school_id, student_id, objective_id, value, level, evidence_count, distinct_days, last_evidence_at, last_evidence_date,
			model_version, created_at, updated_at)
		SELECT md5('perf043/om/' || st.n || '/' || s.idx || '/' || m)::uuid, st.tenant_id, st.school_id, st.student_id, lo.objective_id,
			lv.v, lv.level, e.ev, LEAST(e.ev, 1 + (x.h >> 9) % 5), $1::timestamptz - make_interval(days => ((x.h >> 12) % 60)::int),
			($1::timestamptz - make_interval(days => ((x.h >> 12) % 60)::int))::date, 'perf043', now(), now()
		FROM perf_student st CROSS JOIN perf_subject s CROSS JOIN generate_series(0, $2 - 1) AS m
		CROSS JOIN LATERAL (SELECT hashint8((st.n::bigint << 8) + s.idx * 16 + m) & 2147483647 AS h,
			hashint8((st.n::bigint << 8) + s.idx * 16) & 2147483647 AS h0) x
		CROSS JOIN LATERAL (SELECT 1 + (x.h >> 4) % 10 AS ev) e
		CROSS JOIN LATERAL (SELECT CASE WHEN x.h % 100 < 10 THEN 'not_started' WHEN x.h % 100 < 30 THEN 'beginning'
				WHEN x.h % 100 < 60 THEN 'developing' WHEN x.h % 100 < 85 THEN 'proficient' ELSE 'mastered' END AS level) l0
		CROSS JOIN LATERAL (SELECT l0.level, CASE l0.level WHEN 'not_started' THEN 0.100 WHEN 'beginning' THEN 0.300
				WHEN 'developing' THEN 0.500 WHEN 'proficient' THEN 0.700 ELSE 0.900 END::numeric(4,3) AS v) lv
		JOIN perf_lo lo ON lo.tenant_idx = st.tenant_idx AND lo.subject_idx = s.idx AND lo.grade = st.grade
			AND lo.oi = ((x.h0 >> 3) % $3 + m * (1 + (x.h0 >> 9) % ($3 - 1))) % $3`,
		d.P.Now.UTC(), d.P.MasteriesPerSubject, d.P.TopicsPerSubjectGrade*d.P.ObjectivesPerTopic)

	// ---- lms: one assignment per school × grade × week (AssignmentWeeks before the current week, the current and the next),
	// targeted to every student of the grade, with a submission each ----
	week := analytics.BucketStart(today, analytics.Week)
	exec("temp assignments", `CREATE TEMP TABLE perf_asg AS
		SELECT sc.idx AS school_idx, sc.tenant_id, sc.school_id, g AS grade, w,
			md5('perf043/asg/' || sc.idx || '/' || g || '/' || w)::uuid AS assignment_id,
			md5('perf043/subject/' || ((sc.idx + g + w + 100) % $4))::uuid AS subject_id,
			(($1::date + w * 7 + 4) + time '17:00') AT TIME ZONE 'Asia/Ho_Chi_Minh' AS due_at
		FROM perf_school sc CROSS JOIN generate_series(1, $2) AS g CROSS JOIN generate_series(-($3::int), 1) AS w`,
		day(week), d.P.Grades, d.P.AssignmentWeeks, d.P.Subjects)
	d.Rows["assignments"] = exec("lms.assignments", `INSERT INTO lms.assignments (assignment_id, tenant_id, school_id, subject_id, created_by,
			created_by_role, title, content_type, content_id, pinned_version_id, follow_latest, mode, open_at, due_at, feedback_timing,
			result_release, status, published_at, closed_at, results_released_at)
		SELECT a.assignment_id, a.tenant_id, a.school_id, a.subject_id, md5('perf043/staff/' || a.school_idx)::uuid, 'school_admin',
			'PERF043 bài giao tổng hợp khối ' || a.grade || ' tuần ' || a.w, 'activity', md5('perf043/content/' || a.assignment_id)::uuid,
			md5('perf043/version/' || a.assignment_id)::uuid, false, 'practice', a.due_at - interval '7 days', a.due_at, 'immediate', 'immediate',
			s.status, a.due_at - interval '7 days', CASE WHEN s.status <> 'open' THEN a.due_at END,
			CASE WHEN s.status = 'results_released' THEN a.due_at END
		FROM perf_asg a
		CROSS JOIN LATERAL (SELECT CASE WHEN a.due_at > $1::timestamptz THEN 'open'
			WHEN a.due_at >= $1::timestamptz - interval '7 days' AND a.grade % 2 = 0 THEN 'results_released' ELSE 'closed' END AS status) s`,
		d.P.Now.UTC())
	exec("temp targets", `CREATE TEMP TABLE perf_target AS
		SELECT a.assignment_id, a.tenant_id, a.school_id, a.grade, a.due_at, st.n, st.student_id,
			hashint8((st.n::bigint << 16) + (a.w + 64) * 16 + a.grade) & 2147483647 AS h
		FROM perf_asg a JOIN perf_student st ON st.school_id = a.school_id AND st.grade = a.grade`)
	d.Rows["assignment_target_students"] = exec("lms.assignment_target_students", `INSERT INTO lms.assignment_target_students
			(assignment_target_student_id, tenant_id, school_id, assignment_id, student_id, source, grade_level)
		SELECT md5('perf043/ats/' || assignment_id || '/' || n)::uuid, tenant_id, school_id, assignment_id, student_id, 'publish', grade
		FROM perf_target`)
	d.Rows["assignment_submissions"] = exec("lms.assignment_submissions", `INSERT INTO lms.assignment_submissions (assignment_submission_id,
			tenant_id, school_id, assignment_id, student_id, status, attempts_used, score, max_score, submitted_at, completed_at)
		SELECT md5('perf043/sub/' || t.assignment_id || '/' || t.n)::uuid, t.tenant_id, t.school_id, t.assignment_id, t.student_id, s.status,
			CASE WHEN s.status IN ('submitted', 'late', 'in_progress') THEN 1 ELSE 0 END,
			CASE WHEN s.status IN ('submitted', 'late') THEN (t.h >> 8) % 11 END, CASE WHEN s.status IN ('submitted', 'late') THEN 10 END,
			CASE WHEN s.status = 'submitted' THEN t.due_at - interval '1 day' WHEN s.status = 'late' THEN t.due_at + interval '1 hour' END,
			CASE WHEN s.status IN ('submitted', 'late') THEN t.due_at END
		FROM perf_target t
		CROSS JOIN LATERAL (SELECT CASE WHEN t.due_at > $1::timestamptz THEN
				CASE WHEN t.h % 10 < 5 THEN 'not_started' WHEN t.h % 10 < 7 THEN 'in_progress' ELSE 'submitted' END
			ELSE CASE WHEN t.h % 20 < 13 THEN 'submitted' WHEN t.h % 20 < 15 THEN 'late' WHEN t.h % 20 < 19 THEN 'missed' ELSE 'excused' END
			END AS status) s`, d.P.Now.UTC())

	// ---- learning.rm_student_recommendations: one active recommendation per student, generated in the last 7 days ----
	d.Rows["rm_student_recommendations"] = exec("rm_student_recommendations", `INSERT INTO learning.rm_student_recommendations
			(recommendation_id, tenant_id, school_id, student_id, rule_code, kind, target_type, target_id, subject_id, grade_level, reason,
			reason_code, priority, status, generated_at, expires_at)
		SELECT md5('perf043/rec/' || st.n)::uuid, st.tenant_id, st.school_id, st.student_id, 'R3', 'objective_review', 'activity',
			md5('perf043/rec-target/' || st.n)::uuid, md5('perf043/subject/' || (st.n % $2))::uuid, st.grade, 'weak_objective',
			'weak_objective', 1 + st.n % 9, 'active', $1::timestamptz - make_interval(hours => (st.n % 160)::int),
			$1::timestamptz + interval '7 days'
		FROM perf_student st`, d.P.Now.UTC(), d.P.Subjects)
	exec("commit", `COMMIT`)
}

func day(t time.Time) string { return t.Format(time.DateOnly) }

// rollups builds the derived tables with the production statements: write.RollupRepo.Recompute for every day (final before
// today), ISO week and month of each tenant (what dashboard-day-close and read-model-refresh run), then the job
// read-model-refresh (command.Dashboards.Refresh) and the mastery snapshots of the 7 previous weeks.
func (d *dataset) rollups(ctx context.Context, t *testing.T, uow *entx.UnitOfWork) {
	t.Helper()
	repo := writerepo.RollupRepo{}
	first, today := d.firstDay(), d.Today
	inTenant := func(tenant uuid.UUID, fn func(ctx context.Context) error) {
		t.Helper()
		sc, err := authz.EventScope(tenant)
		if err != nil {
			t.Fatal(err)
		}
		if err := uow.Do(tenancy.WithScope(ctx, sc), fn); err != nil {
			t.Fatalf("rollups of tenant %s: %v", tenant, err)
		}
	}
	for _, tenant := range d.Tenants {
		start := time.Now()
		// daily rows, one transaction per month
		for m := first; !m.After(today); {
			next := time.Date(m.Year(), m.Month()+1, 1, 0, 0, 0, 0, time.UTC)
			inTenant(tenant, func(ctx context.Context) error {
				for x := m; x.Before(next) && !x.After(today); x = x.AddDate(0, 0, 1) {
					if err := repo.Recompute(ctx, write.Period{Suffix: "daily", Bucket: x, From: x, To: x, Final: x.Before(today)}); err != nil {
						return err
					}
				}
				return nil
			})
			m = next
		}
		for _, g := range []analytics.Grain{analytics.Week, analytics.Month} {
			suffix := map[analytics.Grain]string{analytics.Week: "weekly", analytics.Month: "monthly"}[g]
			inTenant(tenant, func(ctx context.Context) error {
				for b := analytics.BucketStart(first, g); !b.After(today); b = analytics.BucketEnd(b, g).AddDate(0, 0, 1) {
					end := analytics.BucketEnd(b, g)
					to := end
					if to.After(today) {
						to = today
					}
					if err := repo.Recompute(ctx, write.Period{Suffix: suffix, Bucket: b, From: b, To: to, Final: end.Before(today)}); err != nil {
						return err
					}
				}
				return nil
			})
		}
		t.Logf("rollups tenant %s: %.1fs", tenant, time.Since(start).Seconds())
	}
	start := time.Now()
	cfg := analytics.DefaultConfig()
	jobs := command.Dashboards{UoW: uow, Jobs: repo, Config: cfg, Clock: func() time.Time { return d.P.Now }}
	if n, err := jobs.Refresh(ctx); err != nil || n != len(d.Tenants) {
		t.Fatalf("read-model-refresh: %d tenants, %v", n, err)
	}
	week := analytics.BucketStart(today, analytics.Week)
	for _, tenant := range d.Tenants {
		inTenant(tenant, func(ctx context.Context) error {
			for i := 1; i < 8; i++ {
				if err := repo.SnapshotMastery(ctx, week.AddDate(0, 0, -7*i)); err != nil {
					return err
				}
			}
			return nil
		})
	}
	t.Logf("read-model-refresh + snapshots: %.1fs", time.Since(start).Seconds())
}
