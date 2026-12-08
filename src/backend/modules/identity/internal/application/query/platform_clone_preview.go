package query

import (
	"context"
	"errors"
	"slices"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/platformadmin"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/observability"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
)

// ClonePreviewInput is the body of previewTenantClone (TenantCloneRequest).
type ClonePreviewInput struct {
	Source, Target uuid.UUID
	ResourceType   string
	ResourceIDs    []uuid.UUID
}

// ClonePreviewView is TenantClonePreview of the API.
type ClonePreviewView struct {
	Source        uuid.UUID               `json:"source_tenant_id"`
	Target        uuid.UUID               `json:"target_tenant_id"`
	ResourceType  string                  `json:"resource_type"`
	Nodes         []port.ClonePreviewNode `json:"nodes"`
	Edges         []port.ClonePreviewEdge `json:"edges"`
	ConflictCount int                     `json:"conflict_count"`
	Truncated     bool                    `json:"truncated"`
}

// Bounds of TenantClonePreview (maxItems of nodes and edges).
const (
	maxPreviewNodes = 5000
	maxPreviewEdges = 10000
)

// cloneRequester admits who may create a clone (createTenantClone): System Admin with platform.tenant_data.clone, also
// in a tenant session (X-Tenant-Id optional), and returns ctx with its platform form and scope — the platform-ops facades
// serve platform principals (ADR-0074).
func cloneRequester(ctx context.Context) (context.Context, error) {
	p, err := authenticated(ctx)
	if err != nil {
		return ctx, err
	}
	if p.TenantID != nil && !p.IsSystemAdmin {
		return ctx, problem.New(problem.PermissionDenied, "")
	}
	if err := authz.Require(ctx, p, authz.PermPlatformTenantDataClone, authz.Resource{}); err != nil {
		return ctx, err
	}
	if p.TenantID == nil && !p.IsPlatform() {
		return ctx, problem.New(problem.PermissionDenied, "")
	}
	p.TenantID, p.TenantType = nil, ""
	sc, err := authz.PlatformScope(p)
	if err != nil {
		return ctx, problem.New(problem.PermissionDenied, "").Wrap(err)
	}
	return tenancy.WithScope(authz.WithPrincipal(ctx, p), sc), nil
}

func previewInvalid(err error) error {
	switch {
	case errors.Is(err, platformadmin.ErrCloneSameTenant):
		return problem.Invalid("target_tenant_id", problem.SubInvalid, "the target tenant must differ from the source")
	case errors.Is(err, platformadmin.ErrCloneNotImplemented):
		return problem.Invalid("resource_type", problem.SubInvalid, platformadmin.CloneNotImplementedMessage)
	case errors.Is(err, platformadmin.ErrCloneNotAllowed):
		return problem.Invalid("resource_type", problem.SubInvalid, "this resource type cannot be cloned")
	default:
		return problem.Invalid("resource_ids", problem.SubInvalid, err.Error())
	}
}

// PreviewTenantClone implements previewTenantClone (F045 T058, OQ F057-1, ADMIN_PORTAL §3.7 step 3): the checks of
// createTenantClone (clone plan, two active tenants) then, for each step of the plan, the dependency graph of the
// owning module (previewTenantDataClone; identity's own settings types have no dependency), merged: a resource listed by
// two steps keeps one node (a conflict wins), edges are distinct, conflict_count counts the conflict nodes. Read-only:
// no job, no saga, no event, no Idempotency-Key. A module without the operation is 503 UNAVAILABLE.
func (q PlatformAdmin) PreviewTenantClone(ctx context.Context, in ClonePreviewInput) (out ClonePreviewView, err error) {
	ctx, done := observability.UseCase(ctx, "identity.query.PreviewTenantClone")
	defer func() { done(err) }()
	pctx, err := cloneRequester(ctx)
	if err != nil {
		return out, err
	}
	plan, err := platformadmin.PlanClone(in.Source, in.Target, in.ResourceType, in.ResourceIDs)
	if err != nil {
		return out, previewInvalid(err)
	}
	active, err := q.Model.ActiveTenantIDs(pctx)
	if err != nil {
		return out, err
	}
	for _, f := range []struct {
		id    uuid.UUID
		field string
	}{{in.Source, "source_tenant_id"}, {in.Target, "target_tenant_id"}} {
		if !slices.Contains(active, f.id) {
			return out, problem.Invalid(f.field, problem.SubInvalid, "the tenant does not exist or is not active")
		}
	}
	var parts []port.ClonePreview
	for _, st := range plan {
		if !st.Root { // no dependency type is planned in Release 1.0 (platformadmin.dependencies)
			continue
		}
		if st.Module == platformadmin.ModuleIdentity {
			parts = append(parts, settingsPreview(st.ResourceType, in.ResourceIDs))
			continue
		}
		if q.Previews == nil {
			return out, problem.New(problem.Unavailable, "").Retry()
		}
		p, err := q.Previews.PreviewClone(pctx, st.Module, port.ClonePreviewRequest{Source: in.Source, Target: in.Target,
			ResourceType: st.ResourceType, ResourceIDs: in.ResourceIDs})
		if err != nil {
			return out, err
		}
		parts = append(parts, p)
	}
	out = MergeClonePreviews(parts...)
	out.Source, out.Target, out.ResourceType = in.Source, in.Target, in.ResourceType
	return out, nil
}

// settingsPreview is the graph of an identity settings clone: the settings themselves, nothing referenced
// (platform_clone_settings.go copies values only).
func settingsPreview(rt string, ids []uuid.UUID) port.ClonePreview {
	p := port.ClonePreview{}
	for _, id := range ids {
		p.Nodes = append(p.Nodes, port.ClonePreviewNode{ResourceType: rt, ResourceID: id, Action: "clone", Root: true})
	}
	return p
}

// MergeClonePreviews merges the graphs of the steps of a plan: nodes in order of first appearance, one per resource
// (a conflict wins over another action), distinct edges, conflict_count, truncated when a part was or the bounds of
// the API are reached.
func MergeClonePreviews(parts ...port.ClonePreview) ClonePreviewView {
	out := ClonePreviewView{Nodes: []port.ClonePreviewNode{}, Edges: []port.ClonePreviewEdge{}}
	type key struct {
		rt string
		id uuid.UUID
	}
	at := map[key]int{}
	edges := map[port.ClonePreviewEdge]bool{}
	for _, p := range parts {
		out.Truncated = out.Truncated || p.Truncated
		for _, n := range p.Nodes {
			k := key{n.ResourceType, n.ResourceID}
			if i, ok := at[k]; ok {
				if n.Action == "conflict" && out.Nodes[i].Action != "conflict" {
					out.Nodes[i].Action, out.Nodes[i].Reason = n.Action, n.Reason
				}
				out.Nodes[i].Root = out.Nodes[i].Root || n.Root
				continue
			}
			if len(out.Nodes) >= maxPreviewNodes {
				out.Truncated = true
				continue
			}
			at[k] = len(out.Nodes)
			out.Nodes = append(out.Nodes, n)
		}
		for _, e := range p.Edges {
			if edges[e] {
				continue
			}
			if len(out.Edges) >= maxPreviewEdges {
				out.Truncated = true
				continue
			}
			edges[e] = true
			out.Edges = append(out.Edges, e)
		}
	}
	for _, n := range out.Nodes {
		if n.Action == "conflict" {
			out.ConflictCount++
		}
	}
	return out
}
