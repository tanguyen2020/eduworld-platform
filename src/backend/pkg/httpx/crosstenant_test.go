package httpx_test

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"sync"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/audit"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
)

var (
	modAssignOp = httpx.Operation{ID: "assignModerationCase", Module: "chat", Method: http.MethodPost,
		Pattern: "/admin/moderation/cases/{case_id}:assign", Tenant: httpx.TenantRequired, CrossTenantReason: tenancy.ReasonModerationCase}
	modTermsOp = httpx.Operation{ID: "listTenantSensitiveTerms", Module: "chat", Method: http.MethodGet, Pattern: "/admin/chat/tenant-terms",
		Tenant: httpx.TenantRequired, CrossTenantReason: tenancy.ReasonModerationCase}
	modCategoriesOp = httpx.Operation{ID: "listTenantSensitiveCategories", Module: "chat", Method: http.MethodGet, Pattern: "/tenant/chat/categories",
		Tenant: httpx.TenantRequired, CrossTenantReason: tenancy.ReasonModerationCase}
	schoolNotifOp = httpx.Operation{ID: "listSchoolSafetyNotifications", Module: "chat", Method: http.MethodGet,
		Pattern: "/tenant/safety/school-notifications", Tenant: httpx.TenantRequired}
	switchesOp = httpx.Operation{ID: "setModerationSwitches", Module: "chat", Method: http.MethodPost, Pattern: "/admin/chat/moderation-switches",
		Tenant: httpx.TenantOptional}
)

// tenancyAudits captures the tenancy hook (cross_tenant.accessed of Bypass / RecordTenantAccess).
type tenancyAudits struct {
	mu   sync.Mutex
	evs  []audit.Event
	fail bool
}

func (a *tenancyAudits) Record(_ context.Context, e audit.Event) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.fail {
		return errors.New("audit store down")
	}
	a.evs = append(a.evs, e)
	return nil
}

func (a *tenancyAudits) crossTenant() []audit.Event {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []audit.Event
	for _, e := range a.evs {
		if e.Action == audit.ActionCrossTenantAccessed {
			out = append(out, e)
		}
	}
	return out
}

func withTenancyAudits(t *testing.T) *tenancyAudits {
	t.Helper()
	a := &tenancyAudits{}
	tenancy.Configure(tenancy.Hooks{Recorder: a})
	t.Cleanup(func() { tenancy.Configure(tenancy.Hooks{}) })
	return a
}

func moderatorClaims(e *env) map[string]any {
	c := e.idp.baseClaims(portalClient)
	e.res.set(c["sub"].(string), authz.PrincipalData{UserID: uuid.New(), UserType: authz.UserTypeStaff,
		Grants: []authz.Grant{{Role: "safety_moderator", ScopeKind: authz.RoleScopePlatform,
			Permissions: []authz.Permission{authz.PermModerationCaseRead, authz.PermModerationCaseAct}}}})
	return c
}

