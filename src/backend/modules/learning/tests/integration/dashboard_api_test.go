//go:build integration

package integration

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/valkey-io/valkey-go"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/query"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/analytics"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/infrastructure/cache"
	readrepo "github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/infrastructure/persistence/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/entx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/testkit"
)

// dashReady delivers the golden dataset, seeds the state sources and runs the refresh and close jobs.
func (c *curEnv) dashReady(ctx context.Context, t *testing.T) *dashKit {
	t.Helper()
	k := c.dashKit(ctx, t)
	k.golden(ctx, t)
	k.seedState(ctx, t)
	if _, err := k.jobs.CloseDays(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := k.jobs.Refresh(ctx); err != nil {
		t.Fatal(err)
	}
	return k
}

func (r resp) obj(path ...string) map[string]any {
	var cur any = r.body
	for _, p := range path {
		m, _ := cur.(map[string]any)
		cur = m[p]
	}
	m, _ := cur.(map[string]any)
	return m
}

func list(m map[string]any, key string) []map[string]any {
	arr, _ := m[key].([]any)
	out := []map[string]any{}
	for _, x := range arr {
		if o, ok := x.(map[string]any); ok {
			out = append(out, o)
		}
	}
	return out
}

func num(m map[string]any, key string) float64 {
	f, _ := m[key].(float64)
	return f
}

// forbiddenFields are never part of a learning dashboard answer (F043-AC-11, F043-AC-24, ADR-0018, R16).
var forbiddenFields = regexp.MustCompile(`"(xp|game_rating|rating|rank|ranking|chat|messages|friends|position)"\s*:`)

func noGameOrChat(t *testing.T, r resp) {
	t.Helper()
	if m := forbiddenFields.FindString(r.raw); m != "" {
		t.Fatalf("dashboard answer carries %s: %s", m, r.raw)
	}
}

const dashRange = "from=2026-12-04&to=2026-12-10"

// F043-AC-07, F043-AC-08, F043-AC-09, F043-AC-11, F043-AC-28 (TC-LMS-003, TC-DASH-009): one call returns the assignment
// (progress by grade), grade, weak objective, attention, self-study and safety blocks with grain/data_as_of/is_partial;
// numbers match the reconciliation of the golden dataset; every grade cell under analytics_min_cell_size is hidden; no XP,
// rating, ranking, chat nor class.
func TestSchoolDashboardWidgets(t *testing.T) {
	ctx := context.Background()
	c := newCurEnv(ctx, t)
	k := c.dashReady(ctx, t)
	r := must(t, c.do(t, http.MethodGet, "/lms/dashboards/school?school_id="+k.school.String()+"&"+dashRange, adS, nil, nil), http.StatusOK, "school dashboard")
	noGameOrChat(t, r)
	if strings.Contains(r.raw, "class") {
		t.Fatalf("school dashboard mentions a class: %s", r.raw)
	}
	if r.str("grain") != "day" || r.str("is_partial") != "true" || r.str("data_as_of") == "" || r.str("suppressed") != "false" {
		t.Fatalf("meta: %s %s %s %s", r.str("grain"), r.str("is_partial"), r.str("data_as_of"), r.str("suppressed"))
	}
	w := r.obj("widgets")
	// Reconciliation: school S days 12-07, 12-08: accuracy (12+3+6+7)/(14+6+7+10) = 28/37, rapid 6/43.
	if num(w, "accuracy") != 0.757 || num(w, "rapid_guess_ratio") != 0.14 || num(w, "active_students") != 3 {
		t.Fatalf("totals: %v %v %v", w["accuracy"], w["rapid_guess_ratio"], w["active_students"])
	}
	if num(w, "assignments_open") != 1 || num(w, "assignments_due_soon") != 1 || len(list(w, "assignments")) != 3 {
		t.Fatalf("assignments: %v %v %v", w["assignments_open"], w["assignments_due_soon"], len(list(w, "assignments")))
	}
	// Progress by grade when targeted: the open assignment (5 students of grade 3) is visible, a closed one (b1 alone) hidden.
	open := list(w, "assignments")[2]
	byGrade := list(open, "by_grade")
	if open["status"] != "open" || num(open, "submitted") != 1 || num(open, "total") != 5 || len(byGrade) != 1 ||
		num(byGrade[0], "grade_level") != 3 || byGrade[0]["suppressed"] != false || num(byGrade[0], "not_started") != 4 {
		t.Fatalf("open assignment: %v", open)
	}
	closed := list(w, "assignments")[0]
	if cg := list(closed, "by_grade"); len(cg) != 1 || cg[0]["suppressed"] != true || cg[0]["total"] != nil || num(closed, "total") != 0 {
		t.Fatalf("closed assignment of one student: %v", closed)
	}
	if w["safety_notifications_unacknowledged"] != nil {
		t.Fatal("safety count must be null until module chat provides it (R17)")
	}
	// Grades of the school: grade 3 (5 students) visible; completion 1 / (5 + 2) over the visible grades.
	grades := list(w, "grades")
	if len(grades) != 1 || num(grades[0], "grade_level") != 3 || num(grades[0], "students") != 5 || num(grades[0], "active_students") != 3 ||
		num(grades[0], "accuracy") != 0.757 || grades[0]["suppressed"] != false || num(w, "assignment_completion_rate") != 0.143 {
		t.Fatalf("grades %v completion %v", grades, w["assignment_completion_rate"])
	}
	// Active students = distinct students with learning activity over the selected period, everywhere (LEARNING_ANALYTICS §7,
	// owner "chốt hết" 2026-11-28): 12-08…12-10 holds a2 and b1 only (a1 learnt on 12-07; the former widget counted the 7 days
	// ending at "to", the grade row the 7 days of the read model).
	short := must(t, c.do(t, http.MethodGet, "/lms/dashboards/school?school_id="+k.school.String()+"&from=2026-12-08&to=2026-12-10", adS, nil, nil),
		http.StatusOK, "school dashboard, 3 days").obj("widgets")
	if sg := list(short, "grades"); num(short, "active_students") != 2 || len(sg) != 1 || num(sg[0], "active_students") != 2 {
		t.Fatalf("active students of 12-08…12-10: widget %v grades %v", short["active_students"], sg)
	}
	weak := list(w, "weak_objectives")
	if len(weak) != 3 || weak[0]["code"] != "DMATH.G3.NUM.SUB" || num(weak[0], "below_proficient_ratio") != 1 ||
		fmt.Sprint(weak[0]["grade_levels"]) != "[3]" {
		t.Fatalf("weak objectives %v", weak)
	}
	// The LO title (description of the objective) is the main text of the card, the code its secondary text.
	for _, o := range weak {
		if o["lo_title"] != "Học sinh có thể "+o["code"].(string) {
			t.Fatalf("weak objective without its LO title: %v", o)
		}
	}
	// F043-AC-08: a1 (3 objectives beginning), a2 (rapid guesses, shown as "làm quá nhanh"), b1 (2 missed in 14 days), with
	// their current grade.
	att := list(w, "students_needing_attention")
	got := map[string]string{}
	for _, a := range att {
		got[a["student_id"].(string)] = fmt.Sprint(a["reasons"])
		if num(a, "grade_level") != 3 {
			t.Fatalf("attention without its grade: %v", a)
		}
	}
	if num(w, "students_needing_attention_total") != 3 || got[k.a1.String()] != "[beginning_objectives]" ||
		got[k.a2.String()] != "[rapid_guess]" || got[k.b1.String()] != "[missed_assignments]" {
		t.Fatalf("attention %v", got)
	}
	// F043-AC-09: 2220 s of learning / 5 students of the visible grades = 7.4 min; no recommendation → null rate.
	self := r.obj("widgets", "self_study")
	if num(self, "avg_active_minutes_per_student") != 7.4 || self["recommendation_started_rate"] != nil ||
		num(self, "objectives_improved_after_recommendation") != 0 {
		t.Fatalf("self study %v", self)
	}
	if len(list(w, "active_minutes_series")) != 7 {
		t.Fatalf("series of 7 days: %d", len(list(w, "active_minutes_series")))
	}
	// The grade filter keeps the visible grade.
	r = must(t, c.do(t, http.MethodGet, "/lms/dashboards/school?school_id="+k.school.String()+"&grade_level=3&"+dashRange, adS, nil, nil),
		http.StatusOK, "grade 3")
	if r.str("suppressed") != "false" || num(r.obj("widgets"), "accuracy") != 0.757 || len(list(r.obj("widgets"), "grades")) != 1 {
		t.Fatalf("grade 3: %s", r.raw)
	}
	// F043-AC-28: school S2 has one grade-4 student (c1): every aggregate is suppressed, the grade row carries no number.
	for _, q := range []string{"", "&grade_level=4"} {
		r = must(t, c.do(t, http.MethodGet, "/lms/dashboards/school?school_id="+k.school2.String()+q+"&"+dashRange, adS2, nil, nil),
			http.StatusOK, "school S2"+q)
		w = r.obj("widgets")
		g := list(w, "grades")
		if r.str("suppressed") != "true" || w["accuracy"] != nil || w["active_students"] != nil || len(g) != 1 || g[0]["suppressed"] != true ||
			g[0]["students"] != nil || g[0]["accuracy"] != nil {
			t.Fatalf("S2%s not suppressed: %s", q, r.raw)
		}
		for _, p := range list(w, "active_minutes_series") {
			if p["value"] != nil || p["suppressed"] != true {
				t.Fatalf("S2%s series point visible: %v", q, p)
			}
		}
	}
	// A closed range is final.
	r = must(t, c.do(t, http.MethodGet, "/lms/dashboards/school?school_id="+k.school.String()+"&from=2026-12-01&to=2026-12-08", adS, nil, nil),
		http.StatusOK, "closed range")
	if r.str("is_partial") != "false" {
		t.Fatalf("closed range partial: %s", r.raw)
	}
}

// F043-AC-10, F043-AC-12, F043-AC-16, F043-AC-17, F043-AC-28 (TC-LMS-003, TC-DASH-002, TC-DASH-003): the grade drill-down
// (LO heatmap of the grade, cursor pages limited to dashboard_page_size_max, a hidden grade without aggregates but with its
// students); series of at most 120 points with the grain of the range, a hidden grade series suppressed; range and grain errors.
func TestGradeDashboardAndSeries(t *testing.T) {
	ctx := context.Background()
	c := newCurEnv(ctx, t)
	k := c.dashReady(ctx, t)
	base := "/lms/schools/" + k.school.String() + "/grades/3/dashboard?" + dashRange
	r := must(t, c.do(t, http.MethodGet, base+"&page_size=2", adS, nil, nil), http.StatusOK, "grade page 1")
	noGameOrChat(t, r)
	if r.str("suppressed") != "false" || num(r.body, "student_count") != 5 || num(r.body, "accuracy") != 0.757 || num(r.body, "active_students_7d") != 3 {
		t.Fatalf("grade 3 aggregates: %s", r.raw)
	}
	byID := map[string]map[string]any{}
	cursor, pages := "", 0
	for {
		q := base + "&page_size=2"
		if cursor != "" {
			q += "&cursor=" + cursor
		}
		p := must(t, c.do(t, http.MethodGet, q, adS, nil, nil), http.StatusOK, "grade page")
		pages++
		for _, s := range list(p.obj("students"), "data") {
			byID[s["student_id"].(string)] = s
		}
		pg := p.obj("students", "page")
		if pg["has_more"] != true {
			break
		}
		cursor = pg["next_cursor"].(string)
	}
	if pages != 3 || len(byID) != 5 {
		t.Fatalf("pages %d students %d", pages, len(byID))
	}
	if a2 := byID[k.a2.String()]; a2["rapid_guess_flag"] != true || fmt.Sprint(a2["reasons"]) != "[rapid_guess]" {
		t.Fatalf("a2 row: %v", a2)
	}
	if b2 := byID[k.b2.String()]; num(b2, "activities_completed") != 0 || b2["accuracy"] != nil {
		t.Fatalf("b2 row (no activity): %v", b2)
	}
	heat := list(r.body, "objective_distribution")
	if len(heat) != 3 {
		t.Fatalf("heatmap columns: %d", len(heat))
	}
	for _, h := range heat {
		if h["code"] == "DMATH.G3.NUM.ADD" && fmt.Sprint(h["level_counts"]) != "map[beginning:2 developing:0 mastered:0 not_started:2 proficient:1]" {
			t.Fatalf("heat O1: %v", h)
		}
	}
	// page_size above dashboard_page_size_max is limited, not refused (F043-AC-16).
	r = must(t, c.do(t, http.MethodGet, base+"&page_size=500", adS, nil, nil), http.StatusOK, "page size 500")
	if num(r.obj("students", "page"), "limit") != 100 {
		t.Fatalf("limit %v", r.obj("students", "page"))
	}
	// F043-AC-28: grade 4 of S2 (1 student) is suppressed — no aggregate, no heatmap — but lists its student.
	r = must(t, c.do(t, http.MethodGet, "/lms/schools/"+k.school2.String()+"/grades/4/dashboard?"+dashRange, adS2, nil, nil), http.StatusOK, "grade 4")
	if r.str("suppressed") != "true" || r.body["accuracy"] != nil || r.body["student_count"] != nil || r.body["active_students_7d"] != nil ||
		len(list(r.body, "objective_distribution")) != 0 || len(list(r.obj("students"), "data")) != 1 {
		t.Fatalf("grade 4 of S2: %s", r.raw)
	}
	// A grade outside 1..9 is refused by the contract.
	if r = c.do(t, http.MethodGet, "/lms/schools/"+k.school.String()+"/grades/10/dashboard?"+dashRange, adS, nil, nil); r.status != http.StatusUnprocessableEntity {
		t.Fatalf("grade 10: %d %s", r.status, r.raw)
	}
	series := "/lms/schools/" + k.school.String() + "/analytics/series?metric="
	for _, cs := range []struct {
		from, to, grain string
		points          int
	}{{"2026-11-10", "2026-12-10", "day", 31}, {"2026-09-12", "2026-12-10", "week", 14}, {"2024-12-11", "2026-12-10", "month", 25}} {
		r = must(t, c.do(t, http.MethodGet, series+"accuracy&from="+cs.from+"&to="+cs.to, adS, nil, nil), http.StatusOK, "series "+cs.grain)
		if r.str("grain") != cs.grain || len(r.items("points")) != cs.points || len(r.items("points")) > 120 {
			t.Fatalf("series %s: grain %s, %d points", cs.grain, r.str("grain"), len(r.items("points")))
		}
	}
	for _, q := range []string{"", "&grade_level=3"} {
		r = must(t, c.do(t, http.MethodGet, series+"active_students&from=2026-12-07&to=2026-12-08"+q, adS, nil, nil), http.StatusOK, "active series"+q)
		if pts := r.items("points"); num(pts[0], "value") != 3 || num(pts[1], "value") != 2 || pts[0]["is_final"] != true {
			t.Fatalf("active students per day%s: %v", q, pts)
		}
	}
	r = must(t, c.do(t, http.MethodGet, "/lms/schools/"+k.school2.String()+"/analytics/series?metric=accuracy&grade_level=4&"+dashRange, adS2, nil, nil),
		http.StatusOK, "hidden grade series")
	for _, p := range r.items("points") {
		if p["value"] != nil || p["suppressed"] != true {
			t.Fatalf("hidden grade point: %v", p)
		}
	}
	// Coarser grain hint accepted, finer refused; 731 days refused (F043-AC-16, AC-DASH-002).
	must(t, c.do(t, http.MethodGet, series+"accuracy&from=2026-12-01&to=2026-12-10&grain=month", adS, nil, nil), http.StatusOK, "coarser")
	for _, q := range []string{"accuracy&from=2026-09-12&to=2026-12-10&grain=day", "accuracy&from=2024-12-10&to=2026-12-10",
		"accuracy&from=2026-12-10&to=2026-12-01"} {
		r = c.do(t, http.MethodGet, series+q, adS, nil, nil)
		if r.status != http.StatusUnprocessableEntity || r.str("code") != "DASHBOARD_RANGE_TOO_LARGE" {
			t.Fatalf("%s: %d %s", q, r.status, r.raw)
		}
	}
	// A missing bound is refused by the contract (required parameter) before the use case [Proposed].
	if r = c.do(t, http.MethodGet, series+"accuracy&to=2026-12-10", adS, nil, nil); r.status != http.StatusUnprocessableEntity {
		t.Fatalf("missing from: %d", r.status)
	}
	if _, err := c.dashq.GetSchoolSeries(k.principalCtx(ctx, adS), query.SeriesInput{SchoolID: k.school, Metric: "accuracy", To: date("2026-12-10")}); code(err) != "DASHBOARD_RANGE_TOO_LARGE" {
		t.Fatalf("missing from at the use case: %v", err)
	}
}

// F043-AC-13, F043-AC-14, F043-AC-15 (TC-TEN-002, TC-TEN-003, TC-DASH-009): School Admin of another school 404, Academic
// Manager outside its subject 403 PERMISSION_DENIED, Safety Moderator / student / no role 403, another tenant 404.
func TestDashboardAuthorizationAndTenant(t *testing.T) {
	ctx := context.Background()
	c := newCurEnv(ctx, t)
	k := c.dashReady(ctx, t)
	school := "/lms/dashboards/school?school_id=" + k.school.String() + "&" + dashRange
	grade := "/lms/schools/" + k.school.String() + "/grades/3/dashboard?" + dashRange
	series := "/lms/schools/" + k.school.String() + "/analytics/series?metric=accuracy&" + dashRange
	profile := "/lms/students/" + k.a1.String() + "/analytics?" + dashRange
	for _, p := range []string{school, grade, series, profile} {
		for _, cs := range []struct {
			sub    string
			status int
			code   string
		}{{adS2, 404, "NOT_FOUND"}, {adSB, 404, "NOT_FOUND"}, {smMod, 403, ""}, {hsA1, 403, ""}, {noRoleA, 403, "PERMISSION_DENIED"}} {
			var h hdr
			if cs.sub == smMod { // platform staff naming a tenant: TENANT_MISMATCH (403)
				h = hdr{"X-Tenant-Id": c.tenantA.String()}
			}
			r := c.do(t, http.MethodGet, p, cs.sub, h, nil)
			if r.status != cs.status || (cs.code != "" && r.str("code") != cs.code) {
				t.Fatalf("%s as %s: %d %s", p, cs.sub, r.status, r.raw)
			}
		}
	}
	// Academic Manager limited to subject M: subject V → 403 (dashboards), 404 (profile); M or no subject → math only.
	for _, p := range []string{school, grade, series} {
		if r := c.do(t, http.MethodGet, p+"&subject_id="+k.subjV.String(), amM, nil, nil); r.status != 403 || r.str("code") != "PERMISSION_DENIED" {
			t.Fatalf("%s subject V: %d %s", p, r.status, r.raw)
		}
		must(t, c.do(t, http.MethodGet, p+"&subject_id="+k.subjM.String(), amM, nil, nil), http.StatusOK, p+" subject M")
	}
	if r := c.do(t, http.MethodGet, profile+"&subject_id="+k.subjV.String(), amM, nil, nil); r.status != 404 {
		t.Fatalf("profile subject V: %d", r.status)
	}
	r := must(t, c.do(t, http.MethodGet, school, amM, nil, nil), http.StatusOK, "academic manager without subject")
	if num(r.obj("widgets"), "accuracy") != 0.792 { // math only: (12+7)/(14+10) = 19/24
		t.Fatalf("subject-limited totals: %v", r.obj("widgets")["accuracy"])
	}
	// A school of another tenant is never served (TC-DASH-009, F043-AC-15): 404 for a school role of tenant A and for a
	// tenant-wide academic manager of A, whose grant covers every school id (ref.schools of the session tenant decides);
	// 403 for the tenant-wide role without analytics.school.read (the permission is checked first).
	if r := c.do(t, http.MethodGet, "/lms/schools/"+k.schoolB.String()+"/grades/3/dashboard?"+dashRange, adS, nil, nil); r.status != 404 {
		t.Fatalf("grade of tenant B as school admin of A: %d %s", r.status, r.raw)
	}
	if r := c.do(t, http.MethodGet, "/lms/schools/"+k.schoolB.String()+"/grades/3/dashboard?"+dashRange, taDash, nil, nil); r.status != 403 ||
		r.str("code") != "PERMISSION_DENIED" {
		t.Fatalf("grade of tenant B: %d %s", r.status, r.raw)
	}
	c.user("dash.am.wide", authztest.Staff(c.tenantA, "academic_manager").PrincipalData, true)
	must(t, c.do(t, http.MethodGet, school, "dash.am.wide", nil, nil), http.StatusOK, "tenant-wide academic manager, school of A")
	for _, p := range []string{
		"/lms/dashboards/school?school_id=" + k.schoolB.String() + "&" + dashRange,
		"/lms/schools/" + k.schoolB.String() + "/grades/3/dashboard?" + dashRange,
		"/lms/schools/" + k.schoolB.String() + "/analytics/series?metric=accuracy&" + dashRange,
		"/lms/schools/" + uuid.New().String() + "/grades/3/dashboard?" + dashRange, // no such school at all
	} {
		if r := c.do(t, http.MethodGet, p, "dash.am.wide", nil, nil); r.status != 404 || r.str("code") != "NOT_FOUND" {
			t.Fatalf("%s as the tenant-wide academic manager of A: %d %s", p, r.status, r.raw)
		}
	}
	authztest.Cover(t, "getSchoolDashboard", authztest.CrossTenant, authztest.RoleDenied)
	authztest.Cover(t, "getGradeDashboard", authztest.CrossTenant, authztest.RoleDenied)
	authztest.Cover(t, "getSchoolAnalyticsSeries", authztest.CrossTenant, authztest.RoleDenied)
	authztest.Cover(t, "getStudentLearningProfile", authztest.CrossTenant, authztest.RoleDenied)
	// Safety Moderator (platform role) at the use case: no tenant staff → 403 PERMISSION_DENIED (F043-AC-14).
	if _, err := c.dashq.GetSchoolDashboard(k.principalCtx(ctx, smMod), query.SchoolDashboardInput{SchoolID: k.school,
		From: date("2026-12-04"), To: date("2026-12-10")}); code(err) != "PERMISSION_DENIED" {
		t.Fatalf("safety moderator at the use case: %v", err)
	}
}

// F043-AC-19 (TC-DASH-006, AC-DASH-004/005): the 5th concurrent query of a user and a tenant over its limit answer 429
// DASHBOARD_BUSY with Retry-After; a statement over dashboard_statement_timeout is cancelled by the database: 504.
func TestDashboardLimits(t *testing.T) {
	ctx := context.Background()
	c := newCurEnv(ctx, t)
	k := c.dashReady(ctx, t)
	lim := cache.NewLimiter(nil)
	c.dashq.Limiter = lim
	user := c.users[adS].UserID
	var held []func()
	for i := 0; i < 4; i++ {
		release, ok := lim.Acquire(ctx, user, c.tenantA, 4, 30)
		if !ok {
			t.Fatalf("slot %d refused", i)
		}
		held = append(held, release)
	}
	school := "/lms/dashboards/school?school_id=" + k.school.String() + "&" + dashRange
	r := c.do(t, http.MethodGet, school, adS, nil, nil)
	if r.status != http.StatusTooManyRequests || r.str("code") != "DASHBOARD_BUSY" || r.header.Get("Retry-After") != "1" {
		t.Fatalf("5th query: %d %s %q", r.status, r.raw, r.header.Get("Retry-After"))
	}
	held[0]()
	must(t, c.do(t, http.MethodGet, school, adS, nil, nil), http.StatusOK, "after release")
	for _, f := range held[1:] {
		f()
	}
	// Tenant limit: 30 queries of other users of the tenant in flight.
	for i := 0; i < 30; i++ {
		release, _ := lim.Acquire(ctx, uuid.New(), c.tenantA, 4, 30)
		defer release()
	}
	if r := c.do(t, http.MethodGet, school, adS, nil, nil); r.status != http.StatusTooManyRequests {
		t.Fatalf("tenant over its limit: %d", r.status)
	}
	c.dashq.Limiter = nil
	// Timeout: a catalog query that sleeps beyond the statement timeout is cancelled at the database.
	c.dashq.Model = slowModel{DashboardModel: readrepo.DashboardModel{}}
	c.dashq.Config.StatementTimeout = 300 * time.Millisecond
	start := time.Now()
	r = c.do(t, http.MethodGet, school, adS, nil, nil)
	if r.status != http.StatusGatewayTimeout || r.str("code") != "DASHBOARD_QUERY_TIMEOUT" || time.Since(start) > 5*time.Second {
		t.Fatalf("timeout: %d %s after %v", r.status, r.raw, time.Since(start))
	}
}

// slowModel is a TEST DOUBLE of the catalog whose school lookup sleeps 2 s in the database (statement_timeout check).
type slowModel struct{ readrepo.DashboardModel }

func (slowModel) SchoolExists(ctx context.Context, _, _ uuid.UUID) (bool, error) {
	tx, _ := entx.Tx(ctx)
	_, err := tx.ExecContext(ctx, `SELECT pg_sleep(2)`)
	return false, readrepo.MapError("slow", err)
}

// F043-AC-20, F043-AC-21 (TC-DASH-007, AC-DASH-008, AC-DASH-012): answers are cached under a key with the tenant and its data
// version; after the day close the old version is never served; without Valkey the numbers come from the database; with
// the replica down the answer is 503 and the primary is never used.
func TestDashboardCacheAndResilience(t *testing.T) {
	ctx := context.Background()
	c := newCurEnv(ctx, t)
	k := c.dashReady(ctx, t)
	container, addr := testkit.StartValkey(ctx, t)
	vk, err := valkey.NewClient(valkey.ClientOption{InitAddress: []string{addr}, DisableCache: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(vk.Close)
	dc := cache.Dashboard{C: vk}
	c.dashq.Cache = dc
	k.jobs.Versions = dc
	school := "/lms/dashboards/school?school_id=" + k.school.String() + "&from=2026-12-01&to=2026-12-10"
	r := must(t, c.do(t, http.MethodGet, school, adS, nil, nil), http.StatusOK, "first")
	keys, err := vk.Do(ctx, vk.B().Keys().Pattern("ew:learning:dash:res:*").Build()).AsStrSlice()
	if err != nil || len(keys) != 1 || !strings.HasPrefix(keys[0], "ew:learning:dash:res:"+c.tenantA.String()+":0:") {
		t.Fatalf("cache keys %v %v", keys, err)
	}
	before := num(r.obj("widgets"), "accuracy")
	// A late event within the window changes the closed day 2026-12-09: the cached answer is still served …
	k.run(ctx, t, c.tenantA, k.a1, k.school, k.subjM, ict(2026, 12, 9, 6), "practice", 60, write.ItemCounts{Answered: 10})
	if _, err := k.jobs.CloseDays(ctx); err != nil { // nothing to reclose yet (2026-12-09 had no row): closes it
		t.Fatal(err)
	}
	if v, _ := dc.Version(ctx, c.tenantA); v != 1 {
		t.Fatalf("version after close: %d", v)
	}
	// … until the version bump of the day close: then the new numbers.
	r = must(t, c.do(t, http.MethodGet, school, adS, nil, nil), http.StatusOK, "after close")
	if after := num(r.obj("widgets"), "accuracy"); after == before {
		t.Fatalf("stale cache after the day close: %v", after)
	}
	// Valkey down: same numbers from the database.
	if err := container.Stop(ctx, nil); err != nil {
		t.Fatal(err)
	}
	r2 := must(t, c.do(t, http.MethodGet, school, adS, nil, nil), http.StatusOK, "without Valkey")
	if num(r2.obj("widgets"), "accuracy") != num(r.obj("widgets"), "accuracy") {
		t.Fatal("numbers differ without Valkey")
	}
	// Replica down: 503, never the business pool.
	dead, err := sql.Open("pgx", "postgres://learning_dashboard:x@127.0.0.1:1/eduworld_learning?sslmode=disable&connect_timeout=2")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = dead.Close() })
	down, err := entx.NewReadSession("learning", entx.DBs{App: dead, Platform: dead})
	if err != nil {
		t.Fatal(err)
	}
	c.dashq.Session, c.dashq.Cache = down, nil
	if r := c.do(t, http.MethodGet, school, adS, nil, nil); r.status != http.StatusServiceUnavailable {
		t.Fatalf("replica down: %d %s", r.status, r.raw)
	}
}

// F043-AC-23, F043-AC-24 (TC-LMS-003, TC-TEN-003): the profile of a student of the school with subjects, topics, 8-week
// trend, assignment history (no answer) and recommendations; audit learning.profile_viewed; 404 outside the scope.
func TestStudentLearningProfile(t *testing.T) {
	ctx := context.Background()
	c := newCurEnv(ctx, t)
	k := c.dashReady(ctx, t)
	p := "/lms/students/" + k.a1.String() + "/analytics?" + dashRange
	r := must(t, c.do(t, http.MethodGet, p, adS, nil, nil), http.StatusOK, "profile")
	noGameOrChat(t, r)
	subjects := r.items("subjects")
	if len(subjects) != 1 || num(subjects[0], "activities_completed") != 2 || num(subjects[0], "active_minutes") != 15 {
		t.Fatalf("subjects %v", subjects)
	}
	topics := list(subjects[0], "mastery_by_topic")
	if len(topics) != 1 || fmt.Sprint(topics[0]["level_dist"]) != "[0 3 0 0 0]" {
		t.Fatalf("topics %v", topics)
	}
	if len(r.items("trend_weeks")) != 1 || len(r.items("recent_attempts")) != 1 || r.items("recent_attempts")[0]["status"] != "submitted" {
		t.Fatalf("trend %v history %v", r.items("trend_weeks"), r.items("recent_attempts"))
	}
	if strings.Contains(r.raw, "response") || strings.Contains(r.raw, "answer") {
		t.Fatalf("profile leaks answers: %s", r.raw)
	}
	if n := c.audits(ctx, t, "learning.profile_viewed", &c.tenantA); n != 1 {
		t.Fatalf("profile_viewed audits: %d", n)
	}
	for _, sub := range []string{adS2, adSB} {
		if r := c.do(t, http.MethodGet, p, sub, nil, nil); r.status != 404 {
			t.Fatalf("profile as %s: %d", sub, r.status)
		}
	}
	if n := c.audits(ctx, t, "learning.profile_viewed", &c.tenantA); n != 1 {
		t.Fatalf("a refused read was audited as viewed: %d", n)
	}
}

// F043-AC-25, F043-AC-26, F043-AC-27 (TC-DASH-009, TC-TEN-004, TC-TEN-011, TC-TEN-018, AC-DASH-011): tenant summary of the
// session tenant with cells < 5 students hidden and totals over visible cells; tenant_ids of a tenant user ignored; System
// Admin cross-tenant summary with tenant_id per row, audit cross_tenant.accessed, QA tenants excluded; tenant roles refused on
// /admin/analytics/*.
func TestTenantAndPlatformSummary(t *testing.T) {
	ctx := context.Background()
	c := newCurEnv(ctx, t)
	k := c.dashKit(ctx, t)
	k.golden(ctx, t)
	// Three more grade-3 students of S (8 students, visible), S2 × grade 4 keeps 1 (hidden).
	for i := 0; i < 3; i++ {
		id := uuid.New()
		if _, err := c.platform.ExecContext(ctx, `INSERT INTO ref.students (student_id, tenant_id, school_id, grade_level, source_version)
			VALUES ($1, $2, $3, 3, 1)`, id, c.tenantA, k.school); err != nil {
			t.Fatal(err)
		}
		k.run(ctx, t, c.tenantA, id, k.school, k.subjM, ict(2026, 12, 8, 9), "practice", 120, write.ItemCounts{Answered: 2, Correct: 2})
	}
	if _, err := k.jobs.CloseDays(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := k.jobs.Refresh(ctx); err != nil {
		t.Fatal(err)
	}
	// The active counts below read progress_days (F043 T029): it holds exactly the days of progress_daily.
	if n := c.progressDaysMismatches(ctx, t); n != 0 {
		t.Fatalf("progress_days differs from progress_daily on %d days/rows", n)
	}
	q := "/tenant/analytics/learning/summary?from=2026-12-01&to=2026-12-10&tenant_ids=" + c.tenantB.String()
	r := must(t, c.do(t, http.MethodGet, q, taDash, nil, nil), http.StatusOK, "tenant summary")
	cells := r.items("cells")
	hidden, visible := 0, 0
	for _, cell := range cells {
		if cell["school_id"] != k.school.String() && cell["school_id"] != k.school2.String() {
			t.Fatalf("cell of another tenant: %v", cell)
		}
		if cell["suppressed"] == true {
			hidden++
			if cell["accuracy"] != nil || cell["students"] != nil {
				t.Fatalf("hidden cell carries values: %v", cell)
			}
		} else {
			visible++
		}
	}
	if hidden != 1 || visible != 2 || num(r.body, "suppressed_cells") != 1 {
		t.Fatalf("cells hidden %d visible %d: %s", hidden, visible, r.raw)
	}
	// Totals over the visible cells only (school S): M (12+7+6)/(14+10+6) = 25/30, V 9/13 → 34/43.
	if num(r.body, "accuracy") != 0.791 || len(r.items("by_school")) != 1 {
		t.Fatalf("totals %v by_school %v", r.body["accuracy"], r.items("by_school"))
	}
	// Active students = distinct over the period (owner "chốt hết" 2026-11-28, LEARNING_ANALYTICS §7), not the mean per day:
	// math a1, a2 (12-07), b1 + the three new students (12-08) → 6; Vietnamese b1 (12-07), a2 (12-08) → 2; school S and the
	// totals → 6 distinct (the daily mean of 10 days was 0).
	for _, cell := range cells {
		if cell["school_id"] != k.school.String() {
			continue
		}
		want := map[string]float64{k.subjM.String(): 6, k.subjV.String(): 2}[cell["subject_id"].(string)]
		if num(cell, "active_students") != want {
			t.Fatalf("active students of cell %v: want %v", cell, want)
		}
	}
	if num(r.body, "active_students") != 6 || num(r.items("by_school")[0], "active_students") != 6 {
		t.Fatalf("active students total %v by_school %v", r.body["active_students"], r.items("by_school"))
	}
	// A School Admin reads its school only.
	r = must(t, c.do(t, http.MethodGet, q, adS2, nil, nil), http.StatusOK, "school admin summary")
	for _, cell := range r.items("cells") {
		if cell["school_id"] != k.school2.String() {
			t.Fatalf("school admin sees another school: %v", cell)
		}
	}
	// Platform: System Admin with tenant_ids (no X-Tenant-Id), tenant_id on every row, audit cross_tenant.accessed.
	audits := c.audits(ctx, t, "cross_tenant.accessed", nil)
	p := "/admin/analytics/learning/summary?from=2026-12-01&to=2026-12-10&tenant_ids=" + c.tenantA.String()
	r = must(t, c.do(t, http.MethodGet, p, saDsh, nil, nil), http.StatusOK, "platform summary")
	for _, cell := range r.items("cells") {
		if cell["tenant_id"] != c.tenantA.String() {
			t.Fatalf("platform cell without its tenant: %v", cell)
		}
	}
	authztest.Cover(t, "getTenantLearningSummary", authztest.CrossTenant, authztest.RoleDenied)
	authztest.Cover(t, "getPlatformLearningSummary", authztest.RoleDenied)
	// Platform cells of tenant A: grade 4 × M (1 student) is hidden, so k-anonymity also hides the smallest other cell of the
	// tenant (grade 3 × M); only grade 3 × V stays (b1, a2) → 2 distinct, never counting a hidden cell (accuracy 9/13).
	if num(r.body, "active_students") != 2 || len(r.items("by_tenant")) != 1 || num(r.items("by_tenant")[0], "active_students") != 2 {
		t.Fatalf("platform active students %v by_tenant %v", r.body["active_students"], r.items("by_tenant"))
	}
	if len(r.items("by_tenant")) != 1 || c.audits(ctx, t, "cross_tenant.accessed", nil) <= audits {
		t.Fatalf("by_tenant %v audits %d → %d", r.items("by_tenant"), audits, c.audits(ctx, t, "cross_tenant.accessed", nil))
	}
	// A student active in two schools of one platform cell counts once (F043 T029: the cell count is corrected for the
	// students with rows of several schools): a2 (grade 3) also learns Vietnamese in S2 → grade 3 × V still 2 (b1, a2).
	k.run(ctx, t, c.tenantA, k.a2, k.school2, k.subjV, ict(2026, 12, 9, 9), "practice", 120, write.ItemCounts{Answered: 1, Correct: 1})
	if _, err := k.jobs.CloseDays(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := k.jobs.Refresh(ctx); err != nil {
		t.Fatal(err)
	}
	var schoolsOfA2 int
	if err := c.platform.QueryRowContext(ctx, `SELECT count(DISTINCT school_id) FROM learning.progress_days
		WHERE tenant_id = $1 AND student_id = $2 AND subject_id = $3 AND grade_level = 3`, c.tenantA, k.a2, k.subjV).Scan(&schoolsOfA2); err != nil {
		t.Fatal(err)
	}
	r = must(t, c.do(t, http.MethodGet, p, saDsh, nil, nil), http.StatusOK, "platform summary, a2 in two schools")
	for _, cell := range r.items("cells") {
		if cell["suppressed"] != true && cell["grade_level"] == float64(3) && cell["subject_id"] == k.subjV.String() &&
			num(cell, "active_students") != 2 {
			t.Fatalf("a2 in %d schools counted twice: %v", schoolsOfA2, cell)
		}
	}
	if schoolsOfA2 != 2 || num(r.body, "active_students") != 2 || num(r.items("by_tenant")[0], "active_students") != 2 {
		t.Fatalf("a2 in %d schools: platform active students %v by_tenant %v", schoolsOfA2, r.body["active_students"], r.items("by_tenant"))
	}
	// Without tenant_ids: every active tenant; tenant B (1 student) is hidden.
	r = must(t, c.do(t, http.MethodGet, "/admin/analytics/learning/summary?from=2026-12-01&to=2026-12-10", saDsh, nil, nil), http.StatusOK, "all tenants")
	tenants := map[string]bool{}
	for _, cell := range r.items("cells") {
		tenants[cell["tenant_id"].(string)] = true
	}
	if !tenants[c.tenantA.String()] || !tenants[c.tenantB.String()] {
		t.Fatalf("tenants %v", tenants)
	}
	// QA tenant excluded (DASHBOARD_DATA §3.4).
	if _, err := c.platform.ExecContext(ctx, `UPDATE ref.tenants SET is_qa = true WHERE tenant_id = $1`, c.tenantB); err != nil {
		t.Fatal(err)
	}
	r = must(t, c.do(t, http.MethodGet, "/admin/analytics/learning/summary?from=2026-12-01&to=2026-12-10&tenant_ids="+c.tenantB.String(), saDsh,
		nil, nil), http.StatusOK, "QA tenant")
	if len(r.items("cells")) != 0 || fmt.Sprint(r.body["excluded_tenant_ids"]) != "["+c.tenantB.String()+"]" {
		t.Fatalf("QA tenant: %s", r.raw)
	}
	// F134-AC-09: every tenant asked → the QA tenant is left out (data written before the flag included) and listed.
	r = must(t, c.do(t, http.MethodGet, "/admin/analytics/learning/summary?from=2026-12-01&to=2026-12-10", saDsh, nil, nil), http.StatusOK, "all tenants, B is QA")
	for _, cell := range r.items("cells") {
		if cell["tenant_id"] == c.tenantB.String() {
			t.Fatalf("QA tenant counted: %s", r.raw)
		}
	}
	if fmt.Sprint(r.body["excluded_tenant_ids"]) != "["+c.tenantB.String()+"]" {
		t.Fatalf("excluded_tenant_ids of every tenant: %s", r.raw)
	}
	// Tenant roles on the platform route → 403.
	for _, sub := range []string{taDash, adS} {
		if r := c.do(t, http.MethodGet, p, sub, hdr{"X-Tenant-Id": ""}, nil); r.status != http.StatusForbidden {
			t.Fatalf("%s on /admin: %d %s", sub, r.status, r.raw)
		}
	}
}

// F043-AC-18, F043-AC-22 (TC-DASH-001, AC-DASH-001, SC-003): the role learning_dashboard reads rollups and read models only
// (no privilege on learning_events, attempts, attempt_answers, mastery_history), has the statement timeout of the
// replica, and every query of the catalog has an index path (no Seq Scan on a daily rollup when sequential scans are
// disabled).
func TestDashboardRoleAndQueryCatalog(t *testing.T) {
	ctx := context.Background()
	c := newCurEnv(ctx, t)
	k := c.dashReady(ctx, t)
	dash := open(t, c.cl.ModuleDSN("learning", "dashboard"))
	for _, table := range []string{"learning.learning_events", "assessment.attempts", "assessment.attempt_answers", "learning.mastery_history",
		"learning.processed_events", "lms.courses"} {
		_, err := dash.ExecContext(ctx, "SELECT 1 FROM "+table+" LIMIT 1")
		if err == nil || (!strings.Contains(err.Error(), "permission denied") && !strings.Contains(err.Error(), "does not exist")) {
			t.Fatalf("learning_dashboard reads %s: %v", table, err)
		}
	}
	var timeout string
	if err := dash.QueryRowContext(ctx, `SHOW statement_timeout`).Scan(&timeout); err != nil || timeout != "5s" {
		t.Fatalf("statement_timeout of learning_dashboard: %q %v", timeout, err)
	}
	if _, err := dash.ExecContext(ctx, `INSERT INTO learning.rollup_days (tenant_id, bucket_date) VALUES ($1, current_date)`, c.tenantA); err == nil {
		t.Fatal("learning_dashboard can write")
	}
	session, err := entx.NewReadSession("learning", entx.DBs{App: dash, Platform: dash})
	if err != nil {
		t.Fatal(err)
	}
	plans := &readrepo.Plans{}
	pctx := readrepo.WithPlans(k.principalCtx(ctx, adS), plans)
	m := readrepo.DashboardModel{}
	grade := 3
	err = session.Read(pctx, func(ctx context.Context) error {
		tx, _ := entx.Tx(ctx)
		if _, err := tx.ExecContext(ctx, `SET LOCAL enable_seqscan = off`); err != nil {
			return err
		}
		sc := read.DashScope{TenantID: c.tenantA, SchoolIDs: []uuid.UUID{k.school}, GradeLevel: &grade, Grades: []int{3}}
		for _, g := range []struct{ from, to string }{{"2026-12-01", "2026-12-10"}, {"2026-09-01", "2026-12-10"}, {"2025-01-01", "2026-12-10"}} {
			rg, err := analytics.NewRange(date(g.from), date(g.to), "", analytics.DefaultConfig().Range)
			if err != nil {
				return err
			}
			if _, err := m.SchoolTotals(ctx, sc, rg); err != nil {
				return err
			}
			if _, _, err := m.GradeTotals(ctx, sc, rg); err != nil {
				return err
			}
			if _, _, err := m.SchoolSeries(ctx, sc, rg); err != nil {
				return err
			}
			if _, _, err := m.SchoolCells(ctx, sc, rg); err != nil {
				return err
			}
			if _, _, err := m.ProfileSubjects(ctx, sc, k.a1, rg); err != nil {
				return err
			}
			if _, err := m.GradeStudents(ctx, sc, rg, nil, 50); err != nil {
				return err
			}
		}
		if _, err := m.ActiveStudents(ctx, sc, date("2026-12-04"), date("2026-12-10")); err != nil {
			return err
		}
		if _, err := m.ActiveByGrade(ctx, sc, date("2026-12-04"), date("2026-12-10")); err != nil {
			return err
		}
		school := k.school
		cells := []read.CellKey{{TenantID: c.tenantA, SchoolID: &school, GradeLevel: 3, SubjectID: k.subjM}}
		if _, err := m.ActiveCells(ctx, []uuid.UUID{c.tenantA}, cells, true, date("2026-12-04"), date("2026-12-10")); err != nil {
			return err
		}
		if _, err := m.ActiveCells(ctx, []uuid.UUID{c.tenantA}, []read.CellKey{{TenantID: c.tenantA, GradeLevel: 3, SubjectID: k.subjM}}, false,
			date("2026-12-04"), date("2026-12-10")); err != nil {
			return err
		}
		if _, err := m.Grades(ctx, sc); err != nil {
			return err
		}
		if _, err := m.ObjectiveStats(ctx, sc); err != nil {
			return err
		}
		// LO titles of the weak LO card: the objectives of the curriculum assigned to tenant A; a tenant without the
		// assignment reads none (explicit tenant filter of objective_titles, RLS on top).
		if titles, err := m.ObjectiveTitles(ctx, sc, k.objectives); err != nil || len(titles) != 3 || titles[k.objectives[1]] != "Học sinh có thể DMATH.G3.NUM.SUB" {
			return fmt.Errorf("objective titles of tenant A: %v %w", titles, err)
		}
		if titles, err := m.ObjectiveTitles(ctx, read.DashScope{TenantID: uuid.New()}, k.objectives); err != nil || len(titles) != 0 {
			return fmt.Errorf("objective titles of a tenant without the curriculum: %v %w", titles, err)
		}
		if _, _, err := m.Attention(ctx, sc, 50); err != nil {
			return err
		}
		if _, err := m.Assignments(ctx, sc, dashNow, 20); err != nil {
			return err
		}
		if _, err := m.SelfStudy(ctx, sc); err != nil {
			return err
		}
		if _, err := m.ProfileTopics(ctx, sc, k.a1); err != nil {
			return err
		}
		if _, err := m.ProfileTrend(ctx, sc, k.a1, date("2026-10-19"), date("2026-12-07")); err != nil {
			return err
		}
		if _, err := m.ProfileAssignments(ctx, sc, k.a1, 20); err != nil {
			return err
		}
		if _, err := m.AvailableFrom(ctx, sc); err != nil {
			return err
		}
		_, err := m.ProfileRecommendations(ctx, sc, k.a1, 3)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	seq := regexp.MustCompile(`Seq Scan on (rollup_(class|school|tenant)_daily\w*|progress_daily\w*)`)
	seen := 0
	for id, ps := range plans.ByQuery {
		for _, p := range ps {
			seen++
			if strings.HasPrefix(p, "EXPLAIN failed") {
				t.Fatalf("%s: %s", id, p)
			}
			if s := seq.FindString(p); s != "" {
				t.Errorf("query %s: %s\n%s", id, s, p)
			}
		}
	}
	if seen < 20 {
		t.Fatalf("only %d plans collected", seen)
	}
	// objective_titles (LO title of the weak LO card) reads ≤ 20 objectives by primary key, never the whole curriculum.
	byPK := regexp.MustCompile(`Index (Only )?Scan using \w+ on learning_objectives`)
	if len(plans.ByQuery["objective_titles"]) == 0 {
		t.Fatal("no plan of objective_titles")
	}
	for _, p := range plans.ByQuery["objective_titles"] {
		if !byPK.MatchString(p) || strings.Contains(p, "Seq Scan on learning_objectives") {
			t.Errorf("objective_titles without the primary-key path:\n%s", p)
		}
	}
	// A soft-deleted objective has no title (the card falls back to its code).
	if _, err := c.platform.ExecContext(ctx, `UPDATE curriculum.learning_objectives SET deleted_at = now() WHERE objective_id = $1`, k.objectives[0]); err != nil {
		t.Fatal(err)
	}
	err = session.Read(k.principalCtx(ctx, adS), func(ctx context.Context) error {
		titles, err := m.ObjectiveTitles(ctx, read.DashScope{TenantID: c.tenantA}, k.objectives)
		if _, deleted := titles[k.objectives[0]]; err != nil || deleted || len(titles) != 2 {
			return fmt.Errorf("titles after the soft delete: %v %w", titles, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
