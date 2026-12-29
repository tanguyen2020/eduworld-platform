package wiring_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/cmd/internal/wiring"
	identityapi "github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/api"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/modcall"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
)

type fakeIdentity struct {
	resp  identityapi.ResolvePrincipalResponseObject
	err   error
	delay time.Duration
	got   identityapi.ResolvePrincipalRequestObject
}

func (f *fakeIdentity) ResolvePrincipal(ctx context.Context, req identityapi.ResolvePrincipalRequestObject) (identityapi.ResolvePrincipalResponseObject, error) {
	f.got = req
	if f.delay > 0 {
		time.Sleep(f.delay)
	}
	return f.resp, f.err
}

func codeOf(err error) problem.Code {
	var pe *problem.Error
	if errors.As(err, &pe) {
		return pe.Code
	}
	return ""
}

// F003-AC-28: the adapter calls resolvePrincipal through modcall and maps the facade answer.
func TestPrincipalResolver(t *testing.T) {
	tenant, school := uuid.New(), uuid.New()
	tid, sid := tenant, school
	tt := identityapi.TenantType("school")
	grants := []identityapi.PrincipalGrant{{RoleCode: "school_admin", RoleScopeKind: "tenant", SchoolId: &sid,
		Permissions: []string{"lms.student.read", "not.a.permission"}}}
	ok := identityapi.ResolvePrincipal200JSONResponse{UserId: uuid.New(), TenantId: &tid, TenantType: &tt, UserType: "staff",
		Status: identityapi.PrincipalStatusActive, Grants: &grants, Roles: []string{"school_admin"}, Permissions: []string{"lms.student.read"}}
	fake := &fakeIdentity{resp: ok}
	r := wiring.PrincipalResolver{Identity: fake}
	ctx := tenancy.WithModule(context.Background(), "learning")
	req := authz.ResolveRequest{Subject: authz.SubjectRef{Issuer: "https://kc/realms/eduworld", Subject: "kc-1"}, TenantID: &tenant, ClientID: "eduworld-portal"}

	p, err := r.Resolve(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	if *p.TenantID != tenant || len(p.Grants) != 1 || *p.Grants[0].SchoolID != school || len(p.Grants[0].Permissions) != 1 || !p.Has(authz.PermLmsStudentRead) {
		t.Fatalf("principal: %+v", p.PrincipalData)
	}
	if *fake.got.Body.Issuer != req.Subject.Issuer || *fake.got.Body.Subject != "kc-1" || *fake.got.Body.TenantId != tenant {
		t.Fatalf("request: %+v", fake.got.Body)
	}
	if n := modcall.Requests().WithLabelValues("learning", "identity", "resolvePrincipal", "ok"); n == nil {
		t.Fatal("call not made through modcall")
	}

	fake.resp = identityapi.ResolvePrincipal404ApplicationProblemPlusJSONResponse{Code: "NOT_FOUND"}
	if _, err := r.Resolve(ctx, req); !errors.Is(err, authz.ErrNotMember) {
		t.Fatalf("no membership: %v", err)
	}

	noGrants := ok
	noGrants.Grants = nil
	fake.resp = noGrants
	if _, err := r.Resolve(ctx, req); !errors.Is(err, wiring.ErrNoGrants) || codeOf(err) != problem.Unavailable {
		t.Fatalf("principal without grants must fail closed: %v", err)
	}

	locked := ok
	locked.Status = identityapi.PrincipalStatusLocked
	fake.resp = locked
	if _, err := r.Resolve(ctx, req); codeOf(err) != problem.AccountLocked {
		t.Fatalf("locked: %v", err)
	}

	fake.resp, fake.delay = ok, time.Second
	if _, err := r.Resolve(ctx, req); codeOf(err) != problem.Unavailable {
		t.Fatalf("deadline: %v", err)
	}
	fake.delay = 0

	// A module outside x-allowed-callers of resolvePrincipal is refused.
	if _, err := r.Resolve(tenancy.WithModule(context.Background(), "realtime"), req); codeOf(err) != problem.CallerNotAllowed {
		t.Fatalf("realtime caller: %v", err)
	}
}

// noDeadline replaces module_call_deadline of reads (800 ms) in a test that is not about the deadline: on a machine under
// load the goroutine of the call may wait longer than that for a CPU.
func noDeadline(t *testing.T) {
	old := modcall.DefaultDeadlines[modcall.Read]
	modcall.DefaultDeadlines[modcall.Read] = time.Minute
	t.Cleanup(func() { modcall.DefaultDeadlines[modcall.Read] = old })
}

// The generated identityapi.Fake serves caller-side facade tests (make test-contract).
func TestGeneratedFake(t *testing.T) {
	noDeadline(t)
	var fake identityapi.Fake
	r := wiring.PrincipalResolver{Identity: &fake}
	ctx := tenancy.WithModule(context.Background(), "game")
	req := authz.ResolveRequest{Subject: authz.SubjectRef{Issuer: "iss", Subject: "s"}}
	if _, err := r.Resolve(ctx, req); codeOf(err) != problem.Internal || !errors.Is(err, identityapi.ErrNotFaked) {
		t.Fatalf("unset fake: %v", err)
	}
	fake.ResolvePrincipalFunc = func(context.Context, identityapi.ResolvePrincipalRequestObject) (identityapi.ResolvePrincipalResponseObject, error) {
		return identityapi.ResolvePrincipal404ApplicationProblemPlusJSONResponse{Code: "NOT_FOUND"}, nil
	}
	if _, err := r.Resolve(ctx, req); !errors.Is(err, authz.ErrNotMember) {
		t.Fatalf("faked 404: %v", err)
	}
}

// F012 T058: TenantReason moderation_case is sent as tenant_access_reason; the Principal answered with
// tenant_access_reason = moderation_case carries TenantAccess; an unknown reason never reaches identity.
func TestPrincipalResolverTenantAccess(t *testing.T) {
	noDeadline(t)
	tenant := uuid.New()
	tid := tenant
	tt := identityapi.TenantType("school")
	reason := identityapi.PrincipalTenantAccessReasonModerationCase
	grants := []identityapi.PrincipalGrant{{RoleCode: "safety_moderator", RoleScopeKind: "platform", Permissions: []string{"moderation.case.act"}}}
	ok := identityapi.ResolvePrincipal200JSONResponse{UserId: uuid.New(), TenantId: &tid, TenantType: &tt, UserType: "staff",
		Status: identityapi.PrincipalStatusActive, Grants: &grants, TenantAccessReason: &reason}
	fake := &fakeIdentity{resp: ok}
	r := wiring.PrincipalResolver{Identity: fake}
	ctx := tenancy.WithModule(context.Background(), "chat")
	req := authz.ResolveRequest{Subject: authz.SubjectRef{Issuer: "https://kc/realms/eduworld", Subject: "kc-sm"}, TenantID: &tenant,
		ClientID: "eduworld-portal", TenantReason: tenancy.ReasonModerationCase}
	p, err := r.Resolve(ctx, req)
	if err != nil || p.TenantAccess != tenancy.ReasonModerationCase || *p.TenantID != tenant || !p.Has(authz.PermModerationCaseAct) {
		t.Fatalf("principal: %+v %v", p.PrincipalData, err)
	}
	if fake.got.Body.TenantAccessReason == nil || *fake.got.Body.TenantAccessReason != identityapi.PrincipalResolveRequestTenantAccessReasonModerationCase {
		t.Fatalf("request: %+v", fake.got.Body)
	}
	// Without the reason the request carries none.
	plain := req
	plain.TenantReason = ""
	member := ok
	member.TenantAccessReason = nil
	fake.resp = member
	if p, err := r.Resolve(ctx, plain); err != nil || p.TenantAccess != "" || fake.got.Body.TenantAccessReason != nil {
		t.Fatalf("member: %+v %v %+v", p.PrincipalData, err, fake.got.Body)
	}
	// Another reason of the closed list does not resolve into a foreign tenant.
	other := req
	other.TenantReason = tenancy.ReasonTrash
	fake.got = identityapi.ResolvePrincipalRequestObject{}
	if _, err := r.Resolve(ctx, other); !errors.Is(err, authz.ErrNotMember) || fake.got.Body != nil {
		t.Fatalf("other reason: %v (identity called: %v)", err, fake.got.Body != nil)
	}
	// A tenant access of a platform principal (no tenant) is an identity bug: fail closed.
	broken := ok
	broken.TenantId = nil
	fake.resp = broken
	if _, err := r.Resolve(ctx, req); codeOf(err) != problem.Unavailable {
		t.Fatalf("tenant access without tenant: %v", err)
	}
}