// F012 T058 (ADR-0072 §4, AC-MOD-026, AC-ORG-025): the Safety Team acts in the tenant of X-Tenant-Id without membership only
// on an operation that declares CrossTenantReason moderation_case — every such request is audited (cross_tenant.accessed,
// target tenant, mode) and counted (eduworld_tenant_filter_bypass_total{module="chat",reason="moderation_case"}); the same
// token with X-Tenant-Id anywhere else is 403 TENANT_MISMATCH; members and System Admin are unchanged.
func TestCrossTenantReasonModeration(t *testing.T) {
	audits := withTenancyAudits(t)
	e := newEnv(t, modAssignOp, modTermsOp, modCategoriesOp, schoolNotifOp, switchesOp)
	tb := uuid.New()
	mod := e.idp.sign(tok{claims: moderatorClaims(e)})
	counter := tenancy.BypassCounter().WithLabelValues("chat", string(tenancy.ReasonModerationCase))
	before := testutil.ToFloat64(counter)

	r := e.do(t, http.MethodPost, "/api/v1/admin/moderation/cases/"+uuid.NewString()+":assign", mod, map[string]string{"X-Tenant-Id": tb.String()})
	if r.status != http.StatusOK || r.body.TenantID != tb.String() || len(r.body.Scope) != 1 || r.body.Scope[0] != tb.String() {
		t.Fatalf("moderation write in the case tenant: %d %+v %v", r.status, r.body, r.raw)
	}
	if e.res.last.TenantReason != tenancy.ReasonModerationCase {
		t.Fatalf("resolver asked with reason %q", e.res.last.TenantReason)
	}
	if r := e.do(t, http.MethodGet, "/api/v1/admin/chat/tenant-terms", mod, map[string]string{"X-Tenant-Id": tb.String()}); r.status != http.StatusOK ||
		r.body.TenantID != tb.String() {
		t.Fatalf("tenant terms of the target tenant: %d %v", r.status, r.raw)
	}
	evs := audits.crossTenant()
	if len(evs) != 2 {
		t.Fatalf("cross_tenant.accessed = %d, want one per request", len(evs))
	}
	for i, mode := range []tenancy.Mode{tenancy.ModeWrite, tenancy.ModeRead} {
		m := evs[i].Metadata
		ids, _ := m["tenant_ids"].([]string)
		if evs[i].Reason != string(tenancy.ReasonModerationCase) || m["mode"] != string(mode) || !slices.Equal(ids, []string{tb.String()}) {
			t.Fatalf("audit %d = %+v", i, evs[i])
		}
	}
	if got := testutil.ToFloat64(counter) - before; got != 2 {
		t.Fatalf("eduworld_tenant_filter_bypass_total{chat,moderation_case} += %v", got)
	}

	// Outside the moderation operations the moderator has no tenant (R20): TENANT_MISMATCH, no reason sent, no access audit.
	mismatch := testutil.ToFloat64(httpx.TenantMismatchCounter())
	for _, c := range []struct{ method, path string }{{http.MethodGet, "/api/v1/tenant/safety/school-notifications"},
		{http.MethodPost, "/api/v1/admin/chat/moderation-switches"}} {
		r := e.do(t, c.method, c.path, mod, map[string]string{"X-Tenant-Id": tb.String()})
		if r.status != http.StatusForbidden || r.code != "TENANT_MISMATCH" {
			t.Fatalf("%s outside moderation: %d %q", c.path, r.status, r.code)
		}
		if e.res.last.TenantReason != "" {
			t.Fatalf("%s: reason %q sent outside moderation", c.path, e.res.last.TenantReason)
		}
	}
	if got := testutil.ToFloat64(httpx.TenantMismatchCounter()) - mismatch; got != 2 {
		t.Fatalf("eduworld_auth_tenant_mismatch_total += %v", got)
	}
	if n := len(audits.crossTenant()); n != 2 {
		t.Fatalf("access audited outside moderation: %d", n)
	}
	// Without X-Tenant-Id the moderator stays a platform principal (no reason, no access).
	if r := e.do(t, http.MethodPost, "/api/v1/admin/chat/moderation-switches", mod, nil); r.status != http.StatusOK || !r.body.Platform ||
		e.res.last.TenantReason != "" {
		t.Fatalf("platform scope: %d %+v", r.status, r.body)
	}

	// School staff (member of ta) are unchanged on a moderation operation: own tenant 200 without access audit, other 403.
	ta := uuid.New()
	sc := e.idp.baseClaims(portalClient)
	staffFor(e, sc, &ta)
	school := e.idp.sign(tok{claims: sc})
	if r := e.do(t, http.MethodGet, "/api/v1/tenant/chat/categories", school, map[string]string{"X-Tenant-Id": ta.String()}); r.status != http.StatusOK ||
		r.body.TenantID != ta.String() {
		t.Fatalf("member own tenant: %d %v", r.status, r.raw)
	}
	if r := e.do(t, http.MethodGet, "/api/v1/tenant/chat/categories", school, map[string]string{"X-Tenant-Id": tb.String()}); r.status != http.StatusForbidden ||
		r.code != "TENANT_MISMATCH" {
		t.Fatalf("member other tenant: %d %q", r.status, r.code)
	}
	// System Admin acts in any tenant as before (its own audit trail, not the moderation access).
	sa := e.idp.baseClaims(portalClient)
	e.res.set(sa["sub"].(string), authz.PrincipalData{UserID: uuid.New(), UserType: authz.UserTypeStaff, IsSystemAdmin: true,
		Grants: []authz.Grant{{Role: "system_admin", ScopeKind: authz.RoleScopePlatform, Permissions: []authz.Permission{authz.PermModerationCaseAct}}}})
	if r := e.do(t, http.MethodPost, "/api/v1/admin/moderation/cases/"+uuid.NewString()+":assign", e.idp.sign(tok{claims: sa}),
		map[string]string{"X-Tenant-Id": tb.String()}); r.status != http.StatusOK || r.body.TenantID != tb.String() {
		t.Fatalf("system admin: %d %v", r.status, r.raw)
	}
	if n := len(audits.crossTenant()); n != 2 {
		t.Fatalf("member/System Admin requests audited as moderation access: %d", n)
	}

	// Fail closed: no audit, no access.
	audits.mu.Lock()
	audits.fail = true
	audits.mu.Unlock()
	if r := e.do(t, http.MethodPost, "/api/v1/admin/moderation/cases/"+uuid.NewString()+":assign", mod, map[string]string{"X-Tenant-Id": tb.String()}); r.status != http.StatusServiceUnavailable ||
		r.code != "UNAVAILABLE" {
		t.Fatalf("audit down: %d %q", r.status, r.code)
	}
}

// resolverFunc adapts a function to authz.PrincipalResolver.
type resolverFunc func(ctx context.Context, req authz.ResolveRequest) (authz.Principal, error)

func (f resolverFunc) Resolve(ctx context.Context, req authz.ResolveRequest) (authz.Principal, error) {
	return f(ctx, req)
}

