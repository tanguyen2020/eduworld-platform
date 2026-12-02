//go:build integration

package integration

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/persistence/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx/httpxtest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
)

// F141 (FR-LMS-014): the feature flag learning.school_assignments_in_game — seeded off by the migration (AC-02), only
// a System Admin changes it with reason + If-Match + audit (AC-10, AC-11), per tenant (AC-12), read by the bootstrap
// and getMyPermissions.feature_flags (AC-01, AC-13, AC-15) — TC-LMS-002, TC-TEN-001, TC-TEN-004.
func TestSchoolAssignmentsFlag(t *testing.T) {
	ctx := context.Background()
	e := setup(ctx, t)
	h, idp := realAuthHTTP(ctx, t, e)
	a := seedTenant(ctx, t, e.platform, "pgd-f141-a")
	b := seedTenant(ctx, t, e.platform, "pgd-f141-b")
	iss := idp.Issuer()
	portalUser(ctx, t, e, iss, "sa.f141", "system_admin", nil, "platform", nil)
	portalUser(ctx, t, e, iss, "ad.donvi.f141", "tenant_admin", &a.tenant, "tenant", nil)
	portalUser(ctx, t, e, iss, "ad.truong.f141", "school_admin", &a.tenant, "school", &a.school)
	portalUser(ctx, t, e, iss, "ca.f141", "content_admin", nil, "platform", nil)
	portalUser(ctx, t, e, iss, "ad.truong.f141b", "school_admin", &b.tenant, "school", &b.school)
	now := time.Now()
	sa := idp.Token("sub-sa.f141", httpxtest.PortalClient, now)
	ta := idp.Token("sub-ad.donvi.f141", httpxtest.PortalClient, now)
	sch := idp.Token("sub-ad.truong.f141", httpxtest.PortalClient, now)
	ca := idp.Token("sub-ca.f141", httpxtest.PortalClient, now)
	schB := idp.Token("sub-ad.truong.f141b", httpxtest.PortalClient, now)
	const key = read.SchoolAssignmentsFlag
	path := "/admin/feature-flags/" + key

	// AC-02: the migration seeded the row off with no tenant override; it is listed (not "no row = on").
	var kind, overrides string
	var def bool
	var version int
	if err := e.platform.QueryRowContext(ctx, `SELECT flag_kind, default_enabled, tenant_overrides::text, version FROM platform.feature_flags
		WHERE flag_key = $1 AND deleted_at IS NULL`, key).Scan(&kind, &def, &overrides, &version); err != nil {
		t.Fatalf("seeded row: %v", err)
	}
	if kind != "feature" || def || overrides != "{}" {
		t.Fatalf("seeded row: kind=%s default=%v overrides=%s", kind, def, overrides)
	}
	r := h.do(t, "GET", "/admin/feature-flags?flag_kind=feature&limit=100&tenant_id="+a.tenant, sa, nil, nil)
	if r.status != 200 || !listed(r.body, key, false) {
		t.Fatalf("listFeatureFlags: %d %v", r.status, r.body)
	}

	stA := enrolled(ctx, t, e.platform, a, "hs.f141.a")
	stB := enrolled(ctx, t, e.platform, b, "hs.f141.b")
	tA, tB := uuid.MustParse(a.tenant), uuid.MustParse(b.tenant)
	boot := func(tenant, user uuid.UUID) map[string]bool {
		t.Helper()
		sc, _ := authz.EventScope(tenant)
		bs, err := read.BootstrapReader{Session: e.read}.Bootstrap(tenancy.WithScope(ctx, sc), user)
		if err != nil {
			t.Fatal(err)
		}
		return bs.FeatureFlags
	}
	perms := func(tok, tenant string) map[string]any {
		t.Helper()
		r := h.do(t, "GET", "/me/permissions", tok, map[string]string{"X-Tenant-Id": tenant}, nil)
		ff, _ := r.body["feature_flags"].(map[string]any)
		if r.status != 200 || ff == nil {
			t.Fatalf("getMyPermissions: %d %v", r.status, r.body)
		}
		return ff
	}
	// AC-01, AC-15: off everywhere, the key always present.
	if v, ok := boot(tA, stA)[key]; !ok || v {
		t.Fatalf("bootstrap A before: %v", boot(tA, stA))
	}
	if ff := perms(sch, a.tenant); ff[key] != false || ff[read.FriendsEnabledFlag] != true {
		t.Fatalf("getMyPermissions A before: %v", ff)
	}

	tenantA := func(ifMatch string) map[string]string {
		m := map[string]string{"X-Tenant-Id": a.tenant}
		if ifMatch != "" {
			m["If-Match"] = ifMatch
		}
		return m
	}
	on := map[string]any{"scope": "tenant", "state": "enabled", "reason": "Trường đã tích hợp SIS"}
	current := `W/"` + strconv.Itoa(version) + `"`
	// AC-10: tenant roles and other platform roles cannot change it.
	for name, tok := range map[string]string{"tenant_admin": ta, "school_admin": sch, "content_admin": ca} {
		if r := h.do(t, "PUT", path, tok, tenantA(current), on); r.status != 403 {
			t.Fatalf("%s: %d %v", name, r.status, r.body)
		}
	}
	// AC-11: If-Match and reason are mandatory; a stale version is refused.
	if r := h.do(t, "PUT", path, sa, tenantA(""), on); r.status != 428 {
		t.Fatalf("no If-Match: %d", r.status)
	}
	if r := h.do(t, "PUT", path, sa, tenantA(`W/"99"`), on); r.status != 412 {
		t.Fatalf("stale: %d", r.status)
	}
	if r := h.do(t, "PUT", path, sa, tenantA(current), map[string]any{"scope": "tenant", "state": "enabled"}); r.status != 422 && r.status != 400 {
		t.Fatalf("no reason: %d", r.status)
	}
	if n := count(ctx, t, e.platform, `SELECT version FROM platform.feature_flags WHERE flag_key = $1`, key); n != version {
		t.Fatalf("a refused write changed the row: version %d", n)
	}

	// AC-11, AC-12: the System Admin turns it on for tenant A only (audit + platform_settings.changed).
	auditBefore := count(ctx, t, e.relay, `SELECT count(*) FROM infra.outbox_events WHERE event_type = 'audit.recorded' AND envelope::text LIKE '%feature_flag.updated%'
		AND envelope::text LIKE '%`+key+`%'`)
	r = h.do(t, "PUT", path, sa, tenantA(current), on)
	if r.status != 200 || r.body["effective_enabled"] != true || r.body["flag_kind"] != "feature" {
		t.Fatalf("enable A: %d %v", r.status, r.body)
	}
	if count(ctx, t, e.relay, `SELECT count(*) FROM infra.outbox_events WHERE event_type = 'audit.recorded' AND envelope::text LIKE '%feature_flag.updated%'
		AND envelope::text LIKE '%`+key+`%'`) != auditBefore+1 ||
		count(ctx, t, e.relay, `SELECT count(*) FROM infra.outbox_events WHERE event_type = 'platform_settings.changed' AND envelope::text LIKE '%`+key+`%'`) < 1 {
		t.Fatal("audit / platform_settings.changed of the F141 flag")
	}
	// AC-01, AC-12, AC-13: the next bootstrap of A is on, B is untouched; getMyPermissions follows per tenant.
	if !boot(tA, stA)[key] || boot(tB, stB)[key] {
		t.Fatalf("bootstrap after enable A: A=%v B=%v", boot(tA, stA), boot(tB, stB))
	}
	if perms(sch, a.tenant)[key] != true || perms(schB, b.tenant)[key] != false {
		t.Fatal("getMyPermissions after enable A")
	}
	// AC-12: inherit removes the override of A (back to the platform default off).
	inherit := map[string]any{"scope": "tenant", "state": "inherit", "reason": "Tạm dừng"}
	if r := h.do(t, "PUT", path, sa, tenantA(r.header.Get("ETag")), inherit); r.status != 200 || r.body["effective_enabled"] != false {
		t.Fatalf("inherit A: %d %v", r.status, r.body)
	}
	if boot(tA, stA)[key] {
		t.Fatal("bootstrap A after inherit")
	}
}
