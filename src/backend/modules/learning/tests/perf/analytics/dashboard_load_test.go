//go:build integration && perf

// Package perf is the load test of the School Learning Dashboard API on 2 years of data for 50,000 students (F043 T029,
// F043-AC-22, TC-DASH-010, TC-PERF-025 of tests/load/scenarios.yaml) — LOCAL evidence on SYNTHETIC data (dataset_test.go),
// on a throwaway PostgreSQL 17, never staging and never the shared compose stack.
//
// It measures the real query handlers (query.Dashboards: authorization, scope, range/grain rules, statement timeout, the
// dashboard read session as learning_dashboard with RLS — learning_platform for the System Admin cross-tenant summary), with
// no result cache (the "cache lạnh" case of DASHBOARD_DATA §15: every request reads the database) and no concurrency limiter.
//
// Run (excluded from `go test` and `make test-integration`: needs both build tags):
//
//	TESTCONTAINERS_RYUK_DISABLED=true go test -tags 'integration perf' -run TestDashboardLoad2Years -timeout 3h -v \
//	  ./modules/learning/tests/perf/analytics/
//
// Environment (all optional): EW_PERF043_WINDOW (TC-PERF-025 window, default 10m), EW_PERF043_SCALE (multiplies the 1,500
// grade-level opens and 200 long-range sessions of the window, default 1), EW_PERF043_SEQ (sequential samples per operation,
// default 20), EW_PERF043_STUDENTS / EW_PERF043_DAY_RATE (smaller smoke dataset), EW_PERF043_REPORT (file receiving the
// report), EW_PERF043_PG=host:port (reuse a cluster initialised with deploy/postgres/init and the learning migrations; the
// dataset is generated once and kept).
package perf

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"net"
	"os"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // database/sql driver "pgx"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/query"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/analytics"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/infrastructure/persistence/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/entx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/outbox"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/page"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/testkit"

	_ "github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/ent/runtime" // mixin hooks, interceptors
)

// Targets of F043-AC-22 / NFR-PERF-017: dashboard_query_p95_target (CONFIG_DEFAULTS: 2 s, DASHBOARD_DATA §15); no query
// above dashboard_statement_timeout (analytics.DefaultConfig().StatementTimeout, 5 s); the error budget of TC-PERF-025
// (tests/load/scenarios.yaml: http_req_failed rate < 0.005).
//
// The p95 target gates the TC-PERF-025 requests and every school/tenant operation (DASHBOARD_DATA §15: school/tenant
// reports over 1–2 years p95 ≤ 2 s). The platform summary of the System Admin over every tenant and 2 years — not a row of
// §15 and outside the TC-PERF-025 mix — reads every student of the platform; it is gated on no error and no request above
// the statement timeout, its p95 reported.
const (
	p95Target       = 2 * time.Second
	errorBudget     = 0.005
	platformSummary = "platform_summary_2y"
)

// TC-PERF-025 load of tests/load/k6/dashboard_2y.js: 1,500 school staff open the dashboard at grade level (31 days) and
// 200 sessions pick a 1–2 year range within 10 minutes; dashboard_db_pool_per_api_replica connections (CONFIG_DEFAULTS).
const (
	gradeOpens   = 1500
	longSessions = 200
	poolSize     = 10
)

// fixed clock of the dataset: 2026-12-10 12:00 ICT.
var perfNow = time.Date(2026, 12, 10, 12, 0, 0, 0, analytics.Zone)

type pgCluster struct{ host, port string }

func (c pgCluster) dsn(role string) string {
	return fmt.Sprintf("postgres://%s:%s@%s/eduworld_learning?sslmode=disable", role, testkit.Password, net.JoinHostPort(c.host, c.port))
}

func open(t *testing.T, dsn string) *sql.DB {
	t.Helper()
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func envInt(name string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(name)); err == nil && v > 0 {
		return v
	}
	return def
}

func envFloat(name string, def float64) float64 {
	if v, err := strconv.ParseFloat(os.Getenv(name), 64); err == nil && v > 0 {
		return v
	}
	return def
}

