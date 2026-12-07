//go:build integration

package integration

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
)

// F002 T060 authorization matrix, F015 settings, feature flags, menu catalog and audit logs: the right role is served,
// every other role gets 403 (R7; platform settings are never reachable from a tenant role, R20), and tenant data stays
// in its tenant (R8: X-Tenant-Id of another tenant 403, a school of another tenant 404, B never sees A's values).
func TestAuthzMatrixSettings(t *testing.T) {
	ctx := context.Background()
	m := matrixHTTP(ctx, t, "pgd-mx-set")
	a, b := m.a, m.b
	inA, inB := hdrs{tenant: a.tenant}, hdrs{tenant: b.tenant}

	// Platform settings (platform.settings.write): read and written by platform staff holding it, outside any tenant.
	// Cross-tenant: a tenant session never writes them — neither a tenant role in its tenant, nor another tenant's
	// admin naming A, nor the System Admin inside a tenant (X-Tenant-Id) — and a refused write changes nothing.
	type platformSetting struct {
		id, path string
		put      map[string]any
		field    string // a field of the answer changed by put
		want     any
		bad      map[string]any // valid against the contract, refused by the use case (422 for the System Admin)
	}
	for _, s := range []platformSetting{
		{"ChatRetentionSettings", "/admin/settings/chat-retention", map[string]any{"gameplay_chat_retention_days": 30, "ephemeral_retention_hours": 24,
			"allow_tenant_override": true, "reason": "ma trận quyền"}, "gameplay_chat_retention_days", float64(30),
			map[string]any{"gameplay_chat_retention_days": 30, "ephemeral_retention_hours": 24, "allow_tenant_override": true, "reason": "   "}},
		{"PlatformCurfewSettings", "/admin/settings/curfew", map[string]any{"start": "21:00", "end": "06:30", "reason": "ma trận quyền"}, "start", "21:00",
			map[string]any{"start": "21:00", "end": "21:00", "reason": "ma trận quyền"}},
		{"SelfRegistrationSettings", "/admin/settings/self-registration", map[string]any{"enabled": false, "reason": "ma trận quyền"}, "enabled", false,
			map[string]any{"enabled": false, "reason": "   "}},
		{"StudentCleanupSettings", "/admin/settings/student-cleanup", map[string]any{"default_days": 200, "notice_days": 14, "allow_tenant_override": true,
			"approval_threshold_percent": 10, "reason": "ma trận quyền"}, "default_days", float64(200),
			map[string]any{"default_days": 200, "notice_days": 14, "allow_tenant_override": true, "approval_threshold_percent": 10, "reason": "   "}},
	} {
		before := m.ok(t, "sa", "GET", s.path, hdrs{}, nil)
		m.expect(t, 403, platformOnly, "GET", s.path, hdrs{}, nil)
		v0 := etagOf(t, before)
		m.expect(t, 403, platformOnly, "PUT", s.path, hdrs{ifMatch: v0}, s.put)
		// R26: the permission is checked before the body — a caller without it gets 403 for an invalid body too, never
		// the validation answer the System Admin gets.
		m.expect(t, 403, platformOnly, "PUT", s.path, hdrs{ifMatch: v0}, s.bad)
		m.expect(t, 422, []string{"sa"}, "PUT", s.path, hdrs{ifMatch: v0}, s.bad)
		m.expect(t, 403, []string{"ad.a", "sc.a"}, "PUT", s.path, hdrs{tenant: a.tenant, ifMatch: v0}, s.put)
		m.expect(t, 403, []string{"ad.b"}, "PUT", s.path, hdrs{tenant: a.tenant, ifMatch: v0}, s.put)
		if strings.Contains(s.path, "chat-retention") || strings.Contains(s.path, "student-cleanup") { // X-Tenant-Id optional in the spec
			m.expect(t, 403, []string{"sa"}, "PUT", s.path, hdrs{tenant: a.tenant, ifMatch: v0}, s.put)
		}
		if r := m.ok(t, "sa", "GET", s.path, hdrs{}, nil); etagOf(t, r) != v0 {
			t.Fatalf("%s: a refused PUT changed the setting: %s", s.id, r.raw)
		}
		m.ok(t, "sa", "PUT", s.path, hdrs{ifMatch: v0}, s.put)
		if r := m.ok(t, "sa", "GET", s.path, hdrs{}, nil); r.body[s.field] != s.want {
			t.Fatalf("%s after PUT: %s", s.id, r.raw)
		}
	}
	authztest.Cover(t, "getChatRetentionSettings", authztest.RoleDenied)
	authztest.Cover(t, "putChatRetentionSettings", authztest.CrossTenant, authztest.RoleDenied)
	authztest.Cover(t, "getPlatformCurfewSettings", authztest.RoleDenied)
	authztest.Cover(t, "putPlatformCurfewSettings", authztest.RoleDenied)
	authztest.Cover(t, "getSelfRegistrationSettings", authztest.RoleDenied)
	authztest.Cover(t, "putSelfRegistrationSettings", authztest.RoleDenied)
	authztest.Cover(t, "getStudentCleanupSettings", authztest.RoleDenied)
	authztest.Cover(t, "putStudentCleanupSettings", authztest.CrossTenant, authztest.RoleDenied)

	// Tenant settings (tenant.settings.read/write): the Tenant Admin of the session tenant only.
	r := m.ok(t, "ad.a", "GET", "/tenant/settings", inA, nil)
	etag := etagOf(t, r)
	m.expect(t, 403, []string{"sc.a", "am.a", "nr.a", "hs.a"}, "GET", "/tenant/settings", inA, nil)
	m.expect(t, 403, []string{"ad.b"}, "GET", "/tenant/settings", inA, nil)
	patch := map[string]any{"default_locale": "en-US"}
	m.expect(t, 403, []string{"sc.a", "am.a", "nr.a", "hs.a"}, "PATCH", "/tenant/settings", hdrs{tenant: a.tenant, ifMatch: etag, patch: true}, patch)
	m.expect(t, 403, []string{"ad.b"}, "PATCH", "/tenant/settings", hdrs{tenant: a.tenant, ifMatch: etag, patch: true}, patch)
	if r = m.ok(t, "ad.a", "GET", "/tenant/settings", inA, nil); etagOf(t, r) != etag || r.body["default_locale"] == "en-US" {
		t.Fatalf("a refused PATCH changed the tenant settings: %s", r.raw)
	}
	m.ok(t, "ad.a", "PATCH", "/tenant/settings", hdrs{tenant: a.tenant, ifMatch: etag, patch: true}, patch)
	if r = m.ok(t, "ad.a", "GET", "/tenant/settings", inA, nil); r.body["default_locale"] != "en-US" {
		t.Fatalf("tenant settings of A: %s", r.raw)
	}
	if r = m.ok(t, "ad.b", "GET", "/tenant/settings", inB, nil); r.body["default_locale"] == "en-US" {
		t.Fatalf("tenant B reads the settings of A: %s", r.raw)
	}
	authztest.Cover(t, "getTenantSettings", authztest.CrossTenant, authztest.RoleDenied)
	authztest.Cover(t, "updateTenantSettings", authztest.CrossTenant, authztest.RoleDenied)

	// School settings (school.settings.read/write on that school): Tenant Admin and the School Admin of the school;
	// the School Admin of another school 403, a school of another tenant 404.
	path := "/schools/" + a.school + "/settings"
	m.ok(t, "sc.a", "GET", path, inA, nil)
	r = m.ok(t, "ad.a", "GET", path, inA, nil)
	etag = etagOf(t, r)
	m.expect(t, 403, []string{"am.a", "nr.a", "hs.a"}, "GET", path, inA, nil)
	m.expect(t, 403, []string{"sc.a"}, "GET", "/schools/"+a.otherSchool+"/settings", inA, nil)
	m.expect(t, 404, []string{"ad.b"}, "GET", path, inB, nil)
	m.expect(t, 403, []string{"ad.b"}, "GET", path, inA, nil)
	spatch := map[string]any{"school_leaderboard_enabled": false}
	m.expect(t, 403, []string{"am.a", "nr.a", "hs.a"}, "PATCH", path, hdrs{tenant: a.tenant, ifMatch: etag, patch: true}, spatch)
	m.expect(t, 403, []string{"sc.a"}, "PATCH", "/schools/"+a.otherSchool+"/settings", hdrs{tenant: a.tenant, ifMatch: etag, patch: true}, spatch)
	m.expect(t, 404, []string{"ad.b"}, "PATCH", path, hdrs{tenant: b.tenant, ifMatch: etag, patch: true}, spatch)
	if r = m.ok(t, "ad.a", "GET", path, inA, nil); etagOf(t, r) != etag {
		t.Fatalf("a refused PATCH changed the school settings: %s", r.raw)
	}
	if r = m.ok(t, "sc.a", "PATCH", path, hdrs{tenant: a.tenant, ifMatch: etag, patch: true}, spatch); r.body["school_leaderboard_enabled"] != false {
		t.Fatalf("school settings PATCH: %s", r.raw)
	}
	authztest.Cover(t, "getSchoolSettings", authztest.CrossTenant, authztest.RoleDenied)
	authztest.Cover(t, "updateSchoolSettings", authztest.CrossTenant, authztest.RoleDenied)

	// Feature flags and the menu catalog (platform.feature_flag.write): platform staff holding it only; a tenant session
	// does not switch a flag of its own tenant (R20) and another tenant's admin cannot name A.
	var menu string
	if err := m.platform.QueryRowContext(ctx, `SELECT item_key FROM platform.portal_menu_catalog WHERE item_kind = 'menu' AND can_disable
		AND deleted_at IS NULL ORDER BY item_key LIMIT 1`).Scan(&menu); err != nil {
		t.Fatal(err)
	}
	m.ok(t, "sa", "GET", "/admin/feature-flags?flag_kind=menu", hdrs{}, nil)
	m.expect(t, 403, platformOnly, "GET", "/admin/feature-flags?flag_kind=menu", hdrs{}, nil)
	m.ok(t, "sa", "GET", "/admin/portal-menu-catalog?tenant_id="+a.tenant, hdrs{}, nil)
	m.expect(t, 403, platformOnly, "GET", "/admin/portal-menu-catalog?tenant_id="+a.tenant, hdrs{}, nil)
	flag := map[string]any{"scope": "tenant", "state": "disabled", "reason": "ma trận quyền"}
	m.expect(t, 403, platformOnly, "PUT", "/admin/feature-flags/"+menu, hdrs{tenant: a.tenant, ifMatch: `W/"0"`}, flag)
	m.expect(t, 403, []string{"ad.b"}, "PUT", "/admin/feature-flags/"+menu, hdrs{tenant: a.tenant, ifMatch: `W/"0"`}, flag)
	if n := m.countRows(ctx, t, `SELECT count(*) FROM platform.feature_flags WHERE flag_key = $1 AND deleted_at IS NULL`, menu); n != 0 {
		t.Fatalf("a refused PUT stored the flag (%d rows)", n)
	}
	if r = m.ok(t, "sa", "PUT", "/admin/feature-flags/"+menu, hdrs{tenant: a.tenant, ifMatch: `W/"0"`}, flag); r.body["effective_enabled"] != false {
		t.Fatalf("put flag: %s", r.raw)
	}
	// B keeps the menu: the flag of A is not applied to another tenant.
	if r = m.ok(t, "sa", "GET", "/admin/portal-menu-catalog?tenant_id="+b.tenant, hdrs{}, nil); menuEnabled(r.body, menu) != true {
		t.Fatalf("the flag of A applies to B: %s", r.raw)
	}
	authztest.Cover(t, "listFeatureFlags", authztest.RoleDenied)
	authztest.Cover(t, "putFeatureFlag", authztest.CrossTenant, authztest.RoleDenied)
	authztest.Cover(t, "listPortalMenuCatalog", authztest.RoleDenied)

	// Audit logs: platform.audit.read on /admin (platform staff), tenant.audit.read on /tenant (Tenant Admin, School
	// Admin for its school); a row of A is never listed in B.
	aRow := auditRow(ctx, t, m.env, &a.tenant, &a.school, "user.locked")
	window := "from=" + time.Now().Add(-24*time.Hour).UTC().Format(time.RFC3339) + "&to=" + time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
	m.ok(t, "sa", "GET", "/admin/audit-logs?"+window, hdrs{}, nil)
	m.expect(t, 403, platformOnly, "GET", "/admin/audit-logs?"+window, hdrs{}, nil)
	if r = m.ok(t, "ad.a", "GET", "/tenant/audit-logs?"+window, inA, nil); !strings.Contains(r.raw, aRow.String()) {
		t.Fatalf("tenant audit of A: %s", r.raw)
	}
	m.ok(t, "sc.a", "GET", "/tenant/audit-logs?"+window, inA, nil)
	m.expect(t, 403, []string{"am.a", "nr.a", "hs.a"}, "GET", "/tenant/audit-logs?"+window, inA, nil)
	m.expect(t, 403, []string{"ad.b"}, "GET", "/tenant/audit-logs?"+window, inA, nil)
	if r = m.ok(t, "ad.b", "GET", "/tenant/audit-logs?"+window, inB, nil); strings.Contains(r.raw, aRow.String()) {
		t.Fatalf("tenant B lists an audit row of A: %s", r.raw)
	}
	authztest.Cover(t, "listPlatformAuditLogs", authztest.RoleDenied)
	authztest.Cover(t, "listTenantAuditLogs", authztest.CrossTenant, authztest.RoleDenied)
}
