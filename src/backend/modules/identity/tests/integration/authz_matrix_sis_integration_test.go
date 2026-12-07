//go:build integration

package integration

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/persistence/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/ids"
)

// F002 T060 authorization matrix of the F011 SIS operations kept in this version (CSV import, ADR-0110) on the
// mounted routes: connections and runs are platform.sis_connection.manage only (R20) and System Admin reaches a
// tenant only through the tenant of the resource (TargetTenant); imports and reconciliation issues need
// tenant.sis.import on the school, stay inside the session tenant (R8) and a school-limited grant never sees
// another school.
func TestAuthzMatrixSis(t *testing.T) {
	ctx := context.Background()
	m := matrixHTTP(ctx, t, "mx-sis")
	A, B := m.a.tenant, m.b.tenant
	inA := hdrs{tenant: A}
	inB := hdrs{tenant: B}
	reason := "ma tran quyen"

	// Connections: createSisConnection (X-Tenant-Id is the target tenant).
	conn := map[string]any{"provider_kind": "csv_import", "reason": reason}
	m.expect(t, 403, platformOnly, "POST", "/sis/connections", hdrs{tenant: A, key: true}, conn)
	m.expect(t, 403, []string{"ad.b"}, "POST", "/sis/connections", hdrs{tenant: B, key: true}, conn)
	m.expect(t, 403, []string{"ad.a"}, "POST", "/sis/connections", hdrs{tenant: B, key: true}, conn)
	if n := m.countRows(ctx, t, `SELECT count(*) FROM sis.sis_connections WHERE tenant_id IN ($1, $2)`, A, B); n != 0 {
		t.Fatalf("refused createSisConnection wrote %d connections", n)
	}
	connA := m.ok(t, "sa", "POST", "/sis/connections", hdrs{tenant: A, key: true}, conn).body["sis_connection_id"].(string)
	connB := m.ok(t, "sa", "POST", "/sis/connections", hdrs{tenant: B, key: true}, conn).body["sis_connection_id"].(string)
	authztest.Cover(t, "createSisConnection", authztest.CrossTenant, authztest.RoleDenied)

	// setSisConnectionSchools: System Admin inside B cannot touch A's connection (404); a school of B never joins
	// A's connection (422).
	schools := "/admin/sis/connections/" + connA + "/schools"
	set := map[string]any{"school_ids": []string{m.a.school, m.a.otherSchool}, "reason": reason}
	m.expect(t, 403, append([]string{"ad.b"}, platformOnly...), "PUT", schools, hdrs{key: true}, set)
	m.expect(t, 403, []string{"ad.a"}, "PUT", schools, hdrs{tenant: A, key: true}, set)
	m.expect(t, 404, []string{"sa"}, "PUT", schools, hdrs{tenant: B, key: true}, set)
	m.expect(t, 422, []string{"sa"}, "PUT", schools, hdrs{key: true}, map[string]any{"school_ids": []string{m.b.school}, "reason": reason})
	if n := m.countRows(ctx, t, `SELECT count(*) FROM sis.sis_connection_schools WHERE sis_connection_id = $1`, connA); n != 0 {
		t.Fatalf("refused setSisConnectionSchools wrote %d rows", n)
	}
	m.ok(t, "sa", "PUT", schools, hdrs{key: true}, set)
	m.ok(t, "sa", "PUT", "/admin/sis/connections/"+connB+"/schools", hdrs{key: true}, map[string]any{"school_ids": []string{m.b.school}, "reason": reason})
	authztest.Cover(t, "setSisConnectionSchools", authztest.CrossTenant, authztest.RoleDenied)

	// listSisConnectionSchools / listSisConnections: platform reads; tenant_ids bounds the System Admin list.
	m.expect(t, 403, append([]string{"ad.b"}, platformOnly...), "GET", schools, hdrs{}, nil)
	if r := m.ok(t, "sa", "GET", schools, hdrs{}, nil); !strings.Contains(r.raw, m.a.otherSchool) || strings.Contains(r.raw, m.b.school) {
		t.Fatalf("schools of A's connection: %s", r.raw)
	}
	authztest.Cover(t, "listSisConnectionSchools", authztest.CrossTenant, authztest.RoleDenied)
	m.expect(t, 403, append([]string{"ad.b"}, platformOnly...), "GET", "/sis/connections?tenant_ids="+A, hdrs{}, nil)
	if r := m.ok(t, "sa", "GET", "/sis/connections?tenant_ids="+B, hdrs{}, nil); strings.Contains(r.raw, connA) || !strings.Contains(r.raw, connB) {
		t.Fatalf("connections of B: %s", r.raw)
	}
	authztest.Cover(t, "listSisConnections", authztest.RoleDenied)

	// Runs: one run on A's connection through the use case, then the platform reads.
	run := command.SisRun{UoW: m.uow, Savepoints: m.uow, Connections: write.SisConnectionRepo{}, Sync: write.SisSyncRepo{},
		Missing: write.SisSyncRepo{}, Rules: write.SisSyncRepo{}, Transfers: write.SisSyncRepo{}, Students: write.StudentRepo{},
		Events: m.deps.Events, Audit: m.deps.Audit}
	res, err := run.Handle(authztest.Ctx(ctx, authztest.Staff(uuid.MustParse(A), "school_admin")), command.RunImportInput{ConnectionID: uuid.MustParse(connA),
		SchoolID: uuid.MustParse(m.a.school), Files: sisFiles(t, map[string]string{"students.csv": "student_external_id,school_external_id,student_code,full_name,grade_level,status,login_username\n" +
			"HS-1,TH-A,001,An,3,active,hs.mx.sis.an\nHS-2,TH-A,002,,x,active,hs.mx.sis.b\n"})})
	if err != nil {
		t.Fatal(err)
	}
	runID := res.RunID.String()
	for _, path := range []string{"/sis/connections/" + connA + "/sync-runs", "/sis/runs/" + runID, "/sis/runs/" + runID + "/errors"} {
		m.expect(t, 403, append([]string{"ad.b"}, platformOnly...), "GET", path, hdrs{}, nil)
		if r := m.ok(t, "sa", "GET", path, hdrs{}, nil); !strings.Contains(r.raw, runID) && !strings.Contains(r.raw, "SIS_CONTRACT_VIOLATION") {
			t.Fatalf("%s: %s", path, r.raw)
		}
	}
	if r := m.ok(t, "sa", "GET", "/sis/connections/"+connB+"/sync-runs", hdrs{}, nil); strings.Contains(r.raw, runID) {
		t.Fatalf("A's run under B's connection: %s", r.raw)
	}
	authztest.Cover(t, "listSisSyncRuns", authztest.CrossTenant, authztest.RoleDenied)
	authztest.Cover(t, "getSisSyncRun", authztest.CrossTenant, authztest.RoleDenied)
	authztest.Cover(t, "listSisSyncRunErrors", authztest.CrossTenant, authztest.RoleDenied)

	// createSisImport: tenant.sis.import on the school of the path.
	file := map[string]any{"file_name": "students.csv", "size_bytes": 120, "entity_kinds": []string{"students"}}
	imports := func(school string) string { return "/schools/" + school + "/sis-imports" }
	before := m.countRows(ctx, t, `SELECT count(*) FROM sis.sis_imports`)
	m.expect(t, 403, []string{"am.a", "nr.a", "hs.a"}, "POST", imports(m.a.school), hdrs{tenant: A, key: true}, file)
	m.expect(t, 403, []string{"sc.a"}, "POST", imports(m.a.otherSchool), hdrs{tenant: A, key: true}, file)
	m.expect(t, 403, []string{"ad.b"}, "POST", imports(m.a.school), hdrs{tenant: A, key: true}, file)
	m.expect(t, 422, []string{"ad.b"}, "POST", imports(m.a.school), hdrs{tenant: B, key: true}, file) // no connection of B serves A's school
	if n := m.countRows(ctx, t, `SELECT count(*) FROM sis.sis_imports`); n != before {
		t.Fatalf("refused createSisImport wrote %d imports", n-before)
	}
	imp := m.ok(t, "sc.a", "POST", imports(m.a.school), hdrs{tenant: A, key: true}, file).body["import_id"].(string)
	authztest.Cover(t, "createSisImport", authztest.CrossTenant, authztest.RoleDenied)

	// getSisImport: the same grant; another school's path or another tenant answers 404/403, never the import.
	one := imports(m.a.school) + "/" + imp
	m.expect(t, 403, []string{"am.a", "nr.a", "hs.a"}, "GET", one, inA, nil)
	m.expect(t, 403, []string{"sc.a"}, "GET", imports(m.a.otherSchool)+"/"+imp, inA, nil)
	m.expect(t, 404, []string{"ad.a"}, "GET", imports(m.a.otherSchool)+"/"+imp, inA, nil)
	m.expect(t, 404, []string{"ad.b"}, "GET", one, inB, nil)
	m.expect(t, 404, []string{"ad.b"}, "GET", imports(m.b.school)+"/"+imp, inB, nil)
	m.ok(t, "sc.a", "GET", one, inA, nil)
	authztest.Cover(t, "getSisImport", authztest.CrossTenant, authztest.RoleDenied)

	// createPlatformSisImport: platform.sis_connection.manage; the school must be served in the header tenant.
	pfile := map[string]any{"school_id": m.a.school, "file_name": "students.csv", "size_bytes": 120, "entity_kinds": []string{"students"}}
	before = m.countRows(ctx, t, `SELECT count(*) FROM sis.sis_imports`)
	m.expect(t, 403, platformOnly, "POST", "/sis/imports", hdrs{tenant: A, key: true}, pfile)
	m.expect(t, 422, []string{"sa"}, "POST", "/sis/imports", hdrs{tenant: B, key: true}, pfile)
	if n := m.countRows(ctx, t, `SELECT count(*) FROM sis.sis_imports`); n != before {
		t.Fatalf("refused createPlatformSisImport wrote %d imports", n-before)
	}
	m.ok(t, "sa", "POST", "/sis/imports", hdrs{tenant: A, key: true}, pfile)
	authztest.Cover(t, "createPlatformSisImport", authztest.CrossTenant, authztest.RoleDenied)

	// Reconciliation issues of A (two schools) and B.
	issue := func(tenant, school string) string {
		t.Helper()
		id := ids.New().String()
		if _, err := m.platform.ExecContext(ctx, `INSERT INTO sis.reconciliation_issues (issue_id, tenant_id, created_at, updated_at, school_id, issue_type,
			entity_refs, status) VALUES ($1, $2, now(), now(), $3, 'duplicate_identifier', '{}', 'open')`, id, tenant, school); err != nil {
			t.Fatal(err)
		}
		return id
	}
	issA, issO, issB := issue(A, m.a.school), issue(A, m.a.otherSchool), issue(B, m.b.school)
	list := "/sis/reconciliation-issues?status=open"
	m.expect(t, 403, []string{"am.a", "nr.a", "hs.a"}, "GET", list, inA, nil)
	m.expect(t, 403, []string{"ad.a"}, "GET", list, inB, nil)
	// System Admin without a header nor tenant_ids: the platform scope holds no tenant, so no issue of any tenant.
	if r := m.ok(t, "sa", "GET", list, hdrs{}, nil); strings.Contains(r.raw, issA) || strings.Contains(r.raw, issB) {
		t.Fatalf("System Admin issues without tenant_ids: %s", r.raw)
	}
	if r := m.ok(t, "sc.a", "GET", list, inA, nil); !strings.Contains(r.raw, issA) || strings.Contains(r.raw, issO) || strings.Contains(r.raw, issB) {
		t.Fatalf("school admin issues: %s", r.raw)
	}
	if r := m.ok(t, "ad.b", "GET", list, inB, nil); strings.Contains(r.raw, issA) || !strings.Contains(r.raw, issB) {
		t.Fatalf("tenant B issues: %s", r.raw)
	}
	if r := m.ok(t, "sa", "GET", list+"&tenant_ids="+A, hdrs{}, nil); !strings.Contains(r.raw, issO) || strings.Contains(r.raw, issB) {
		t.Fatalf("System Admin issues of A: %s", r.raw)
	}
	authztest.Cover(t, "listSisReconciliationIssues", authztest.CrossTenant, authztest.RoleDenied)

	resolve := func(id string) string { return "/sis/reconciliation-issues/" + id + ":resolve" }
	ignore := map[string]any{"resolution": "ignore", "resolution_note": reason}
	m.expect(t, 403, []string{"am.a", "nr.a", "hs.a"}, "POST", resolve(issA), hdrs{tenant: A, key: true}, ignore)
	// R26: the use case (shared with resolveSchoolReconciliationIssue) checks the permission before the body: a blank
	// reason (valid against the contract) is 403 without tenant.sis.import, 422 with it.
	blank := map[string]any{"resolution": "ignore", "reason": "   "}
	schoolResolve := "/schools/" + m.a.school + "/reconciliation-issues/" + issA + ":resolve"
	m.expect(t, 403, []string{"am.a", "nr.a", "hs.a"}, "POST", schoolResolve, hdrs{tenant: A, key: true}, blank)
	m.expect(t, 422, []string{"sc.a"}, "POST", schoolResolve, hdrs{tenant: A, key: true}, blank)
	m.expect(t, 404, []string{"sc.a"}, "POST", resolve(issO), hdrs{tenant: A, key: true}, ignore)
	m.expect(t, 404, []string{"ad.b"}, "POST", resolve(issA), hdrs{tenant: B, key: true}, ignore)
	m.expect(t, 403, []string{"ad.b"}, "POST", resolve(issA), hdrs{tenant: A, key: true}, ignore)
	if n := m.countRows(ctx, t, `SELECT count(*) FROM sis.reconciliation_issues WHERE issue_id IN ($1, $2) AND status = 'open'`, issA, issO); n != 2 {
		t.Fatal("a refused resolveSisReconciliationIssue changed an issue")
	}
	m.ok(t, "sc.a", "POST", resolve(issA), hdrs{tenant: A, key: true}, ignore)
	m.ok(t, "ad.a", "POST", resolve(issO), hdrs{tenant: A, key: true}, ignore)
	if n := m.countRows(ctx, t, `SELECT count(*) FROM sis.reconciliation_issues WHERE issue_id = $1 AND status = 'open'`, issB); n != 1 {
		t.Fatal("B's issue changed")
	}
	authztest.Cover(t, "resolveSisReconciliationIssue", authztest.CrossTenant, authztest.RoleDenied)
}