func TestDashboardLoad2Years(t *testing.T) {
	ctx := context.Background()
	p := defaultParams(perfNow)
	p.Students = envInt("EW_PERF043_STUDENTS", p.Students)
	p.DayRate = envFloat("EW_PERF043_DAY_RATE", p.DayRate)
	d := newDataset(p)

	var cl pgCluster
	if hp := os.Getenv("EW_PERF043_PG"); hp != "" {
		h, port, err := net.SplitHostPort(hp)
		if err != nil {
			t.Fatalf("EW_PERF043_PG: %v", err)
		}
		cl = pgCluster{host: h, port: port}
	} else {
		c := testkit.StartCluster(ctx, t, false)
		c.Migrate(ctx, t, "learning")
		cl = pgCluster{host: c.Host, port: c.Port}
	}
	su := open(t, cl.dsn("postgres"))
	app, platform := open(t, cl.dsn("learning_app")), open(t, cl.dsn("learning_platform"))

	writer, err := outbox.NewWriter("learning", "core", nil)
	if err != nil {
		t.Fatal(err)
	}
	tenancy.Configure(tenancy.Hooks{Recorder: outbox.NewAuditRecorder(writer, app)})
	t.Cleanup(func() { tenancy.Configure(tenancy.Hooks{}) })

	var have int
	if err := su.QueryRowContext(ctx, `SELECT count(*) FROM ref.tenants WHERE code LIKE 'perf043-t%'`).Scan(&have); err != nil {
		t.Fatal(err)
	}
	if have == 0 {
		start := time.Now()
		d.generate(ctx, t, su)
		uow, err := entx.NewUnitOfWork(entx.Options{Module: "learning", DBs: entx.DBs{App: app, Platform: platform}, Events: writer})
		if err != nil {
			t.Fatal(err)
		}
		d.rollups(ctx, t, uow)
		// Settled partitions are vacuumed and analysed by autovacuum on a running replica; do it once here.
		for _, tb := range []string{"learning.progress_daily", "learning.progress_days", "learning.rollup_school_daily", "learning.rollup_school_weekly",
			"learning.rollup_school_monthly", "learning.rollup_tenant_daily", "learning.rollup_tenant_weekly", "learning.rollup_tenant_monthly",
			"learning.rm_school_grade_summary", "learning.rm_grade_objective_stats", "learning.rm_student_attention",
			"learning.mastery_snapshots_weekly", "learning.objective_masteries", "learning.rm_student_recommendations", "ref.students",
			"ref.schools", "ref.tenants", "lms.assignments", "lms.assignment_submissions", "lms.assignment_target_students",
			"curriculum.topics", "curriculum.learning_objectives"} {
			if _, err := su.ExecContext(ctx, "VACUUM (ANALYZE) "+tb); err != nil {
				t.Fatalf("vacuum %s: %v", tb, err)
			}
		}
		t.Logf("dataset ready in %.1f min", time.Since(start).Minutes())
	} else {
		t.Logf("dataset reused (%d perf043 tenants on %s)", have, net.JoinHostPort(cl.host, cl.port))
	}
	rep := &report{}
	rep.dataset(ctx, t, su, d)

	dash, plat := open(t, cl.dsn("learning_dashboard")), open(t, cl.dsn("learning_platform"))
	dash.SetMaxOpenConns(poolSize)
	plat.SetMaxOpenConns(poolSize)
	sess, err := entx.NewReadSession("learning", entx.DBs{App: dash, Platform: plat})
	if err != nil {
		t.Fatal(err)
	}
	codec, err := page.NewCodec([]byte("perf043-synthetic-cursor-key-0123456789"))
	if err != nil {
		t.Fatal(err)
	}
	q := query.Dashboards{Session: sess, Model: read.DashboardModel{}, Config: analytics.DefaultConfig(), Cursors: codec,
		Clock: func() time.Time { return perfNow }}
	w := newWorkload(d, q)

	// 1. warm the buffers (a running replica is warm; the result cache stays cold: there is none).
	for _, op := range w.ops {
		for i := 0; i < 2; i++ {
			_ = op.run(ctx, rand.New(rand.NewPCG(uint64(i), 7)))
		}
	}
	// 2. every operation alone, one request at a time: the cost of its statements.
	seq := envInt("EW_PERF043_SEQ", 20)
	for _, op := range w.ops {
		rng := rand.New(rand.NewPCG(42, uint64(len(op.name))))
		s := &series{}
		for i := 0; i < seq; i++ {
			var err error
			dur := timed(func() error { err = op.run(ctx, rng); return err })
			s.add(dur, err)
		}
		rep.seq = append(rep.seq, named{op.name, s})
	}
	// 3. TC-PERF-025: open-loop arrivals of both streams of dashboard_2y.js over the window.
	window := 10 * time.Minute
	if v, err := time.ParseDuration(os.Getenv("EW_PERF043_WINDOW")); err == nil && v > 0 {
		window = v
	}
	scale := envFloat("EW_PERF043_SCALE", 1)
	rep.window, rep.scale = window, scale
	all, grade, long := &series{}, &series{}, &series{}
	var wg sync.WaitGroup
	stream := func(n int, op operation, own *series, seed uint64) {
		defer wg.Done()
		if n <= 0 {
			return
		}
		every := window / time.Duration(n)
		var inner sync.WaitGroup
		for i := 0; i < n; i++ {
			inner.Add(1)
			go func(i int) {
				defer inner.Done()
				rng := rand.New(rand.NewPCG(seed, uint64(i)))
				var err error
				dur := timed(func() error { err = op.run(ctx, rng); return err })
				own.add(dur, err)
				all.add(dur, err)
			}(i)
			time.Sleep(every)
		}
		inner.Wait()
	}
	wg.Add(2)
	loadStart := time.Now()
	go stream(int(math.Round(gradeOpens*scale)), w.byName("school_grade_31d"), grade, 1)
	go stream(int(math.Round(longSessions*scale)), w.byName("school_long_1y_2y"), long, 2)
	wg.Wait()
	rep.loadElapsed = time.Since(loadStart)
	rep.load = []named{{"TC-PERF-025 all dashboard requests", all}, {"grade_level (31 days, grade filter)", grade},
		{"long_range (366–730 days, whole school)", long}}
	// 4. EXPLAIN (ANALYZE, TIMING OFF, BUFFERS) of every statement of each operation, once.
	plans := &read.Plans{Analyze: true}
	for _, op := range w.ops {
		_ = op.run(read.WithPlans(ctx, plans), rand.New(rand.NewPCG(9, 9)))
	}
	rep.plans = plans

	text := rep.render()
	t.Log("\n" + text)
	if path := os.Getenv("EW_PERF043_REPORT"); path != "" {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Errorf("report: %v", err)
		}
	}
	// Gates (F043-AC-22).
	timeout := analytics.DefaultConfig().StatementTimeout
	check := func(name string, s *series) {
		st := s.stats()
		if st.p95 > p95Target && name != "sequential "+platformSummary {
			t.Errorf("%s: p95 %v > dashboard_query_p95_target %v", name, st.p95, p95Target)
		}
		if st.max >= timeout {
			t.Errorf("%s: max %v ≥ dashboard_statement_timeout %v", name, st.max, timeout)
		}
		if float64(st.errs) > errorBudget*float64(st.n) {
			t.Errorf("%s: %d/%d errors %v", name, st.errs, st.n, st.codes)
		}
	}
	for _, x := range rep.load {
		check(x.name, x.s)
	}
	for _, x := range rep.seq {
		check("sequential "+x.name, x.s)
		if st := x.s.stats(); st.errs > 0 {
			t.Errorf("sequential %s: %d errors %v", x.name, st.errs, st.codes)
		}
	}
	for id, ps := range plans.ByQuery {
		for _, pl := range ps {
			if node := dailySeqScan(pl); node != "" {
				t.Errorf("query %s: Seq Scan reading a daily rollup partition (F043-AC-22): %s\n%s", id, node, pl)
			}
			if strings.HasPrefix(pl, "EXPLAIN failed") {
				t.Errorf("query %s: %s", id, pl)
			}
		}
	}
}

