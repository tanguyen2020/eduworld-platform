//go:build integration

package integration

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/persistence/seed"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
)

// F002 T060 authorization matrix, F012 access control (permission catalogs, roles, user roles, tenant users, the
// session endpoints): the right role is served, every other role gets 403 (R7; the /admin routes and the platform-only
// permissions are never reachable from a tenant role, R20), a resource of another tenant is 404 or refused and never
// listed (R8), and a refused request changes nothing.
func TestAuthzMatrixAccessControl(t *testing.T) {
	ctx := context.Background()
	m := matrixHTTP(ctx, t, "pgd-mx-ac")
	a, b := m.a, m.b
	inA, inB := hdrs{tenant: a.tenant}, hdrs{tenant: b.tenant}
	noTenantRole := []string{"am.a", "nr.a", "hs.a"}
	ifm := func(v any) string { return `W/"` + strconv.FormatInt(int64(v.(float64)), 10) + `"` }
	live := func(table, idCol, id string) int {
		return m.countRows(ctx, t, `SELECT count(*) FROM identity.`+table+` WHERE `+idCol+` = $1 AND deleted_at IS NULL`, id)
	}

	// Permission catalogs: tenant.role.read in the session tenant (never a platform permission), platform.role.read on /admin.
	if r := m.ok(t, "ad.a", "GET", "/tenant/permissions", inA, nil); strings.Contains(r.raw, `"scope_kind":"platform"`) || strings.Contains(r.raw, `"game.`) {
		t.Fatalf("tenant catalog carries platform permissions: %s", r.raw)
	}
	m.ok(t, "sc.a", "GET", "/tenant/permissions", inA, nil)
	m.expect(t, 403, noTenantRole, "GET", "/tenant/permissions", inA, nil)
	m.expect(t, 403, []string{"ad.b"}, "GET", "/tenant/permissions", inA, nil)
	authztest.Cover(t, "listTenantPermissions", authztest.CrossTenant, authztest.RoleDenied)
	m.ok(t, "sa", "GET", "/admin/permissions", hdrs{}, nil)
	m.expect(t, 403, platformOnly, "GET", "/admin/permissions", hdrs{}, nil)
	authztest.Cover(t, "listAllPermissions", authztest.RoleDenied)

	// Custom roles of a tenant (tenant.role.write; tenant.role.read for the School Admin).
	roleBody := func(code, perm string) map[string]any {
		return map[string]any{"code": code, "name": map[string]any{"vi": "Vai trò " + code}, "permission_codes": []string{perm}}
	}
	create := roleBody("gv_mx", "lms.student.read")
	m.expect(t, 403, []string{"sc.a", "am.a", "nr.a", "hs.a"}, "POST", "/tenant/roles", hdrs{tenant: a.tenant, key: true}, create)
	m.expect(t, 403, []string{"ad.b"}, "POST", "/tenant/roles", hdrs{tenant: a.tenant, key: true}, create)
	if n := m.countRows(ctx, t, `SELECT count(*) FROM identity.roles WHERE code = 'gv_mx'`); n != 0 {
		t.Fatalf("a refused create stored %d roles", n)
	}
	r := m.ok(t, "ad.a", "POST", "/tenant/roles", hdrs{tenant: a.tenant, key: true}, create)
	role, ver := r.body["role_id"].(string), r.body["version"]
	if r.body["tenant_id"] != a.tenant {
		t.Fatalf("custom role: %s", r.raw)
	}
	authztest.Cover(t, "createTenantRole", authztest.CrossTenant, authztest.RoleDenied)

	if r = m.ok(t, "ad.a", "GET", "/tenant/roles?limit=100", inA, nil); !strings.Contains(r.raw, role) {
		t.Fatalf("tenant roles of A: %s", r.raw)
	}
	m.ok(t, "sc.a", "GET", "/tenant/roles", inA, nil)
	m.expect(t, 403, noTenantRole, "GET", "/tenant/roles", inA, nil)
	m.expect(t, 403, []string{"ad.b"}, "GET", "/tenant/roles", inA, nil)
	if r = m.ok(t, "ad.b", "GET", "/tenant/roles?limit=100", inB, nil); strings.Contains(r.raw, role) {
		t.Fatalf("tenant B lists the custom role of A: %s", r.raw)
	}
	authztest.Cover(t, "listTenantRoles", authztest.CrossTenant, authztest.RoleDenied)

	m.ok(t, "ad.a", "GET", "/tenant/roles/"+role, inA, nil)
	m.ok(t, "sc.a", "GET", "/tenant/roles/"+role, inA, nil)
	m.expect(t, 403, noTenantRole, "GET", "/tenant/roles/"+role, inA, nil)
	m.expect(t, 404, []string{"ad.b"}, "GET", "/tenant/roles/"+role, inB, nil)
	authztest.Cover(t, "getTenantRole", authztest.CrossTenant, authztest.RoleDenied)

	upd := roleBody("gv_mx", "lms.report.read")
	m.expect(t, 403, []string{"sc.a", "am.a", "nr.a", "hs.a"}, "PATCH", "/tenant/roles/"+role, hdrs{tenant: a.tenant, ifMatch: ifm(ver)}, upd)
	m.expect(t, 403, []string{"ad.b"}, "PATCH", "/tenant/roles/"+role, hdrs{tenant: a.tenant, ifMatch: ifm(ver)}, upd)
	m.expect(t, 404, []string{"ad.b"}, "PATCH", "/tenant/roles/"+role, hdrs{tenant: b.tenant, ifMatch: ifm(ver)}, upd)
	if r = m.ok(t, "ad.a", "GET", "/tenant/roles/"+role, inA, nil); r.body["version"] != ver || strings.Contains(r.raw, "lms.report.read") {
		t.Fatalf("a refused PATCH changed the role: %s", r.raw)
	}
	r = m.ok(t, "ad.a", "PATCH", "/tenant/roles/"+role, hdrs{tenant: a.tenant, ifMatch: ifm(ver)}, upd)
	ver = r.body["version"]
	authztest.Cover(t, "updateTenantRole", authztest.CrossTenant, authztest.RoleDenied)

	del := "/tenant/roles/" + role + "?reason=ma-tran-quyen"
	m.expect(t, 403, []string{"sc.a", "am.a", "nr.a", "hs.a"}, "DELETE", del, hdrs{tenant: a.tenant, ifMatch: ifm(ver)}, nil)
	m.expect(t, 403, []string{"ad.b"}, "DELETE", del, hdrs{tenant: a.tenant, ifMatch: ifm(ver)}, nil)
	m.expect(t, 404, []string{"ad.b"}, "DELETE", del, hdrs{tenant: b.tenant, ifMatch: ifm(ver)}, nil)
	if live("roles", "role_id", role) != 1 {
		t.Fatal("a refused DELETE removed the role")
	}
	m.ok(t, "ad.a", "DELETE", del, hdrs{tenant: a.tenant, ifMatch: ifm(ver)}, nil)
	if live("roles", "role_id", role) != 0 {
		t.Fatal("role still live after DELETE")
	}
	authztest.Cover(t, "deleteTenantRole", authztest.CrossTenant, authztest.RoleDenied)

	// Roles on the platform route (platform.role.read / platform.role.write): System Admin only — a tenant role cannot
	// manage the custom roles of its own tenant there (R20); with X-Tenant-Id the System Admin manages a custom role
	// of that tenant only (another tenant's role → 404).
	m.ok(t, "sa", "GET", "/admin/roles", hdrs{}, nil)
	m.expect(t, 403, platformOnly, "GET", "/admin/roles", hdrs{}, nil)
	authztest.Cover(t, "listPlatformRoles", authztest.RoleDenied)

	pbody := map[string]any{"code": "ops_mx", "name": map[string]any{"vi": "Vận hành MX"}, "role_scope_kind": "platform",
		"permission_codes": []string{"learning_content.read"}}
	tbody := map[string]any{"code": "gv_mx_sa", "name": map[string]any{"vi": "GV MX SA"}, "role_scope_kind": "tenant",
		"permission_codes": []string{"lms.student.read"}}
	m.expect(t, 403, platformOnly, "POST", "/admin/roles", hdrs{key: true}, pbody)
	m.expect(t, 403, []string{"ad.a"}, "POST", "/admin/roles", hdrs{tenant: a.tenant, key: true}, tbody)
	m.expect(t, 403, []string{"ad.b"}, "POST", "/admin/roles", hdrs{tenant: a.tenant, key: true}, tbody)
	if n := m.countRows(ctx, t, `SELECT count(*) FROM identity.roles WHERE code IN ('ops_mx', 'gv_mx_sa')`); n != 0 {
		t.Fatalf("a refused create stored %d roles", n)
	}
	r = m.ok(t, "sa", "POST", "/admin/roles", hdrs{key: true}, pbody)
	prole, pver := r.body["role_id"].(string), r.body["version"]
	r = m.ok(t, "sa", "POST", "/admin/roles", hdrs{tenant: a.tenant, key: true}, tbody)
	arole, aver := r.body["role_id"].(string), r.body["version"]
	if r.body["tenant_id"] != a.tenant {
		t.Fatalf("custom role of A by the System Admin: %s", r.raw)
	}
	m.ok(t, "ad.a", "GET", "/tenant/roles/"+arole, inA, nil)
	m.expect(t, 404, []string{"ad.b"}, "GET", "/tenant/roles/"+arole, inB, nil)
	authztest.Cover(t, "createPlatformRole", authztest.CrossTenant, authztest.RoleDenied)

	m.ok(t, "sa", "GET", "/admin/roles/"+prole, hdrs{}, nil)
	m.ok(t, "sa", "GET", "/admin/roles/"+arole, hdrs{}, nil)
	m.expect(t, 403, platformOnly, "GET", "/admin/roles/"+prole, hdrs{}, nil)
	m.expect(t, 403, []string{"ad.a", "ad.b"}, "GET", "/admin/roles/"+arole, hdrs{}, nil)
	authztest.Cover(t, "getPlatformRole", authztest.CrossTenant, authztest.RoleDenied)

	pupd := map[string]any{"code": "ops_mx", "name": map[string]any{"vi": "Vận hành MX 2"}, "role_scope_kind": "platform",
		"permission_codes": []string{"learning_content.read", "curriculum.read"}, "reason": "ma tran quyen"}
	tupd := map[string]any{"code": "gv_mx_sa", "name": map[string]any{"vi": "GV MX SA 2"}, "role_scope_kind": "tenant",
		"permission_codes": []string{"lms.report.read"}, "reason": "ma tran quyen"}
	m.expect(t, 403, platformOnly, "PATCH", "/admin/roles/"+prole, hdrs{ifMatch: ifm(pver)}, pupd)
	// R26: the permission before the body — an invalid reason (valid against the contract) is 403 for them, 422 for sa.
	pbad := map[string]any{"code": "ops_mx", "name": map[string]any{"vi": "Vận hành MX 2"}, "role_scope_kind": "platform",
		"permission_codes": []string{"learning_content.read"}, "reason": "   "}
	m.expect(t, 403, platformOnly, "PATCH", "/admin/roles/"+prole, hdrs{ifMatch: ifm(pver)}, pbad)
	m.expect(t, 422, []string{"sa"}, "PATCH", "/admin/roles/"+prole, hdrs{ifMatch: ifm(pver)}, pbad)
	m.expect(t, 403, []string{"ad.a"}, "PATCH", "/admin/roles/"+arole, hdrs{tenant: a.tenant, ifMatch: ifm(aver)}, tupd)
	m.expect(t, 404, []string{"sa"}, "PATCH", "/admin/roles/"+arole, hdrs{tenant: b.tenant, ifMatch: ifm(aver)}, tupd)
	if r = m.ok(t, "sa", "GET", "/admin/roles/"+arole, hdrs{}, nil); r.body["version"] != aver || r.body["version"] == nil {
		t.Fatalf("a refused PATCH changed the role of A: %s", r.raw)
	}
	m.ok(t, "sa", "PATCH", "/admin/roles/"+prole, hdrs{ifMatch: ifm(pver)}, pupd)
	r = m.ok(t, "sa", "PATCH", "/admin/roles/"+arole, hdrs{tenant: a.tenant, ifMatch: ifm(aver)}, tupd)
	aver = r.body["version"]
	authztest.Cover(t, "updatePlatformRole", authztest.CrossTenant, authztest.RoleDenied)

	pdel := "/admin/roles/" + prole + "?reason=ma-tran-quyen"
	adel := "/admin/roles/" + arole + "?reason=ma-tran-quyen"
	r = m.ok(t, "sa", "GET", "/admin/roles/"+prole, hdrs{}, nil)
	m.expect(t, 403, platformOnly, "DELETE", pdel, hdrs{ifMatch: ifm(r.body["version"])}, nil)
	badDel := "/admin/roles/" + prole + "?reason=%20%20%20" // blank reason: 403 without the permission (R26), 422 with it
	m.expect(t, 403, platformOnly, "DELETE", badDel, hdrs{ifMatch: ifm(r.body["version"])}, nil)
	m.expect(t, 422, []string{"sa"}, "DELETE", badDel, hdrs{ifMatch: ifm(r.body["version"])}, nil)
	m.expect(t, 403, []string{"ad.a"}, "DELETE", adel, hdrs{tenant: a.tenant, ifMatch: ifm(aver)}, nil)
	m.expect(t, 404, []string{"sa"}, "DELETE", adel, hdrs{tenant: b.tenant, ifMatch: ifm(aver)}, nil)
	if live("roles", "role_id", prole) != 1 || live("roles", "role_id", arole) != 1 {
		t.Fatal("a refused DELETE removed a role")
	}
	m.ok(t, "sa", "DELETE", pdel, hdrs{ifMatch: ifm(r.body["version"])}, nil)
	authztest.Cover(t, "deletePlatformRole", authztest.CrossTenant, authztest.RoleDenied)

	// User roles of the tenant (tenant.user_role.write; tenant.user.read lists): a tenant-wide grant by the Tenant Admin;
	// another tenant cannot hand out A's custom role nor a role at A's school, and never lists A's grants.
	gv := staffUser(ctx, t, m.env, "gv.mx.a", &a.tenant)
	grant := map[string]any{"user_id": gv.String(), "role_id": seed.RoleID("academic_manager").String(), "scope_type": "tenant"}
	m.expect(t, 403, []string{"sc.a", "am.a", "nr.a", "hs.a"}, "POST", "/tenant/user-roles", hdrs{tenant: a.tenant, key: true}, grant)
	m.expect(t, 403, []string{"ad.b"}, "POST", "/tenant/user-roles", hdrs{tenant: a.tenant, key: true}, grant)
	gvB := staffUser(ctx, t, m.env, "gv.mx.b", &b.tenant)
	m.expect(t, 422, []string{"ad.b"}, "POST", "/tenant/user-roles", hdrs{tenant: b.tenant, key: true},
		map[string]any{"user_id": gvB.String(), "role_id": arole, "scope_type": "tenant"})
	m.expect(t, 422, []string{"ad.b"}, "POST", "/tenant/user-roles", hdrs{tenant: b.tenant, key: true},
		map[string]any{"user_id": gvB.String(), "role_id": seed.RoleID("school_admin").String(), "scope_type": "school", "scope_id": a.school})
	if n := m.countRows(ctx, t, `SELECT count(*) FROM identity.user_roles WHERE user_id IN ($1, $2)`, gv, gvB); n != 0 {
		t.Fatalf("a refused grant stored %d user roles", n)
	}
	r = m.ok(t, "ad.a", "POST", "/tenant/user-roles", hdrs{tenant: a.tenant, key: true}, grant)
	ur := r.body["user_role_id"].(string)
	authztest.Cover(t, "grantTenantUserRole", authztest.CrossTenant, authztest.RoleDenied)

	if r = m.ok(t, "ad.a", "GET", "/tenant/user-roles?limit=100", inA, nil); !strings.Contains(r.raw, ur) {
		t.Fatalf("user roles of A: %s", r.raw)
	}
	m.ok(t, "sc.a", "GET", "/tenant/user-roles", inA, nil)
	m.expect(t, 403, noTenantRole, "GET", "/tenant/user-roles", inA, nil)
	m.expect(t, 403, []string{"ad.b"}, "GET", "/tenant/user-roles", inA, nil)
	if r = m.ok(t, "ad.b", "GET", "/tenant/user-roles?limit=100", inB, nil); strings.Contains(r.raw, ur) || strings.Contains(r.raw, a.tenant) {
		t.Fatalf("tenant B lists user roles of A: %s", r.raw)
	}
	authztest.Cover(t, "listTenantUserRoles", authztest.CrossTenant, authztest.RoleDenied)

	revoke := "/tenant/user-roles/" + ur + "?reason=ma-tran-quyen"
	m.expect(t, 403, noTenantRole, "DELETE", revoke, inA, nil)
	blankRevoke := "/tenant/user-roles/" + ur + "?reason=%20%20%20" // blank reason: 403 without the permission (R26), 422 with it
	m.expect(t, 403, noTenantRole, "DELETE", blankRevoke, inA, nil)
	m.expect(t, 422, []string{"ad.a"}, "DELETE", blankRevoke, inA, nil)
	m.expect(t, 404, []string{"sc.a"}, "DELETE", revoke, inA, nil) // a tenant-wide grant is outside the School Admin's school
	m.expect(t, 403, []string{"ad.b"}, "DELETE", revoke, inA, nil)
	m.expect(t, 404, []string{"ad.b"}, "DELETE", revoke, inB, nil)
	if live("user_roles", "user_role_id", ur) != 1 {
		t.Fatal("a refused revoke removed the user role")
	}
	m.ok(t, "ad.a", "DELETE", revoke, inA, nil)
	if live("user_roles", "user_role_id", ur) != 0 {
		t.Fatal("user role still live after revoke")
	}
	authztest.Cover(t, "revokeTenantUserRole", authztest.CrossTenant, authztest.RoleDenied)

	// User roles of a school (tenant.user_role.write on the school): the School Admin of the school hands out roles it holds.
	gv2 := staffUser(ctx, t, m.env, "gv.mx.a2", &a.tenant)
	sgrant := map[string]any{"user_id": gv2.String(), "role_id": seed.RoleID("school_admin").String(), "scope_type": "school"}
	spath := "/schools/" + a.school + "/user-roles"
	m.expect(t, 403, noTenantRole, "POST", spath, hdrs{tenant: a.tenant, key: true}, sgrant)
	m.expect(t, 403, []string{"sc.a"}, "POST", "/schools/"+a.otherSchool+"/user-roles", hdrs{tenant: a.tenant, key: true}, sgrant)
	m.expect(t, 403, []string{"ad.b"}, "POST", spath, hdrs{tenant: a.tenant, key: true}, sgrant)
	m.expect(t, 422, []string{"ad.b"}, "POST", spath, hdrs{tenant: b.tenant, key: true},
		map[string]any{"user_id": gvB.String(), "role_id": seed.RoleID("school_admin").String(), "scope_type": "school"})
	if n := m.countRows(ctx, t, `SELECT count(*) FROM identity.user_roles WHERE user_id IN ($1, $2)`, gv2, gvB); n != 0 {
		t.Fatalf("a refused school grant stored %d user roles", n)
	}
	r = m.ok(t, "sc.a", "POST", spath, hdrs{tenant: a.tenant, key: true}, sgrant)
	sur := r.body["user_role_id"].(string)
	authztest.Cover(t, "grantSchoolUserRole", authztest.CrossTenant, authztest.RoleDenied)

	if r = m.ok(t, "sc.a", "GET", spath+"?limit=100", inA, nil); !strings.Contains(r.raw, sur) {
		t.Fatalf("school user roles: %s", r.raw)
	}
	m.ok(t, "ad.a", "GET", spath, inA, nil)
	m.expect(t, 403, noTenantRole, "GET", spath, inA, nil)
	m.expect(t, 403, []string{"sc.a"}, "GET", "/schools/"+a.otherSchool+"/user-roles", inA, nil)
	m.expect(t, 403, []string{"ad.b"}, "GET", spath, inA, nil)
	if r = m.call(t, "ad.b", "GET", spath+"?limit=100", inB, nil); (r.status != 200 && r.status != 404) || strings.Contains(r.raw, sur) {
		t.Fatalf("tenant B reads the school user roles of A: %d %s", r.status, r.raw)
	}
	authztest.Cover(t, "listSchoolUserRoles", authztest.CrossTenant, authztest.RoleDenied)

	// User roles on the platform route (platform.user_role.write): System Admin only; with X-Tenant-Id a grant of that
	// tenant, revoked only inside that tenant.
	m.ok(t, "sa", "GET", "/admin/user-roles", hdrs{}, nil)
	m.expect(t, 403, platformOnly, "GET", "/admin/user-roles", hdrs{}, nil)
	authztest.Cover(t, "listAllUserRoles", authztest.RoleDenied)

	ops := staffUser(ctx, t, m.env, "ops.mx", nil)
	pgrant := map[string]any{"user_id": ops.String(), "role_id": seed.RoleID("content_reviewer").String(), "scope_type": "platform"}
	agrant := map[string]any{"user_id": gv.String(), "role_id": seed.RoleID("academic_manager").String(), "scope_type": "tenant"}
	m.expect(t, 403, platformOnly, "POST", "/admin/user-roles", hdrs{key: true}, pgrant)
	m.expect(t, 403, []string{"ad.a"}, "POST", "/admin/user-roles", hdrs{tenant: a.tenant, key: true}, agrant)
	m.expect(t, 403, []string{"ad.b"}, "POST", "/admin/user-roles", hdrs{tenant: a.tenant, key: true}, agrant)
	if n := m.countRows(ctx, t, `SELECT count(*) FROM identity.user_roles WHERE user_id = $1`, ops); n != 0 {
		t.Fatalf("a refused platform grant stored %d user roles", n)
	}
	r = m.ok(t, "sa", "POST", "/admin/user-roles", hdrs{key: true}, pgrant)
	pur := r.body["user_role_id"].(string)
	r = m.ok(t, "sa", "POST", "/admin/user-roles", hdrs{tenant: a.tenant, key: true}, agrant)
	aur := r.body["user_role_id"].(string)
	if r.body["tenant_id"] != a.tenant {
		t.Fatalf("grant of the System Admin in A: %s", r.raw)
	}
	authztest.Cover(t, "grantPlatformUserRole", authztest.CrossTenant, authztest.RoleDenied)

	m.expect(t, 403, platformOnly, "DELETE", "/admin/user-roles/"+pur+"?reason=ma-tran-quyen", hdrs{}, nil)
	m.expect(t, 403, []string{"ad.a"}, "DELETE", "/admin/user-roles/"+aur+"?reason=ma-tran-quyen", inA, nil)
	m.expect(t, 404, []string{"sa"}, "DELETE", "/admin/user-roles/"+aur+"?reason=ma-tran-quyen", inB, nil)
	m.expect(t, 404, []string{"sa"}, "DELETE", "/admin/user-roles/"+aur+"?reason=ma-tran-quyen", hdrs{}, nil) // a tenant grant is not a platform grant
	if live("user_roles", "user_role_id", pur) != 1 || live("user_roles", "user_role_id", aur) != 1 {
		t.Fatal("a refused revoke removed a user role")
	}
	m.ok(t, "sa", "DELETE", "/admin/user-roles/"+pur+"?reason=ma-tran-quyen", hdrs{}, nil)
	m.ok(t, "sa", "DELETE", "/admin/user-roles/"+aur+"?reason=ma-tran-quyen", inA, nil)
	authztest.Cover(t, "revokePlatformUserRole", authztest.CrossTenant, authztest.RoleDenied)

	// Tenant users (tenant.user.read / tenant.user.write): staff of the session tenant only.
	if r = m.ok(t, "ad.a", "GET", "/tenant/users?limit=100", inA, nil); !strings.Contains(r.raw, "gv.mx.a") {
		t.Fatalf("users of A: %s", r.raw)
	}
	m.ok(t, "sc.a", "GET", "/tenant/users", inA, nil)
	m.expect(t, 403, noTenantRole, "GET", "/tenant/users", inA, nil)
	m.expect(t, 403, []string{"ad.b"}, "GET", "/tenant/users", inA, nil)
	if r = m.ok(t, "ad.b", "GET", "/tenant/users?limit=100", inB, nil); strings.Contains(r.raw, "gv.mx.a") || strings.Contains(r.raw, gv.String()) {
		t.Fatalf("tenant B lists users of A: %s", r.raw)
	}
	authztest.Cover(t, "listTenantUsers", authztest.CrossTenant, authztest.RoleDenied)

	newUser := func(name, role string) map[string]any {
		return map[string]any{"username": name, "email": name + "@test.vn", "display_name": "GV " + name, "user_type": "staff",
			"initial_user_roles": []map[string]any{{"role_id": role, "scope_type": "tenant"}}}
	}
	nu := newUser("gv.mx.new", seed.RoleID("academic_manager").String())
	m.expect(t, 403, []string{"sc.a", "am.a", "nr.a", "hs.a"}, "POST", "/tenant/users", hdrs{tenant: a.tenant, key: true}, nu)
	m.expect(t, 403, []string{"ad.b"}, "POST", "/tenant/users", hdrs{tenant: a.tenant, key: true}, nu)
	m.expect(t, 422, []string{"ad.b"}, "POST", "/tenant/users", hdrs{tenant: b.tenant, key: true}, newUser("gv.mx.newb", arole))
	if n := m.countRows(ctx, t, `SELECT count(*) FROM identity.users WHERE username IN ('gv.mx.new', 'gv.mx.newb')`); n != 0 {
		t.Fatalf("a refused create stored %d users", n)
	}
	if r = m.ok(t, "ad.a", "POST", "/tenant/users", hdrs{tenant: a.tenant, key: true}, nu); r.body["primary_tenant_id"] != nil && r.body["primary_tenant_id"] != a.tenant {
		t.Fatalf("created user: %s", r.raw)
	}
	if n := m.countRows(ctx, t, `SELECT count(*) FROM identity.users WHERE username = 'gv.mx.new' AND primary_tenant_id = $1`, a.tenant); n != 1 {
		t.Fatalf("created user in A: %d", n)
	}
	authztest.Cover(t, "createTenantUser", authztest.CrossTenant, authztest.RoleDenied)

	var uver int64
	if err := m.platform.QueryRowContext(ctx, `SELECT version FROM identity.users WHERE user_id = $1`, gv).Scan(&uver); err != nil {
		t.Fatal(err)
	}
	uifm := `W/"` + strconv.FormatInt(uver, 10) + `"`
	rename := map[string]any{"display_name": "GV MX đổi tên"}
	m.expect(t, 403, []string{"sc.a", "am.a", "nr.a", "hs.a"}, "PATCH", "/tenant/users/"+gv.String(), hdrs{tenant: a.tenant, ifMatch: uifm}, rename)
	m.expect(t, 403, []string{"ad.b"}, "PATCH", "/tenant/users/"+gv.String(), hdrs{tenant: a.tenant, ifMatch: uifm}, rename)
	m.expect(t, 404, []string{"ad.b"}, "PATCH", "/tenant/users/"+gv.String(), hdrs{tenant: b.tenant, ifMatch: uifm}, rename)
	if n := m.countRows(ctx, t, `SELECT count(*) FROM identity.users WHERE user_id = $1 AND version = $2`, gv, uver); n != 1 {
		t.Fatal("a refused PATCH changed the user")
	}
	m.ok(t, "ad.a", "PATCH", "/tenant/users/"+gv.String(), hdrs{tenant: a.tenant, ifMatch: uifm}, rename)
	authztest.Cover(t, "updateTenantUser", authztest.CrossTenant, authztest.RoleDenied)

	// Session endpoints: portal staff only (a student is refused), the session tenant of X-Tenant-Id only (another
	// tenant 403), never a platform-only permission in a tenant session.
	if r = m.ok(t, "ad.a", "GET", "/auth/me", inA, nil); r.body["user_id"] != m.users["ad.a"].String() || !strings.Contains(r.raw, a.tenant) ||
		strings.Contains(r.raw, b.tenant) {
		t.Fatalf("getMe of A: %s", r.raw)
	}
	m.ok(t, "sa", "GET", "/auth/me", hdrs{}, nil)
	m.expect(t, 403, []string{"hs.a"}, "GET", "/auth/me", inA, nil)
	m.expect(t, 403, []string{"ad.a"}, "GET", "/auth/me", inB, nil)
	authztest.Cover(t, "getMe", authztest.CrossTenant, authztest.RoleDenied)

	if r = m.ok(t, "ad.a", "GET", "/me/permissions", inA, nil); strings.Contains(r.raw, `"platform.`) || strings.Contains(r.raw, `"game.`) ||
		!strings.Contains(r.raw, "tenant.settings.write") {
		t.Fatalf("permissions of the Tenant Admin of A: %s", r.raw)
	}
	if r = m.ok(t, "sa", "GET", "/me/permissions", hdrs{}, nil); !strings.Contains(r.raw, `"platform.`) {
		t.Fatalf("permissions of the System Admin: %s", r.raw)
	}
	m.expect(t, 403, []string{"hs.a"}, "GET", "/me/permissions", inA, nil)
	m.expect(t, 403, []string{"ad.a"}, "GET", "/me/permissions", inB, nil)
	authztest.Cover(t, "getMyPermissions", authztest.CrossTenant, authztest.RoleDenied)

	if r = m.ok(t, "ad.a", "GET", "/me/tenants", hdrs{}, nil); !strings.Contains(r.raw, a.tenant) || strings.Contains(r.raw, b.tenant) {
		t.Fatalf("tenants of the Tenant Admin of A: %s", r.raw)
	}
	m.expect(t, 403, []string{"nr.a"}, "GET", "/me/tenants", hdrs{}, nil)
	authztest.Cover(t, "listMyTenants", authztest.RoleDenied)
}
