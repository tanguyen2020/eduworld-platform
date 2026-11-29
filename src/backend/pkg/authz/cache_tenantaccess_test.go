package authz_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/clock"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
)

// F012 T058: a principal resolved into a tenant without membership (TenantAccess moderation_case) is never cached — the next
// request asks identity again, and a later request of the same subject and tenant without the reason cannot reuse it; a
// tenant access returned for a request that did not ask for it is refused (ErrNotMember).
func TestCacheNeverKeepsTenantAccess(t *testing.T) {
	ctx := context.Background()
	tid := uuid.New()
	next := &fakeResolver{p: authz.NewPrincipal(authz.PrincipalData{UserID: uuid.New(), UserType: authz.UserTypeStaff, TenantID: &tid,
		TenantAccess: tenancy.ReasonModerationCase, Grants: []authz.Grant{{Role: "safety_moderator", ScopeKind: authz.RoleScopePlatform,
			Permissions: []authz.Permission{authz.PermModerationCaseAct}}}})}
	c := newCache(t, next, clock.NewFake(time.Date(2026, 11, 29, 8, 0, 0, 0, time.UTC)))
	sub := authz.SubjectRef{Issuer: "https://kc/realms/eduworld", Subject: "kc-sm"}
	mod := authz.ResolveRequest{Subject: sub, TenantID: &tid, ClientID: "eduworld-portal", TenantReason: tenancy.ReasonModerationCase}
	for i := 1; i <= 2; i++ {
		p, err := c.Resolve(ctx, mod)
		if err != nil || p.TenantAccess != tenancy.ReasonModerationCase || p.ClientID != "eduworld-portal" {
			t.Fatalf("moderation request %d: %+v %v", i, p, err)
		}
		if got := next.calls.Load(); got != int32(i) {
			t.Fatalf("identity calls = %d, want %d (never cached)", got, i)
		}
	}
	plain := mod
	plain.TenantReason = ""
	if _, err := c.Resolve(ctx, plain); !errors.Is(err, authz.ErrNotMember) {
		t.Fatalf("tenant access without the reason: %v, want ErrNotMember", err)
	}
	if got := next.calls.Load(); got != 3 {
		t.Fatalf("identity calls = %d, want 3", got)
	}
}
