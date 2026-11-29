//go:build integration

package integration

import (
	"context"
	"slices"
	"testing"

	"github.com/google/uuid"

	identityapi "github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/api"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/query"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/persistence/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/presentation/facade"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/modcall"
)

// F012 T058 (ADR-0072 §4, AC-MOD-026, AC-ORG-025, TC-TEN-023): through the identity facade, tenant_access_reason
// moderation_case resolves a platform staff member holding moderation.case.read (safety_moderator) into ANY active tenant
// with its platform grants and tenant_access_reason; without the reason the same request is 404 (TENANT_MISMATCH at the
// caller); tenant roles, students and platform roles without moderation.case.read are never widened; only module chat may
// send the reason (403 CALLER_NOT_ALLOWED otherwise); System Admin is unchanged.
func TestResolvePrincipalModerationTarget(t *testing.T) {
	ctx := context.Background()
	e := setup(ctx, t)
	a := seedTenant(ctx, t, e.platform, "pgd-mod-a")
	b := seedTenant(ctx, t, e.platform, "pgd-mod-b")
	model := read.PrincipalModel{Session: e.read}
	f := facade.Principals{Resolve: query.ResolvePrincipal{Model: model}, Memberships: query.CheckMemberships{Model: model}}
	modReason := identityapi.PrincipalResolveRequestTenantAccessReasonModerationCase
	resolve := func(caller string, user uuid.UUID, tenant string, reason bool) identityapi.ResolvePrincipalResponseObject {
		t.Helper()
		tid := uuid.MustParse(tenant)
		body := identityapi.PrincipalResolveRequest{UserId: &user, TenantId: &tid}
		if reason {
			body.TenantAccessReason = &modReason
		}
		resp, err := modcall.Call(ctx, modcall.Op{Caller: caller, Callee: "identity", Operation: "resolvePrincipal", Kind: modcall.Read,
			AllowedCallers: identityapi.AllowedCallers["resolvePrincipal"]},
			func(ctx context.Context) (identityapi.ResolvePrincipalResponseObject, error) {
				return f.ResolvePrincipal(ctx, identityapi.ResolvePrincipalRequestObject{Body: &body})
			})
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}
	notMember := func(name string, r identityapi.ResolvePrincipalResponseObject) {
		t.Helper()
		if _, ok := r.(identityapi.ResolvePrincipal404ApplicationProblemPlusJSONResponse); !ok {
			t.Fatalf("%s: %T, want 404", name, r)
		}
	}

	sm := staffUser(ctx, t, e, "sm.mod", nil)
	grantRole(ctx, t, e, sm, "safety_moderator", nil, "platform", nil, "NULL")
	for _, tenant := range []string{a.tenant, b.tenant} {
		r, ok := resolve("chat", sm, tenant, true).(identityapi.ResolvePrincipal200JSONResponse)
		if !ok {
			t.Fatalf("safety_moderator into %s: %T", tenant, r)
		}
		p := identityapi.Principal(r)
		if p.TenantId == nil || p.TenantId.String() != tenant || p.TenantAccessReason == nil ||
			*p.TenantAccessReason != identityapi.PrincipalTenantAccessReasonModerationCase || p.IsSystemAdmin || p.TenantType == nil ||
			!slices.Contains(p.Permissions, "moderation.case.act") || slices.Contains(p.Permissions, "platform.cross_tenant.read") ||
			p.Grants == nil || len(*p.Grants) != 1 || (*p.Grants)[0].RoleScopeKind != "platform" {
			t.Fatalf("safety_moderator in %s = %+v", tenant, p)
		}
	}
	// The same user without the reason (any other route) is not a member of the tenant.
	notMember("safety_moderator without reason", resolve("chat", sm, a.tenant, false))
	// Only module chat (moderation routes) may ask.
	for _, caller := range []string{"learning", "game", "competition"} {
		if _, ok := resolve(caller, sm, a.tenant, true).(identityapi.ResolvePrincipal403ApplicationProblemPlusJSONResponse); !ok {
			t.Fatalf("reason from %s must be 403 CALLER_NOT_ALLOWED", caller)
		}
	}
	// An unknown tenant stays 404.
	notMember("unknown tenant", resolve("chat", sm, uuid.NewString(), true))

	// School roles are unaffected: own tenant as a member (no access reason), other tenant 404 even with the reason.
	adm := staffUser(ctx, t, e, "ad.mod.a", &a.tenant)
	grantRole(ctx, t, e, adm, "school_admin", &a.tenant, "tenant", nil, "NULL")
	own, ok := resolve("chat", adm, a.tenant, true).(identityapi.ResolvePrincipal200JSONResponse)
	if !ok || own.TenantAccessReason != nil || !slices.Equal(own.Roles, []string{"school_admin"}) {
		t.Fatalf("school_admin own tenant = %+v", own)
	}
	notMember("school_admin other tenant with reason", resolve("chat", adm, b.tenant, true))
	// A platform role without moderation.case.read (Content Admin) is not the Safety Team.
	ca := staffUser(ctx, t, e, "ca.mod", nil)
	grantRole(ctx, t, e, ca, "content_admin", nil, "platform", nil, "NULL")
	notMember("content_admin with reason", resolve("chat", ca, a.tenant, true))
	// Students never.
	st := enrolled(ctx, t, e.platform, a, "hs.mod")
	notMember("student other tenant with reason", resolve("chat", st, b.tenant, true))
	// A revoked safety_moderator role ends the access.
	if _, err := e.platform.ExecContext(ctx, `UPDATE identity.user_roles SET deleted_at = now() WHERE user_id = $1`, sm); err != nil {
		t.Fatal(err)
	}
	notMember("revoked safety_moderator", resolve("chat", sm, a.tenant, true))

	// System Admin: any tenant as before, never marked as a moderation access.
	sa := staffUser(ctx, t, e, "sa.mod", nil)
	grantRole(ctx, t, e, sa, "system_admin", nil, "platform", nil, "NULL")
	sp, ok := resolve("chat", sa, b.tenant, true).(identityapi.ResolvePrincipal200JSONResponse)
	if !ok || !sp.IsSystemAdmin || sp.TenantAccessReason != nil || sp.TenantId == nil || sp.TenantId.String() != b.tenant {
		t.Fatalf("system admin = %+v", sp)
	}
}
