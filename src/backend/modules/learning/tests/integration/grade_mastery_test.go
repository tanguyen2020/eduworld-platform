//go:build integration

package integration

import (
	"context"
	"net/http"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/analytics"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/infrastructure/observability"
	writerepo "github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/infrastructure/persistence/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx/httpxtest"
)

const gradeMasteryPath = "/learning/mastery/school-grade"

// studentAs signs in a game student of tenant whose user id is id (a row of ref.students).
func (c *curEnv) studentAs(sub string, tenant, id uuid.UUID) {
	d := authztest.Student(tenant).PrincipalData
	d.UserID = id
	c.res.Set(sub, d)
	c.users[sub] = d
	c.tokens[sub] = c.idp.Token(sub, httpxtest.GameClient, time.Now())
}

// F068 T040 (WORLD_DESIGN §4.1, LEARNING_ANALYTICS §5.1, FR-ANL-016, R8, R16, R23): getMySchoolGradeMastery returns ONE
// aggregate level of the playing student's own school × grade from the read model — isolated per tenant and per school,
// "insufficient_data" under analytics_min_cell_size students with evidence, no name, rank, count nor per-student figure;
// only a game student reaches it (GAME_ACCESS_STUDENT_ONLY), only in the session tenant.
func TestSchoolGradeMasteryAggregate(t *testing.T) {
	ctx := context.Background()
	c := newCurEnv(ctx, t)
	authztest.Cover(t, "getMySchoolGradeMastery", authztest.CrossTenant, authztest.RoleDenied)
	A, B := c.tenantA, c.tenantB
	school, school2, schoolB := uuid.New(), uuid.New(), uuid.New()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := c.platform.ExecContext(ctx, q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	for _, s := range []struct{ id, tenant uuid.UUID }{{school, A}, {school2, A}, {schoolB, B}} {
		exec(`INSERT INTO ref.schools (school_id, tenant_id, status, source_version) VALUES ($1, $2, 'active', 1)`, s.id, s.tenant)
	}
	subj := c.subject(t, "gm_math")
	cur, ver := c.curriculum(t, cmNoidung, "GM_MATH")
	topic := c.topic(t, cmNoidung, ver, subj, "GM.G3.T01", 3, "")
	var objs []uuid.UUID
	for _, code := range []string{"GM.G3.NUM.ADD", "GM.G3.NUM.SUB"} {
		objs = append(objs, uuid.MustParse(must(t, c.objective(t, cmNoidung, topic, code, nil), 201, "objective "+code).str("objective_id")))
	}
	c.assign(ctx, t, cur, A)
	c.assign(ctx, t, cur, B)

	// cell seeds n students of tenant × school × grade with the levels of objective 1 (and objective 2 for the first one).
	cell := func(tenant, sch uuid.UUID, grade int, levels []string, second string) []uuid.UUID {
		t.Helper()
		var out []uuid.UUID
		for i, lv := range levels {
			id := uuid.New()
			exec(`INSERT INTO ref.students (student_id, tenant_id, school_id, grade_level, source_version) VALUES ($1, $2, $3, $4, 1)`,
				id, tenant, sch, grade)
			exec(`INSERT INTO learning.objective_masteries (objective_mastery_id, tenant_id, school_id, student_id, objective_id, value,
					level, evidence_count, model_version) VALUES ($1, $2, $3, $4, $5, 0.5, $6, 3, 'we-1.0')`, uuid.New(), tenant, sch, id, objs[0], lv)
			if i == 0 && second != "" {
				exec(`INSERT INTO learning.objective_masteries (objective_mastery_id, tenant_id, school_id, student_id, objective_id, value,
						level, evidence_count, model_version) VALUES ($1, $2, $3, $4, $5, 0.5, $6, 3, 'we-1.0')`, uuid.New(), tenant, sch, id, objs[1], second)
			}
			out = append(out, id)
		}
		return out
	}
	// S × 3: 5 contributors, levels 1,2,2,3,3 + 2 → mean 13/6 ≈ 2.17 → developing.
	s3 := cell(A, school, 3, []string{"beginning", "developing", "developing", "proficient", "proficient"}, "developing")
	// S × 4: one student (mastered) → small cell.
	s4 := cell(A, school, 4, []string{"mastered"}, "")
	// S2 × 3: another school of the same tenant and grade, all mastered → never mixed into S × 3.
	s23 := cell(A, school2, 3, []string{"mastered", "mastered", "mastered", "mastered", "mastered"}, "")
	// S2 × 5: four contributors (one below analytics_min_cell_size = 5) → small cell.
	s25 := cell(A, school2, 5, []string{"mastered", "mastered", "mastered", "mastered"}, "")
	// Tenant B × 3: all beginning → tenant A never sees it.
	b3 := cell(B, schoolB, 3, []string{"beginning", "beginning", "beginning", "beginning", "beginning"}, "")
	// A student of S × 3 with no mastery yet still reads the level of the cell.
	quiet := uuid.New()
	exec(`INSERT INTO ref.students (student_id, tenant_id, school_id, grade_level, source_version) VALUES ($1, $2, $3, 3, 1)`, quiet, A, school)

	jobs := command.Dashboards{UoW: c.uow, Jobs: writerepo.RollupRepo{}, Versions: &versionsSpy{n: map[uuid.UUID]int{}},
		Config: analytics.DefaultConfig(), Metrics: observability.DashboardCounter{}, Clock: c.clk.Now}
	if _, err := jobs.Refresh(ctx); err != nil {
		t.Fatalf("refresh: %v", err)
	}

	c.studentAs("gm.s3", A, s3[2])
	c.studentAs("gm.quiet", A, quiet)
	c.studentAs("gm.s4", A, s4[0])
	c.studentAs("gm.s23", A, s23[0])
	c.studentAs("gm.s25", A, s25[0])
	c.studentAs("gm.b3", B, b3[0])
	for _, tc := range []struct {
		sub, status, level string
	}{
		{"gm.s3", "available", "developing"},
		{"gm.quiet", "available", "developing"},
		{"gm.s23", "available", "mastered"},
		{"gm.b3", "available", "beginning"},
		{"gm.s4", "insufficient_data", ""},
		{"gm.s25", "insufficient_data", ""},
		{hsAn, "insufficient_data", ""}, // no projected school × grade in the tenant
	} {
		r := must(t, c.do(t, http.MethodGet, gradeMasteryPath, tc.sub, nil, nil), http.StatusOK, tc.sub)
		if r.str("status") != tc.status || r.str("level") != tc.level {
			t.Fatalf("%s: %s", tc.sub, r.raw)
		}
		// No name, rank, count, school, grade nor per-student figure: exactly status + level.
		keys := make([]string, 0, len(r.body))
		for k := range r.body {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		if strings.Join(keys, ",") != "level,status" {
			t.Fatalf("%s: fields %v", tc.sub, keys)
		}
		if tc.level == "" && r.body["level"] != nil {
			t.Fatalf("%s: level not null: %s", tc.sub, r.raw)
		}
	}

	// Cross tenant: a student of tenant B asking in tenant A is refused; the session tenant is the only scope.
	if r := c.do(t, http.MethodGet, gradeMasteryPath, "gm.b3", hdr{"X-Tenant-Id": A.String()}, nil); r.status != http.StatusForbidden {
		t.Fatalf("cross tenant: %d %s", r.status, r.raw)
	}
	// Role denied: staff with a portal token, and staff with a game token, get GAME_ACCESS_STUDENT_ONLY (R23).
	c.user("gm.staff.game", authztest.Staff(A, "school_admin", authztest.AtSchool(school)).PrincipalData, false)
	for _, sub := range []string{qlcmA, adA, "gm.staff.game"} {
		if r := c.do(t, http.MethodGet, gradeMasteryPath, sub, nil, nil); r.status != http.StatusForbidden || r.str("code") != "GAME_ACCESS_STUDENT_ONLY" {
			t.Fatalf("%s: %d %s", sub, r.status, r.raw)
		}
	}
	// No query parameter can pick another school or grade: unknown parameters are refused or ignored, never honoured.
	r := c.do(t, http.MethodGet, gradeMasteryPath+"?school_id="+school2.String()+"&grade_level=3", "gm.s3", nil, nil)
	if r.status == http.StatusOK && r.str("level") != "developing" {
		t.Fatalf("school_id parameter honoured: %s", r.raw)
	}
}
