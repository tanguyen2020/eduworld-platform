//go:build integration

package integration

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/saga"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/persistence/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/settingscfg"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/config"
)

// F002 T060 authorization matrix, F016 account lifecycle and student cleanup: the right role is served, every other
// role gets 403 (R7, R20: the /admin routes stay platform-only), a student of another tenant is 404 (R8) and a refused
// request changes nothing.
func TestAuthzMatrixLifecycle(t *testing.T) {
	ctx := context.Background()
	m := matrixHTTP(ctx, t, "pgd-mx-lc")
	a, b := m.a, m.b
	reason := map[string]any{"reason": "ma trận quyền"}
	blank := map[string]any{"reason": "   "} // valid against the contract, refused by the use case: 403 without the permission (R26)
	status := func(id uuid.UUID) string {
		t.Helper()
		var s string
		if err := m.platform.QueryRowContext(ctx, `SELECT status FROM identity.users WHERE user_id = $1`, id).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	stA := enrolled(ctx, t, m.platform, a, "hs.mx.lc.a")
	linkLocal(ctx, t, m.env, stA, "kc-hs.mx.lc.a")
	m.kc.users["hs.mx.lc.a"] = "kc-hs.mx.lc.a"
	stB := enrolled(ctx, t, m.platform, b, "hs.mx.lc.b")

	// Platform lifecycle routes (platform.user.manage): System Admin only; a tenant session (its own tenant included) and
	// another tenant naming A are refused, and the account keeps its status.
	for _, action := range []string{"lock", "unlock", "deactivate"} {
		path := "/admin/users/" + stA.String() + ":" + action
		before := status(stA)
		m.expect(t, 403, platformOnly, "POST", path, hdrs{key: true}, reason)
		m.expect(t, 403, platformOnly, "POST", path, hdrs{key: true}, blank)
		m.expect(t, 422, []string{"sa"}, "POST", path, hdrs{tenant: a.tenant, key: true}, blank)
		m.expect(t, 403, []string{"ad.a", "sc.a"}, "POST", path, hdrs{tenant: a.tenant, key: true}, reason)
		m.expect(t, 403, []string{"ad.b"}, "POST", path, hdrs{tenant: a.tenant, key: true}, reason)
		m.expect(t, 403, []string{"ad.b"}, "POST", "/admin/users/"+stB.String()+":"+action, hdrs{tenant: b.tenant, key: true}, reason)
		if s := status(stA); s != before {
			t.Fatalf("a refused %s moved the account %s → %s", action, before, s)
		}
		m.ok(t, "sa", "POST", path, hdrs{tenant: a.tenant, key: true}, reason)
	}
	if s := status(stA); s != "deactivated" {
		t.Fatalf("status after the System Admin's lock, unlock, deactivate: %s", s)
	}
	authztest.Cover(t, "lockUser", authztest.CrossTenant, authztest.RoleDenied)
	authztest.Cover(t, "unlockUser", authztest.CrossTenant, authztest.RoleDenied)
	authztest.Cover(t, "deactivateUser", authztest.CrossTenant, authztest.RoleDenied)

	// Tenant lifecycle routes (tenant.user.lock): Tenant Admin and School Admin of the student's school; another tenant's
	// student 404, a refused request changes nothing.
	st := enrolled(ctx, t, m.platform, a, "hs.mx.lc.a2")
	for _, action := range []string{"lock", "unlock"} {
		path := "/tenant/users/" + st.String() + ":" + action
		before := status(st)
		m.expect(t, 403, []string{"am.a", "nr.a", "hs.a"}, "POST", path, hdrs{tenant: a.tenant, key: true}, reason)
		m.expect(t, 403, []string{"am.a", "nr.a", "hs.a"}, "POST", path, hdrs{tenant: a.tenant, key: true}, blank)
		m.expect(t, 422, []string{"sc.a"}, "POST", path, hdrs{tenant: a.tenant, key: true}, blank)
		m.expect(t, 403, []string{"ad.b"}, "POST", path, hdrs{tenant: a.tenant, key: true}, reason)
		m.expect(t, 404, []string{"ad.b"}, "POST", path, hdrs{tenant: b.tenant, key: true}, reason)
		m.expect(t, 404, []string{"ad.a", "sc.a"}, "POST", "/tenant/users/"+stB.String()+":"+action, hdrs{tenant: a.tenant, key: true}, reason)
		if s := status(st); s != before || status(stB) != "pending" {
			t.Fatalf("a refused %s changed an account: %s → %s, B %s", action, before, s, status(stB))
		}
		m.ok(t, "sc.a", "POST", path, hdrs{tenant: a.tenant, key: true}, reason)
	}
	if s := status(st); s != "active" {
		t.Fatalf("status after lock + unlock: %s", s)
	}
	authztest.Cover(t, "lockTenantUser", authztest.CrossTenant, authztest.RoleDenied)
	authztest.Cover(t, "unlockTenantUser", authztest.CrossTenant, authztest.RoleDenied)

	// resetStudentPassword (lms.student.password_reset): Tenant Admin, School Admin of the school; the academic manager
	// (lms.student.read only) 403; another tenant's student 404; no password set, no session revoked when refused.
	linkLocal(ctx, t, m.env, st, "kc-hs.mx.lc.a2")
	m.kc.users["hs.mx.lc.a2"] = "kc-hs.mx.lc.a2"
	path := "/tenant/students/" + st.String() + "/password:reset"
	m.expect(t, 403, []string{"am.a", "nr.a", "hs.a"}, "POST", path, hdrs{tenant: a.tenant, key: true}, reason)
	m.expect(t, 403, []string{"am.a", "nr.a", "hs.a"}, "POST", path, hdrs{tenant: a.tenant, key: true}, blank)
	m.expect(t, 422, []string{"sc.a"}, "POST", path, hdrs{tenant: a.tenant, key: true}, blank)
	m.expect(t, 403, []string{"ad.b"}, "POST", path, hdrs{tenant: a.tenant, key: true}, reason)
	m.expect(t, 404, []string{"ad.b"}, "POST", path, hdrs{tenant: b.tenant, key: true}, reason)
	m.expect(t, 404, []string{"ad.a"}, "POST", "/tenant/students/"+stB.String()+"/password:reset", hdrs{tenant: a.tenant, key: true}, reason)
	if _, set := m.kc.temporary["kc-hs.mx.lc.a2"]; set || len(m.revoker.calls) != 0 {
		t.Fatalf("a refused reset changed the account: %v %v", m.kc.temporary, m.revoker.calls)
	}
	if r := m.ok(t, "sc.a", "POST", path, hdrs{tenant: a.tenant, key: true}, reason); r.body["initial_password"] == nil {
		t.Fatalf("reset: %s", r.raw)
	}
	authztest.Cover(t, "resetStudentPassword", authztest.CrossTenant, authztest.RoleDenied)

	// Student cleanup, tenant side (tenant.student_cleanup.*): the Tenant Admin; a due student of A is never previewed,
	// excluded or released from B.
	due := enrolled(ctx, t, m.platform, a, "hs.mx.lc.due")
	dueB := enrolled(ctx, t, m.platform, b, "hs.mx.lc.dueb")
	if _, err := m.platform.ExecContext(ctx, `UPDATE identity.users SET status = 'active', provisioned_at = now() - interval '900 days',
		last_login_at = now() - interval '800 days' WHERE user_id IN ($1, $2)`, due, dueB); err != nil {
		t.Fatal(err)
	}
	if _, err := m.platform.ExecContext(ctx, `UPDATE platform.tenants SET settings = '{"inactive_student_cleanup_days": 90}' WHERE tenant_id IN ($1, $2)`,
		a.tenant, b.tenant); err != nil {
		t.Fatal(err)
	}
	if r := m.ok(t, "ad.a", "GET", "/tenant/student-cleanup/preview?limit=100", hdrs{tenant: a.tenant}, nil); !strings.Contains(r.raw, due.String()) ||
		strings.Contains(r.raw, dueB.String()) {
		t.Fatalf("preview of A: %s", r.raw)
	}
	m.expect(t, 403, []string{"sc.a", "am.a", "nr.a", "hs.a"}, "GET", "/tenant/student-cleanup/preview", hdrs{tenant: a.tenant}, nil)
	m.expect(t, 403, []string{"ad.b"}, "GET", "/tenant/student-cleanup/preview", hdrs{tenant: a.tenant}, nil)
	if r := m.ok(t, "ad.b", "GET", "/tenant/student-cleanup/preview?limit=100", hdrs{tenant: b.tenant}, nil); strings.Contains(r.raw, due.String()) ||
		!strings.Contains(r.raw, dueB.String()) {
		t.Fatalf("preview of B: %s", r.raw)
	}
	authztest.Cover(t, "previewTenantStudentCleanup", authztest.CrossTenant, authztest.RoleDenied)

	excl := map[string]any{"student_ids": []string{due.String()}, "reason": "ma trận quyền"}
	exclusions := func() int {
		return m.countRows(ctx, t, `SELECT count(*) FROM platform.cleanup_exclusions WHERE student_id = $1 AND deleted_at IS NULL`, due)
	}
	for _, method := range []string{"POST", "DELETE"} {
		h := hdrs{tenant: a.tenant, key: method == "POST"}
		before := exclusions()
		m.expect(t, 403, []string{"sc.a", "am.a", "nr.a", "hs.a"}, method, "/tenant/student-cleanup/exclusions", h, excl)
		blankExcl := map[string]any{"student_ids": []string{due.String()}, "reason": "   "} // R26: 403 without the permission, 422 with it
		m.expect(t, 403, []string{"sc.a", "am.a", "nr.a", "hs.a"}, method, "/tenant/student-cleanup/exclusions", h, blankExcl)
		m.expect(t, 422, []string{"ad.a"}, method, "/tenant/student-cleanup/exclusions", h, blankExcl)
		m.expect(t, 403, []string{"ad.b"}, method, "/tenant/student-cleanup/exclusions", h, excl)
		m.expect(t, 404, []string{"ad.b"}, method, "/tenant/student-cleanup/exclusions", hdrs{tenant: b.tenant, key: method == "POST"}, excl)
		if n := exclusions(); n != before {
			t.Fatalf("a refused %s changed the exclusions: %d → %d", method, before, n)
		}
		m.ok(t, "ad.a", method, "/tenant/student-cleanup/exclusions", h, excl)
		if n, want := exclusions(), map[string]int{"POST": 1, "DELETE": 0}[method]; n != want {
			t.Fatalf("exclusions after %s: %d", method, n)
		}
	}
	authztest.Cover(t, "createStudentCleanupExclusions", authztest.CrossTenant, authztest.RoleDenied)
	authztest.Cover(t, "deleteStudentCleanupExclusions", authztest.CrossTenant, authztest.RoleDenied)

	// Student cleanup runs (platform.student_cleanup.approve): System Admin only; the Tenant Admin of the run's tenant
	// cannot approve or cancel it (R20) and the run keeps its status.
	defaults, err := settingscfg.DefaultsFrom(config.Load())
	if err != nil {
		t.Fatal(err)
	}
	game, learning := newFakeParticipant("game"), newFakeParticipant("learning")
	runner := command.StudentCleanup{UoW: m.uow, Repo: write.CleanupRepo{}, Settings: write.SettingsRepo{}, Defaults: defaults,
		Saga: saga.Engine{UoW: m.uow, Repo: write.SagaRepo{}}, Participants: []port.StudentDataParticipant{game, learning},
		Lifecycle: write.LifecycleRepo{}, Events: m.deps.Events, Audit: m.deps.Audit}
	runStatus := func(id uuid.UUID) string {
		t.Helper()
		var s string
		if err := m.platform.QueryRowContext(ctx, `SELECT status FROM platform.student_cleanup_runs WHERE run_id = $1`, id).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	newRun := func() uuid.UUID {
		t.Helper()
		for i := 0; i < 3; i++ { // enough due students to pass the approval threshold
			id := enrolled(ctx, t, m.platform, a, "hs.mx.lc.run"+uuid.NewString()[:8])
			if _, err := m.platform.ExecContext(ctx, `UPDATE identity.users SET status = 'active', provisioned_at = now() - interval '900 days',
				last_login_at = now() - interval '800 days' WHERE user_id = $1`, id); err != nil {
				t.Fatal(err)
			}
		}
		run, err := runner.RunTenant(ctx, uuid.MustParse(a.tenant))
		if err != nil || run == nil || run.Status != "awaiting_approval" {
			t.Fatalf("cleanup run: %+v %v", run, err)
		}
		return run.ID
	}
	m.ok(t, "sa", "GET", "/admin/student-cleanup/runs", hdrs{}, nil)
	m.expect(t, 403, platformOnly, "GET", "/admin/student-cleanup/runs", hdrs{}, nil)
	authztest.Cover(t, "listStudentCleanupRuns", authztest.RoleDenied)

	run := newRun()
	for _, op := range []struct {
		action string
		body   any
		after  string
	}{{"cancel", reason, "cancelled"}, {"approve", nil, "approved"}} {
		if op.action == "approve" {
			run = newRun()
		}
		path := "/admin/student-cleanup/runs/" + run.String() + ":" + op.action
		m.expect(t, 403, platformOnly, "POST", path, hdrs{key: true}, op.body)
		m.expect(t, 403, []string{"ad.a"}, "POST", path, hdrs{tenant: a.tenant, key: true}, op.body)
		m.expect(t, 403, []string{"ad.b"}, "POST", path, hdrs{tenant: a.tenant, key: true}, op.body)
		if s := runStatus(run); s != "awaiting_approval" {
			t.Fatalf("a refused %s moved the run to %s", op.action, s)
		}
		m.ok(t, "sa", "POST", path, hdrs{key: true}, op.body)
		if s := runStatus(run); s != op.after {
			t.Fatalf("run after %s: %s", op.action, s)
		}
	}
	authztest.Cover(t, "approveStudentCleanupRun", authztest.CrossTenant, authztest.RoleDenied)
	authztest.Cover(t, "cancelStudentCleanupRun", authztest.CrossTenant, authztest.RoleDenied)
}
