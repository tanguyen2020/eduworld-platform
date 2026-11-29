package httpx

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/observability"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
)

// TenantHeader is the tenant header of the public API (ADR-0065).
const TenantHeader = "X-Tenant-Id"

// maxTenantIDs bounds the tenant_ids parameter of System Admin cross-tenant reads.
const maxTenantIDs = 100

var tenantMismatch = prometheus.NewCounter(prometheus.CounterOpts{
	Name: "eduworld_auth_tenant_mismatch_total",
	Help: "Requests refused with TENANT_MISMATCH (X-Tenant-Id outside the user's memberships).",
})

// TenantMismatchCounter exposes eduworld_auth_tenant_mismatch_total (tests).
func TenantMismatchCounter() prometheus.Counter { return tenantMismatch }

type headerTenantKey struct{}

// HeaderTenant returns the parsed X-Tenant-Id of a request. Authenticated handlers must use
// Principal.TenantID instead (F002-AC-08); this is for public operations such as token refresh.
func HeaderTenant(ctx context.Context) (uuid.UUID, bool) {
	t, ok := ctx.Value(headerTenantKey{}).(uuid.UUID)
	return t, ok
}

func (s *Server) tenant(mode TenantMode, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if mode == TenantNone {
			next.ServeHTTP(w, r)
			return
		}
		raw := strings.TrimSpace(r.Header.Get(TenantHeader))
		if raw == "" {
			if mode == TenantRequired {
				WriteError(w, r, problem.New(problem.TenantHeaderRequired, ""))
				return
			}
			next.ServeHTTP(w, r)
			return
		}
		id, err := uuid.Parse(raw)
		if err != nil || id == uuid.Nil || len(raw) != 36 {
			WriteError(w, r, problem.New(problem.BadRequest, "X-Tenant-Id must be a UUID"))
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), headerTenantKey{}, id)))
	})
}

// principal resolves the Principal once per request, checks the tenant against memberships and puts the
// Principal and its data scope in the context (F002-AC-07, F002-AC-08, F002-AC-09).
func (s *Server) principal(op Operation, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		c, ok := authz.ClaimsFrom(ctx)
		if !ok {
			WriteError(w, r, unauthenticated(""))
			return
		}
		if len(c.Organizations) > 1 {
			// A token of several organizations never selects a tenant by itself (F013-AC-25, ADR-0063).
			authz.RecordDenied(ctx, string(problem.TenantNotSelected), map[string]any{"operation": op.ID})
			WriteError(w, r, problem.New(problem.TenantNotSelected, ""))
			return
		}
		var hdr *uuid.UUID
		req := authz.ResolveRequest{Subject: c.SubjectRef(), ClientID: c.AZP}
		if t, ok := HeaderTenant(ctx); ok {
			hdr = &t
			req.TenantID, req.TenantReason = hdr, op.CrossTenantReason
		}
		p, err := s.d.Resolver.Resolve(ctx, req)
		// A tenant access without membership is accepted only for the reason this operation declares (F012 T058).
		strayAccess := err == nil && p.TenantAccess != "" && (hdr == nil || p.TenantAccess != op.CrossTenantReason)
		if errors.Is(err, authz.ErrNotMember) || strayAccess || (err == nil && hdr != nil && (p.TenantID == nil || *p.TenantID != *hdr)) {
			tenantMismatch.Inc()
			authz.RecordDenied(ctx, string(problem.TenantMismatch), map[string]any{"operation": op.ID})
			WriteError(w, r, problem.New(problem.TenantMismatch, ""))
			return
		}
		if err != nil {
			var pe *problem.Error
			if !errors.As(err, &pe) {
				err = problem.New(problem.Unavailable, "identity unavailable").Retry().Wrap(err)
			}
			WriteError(w, r, err)
			return
		}
		d := p.PrincipalData
		d.ClientID, d.SessionID = c.AZP, c.SessionID
		d.Channel = s.verifier.channel(c.AZP)
		p = authz.NewPrincipal(d)

		scope, err := s.scopeFor(r, p)
		if err != nil {
			WriteError(w, r, err)
			return
		}
		tenant := ""
		if p.TenantID != nil {
			tenant = p.TenantID.String()
		}
		observability.InfoFrom(ctx).SetPrincipal(p.UserID.String(), tenant)
		ctx = authz.WithPrincipal(ctx, p)
		if p.TenantAccess != "" {
			if err := recordTenantAccess(ctx, p, r.Method); err != nil {
				WriteError(w, r, err)
				return
			}
		}
		if scope != nil {
			ctx = tenancy.WithScope(ctx, scope)
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// recordTenantAccess audits (cross_tenant.accessed) and counts (eduworld_tenant_filter_bypass_total) every request of
// platform staff acting in a tenant without membership (F012 T058, ADR-0072 §4, ADMIN_PORTAL §2.5b); an audit failure
// denies the request (fail closed).
func recordTenantAccess(ctx context.Context, p authz.Principal, method string) error {
	mode := tenancy.ModeWrite
	if method == http.MethodGet || method == http.MethodHead {
		mode = tenancy.ModeRead
	}
	var err error
	switch p.TenantAccess {
	case tenancy.ReasonModerationCase:
		err = tenancy.RecordTenantAccess(ctx, tenancy.ReasonModerationCase, *p.TenantID, mode)
	default:
		return problem.New(problem.TenantMismatch, "")
	}
	if err != nil {
		return problem.New(problem.Unavailable, "audit unavailable").Retry().Wrap(err)
	}
	return nil
}

// scopeFor: tenant principal → TenantScope (tenant_ids ignored); platform principal with tenant_ids and
// platform.cross_tenant.read → CrossTenantScope (audited on use); other platform staff → PlatformScope.
func (s *Server) scopeFor(r *http.Request, p authz.Principal) (tenancy.Scope, error) {
	if p.TenantID != nil {
		sc, err := authz.ScopeFor(p)
		if err != nil {
			return nil, problem.New(problem.Internal, "").Wrap(err)
		}
		return sc, nil
	}
	if p.UserType != authz.UserTypeStaff {
		return nil, nil // students always have a tenant; nothing to scope
	}
	// tenant_ids is `style: form, explode: true` in the contract (tenant_ids=a&tenant_ids=b); a comma list is accepted too.
	raw := strings.Join(r.URL.Query()["tenant_ids"], ",")
	if raw != "" && p.Has(authz.PermPlatformCrossTenantRead) {
		parts := strings.Split(raw, ",")
		if len(parts) > maxTenantIDs {
			return nil, problem.Invalid("tenant_ids", problem.SubInvalid, "too many tenant ids")
		}
		ids := make([]uuid.UUID, 0, len(parts))
		for _, part := range parts {
			id, err := uuid.Parse(strings.TrimSpace(part))
			if err != nil {
				return nil, problem.Invalid("tenant_ids", problem.SubInvalid, "tenant_ids must be UUIDs")
			}
			ids = append(ids, id)
		}
		sc, err := authz.CrossTenantScope(p, ids, tenancy.ReasonSystemAdminCrossTenant)
		if err != nil {
			authz.RecordDenied(r.Context(), string(problem.PermissionDenied), map[string]any{"why": "cross_tenant_scope"})
			return nil, problem.New(problem.PermissionDenied, "")
		}
		return sc, nil
	}
	if !p.IsPlatform() {
		return nil, nil
	}
	sc, err := authz.PlatformScope(p)
	if err != nil {
		return nil, problem.New(problem.Internal, "").Wrap(err)
	}
	return sc, nil
}
