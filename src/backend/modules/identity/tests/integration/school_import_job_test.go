//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/dto"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/query"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/persistence/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/persistence/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx/httpxtest"
)

// Put completes the TEST DOUBLE memStorage (R17) with the write of the importSchools upload.
func (m *memStorage) Put(_ context.Context, key string, data []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.objects[key] = append([]byte(nil), data...)
	return nil
}

// schoolQueueSpy is a TEST DOUBLE (R17) of the IDENTITY_SIS_JOBS publisher for school_import jobs.
type schoolQueueSpy struct{ jobs []port.SchoolImportJob }

func (q *schoolQueueSpy) EnqueueSchoolImport(_ context.Context, j port.SchoolImportJob) error {
	q.jobs = append(q.jobs, j)
	return nil
}

func systemAdminIn(tenant uuid.UUID) authz.Principal {
	d := authztest.Platform("system_admin").PrincipalData
	d.TenantID = &tenant
	return authz.NewPrincipal(d)
}

// F011 T039 (F010-AC-08 through the job): importSchools stores the file and a queued job, the job scans and reads
// it and imports in the target tenant (dry run then apply), getSchoolImport returns counters and row errors;
// platform.school_imports is closed to identity_app (R8), tenant staff are denied (R7).
func TestSchoolImportJob(t *testing.T) {
	ctx := context.Background()
	e := setup(ctx, t)
	tid := uuid.New()
	if _, err := e.platform.ExecContext(ctx, `INSERT INTO platform.tenants (tenant_id, created_at, updated_at, code, name, tenant_type, keycloak_org_alias, settings)
		VALUES ($1, now(), now(), 'pgd-sij', 'PGD SIJ', 'unit', 'pgd-sij', '{}')`, tid); err != nil {
		t.Fatal(err)
	}
	store, queue := &memStorage{objects: map[string][]byte{}}, &schoolQueueSpy{}
	create := command.CreateSchoolImport{UoW: e.uow, Imports: write.SchoolImportRepo{}, Storage: store, Jobs: queue, Audit: e.deps.Audit}
	sd := command.SchoolDeps{UoW: e.uow, Tenants: write.TenantRepo{}, Schools: write.SchoolRepo{}, Catalog: write.CatalogRepo{},
		Events: e.deps.Events, Audit: e.deps.Audit}
	process := command.ProcessSchoolImport{UoW: e.uow, Imports: write.SchoolImportRepo{}, Storage: store, Scanner: eicarScanner{},
		Import: command.ImportSchools{SchoolDeps: sd, Savepoints: e.uow}, Audit: e.deps.Audit}
	get := query.SchoolImports{Model: read.SchoolImportModel{Session: e.read}}
	sa := authztest.Ctx(ctx, systemAdminIn(tid))
	const file = "code,name_vi,school_level,grade_min,grade_max,province_code\n" +
		"sij-1,TH Một,primary,1,5,vn.ha-noi\n" +
		"sij-2,TH Hai,primary,1,5,vn.nowhere\n" +
		"sij-3,TH Ba,primary,x,5,vn.ha-noi\n"

	run := func(dry bool) dto.SchoolImportJob {
		t.Helper()
		out, err := create.Handle(sa, command.CreateSchoolImportInput{File: []byte(file), DryRun: &dry})
		if err != nil || out.Status != command.SchoolImportQueued || out.DryRun != dry {
			t.Fatalf("create = %+v %v", out, err)
		}
		if len(queue.jobs) == 0 || queue.jobs[len(queue.jobs)-1].ImportID != out.ImportID {
			t.Fatalf("not queued: %+v", queue.jobs)
		}
		if err := process.Handle(ctx, out.ImportID, 1); err != nil {
			t.Fatal(err)
		}
		if err := process.Handle(ctx, out.ImportID, 1); err != nil { // duplicate delivery: nothing more
			t.Fatal(err)
		}
		v, err := get.Get(authztest.Ctx(ctx, authztest.Platform("system_admin")), out.ImportID)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	dry := run(true)
	if dry.Status != command.SchoolImportSucceeded || dry.TotalRows != 3 || dry.CreatedRows != 1 || dry.ErrorRows != 2 || dry.FinishedAt == nil ||
		len(dry.Errors) != 2 || dry.Errors[0].Row != 3 || dry.Errors[0].Code != "province_unknown" || dry.Errors[1].Row != 4 ||
		dry.Errors[1].Field != "grade_min" || dry.TargetTenantID != tid {
		t.Fatalf("dry run = %+v", dry)
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM org.schools WHERE tenant_id = $1 AND deleted_at IS NULL`, tid); n != 0 {
		t.Fatalf("dry run persisted %d schools", n)
	}
	applied := run(false)
	if applied.Status != command.SchoolImportSucceeded || applied.CreatedRows != 1 || applied.ErrorRows != 2 {
		t.Fatalf("apply = %+v", applied)
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM org.schools WHERE tenant_id = $1 AND code = 'sij-1' AND deleted_at IS NULL`, tid); n != 1 {
		t.Fatal("the applied import did not create the school")
	}
	// Infected file: failed, one error on the header row, nothing imported.
	bad, err := create.Handle(sa, command.CreateSchoolImportInput{File: []byte("code,name_vi\nEICAR\n")})
	if err != nil {
		t.Fatal(err)
	}
	if err := process.Handle(ctx, bad.ImportID, 1); err != nil {
		t.Fatal(err)
	}
	if v, err := get.Get(authztest.Ctx(ctx, authztest.Platform("system_admin")), bad.ImportID); err != nil || v.Status != command.SchoolImportFailed ||
		len(v.Errors) != 1 || v.Errors[0].Code != command.SchoolImportMalware || v.Errors[0].Row != 1 {
		t.Fatalf("infected = %+v %v", v, err)
	}

	// Audit in the target tenant: three requests, three outcomes.
	for action, want := range map[string]int{"school_import.requested": 3, "school_import.processed": 3} {
		if n := count(ctx, t, e.relay, `SELECT count(*) FROM infra.outbox_events WHERE event_type = 'audit.recorded'
			AND envelope->'payload'->>'action' = $1 AND envelope->>'tenant_id' = $2`, action, tid.String()); n != want {
			t.Fatalf("%s audits in the target tenant = %d, want %d", action, n, want)
		}
	}
	// R8: the platform table is not readable with the tenant role.
	var n int
	if err := e.app.QueryRowContext(ctx, `SELECT count(*) FROM platform.school_imports`).Scan(&n); err == nil ||
		!strings.Contains(err.Error(), "permission denied") {
		t.Fatalf("identity_app reads platform.school_imports: %d %v", n, err)
	}
	// R7: tenant staff can neither start nor read a school import.
	authztest.ExpectDenied(t, func() error {
		_, err := create.Handle(authztest.Ctx(ctx, authztest.Staff(tid, "tenant_admin")), command.CreateSchoolImportInput{File: []byte(file)})
		return err
	}())
	authztest.ExpectDenied(t, func() error {
		_, err := get.Get(authztest.Ctx(ctx, authztest.Staff(tid, "tenant_admin")), dry.ImportID)
		return err
	}())
	authztest.ExpectNotFound(t, func() error {
		_, err := get.Get(authztest.Ctx(ctx, authztest.Platform("system_admin")), uuid.New())
		return err
	}())
	// Cross-tenant: the job writes only into the tenant of X-Tenant-Id (another tenant keeps no school of the file),
	// a job is never readable from a tenant session (its own tenant included) and an unknown id is 404.
	other := uuid.New()
	if _, err := e.platform.ExecContext(ctx, `INSERT INTO platform.tenants (tenant_id, created_at, updated_at, code, name, tenant_type, keycloak_org_alias, settings)
		VALUES ($1, now(), now(), 'pgd-sij-b', 'PGD SIJ B', 'unit', 'pgd-sij-b', '{}')`, other); err != nil {
		t.Fatal(err)
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM org.schools WHERE code LIKE 'sij-%' AND tenant_id <> $1`, tid); n != 0 {
		t.Fatalf("the import wrote %d schools outside its target tenant", n)
	}
	authztest.ExpectDenied(t, func() error {
		_, err := get.Get(authztest.Ctx(ctx, authztest.Staff(other, "tenant_admin")), dry.ImportID)
		return err
	}())
	authztest.ExpectDenied(t, func() error {
		_, err := create.Handle(authztest.Ctx(ctx, authztest.Staff(other, "tenant_admin")), command.CreateSchoolImportInput{File: []byte(file)})
		return err
	}())
	authztest.Cover(t, "importSchools", authztest.CrossTenant, authztest.RoleDenied)
	authztest.Cover(t, "getSchoolImport", authztest.CrossTenant, authztest.RoleDenied)
}

// F011 T039 through the HTTP chain: multipart importSchools (X-Tenant-Id, Idempotency-Key replay) and
// getSchoolImport. A browser retry draws a new multipart boundary: it still replays (canonical multipart hash), with
// the Location of the job; a file above the 1 MB default body cap passes (x-max-body-bytes), one above
// csv_import_max is 413.
func TestSchoolImportHTTP(t *testing.T) {
	ctx := context.Background()
	h := newHTTPEnv(ctx, t, nil)
	tid := uuid.New()
	if _, err := h.platform.ExecContext(ctx, `INSERT INTO platform.tenants (tenant_id, created_at, updated_at, code, name, tenant_type, keycloak_org_alias, settings)
		VALUES ($1, now(), now(), 'pgd-sih', 'PGD SIH', 'unit', 'pgd-sih', '{}')`, tid); err != nil {
		t.Fatal(err)
	}
	saData := authztest.Platform("system_admin").PrincipalData
	saData.UserID = uuid.New()
	h.res.Set("kc-sa-import", saData)
	sa := h.idp.Token("kc-sa-import", httpxtest.PortalClient, time.Now())
	post := func(token, key, boundary string, body []byte, dry string) httpResp {
		t.Helper()
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		_ = mw.SetBoundary(boundary)
		fw, _ := mw.CreateFormFile("file", "schools.csv")
		_, _ = fw.Write(body)
		if dry != "" {
			_ = mw.WriteField("dry_run", dry)
		}
		_ = mw.Close()
		req, _ := http.NewRequest(http.MethodPost, h.srv.URL+"/api/v1/admin/schools:import", &buf)
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		req.Header.Set("X-Tenant-Id", tid.String())
		req.Header.Set("Idempotency-Key", key)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		var out bytes.Buffer
		_, _ = out.ReadFrom(resp.Body)
		r := httpResp{status: resp.StatusCode, header: resp.Header, raw: out.String()}
		_ = json.Unmarshal(out.Bytes(), &r.body)
		return r
	}
	key := uuid.Must(uuid.NewV7()).String()
	csv := []byte("code,name_vi,school_level,grade_min,grade_max\nsih-1,TH,primary,1,5\n")
	first := post(sa, key, "----WebKitFormBoundaryEw0001", csv, "false")
	location := "/api/v1/admin/school-imports/" + fmt.Sprint(first.body["import_id"])
	if first.status != http.StatusAccepted || first.body["status"] != "queued" || first.body["dry_run"] != false ||
		first.body["target_tenant_id"] != tid.String() || first.header.Get("Location") != location {
		t.Fatalf("importSchools = %d %s", first.status, first.raw)
	}
	again := post(sa, key, "----WebKitFormBoundaryEw0002", csv, "false")
	if again.status != http.StatusAccepted || again.body["import_id"] != first.body["import_id"] || again.header.Get("Idempotent-Replayed") != "true" ||
		again.header.Get("Location") != location {
		t.Fatalf("replay with a new boundary = %d %s %v", again.status, again.raw, again.header)
	}
	if r := post(sa, key, "----WebKitFormBoundaryEw0003", csv, "true"); r.status != http.StatusConflict || r.body["code"] != "IDEMPOTENCY_KEY_REUSED" {
		t.Fatalf("same key, other dry_run = %d %s", r.status, r.raw)
	}
	if n := count(ctx, t, h.platform, `SELECT count(*) FROM platform.school_imports WHERE target_tenant_id = $1`, tid); n != 1 {
		t.Fatalf("jobs after a replay = %d, want 1", n)
	}
	got := h.do(t, http.MethodGet, "/admin/school-imports/"+first.body["import_id"].(string), sa, nil, nil)
	if got.status != http.StatusOK || got.body["import_id"] != first.body["import_id"] || got.body["status"] != "queued" {
		t.Fatalf("getSchoolImport = %d %s", got.status, got.raw)
	}
	if r := post(sa, uuid.Must(uuid.NewV7()).String(), "b-maybe", csv, "maybe"); r.status != http.StatusUnprocessableEntity {
		t.Fatalf("dry_run maybe = %d %s", r.status, r.raw)
	}
	// 3 MB: above api_body_max (1 MB), below csv_import_max — accepted, stored whole.
	big := bytes.Repeat([]byte("sih-x,Truong tieu hoc mau,primary,1,5\n"), 3<<20/38)
	big = append([]byte("code,name_vi,school_level,grade_min,grade_max\n"), big...)
	r := post(sa, uuid.Must(uuid.NewV7()).String(), "b-big", big, "true")
	if r.status != http.StatusAccepted {
		t.Fatalf("3 MB import = %d %s", r.status, r.raw)
	}
	if n := count(ctx, t, h.platform, `SELECT count(*) FROM platform.school_imports WHERE school_import_id = $1 AND size_bytes = $2`,
		r.body["import_id"], len(big)); n != 1 {
		t.Fatalf("3 MB import stored with another size (%d rows)", n)
	}
	huge := bytes.Repeat([]byte("x"), 10<<20+1)
	if r := post(sa, uuid.Must(uuid.NewV7()).String(), "b-huge", huge, "true"); r.status != http.StatusRequestEntityTooLarge || r.body["code"] != "MEDIA_TOO_LARGE" {
		t.Fatalf("file above csv_import_max = %d %s", r.status, r.raw)
	}
}