// A tenant access the operation did not ask for (a misbehaving resolver) is never let through.
func TestCrossTenantAccessOnlyWhereDeclared(t *testing.T) {
	withTenancyAudits(t)
	e := newEnv(t)
	stray := resolverFunc(func(_ context.Context, req authz.ResolveRequest) (authz.Principal, error) {
		tid := *req.TenantID
		return authz.NewPrincipal(authz.PrincipalData{UserID: uuid.New(), UserType: authz.UserTypeStaff, TenantID: &tid,
			TenantAccess: tenancy.ReasonModerationCase, Grants: []authz.Grant{{Role: "safety_moderator", ScopeKind: authz.RoleScopePlatform,
				Permissions: []authz.Permission{authz.PermModerationCaseRead}}}}), nil
	})
	srv, err := httpx.NewServer(httpx.Deps{Auth: authCfg(e.idp), Keys: e.jwks, Resolver: stray, Clock: e.clk})
	if err != nil {
		t.Fatal(err)
	}
	for _, op := range []httpx.Operation{schoolNotifOp, modAssignOp} {
		if err := srv.Handle(op, http.HandlerFunc(echo)); err != nil {
			t.Fatal(err)
		}
	}
	e.srv = srv
	tk := e.idp.sign(tok{claims: e.idp.baseClaims(portalClient)})
	if r := e.do(t, http.MethodGet, "/api/v1/tenant/safety/school-notifications", tk, map[string]string{"X-Tenant-Id": uuid.NewString()}); r.status != http.StatusForbidden ||
		r.code != "TENANT_MISMATCH" {
		t.Fatalf("undeclared tenant access: %d %q", r.status, r.code)
	}
	if r := e.do(t, http.MethodPost, "/api/v1/admin/moderation/cases/"+uuid.NewString()+":assign", tk, map[string]string{"X-Tenant-Id": uuid.NewString()}); r.status != http.StatusOK {
		t.Fatalf("declared tenant access: %d %v", r.status, r.raw)
	}
}

const crossTenantSpec = `openapi: 3.1.0
info: { title: t, version: "1" }
paths:
  /admin/moderation/cases/{case_id}:assign:
    post:
      operationId: assignModerationCase
      x-cross-tenant-reason: moderation_case
      parameters:
        - { name: case_id, in: path, required: true, schema: { type: string, format: uuid } }
      responses: { "200": { description: ok } }
  /tenant/safety/school-notifications:
    get:
      operationId: listSchoolSafetyNotifications
      responses: { "200": { description: ok } }
`

// CrossTenantReason is closed (moderation_case of module chat), needs an operation reading X-Tenant-Id, and must match the
// x-cross-tenant-reason of the contract.
func TestCrossTenantReasonRegistration(t *testing.T) {
	e := newEnv(t)
	bad := []httpx.Operation{
		{ID: "a", Module: "learning", Method: http.MethodGet, Pattern: "/lms/a", Tenant: httpx.TenantRequired, CrossTenantReason: tenancy.ReasonModerationCase},
		{ID: "b", Module: "chat", Method: http.MethodGet, Pattern: "/admin/b", Tenant: httpx.TenantNone, CrossTenantReason: tenancy.ReasonModerationCase},
		{ID: "c", Module: "chat", Method: http.MethodGet, Pattern: "/admin/c", Tenant: httpx.TenantRequired, CrossTenantReason: tenancy.ReasonTrash},
		{ID: "d", Module: "chat", Method: http.MethodGet, Pattern: "/admin/d", Tenant: httpx.TenantRequired, CrossTenantReason: tenancy.ReasonSystemAdminCrossTenant},
	}
	for _, op := range bad {
		if err := e.srv.Handle(op, http.HandlerFunc(echo)); err == nil {
			t.Errorf("operation %s with CrossTenantReason %q/%s/%v accepted", op.ID, op.CrossTenantReason, op.Module, op.Tenant)
		}
	}
	doc, err := openapi3.NewLoader().LoadFromData([]byte(crossTenantSpec))
	if err != nil {
		t.Fatal(err)
	}
	newSrv := func() *httpx.Server {
		s, err := httpx.NewServer(httpx.Deps{Auth: authCfg(e.idp), Keys: e.jwks, Resolver: e.res, Clock: e.clk, Spec: doc})
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	missing := modAssignOp
	missing.CrossTenantReason = ""
	if err := newSrv().Handle(missing, http.HandlerFunc(echo)); err == nil {
		t.Error("spec declares x-cross-tenant-reason, operation does not: accepted")
	}
	extra := schoolNotifOp
	extra.CrossTenantReason = tenancy.ReasonModerationCase
	if err := newSrv().Handle(extra, http.HandlerFunc(echo)); err == nil {
		t.Error("operation declares a reason the spec does not: accepted")
	}
	s := newSrv()
	if err := s.Handle(modAssignOp, http.HandlerFunc(echo)); err != nil {
		t.Errorf("matching declaration refused: %v", err)
	}
	if err := s.Handle(schoolNotifOp, http.HandlerFunc(echo)); err != nil {
		t.Errorf("operation without reason refused: %v", err)
	}
}
