//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/placement"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/persistence/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
)

// F011 T043 (OQ F011-1): a CSV import of tenant B names the account of a student of tenant A → issue
// duplicate_identifier in B. same_person while the student is still a member of A → 409 "transfer first" (no link,
// the issue stays open, nothing changes in A). Once the student left A (System Admin moves the student to B — one
// student, one tenant), same_person in B links the existing account: membership in B only, no second account.
func TestSisCrossTenantTransferSamePerson(t *testing.T) {
	ctx := context.Background()
	e := setup(ctx, t)
	a := seedTenant(ctx, t, e.platform, "pgd-xfer-a")
	b := seedTenant(ctx, t, e.platform, "pgd-xfer-b")
	ta, tb, schoolB := uuid.MustParse(a.tenant), uuid.MustParse(b.tenant), uuid.MustParse(b.school)
	moved := enrolled(ctx, t, e.platform, a, "hs.xfer") // student of tenant A

	sa := authztest.Ctx(ctx, authztest.Platform("system_admin"))
	conns := command.SisConnections{UoW: e.uow, Connections: write.SisConnectionRepo{}, Audit: e.deps.Audit}
	conn, err := conns.Create(sa, tb, "csv_import", "pilot B")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conns.SetSchools(sa, conn.ID, []uuid.UUID{schoolB}, "pilot B"); err != nil {
		t.Fatal(err)
	}
	run := command.SisRun{UoW: e.uow, Savepoints: e.uow, Connections: write.SisConnectionRepo{}, Sync: write.SisSyncRepo{},
		Students: write.StudentRepo{}, Missing: write.SisSyncRepo{}, Rules: write.SisSyncRepo{}, Events: e.deps.Events, Audit: e.deps.Audit}
	adminB := authztest.Ctx(ctx, authztest.Staff(tb, "school_admin"))
	files := map[string]string{"students.csv": "student_external_id,school_external_id,student_code,full_name,grade_level,status,login_username\n" +
		"HS-X1,TH-B,101,Chuyen,3,active,hs.xfer\n"}
	res, err := run.Handle(adminB, command.RunImportInput{ConnectionID: conn.ID, SchoolID: schoolB, Files: sisFiles(t, files)})
	if err != nil || res.Issues != 1 {
		t.Fatalf("import B = %+v %v", res, err)
	}
	var issue uuid.UUID
	if err := e.platform.QueryRowContext(ctx, `SELECT issue_id FROM sis.reconciliation_issues WHERE tenant_id = $1 AND issue_type = 'duplicate_identifier'
		AND status = 'open' AND deleted_at IS NULL`, b.tenant).Scan(&issue); err != nil {
		t.Fatalf("duplicate_identifier issue in B: %v", err)
	}

	// Still a member of A: 409, no link, issue open, the student stays in A.
	h := command.ResolveSisIssue{UoW: e.uow, Issues: write.SisSyncRepo{}, Events: e.deps.Events, Audit: e.deps.Audit}
	if _, err := h.Handle(adminB, command.ResolveSisIssueInput{IssueID: issue, Resolution: "same_person"}); code(err) != problem.Conflict {
		t.Fatalf("same_person while in tenant A: %v (want 409)", err)
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM identity.sis_identity_links WHERE user_id = $1`, moved); n != 0 {
		t.Fatalf("links after the 409 = %d", n)
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM sis.reconciliation_issues WHERE issue_id = $1 AND status = 'open'`, issue); n != 1 {
		t.Fatal("the issue is no longer open after the 409")
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM identity.tenant_memberships_v WHERE user_id = $1 AND tenant_id = $2`, moved, a.tenant); n != 1 {
		t.Fatal("membership of A changed by the refused resolution")
	}

	// The student leaves A for B (System Admin, cross-tenant scope over both tenants; user_id kept).
	sysP := authztest.Platform("system_admin")
	cs, err := authz.CrossTenantScope(sysP, []uuid.UUID{ta, tb}, tenancy.ReasonSystemAdminCrossTenant)
	if err != nil {
		t.Fatal(err)
	}
	tr := command.TransferStudent{TransferDeps: command.TransferDeps{UoW: e.uow, Schools: write.SchoolRepo{}, Students: write.StudentRepo{},
		Events: e.deps.Events, Audit: e.deps.Audit}}
	if out, err := tr.Handle(tenancy.WithScope(authz.WithPrincipal(ctx, sysP), cs), command.TransferStudentInput{StudentID: moved,
		TargetSchoolID: schoolB, TargetGrade: 3, On: time.Now().UTC(), Source: placement.SourceSIS}); err != nil || out.Kind != placement.KindTenant {
		t.Fatalf("tenant transfer = %+v %v", out, err)
	}

	// same_person now links the existing account in B; membership is B only; no second account.
	same, err := h.Handle(adminB, command.ResolveSisIssueInput{IssueID: issue, Resolution: "same_person"})
	if err != nil || same.Status != "resolved" {
		t.Fatalf("same_person after the transfer = %+v %v", same, err)
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM identity.sis_identity_links WHERE user_id = $1 AND student_external_id = 'HS-X1'
		AND status = 'active' AND tenant_id = $2 AND school_id = $3`, moved, b.tenant, b.school); n != 1 {
		t.Fatalf("link in B = %d", n)
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM identity.tenant_memberships_v WHERE user_id = $1`, moved); n != 1 {
		t.Fatalf("memberships after the transfer = %d, want 1 (B)", n)
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM identity.tenant_memberships_v WHERE user_id = $1 AND tenant_id = $2`, moved, b.tenant); n != 1 {
		t.Fatal("membership not in B")
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM identity.users WHERE username = 'hs.xfer'`); n != 1 {
		t.Fatalf("accounts named hs.xfer = %d, want 1", n)
	}
	if n := count(ctx, t, e.relay, `SELECT count(*) FROM infra.outbox_events WHERE event_type = 'student.sis_link_created'
		AND envelope->'payload'->>'user_id' = $1 AND envelope->>'tenant_id' = $2`, moved.String(), b.tenant); n != 1 {
		t.Fatalf("student.sis_link_created in B = %d", n)
	}
}