var (
	dailySeqScanRe = regexp.MustCompile(`Seq Scan on (rollup_school_daily|rollup_tenant_daily)\w*.*actual (?:time=\S+ )?rows=(\d+)`)
	removedRe      = regexp.MustCompile(`Rows Removed by Filter: (\d+)`)
)

// dailySeqScan is the first Seq Scan node of an EXPLAIN ANALYZE plan that reads rows of a daily rollup partition (rows
// returned or removed by its filter); empty partitions (the next months created ahead, the DEFAULT partition) are scanned
// sequentially by the planner at no cost and do not count.
func dailySeqScan(plan string) string {
	lines := strings.Split(plan, "\n")
	for i, l := range lines {
		m := dailySeqScanRe.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		if m[2] != "0" {
			return strings.TrimSpace(l)
		}
		for _, next := range lines[i+1 : min(i+4, len(lines))] {
			if r := removedRe.FindStringSubmatch(next); r != nil && r[1] != "0" {
				return strings.TrimSpace(l)
			}
		}
	}
	return ""
}

func timed(fn func() error) time.Duration {
	start := time.Now()
	_ = fn()
	return time.Since(start)
}

// ---- workload ----

type operation struct {
	name string
	run  func(ctx context.Context, rng *rand.Rand) error
}

type workload struct {
	d      *dataset
	q      query.Dashboards
	ops    []operation
	staff  map[int]authz.Principal // school_admin per school index
	admins map[int]authz.Principal // tenant_admin per tenant index
	sa     authz.Principal
}

