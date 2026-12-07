//go:build integration

package integration

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/school"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/tenant"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/persistence/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
)

// F002 T060 authorization matrix of the F010 organization operations (tenants, schools, the administrative
// catalog, common-tenant students, student profiles) on the mounted routes: platform.* operations refuse every
// tenant role (R20) and the platform roles without the permission; tenant operations stay inside the session tenant
// (R8: another tenant's resource is 404, another tenant's header 403); only System Admin reaches another tenant, and
// only through the tenant named on the path (TargetTenant / CrossTenantScope).
func TestAuthzMatrixOrg(t *testing.T) {
	ctx := context.Background()
	m := matrixHTTP(ctx, t, "mx-org")
	A, B := m.a.tenant, m.b.tenant
	version := func(q string, args ...any) string {
		t.Helper()
		var v int64
		if err := m.platform.QueryRowContext(ctx, q, args...).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return strconv.FormatInt(v, 10)
	}
	inA := hdrs{tenant: A}
	inB := hdrs{tenant: B}

	t.Run("Tenants", func(t *testing.T) {
		// listTenants: platform.tenant.manage only.
		m.expect(t, 403, append([]string{"ad.b"}, platformOnly...), "GET", "/admin/tenants", hdrs{}, nil)
		if r := m.ok(t, "sa", "GET", "/admin/tenants?q=mx-org", hdrs{}, nil); !strings.Contains(r.raw, A) || !strings.Contains(r.raw, B) {
			t.Fatalf("System Admin tenant list: %s", r.raw)
		}
		authztest.Cover(t, "listTenants", authztest.RoleDenied)

		// createTenant: refused callers create nothing.
		body := map[string]any{"code": "mx-org-new", "name": "MX ORG NEW", "tenant_type": "school", "keycloak_org_alias": "mx-org-new"}
		m.expect(t, 403, append([]string{"ad.b"}, platformOnly...), "POST", "/admin/tenants", hdrs{key: true}, body)
		if n := m.countRows(ctx, t, `SELECT count(*) FROM platform.tenants WHERE code = 'mx-org-new'`); n != 0 {
			t.Fatalf("refused createTenant wrote %d tenants", n)
		}
		m.ok(t, "sa", "POST", "/admin/tenants", hdrs{key: true}, body)
		authztest.Cover(t, "createTenant", authztest.RoleDenied)

		// updateTenant: the tenant admin of A cannot change tenant A itself (R20), B's admin even less.
		v := version(`SELECT version FROM platform.tenants WHERE tenant_id = $1`, A)
		patch := map[string]any{"name": "MX ORG A doi ten", "reason": "ma tran quyen"}
		m.expect(t, 403, append([]string{"ad.b"}, platformOnly...), "PATCH", "/admin/tenants/"+A, hdrs{key: true, ifMatch: v}, patch)
		if version(`SELECT version FROM platform.tenants WHERE tenant_id = $1`, A) != v {
			t.Fatal("a refused updateTenant changed the tenant")
		}
		m.ok(t, "sa", "PATCH", "/admin/tenants/"+A, hdrs{key: true, ifMatch: v}, patch)
		authztest.Cover(t, "updateTenant", authztest.CrossTenant, authztest.RoleDenied)
	})

	t.Run("AdminSchools", func(t *testing.T) {
		// listAdminTenantSchools: System Admin reads the schools of the tenant on the path only.
		m.expect(t, 403, append([]string{"ad.b"}, platformOnly...), "GET", "/admin/tenants/"+A+"/schools", hdrs{}, nil)
		r := m.ok(t, "sa", "GET", "/admin/tenants/"+A+"/schools", hdrs{}, nil)
		if !strings.Contains(r.raw, m.a.school) || strings.Contains(r.raw, m.b.school) {
			t.Fatalf("schools of A: %s", r.raw)
		}
		authztest.Cover(t, "listAdminTenantSchools", authztest.CrossTenant, authztest.RoleDenied)

		// createAdminTenantSchool: tenant roles (own header) refused; System Admin inside B cannot target A (404).
		school := map[string]any{"code": "mx-org-th", "name": map[string]any{"vi": "TH MX"}, "province_code": "vn.ha-noi",
			"school_level": "primary", "grade_min": 1, "grade_max": 5}
		path := "/admin/tenants/" + A + "/schools"
		m.expect(t, 403, platformOnly, "POST", path, hdrs{tenant: A, key: true}, school)
		m.expect(t, 403, []string{"ad.b"}, "POST", path, hdrs{tenant: B, key: true}, school)
		m.expect(t, 404, []string{"sa"}, "POST", path, hdrs{tenant: B, key: true}, school)
		if n := m.countRows(ctx, t, `SELECT count(*) FROM org.schools WHERE code = 'mx-org-th'`); n != 0 {
			t.Fatalf("refused createAdminTenantSchool wrote %d schools", n)
		}
		m.ok(t, "sa", "POST", path, hdrs{tenant: A, key: true}, school)
		authztest.Cover(t, "createAdminTenantSchool", authztest.CrossTenant, authztest.RoleDenied)

		// updateAdminTenantSchool: same rules; B's school through A's path is not found.
		v := version(`SELECT version FROM org.schools WHERE school_id = $1`, m.a.school)
		patch := map[string]any{"name": map[string]any{"vi": "TH MX A doi ten"}, "reason": "ma tran quyen"}
		one := "/admin/tenants/" + A + "/schools/" + m.a.school
		m.expect(t, 403, platformOnly, "PATCH", one, hdrs{tenant: A, key: true, ifMatch: v}, patch)
		m.expect(t, 403, []string{"ad.b"}, "PATCH", one, hdrs{tenant: B, key: true, ifMatch: v}, patch)
		m.expect(t, 404, []string{"sa"}, "PATCH", one, hdrs{tenant: B, key: true, ifMatch: v}, patch)
		vb := version(`SELECT version FROM org.schools WHERE school_id = $1`, m.b.school)
		m.expect(t, 404, []string{"sa"}, "PATCH", "/admin/tenants/"+A+"/schools/"+m.b.school, hdrs{tenant: A, key: true, ifMatch: vb}, patch)
		if version(`SELECT version FROM org.schools WHERE school_id = $1`, m.a.school) != v ||
			version(`SELECT version FROM org.schools WHERE school_id = $1`, m.b.school) != vb {
			t.Fatal("a refused updateAdminTenantSchool changed a school")
		}
		m.ok(t, "sa", "PATCH", one, hdrs{tenant: A, key: true, ifMatch: v}, patch)
		authztest.Cover(t, "updateAdminTenantSchool", authztest.CrossTenant, authztest.RoleDenied)
	})

	t.Run("TenantSchools", func(t *testing.T) {
		// updateTenantSchool: tenant.school.write (tenant_admin); school_admin only reads (tenant.school.read).
		v := version(`SELECT version FROM org.schools WHERE school_id = $1`, m.a.otherSchool)
		patch := map[string]any{"name": map[string]any{"vi": "TH MX khac"}}
		path := "/tenant/schools/" + m.a.otherSchool
		m.expect(t, 403, []string{"sc.a", "am.a", "nr.a", "hs.a"}, "PATCH", path, hdrs{tenant: A, ifMatch: v}, patch)
		m.expect(t, 403, []string{"ad.b"}, "PATCH", path, hdrs{tenant: A, ifMatch: v}, patch)
		m.expect(t, 404, []string{"ad.b"}, "PATCH", path, hdrs{tenant: B, ifMatch: v}, patch)
		if version(`SELECT version FROM org.schools WHERE school_id = $1`, m.a.otherSchool) != v {
			t.Fatal("a refused updateTenantSchool changed the school")
		}
		m.ok(t, "ad.a", "PATCH", path, hdrs{tenant: A, ifMatch: v}, patch)
		authztest.Cover(t, "updateTenantSchool", authztest.CrossTenant, authztest.RoleDenied)

		// approveTenantSchool: an imported school of A without province waits in pending_review (F010-AC-08); the
		// Tenant Admin sets its province, then the matrix runs on the approval.
		imported, err := school.NewImported(uuid.New(), uuid.MustParse(A), "mx-org-cho", school.Name{Vi: "TH cho duyet"}, "VN", nil,
			school.LevelPrimary, 1, 5, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		scopeA, _ := authz.EventScope(uuid.MustParse(A))
		if err := m.uow.InTenantTx(ctx, scopeA, func(ctx context.Context) error { return write.SchoolRepo{}.Create(ctx, imported) }); err != nil {
			t.Fatal(err)
		}
		pending := imported.ID.String()
		m.ok(t, "ad.a", "PATCH", "/tenant/schools/"+pending, hdrs{tenant: A, ifMatch: "1"}, map[string]any{"province_code": "vn.ha-noi"})
		pv := version(`SELECT version FROM org.schools WHERE school_id = $1`, pending)
		approve := "/tenant/schools/" + pending + ":approve"
		m.expect(t, 403, []string{"sc.a", "am.a", "nr.a", "hs.a"}, "POST", approve, hdrs{tenant: A, ifMatch: pv}, nil)
		m.expect(t, 403, []string{"ad.b"}, "POST", approve, hdrs{tenant: A, ifMatch: pv}, nil)
		m.expect(t, 404, []string{"ad.b"}, "POST", approve, hdrs{tenant: B, ifMatch: pv}, nil)
		if n := m.countRows(ctx, t, `SELECT count(*) FROM org.schools WHERE school_id = $1 AND status = 'pending_review'`, pending); n != 1 {
			t.Fatal("a refused approveTenantSchool approved the school")
		}
		m.ok(t, "ad.a", "POST", approve, hdrs{tenant: A, ifMatch: pv}, nil)
		if n := m.countRows(ctx, t, `SELECT count(*) FROM org.schools WHERE school_id = $1 AND status = 'active'`, pending); n != 1 {
			t.Fatal("approveTenantSchool did not approve")
		}
		authztest.Cover(t, "approveTenantSchool", authztest.CrossTenant, authztest.RoleDenied)
	})

	t.Run("CommonTenantStudents", func(t *testing.T) {
		if _, err := m.platform.ExecContext(ctx, `UPDATE platform.tenants SET keycloak_org_id = $1 WHERE tenant_id = $2 AND deleted_at IS NULL`,
			uuid.New(), tenant.CommonTenantID); err != nil {
			t.Fatal(err)
		}
		common := tenant.CommonTenantID.String()
		body := map[string]any{"students": []map[string]any{{"username": "hs.mx.common", "display_name": "MX", "grade_level": 6}}}
		path := "/admin/common-tenant/students"
		// platform.user.manage only: tenant roles in their own tenant, the platform roles without it.
		m.expect(t, 403, platformOnly, "POST", path, hdrs{tenant: A, key: true}, body)
		// A tenant admin cannot enter the common tenant; System Admin inside tenant A is not the common tenant (422).
		m.expect(t, 403, []string{"ad.a"}, "POST", path, hdrs{tenant: common, key: true}, body)
		m.expect(t, 422, []string{"sa"}, "POST", path, hdrs{tenant: A, key: true}, body)
		if n := m.countRows(ctx, t, `SELECT count(*) FROM identity.users WHERE username = 'hs.mx.common'`); n != 0 {
			t.Fatalf("refused createCommonTenantStudents wrote %d users", n)
		}
		m.ok(t, "sa", "POST", path, hdrs{tenant: common, key: true}, body)
		if n := m.countRows(ctx, t, `SELECT count(*) FROM identity.users WHERE username = 'hs.mx.common' AND primary_tenant_id = $1`, common); n != 1 {
			t.Fatalf("common student rows = %d", n)
		}
		authztest.Cover(t, "createCommonTenantStudents", authztest.CrossTenant, authztest.RoleDenied)
	})

	t.Run("Catalog", func(t *testing.T) {
		// Writes of the global catalog: platform.catalog.write only; a tenant header never turns a tenant role into
		// a catalog writer (R20).
		tenantSide := func(t *testing.T, method, path string, h hdrs, body any) {
			t.Helper()
			ha, hb := h, h
			ha.tenant, hb.tenant = A, B
			m.expect(t, 403, platformOnly, method, path, ha, body)
			m.expect(t, 403, []string{"ad.b"}, method, path, hb, body)
		}
		country := map[string]any{"country_code": "XQ", "name": map[string]any{"vi": "Quoc gia MX", "en": "MX country"}, "default_locale": "vi-VN"}
		tenantSide(t, "POST", "/admin/catalog/countries", hdrs{key: true}, country)
		if n := m.countRows(ctx, t, `SELECT count(*) FROM catalog.countries WHERE country_code = 'XQ'`); n != 0 {
			t.Fatal("a refused createCountry wrote the country")
		}
		m.ok(t, "sa", "POST", "/admin/catalog/countries", hdrs{key: true}, country)
		authztest.Cover(t, "createCountry", authztest.CrossTenant, authztest.RoleDenied)

		cv := version(`SELECT version FROM catalog.countries WHERE country_code = 'XQ'`)
		rename := map[string]any{"name": map[string]any{"vi": "Quoc gia MX 2", "en": "MX country 2"}, "reason": "ma tran quyen"}
		tenantSide(t, "PATCH", "/admin/catalog/countries/XQ", hdrs{ifMatch: cv, json: true}, rename)
		if version(`SELECT version FROM catalog.countries WHERE country_code = 'XQ'`) != cv {
			t.Fatal("a refused updateCountry changed the country")
		}
		m.ok(t, "sa", "PATCH", "/admin/catalog/countries/XQ", hdrs{ifMatch: cv, json: true}, rename)
		authztest.Cover(t, "updateCountry", authztest.CrossTenant, authztest.RoleDenied)

		province := map[string]any{"code": "vn.mx-tinh", "country_code": "VN", "name": map[string]any{"vi": "Tinh MX", "en": "MX province"},
			"short_name": map[string]any{"vi": "MX", "en": "MX"}, "province_type": "province", "effective_from": "2026-07-01"}
		tenantSide(t, "POST", "/admin/catalog/provinces", hdrs{key: true}, province)
		if n := m.countRows(ctx, t, `SELECT count(*) FROM catalog.provinces WHERE code = 'vn.mx-tinh'`); n != 0 {
			t.Fatal("a refused createProvince wrote the province")
		}
		pid := m.ok(t, "sa", "POST", "/admin/catalog/provinces", hdrs{key: true}, province).body["province_id"].(string)
		authztest.Cover(t, "createProvince", authztest.CrossTenant, authztest.RoleDenied)

		pv := version(`SELECT version FROM catalog.provinces WHERE province_id = $1`, pid)
		prename := map[string]any{"name": map[string]any{"vi": "Tinh MX 2", "en": "MX province 2"}, "reason": "ma tran quyen"}
		tenantSide(t, "PATCH", "/admin/catalog/provinces/"+pid, hdrs{ifMatch: pv, json: true}, prename)
		if version(`SELECT version FROM catalog.provinces WHERE province_id = $1`, pid) != pv {
			t.Fatal("a refused updateProvince changed the province")
		}
		m.ok(t, "sa", "PATCH", "/admin/catalog/provinces/"+pid, hdrs{ifMatch: pv, json: true}, prename)
		authztest.Cover(t, "updateProvince", authztest.CrossTenant, authztest.RoleDenied)

		var hanoi string
		if err := m.platform.QueryRowContext(ctx, `SELECT province_id FROM catalog.provinces WHERE code = 'vn.ha-noi'`).Scan(&hanoi); err != nil {
			t.Fatal(err)
		}
		succ := map[string]any{"old_province_id": pid, "new_province_id": hanoi, "effective_date": "2026-12-01", "kind": "merged", "reason": "ma tran quyen"}
		tenantSide(t, "POST", "/admin/catalog/province-successions", hdrs{key: true}, succ)
		if n := m.countRows(ctx, t, `SELECT count(*) FROM catalog.province_successions WHERE old_province_id = $1`, pid); n != 0 {
			t.Fatal("a refused createProvinceSuccession wrote the succession")
		}
		m.ok(t, "sa", "POST", "/admin/catalog/province-successions", hdrs{key: true}, succ)
		authztest.Cover(t, "createProvinceSuccession", authztest.CrossTenant, authztest.RoleDenied)

		// listCountries / listProvinces: any authenticated user; without a token 401, with another tenant's
		// header 403 (the session tenant is never taken from the header alone).
		for _, path := range []string{"/catalog/countries", "/catalog/provinces?country=VN&status=active"} {
			if r := m.do(t, "GET", path, "", nil, nil); r.status != 401 {
				t.Fatalf("%s without a token: %d %s", path, r.status, r.raw)
			}
			m.expect(t, 403, []string{"ad.a", "sc.a"}, "GET", path, inB, nil)
			m.ok(t, "ad.a", "GET", path, inA, nil)
			m.ok(t, "sa", "GET", path, hdrs{}, nil)
		}
		authztest.Cover(t, "listCountries", authztest.CrossTenant, authztest.RoleDenied)
		authztest.Cover(t, "listProvinces", authztest.CrossTenant, authztest.RoleDenied)
	})

	t.Run("CatalogSchools", func(t *testing.T) {
		// listCatalogSchools: staff only; a tenant session sees its tenant (tenant_ids ignored); System Admin
		// without a header needs tenant_ids (CrossTenantScope).
		m.expect(t, 403, []string{"hs.a"}, "GET", "/catalog/schools", inA, nil)
		m.expect(t, 403, []string{"ad.a"}, "GET", "/catalog/schools", inB, nil)
		m.expect(t, 403, []string{"sa"}, "GET", "/catalog/schools", hdrs{}, nil)
		if r := m.ok(t, "ad.b", "GET", "/catalog/schools?tenant_ids="+A, inB, nil); strings.Contains(r.raw, m.a.school) || !strings.Contains(r.raw, m.b.school) {
			t.Fatalf("tenant B with tenant_ids of A: %s", r.raw)
		}
		if r := m.ok(t, "sa", "GET", "/catalog/schools?tenant_ids="+A, hdrs{}, nil); !strings.Contains(r.raw, m.a.school) || strings.Contains(r.raw, m.b.school) {
			t.Fatalf("System Admin tenant_ids=A: %s", r.raw)
		}
		authztest.Cover(t, "listCatalogSchools", authztest.CrossTenant, authztest.RoleDenied)
	})

	t.Run("StudentProfiles", func(t *testing.T) {
		hs := m.users["hs.a"].String()
		other := m.a
		other.school = m.a.otherSchool
		elsewhere := enrolled(ctx, t, m.platform, other, "hs.mx.khac").String()
		stB := enrolled(ctx, t, m.platform, m.b, "hs.mx.b").String()

		// getMyStudentProfile: students only (game_player), in their own tenant.
		m.expect(t, 403, []string{"sa", "ad.a", "sc.a", "nr.a"}, "GET", "/students/me", inA, nil)
		m.expect(t, 403, []string{"hs.a"}, "GET", "/students/me", inB, nil)
		if r := m.ok(t, "hs.a", "GET", "/students/me", inA, nil); !strings.Contains(r.raw, m.a.school) {
			t.Fatalf("own profile: %s", r.raw)
		}
		authztest.Cover(t, "getMyStudentProfile", authztest.CrossTenant, authztest.RoleDenied)

		// getStudentProfile: school.people.read on the student's school; another tenant's student is 404.
		m.expect(t, 403, []string{"am.a", "nr.a", "hs.a"}, "GET", "/students/"+hs, inA, nil)
		m.expect(t, 403, []string{"sc.a"}, "GET", "/students/"+elsewhere, inA, nil)
		m.expect(t, 404, []string{"ad.b"}, "GET", "/students/"+hs, inB, nil)
		m.expect(t, 404, []string{"ad.a", "sc.a"}, "GET", "/students/"+stB, inA, nil)
		m.expect(t, 403, []string{"ad.b"}, "GET", "/students/"+hs, inA, nil)
		m.ok(t, "sc.a", "GET", "/students/"+hs, inA, nil)
		m.ok(t, "ad.a", "GET", "/students/"+elsewhere, inA, nil)
		authztest.Cover(t, "getStudentProfile", authztest.CrossTenant, authztest.RoleDenied)
	})
}