func (w *workload) byName(n string) operation {
	for _, op := range w.ops {
		if op.name == n {
			return op
		}
	}
	panic("no operation " + n)
}

func newWorkload(d *dataset, q query.Dashboards) *workload {
	w := &workload{d: d, q: q, staff: map[int]authz.Principal{}, admins: map[int]authz.Principal{}, sa: authztest.Platform("system_admin")}
	for _, s := range d.Schools {
		w.staff[s.Idx] = authztest.Staff(s.TenantID, "school_admin", authztest.AtSchool(s.ID))
	}
	for i, tenant := range d.Tenants {
		w.admins[i] = authztest.Staff(tenant, "tenant_admin")
	}
	today := d.Today
	ago := func(n int) time.Time { return today.AddDate(0, 0, -n) }
	anySchool := func(rng *rand.Rand) school { return d.Schools[rng.IntN(len(d.Schools))] }
	dense := func(*rand.Rand) school { return d.Schools[0] }
	gradeOf := func(rng *rand.Rand) *int { g := 1 + rng.IntN(d.P.Grades); return &g }
	longFrom := func(rng *rand.Rand) time.Time { return ago(365 + rng.IntN(365)) } // dashboard_2y.js longRange: 366–730 days
	as := func(ctx context.Context, s school) context.Context { return authztest.Ctx(ctx, w.staff[s.Idx]) }
	schoolGrade := func(pick func(*rand.Rand) school) func(context.Context, *rand.Rand) error {
		return func(ctx context.Context, rng *rand.Rand) error {
			s := pick(rng)
			_, err := q.GetSchoolDashboard(as(ctx, s), query.SchoolDashboardInput{SchoolID: s.ID, GradeLevel: gradeOf(rng), From: ago(30), To: today,
				PageSize: 50})
			return err
		}
	}
	schoolLong := func(pick func(*rand.Rand) school, from func(*rand.Rand) time.Time) func(context.Context, *rand.Rand) error {
		return func(ctx context.Context, rng *rand.Rand) error {
			s := pick(rng)
			_, err := q.GetSchoolDashboard(as(ctx, s), query.SchoolDashboardInput{SchoolID: s.ID, From: from(rng), To: today, PageSize: 50})
			return err
		}
	}
	gradeDash := func(pick func(*rand.Rand) school) func(context.Context, *rand.Rand) error {
		return func(ctx context.Context, rng *rand.Rand) error {
			s := pick(rng)
			_, err := q.GetGradeDashboard(as(ctx, s), query.GradeDashboardInput{SchoolID: s.ID, GradeLevel: *gradeOf(rng), From: ago(30), To: today,
				PageSize: 50})
			return err
		}
	}
	w.ops = []operation{
		{"school_grade_31d", schoolGrade(anySchool)},
		{"school_long_1y_2y", schoolLong(anySchool, longFrom)},
		{"grade_dashboard_31d", gradeDash(anySchool)},
		{"school_series_730d", func(ctx context.Context, rng *rand.Rand) error {
			s := anySchool(rng)
			_, err := q.GetSchoolSeries(as(ctx, s), query.SeriesInput{SchoolID: s.ID, Metric: "active_students", From: ago(729), To: today})
			return err
		}},
		{"student_profile_90d", func(ctx context.Context, rng *rand.Rand) error {
			s := anySchool(rng)
			st, _ := d.studentOf(s, rng.IntN(s.Size))
			_, err := q.GetStudentProfile(as(ctx, s), query.ProfileInput{StudentID: st, From: ago(89), To: today})
			return err
		}},
		{"tenant_summary_1y_2y", func(ctx context.Context, rng *rand.Rand) error {
			i := rng.IntN(len(d.Tenants))
			_, err := q.GetTenantSummary(authztest.Ctx(ctx, w.admins[i]), query.TenantSummaryInput{From: longFrom(rng), To: today})
			return err
		}},
		{platformSummary, func(ctx context.Context, _ *rand.Rand) error {
			_, err := q.GetPlatformSummary(authztest.Ctx(ctx, w.sa), query.PlatformSummaryInput{From: ago(729), To: today})
			return err
		}},
		{"dense_school_grade_31d", schoolGrade(dense)},
		{"dense_school_long_2y", schoolLong(dense, func(*rand.Rand) time.Time { return ago(729) })},
		{"dense_grade_dashboard_31d", gradeDash(dense)},
	}
	return w
}

// ---- statistics ----

type series struct {
	mu    sync.Mutex
	durs  []time.Duration
	errs  int
	codes map[string]int
}

func (s *series) add(d time.Duration, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.durs = append(s.durs, d)
	if err != nil {
		s.errs++
		if s.codes == nil {
			s.codes = map[string]int{}
		}
		code := "other"
		var pe *problem.Error
		if errors.As(err, &pe) {
			code = string(pe.Code)
		}
		s.codes[code]++
	}
}

type stats struct {
	n, errs                  int
	p50, p95, p99, max, mean time.Duration
	codes                    map[string]int
}

// pct is the nearest-rank percentile of sorted durations.
func pct(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	i := int(math.Ceil(p*float64(len(sorted)))) - 1
	return sorted[max(0, min(i, len(sorted)-1))]
}

func (s *series) stats() stats {
	s.mu.Lock()
	defer s.mu.Unlock()
	d := slices.Clone(s.durs)
	slices.Sort(d)
	var sum time.Duration
	for _, x := range d {
		sum += x
	}
	st := stats{n: len(d), errs: s.errs, p50: pct(d, 0.50), p95: pct(d, 0.95), p99: pct(d, 0.99), codes: s.codes}
	if len(d) > 0 {
		st.max, st.mean = d[len(d)-1], sum/time.Duration(len(d))
	}
	return st
}

type named struct {
	name string
	s    *series
}

// ---- report ----

type report struct {
	info        []string
	seq, load   []named
	window      time.Duration
	scale       float64
	loadElapsed time.Duration
	plans       *read.Plans
}

func (r *report) dataset(ctx context.Context, t *testing.T, su *sql.DB, d *dataset) {
	t.Helper()
	var size string
	var bytes int64
	if err := su.QueryRowContext(ctx, `SELECT pg_size_pretty(pg_database_size(current_database())), pg_database_size(current_database())`).Scan(&size,
		&bytes); err != nil {
		t.Fatal(err)
	}
	r.info = append(r.info, fmt.Sprintf("SYNTHETIC dataset (perf only): %d tenants, %d schools × %d grades, %d students, %d subjects, %d days ending %s;"+
		" day rate %.3f (off days × %.1f), %d subjects per active day, %d dense school(s) at full density", d.P.Tenants, len(d.Schools), d.P.Grades,
		d.P.Students, d.P.Subjects, d.P.Days, day(d.Today), d.P.DayRate, d.P.OffDayFactor, d.P.SubjectsPerDay, d.P.DenseSchools))
	r.info = append(r.info, fmt.Sprintf("database eduworld_learning: %s (%d bytes)", size, bytes))
	rows, err := su.QueryContext(ctx, `SELECT c.relname, (SELECT count(*) FROM pg_inherits i WHERE i.inhparent = c.oid),
			COALESCE((SELECT sum(s.n_live_tup) FROM pg_stat_user_tables s WHERE s.relid = c.oid
				OR s.relid IN (SELECT inhrelid FROM pg_inherits WHERE inhparent = c.oid)), 0)::bigint,
			pg_size_pretty(COALESCE((SELECT sum(pg_total_relation_size(i.inhrelid)) FROM pg_inherits i WHERE i.inhparent = c.oid), 0)
				+ pg_total_relation_size(c.oid))
		FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname || '.' || c.relname = ANY($1::text[]) ORDER BY 1`, []string{"learning.progress_daily", "learning.progress_days", "learning.rollup_school_daily",
		"learning.rollup_school_weekly", "learning.rollup_school_monthly", "learning.rollup_tenant_daily", "learning.rollup_tenant_weekly",
		"learning.rollup_tenant_monthly", "learning.rm_school_grade_summary", "learning.rm_grade_objective_stats", "learning.rm_student_attention",
		"learning.mastery_snapshots_weekly", "learning.objective_masteries", "learning.rm_student_recommendations", "lms.assignments",
		"lms.assignment_submissions", "lms.assignment_target_students", "ref.students"})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var name, sz string
		var parts int
		var n int64
		if err := rows.Scan(&name, &parts, &n, &sz); err != nil {
			t.Fatal(err)
		}
		r.info = append(r.info, fmt.Sprintf("  %-32s %12d rows %10s (%d partitions)", name, n, sz, parts))
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	var settings string
	_ = su.QueryRowContext(ctx, `SELECT string_agg(name || '=' || setting || COALESCE(unit, ''), ' ' ORDER BY name) FROM pg_settings
		WHERE name IN ('shared_buffers', 'work_mem', 'max_parallel_workers_per_gather', 'random_page_cost', 'effective_cache_size', 'jit')`).Scan(&settings)
	r.info = append(r.info, "postgres "+settings+" (learning_dashboard: work_mem 32MB, statement_timeout 5s — deploy/postgres/init/02-roles.sh)")
}

func ms(d time.Duration) string { return fmt.Sprintf("%.0f", float64(d)/float64(time.Millisecond)) }

func table(b *strings.Builder, rows []named) {
	fmt.Fprintf(b, "| %-40s | %5s | %4s | %7s | %7s | %7s | %7s | %7s |\n", "operation", "n", "err", "p50 ms", "p95 ms", "p99 ms", "max ms", "mean ms")
	for _, x := range rows {
		st := x.s.stats()
		fmt.Fprintf(b, "| %-40s | %5d | %4d | %7s | %7s | %7s | %7s | %7s |\n", x.name, st.n, st.errs, ms(st.p50), ms(st.p95), ms(st.p99), ms(st.max),
			ms(st.mean))
	}
}

var execTime = regexp.MustCompile(`Execution Time: ([0-9.]+) ms`)

func (r *report) render() string {
	var b strings.Builder
	b.WriteString("F043 T029 — School Learning Dashboard API on 2 years (TC-DASH-010, TC-PERF-025) — LOCAL, SYNTHETIC DATA, NOT STAGING\n")
	for _, l := range r.info {
		b.WriteString(l + "\n")
	}
	b.WriteString("\nSequential (one request at a time, cold result cache):\n")
	table(&b, r.seq)
	fmt.Fprintf(&b, "\nTC-PERF-025 open-loop load: %d grade-level opens + %d long-range sessions over %v (scale %.2f), elapsed %v, pool %d:\n",
		int(math.Round(gradeOpens*r.scale)), int(math.Round(longSessions*r.scale)), r.window, r.scale, r.loadElapsed.Round(time.Second), poolSize)
	table(&b, r.load)
	if r.plans != nil {
		type pl struct {
			id, plan string
			ms       float64
		}
		var all []pl
		for id, ps := range r.plans.ByQuery {
			for _, p := range ps {
				v := 0.0
				if m := execTime.FindStringSubmatch(p); m != nil {
					v, _ = strconv.ParseFloat(m[1], 64)
				}
				all = append(all, pl{id, p, v})
			}
		}
		sort.Slice(all, func(i, j int) bool { return all[i].ms > all[j].ms })
		b.WriteString("\nEXPLAIN (ANALYZE, TIMING OFF, BUFFERS) execution time per catalog statement (slowest first):\n")
		for _, p := range all {
			fmt.Fprintf(&b, "  %-24s %9.1f ms\n", p.id, p.ms)
		}
		for i := 0; i < len(all) && i < 6; i++ {
			fmt.Fprintf(&b, "\n--- plan %d: %s (%.1f ms)\n%s\n", i+1, all[i].id, all[i].ms, all[i].plan)
		}
	}
	return b.String()
}
