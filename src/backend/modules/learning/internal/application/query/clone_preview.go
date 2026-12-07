package query

import (
	"context"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/contentmodel"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/observability"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
)

// Actions of a node of the clone preview (TenantDataClonePreviewNode.action).
const (
	NodeClone         = "clone"
	NodeKeepReference = "keep_reference"
	NodeConflict      = "conflict"
)

// Reasons of a conflict node (TenantDataClonePreviewNode.reason_code).
const (
	ReasonNotInSourceTenant     = "not_in_source_tenant"
	ReasonNoCloner              = "no_cloner"
	ReasonSourceTenantReference = "source_tenant_reference"
	ReasonOtherTenantReference  = "other_tenant_reference"
	ReasonPlatformNotAssigned   = "platform_not_assigned"
	ReasonNotFound              = "not_found"
)

// Bounds of the preview (maxItems of TenantDataClonePreview and of resource_ids).
const (
	MaxPreviewNodes = 5000
	MaxPreviewEdges = 10000
	MaxPreviewRoots = 500
)

// ClonePreviewInput is the request of previewTenantDataClone.
type ClonePreviewInput struct {
	SourceTenant uuid.UUID
	TargetTenant uuid.UUID
	ResourceType string
	ResourceIDs  []uuid.UUID
}

// PreviewNode is one resource of the dependency graph.
type PreviewNode struct {
	ResourceType string
	ID           uuid.UUID
	Action       string
	Root         bool
	Reason       string // conflict only
}

// PreviewEdge goes from a resource to one of its dependencies.
type PreviewEdge struct {
	FromType string
	FromID   uuid.UUID
	ToType   string
	ToID     uuid.UUID
}

// ClonePreview is the dependency graph of a clone (roots in request order, then dependencies breadth first).
type ClonePreview struct {
	ResourceType string
	Nodes        []PreviewNode
	Edges        []PreviewEdge
	Truncated    bool
}

// ClonePreviewHandler is the use case behind facade previewTenantDataClone (F045 T058, OQ F057-1).
type ClonePreviewHandler interface {
	Handle(ctx context.Context, in ClonePreviewInput) (ClonePreview, error)
}

// PreviewClone implements ClonePreviewHandler: what executeTenantCloneStep would do, read-only. A root is cloned when
// it is a live item of the source tenant (else conflict not_in_source_tenant, the step skips it); its dependencies come
// from the port.CloneDependencyLister of its handler: a followed dependency of the source tenant is cloned too (and its
// own dependencies listed), a platform one is kept when assigned to the target tenant, anything the target tenant could
// not read is a conflict. Platform principal with platform.tenant_data.clone; reads under tenancy.Bypass(tenant_clone)
// (audit cross_tenant.accessed, mode read); no write, no event.
type PreviewClone struct {
	Session     read.Session
	Resources   *port.Registry
	Assignments read.AssignmentReadModel
	Tenants     port.TenantDirectory
}

var _ ClonePreviewHandler = PreviewClone{}

type nodeKey struct {
	rt contentmodel.ResourceType
	id uuid.UUID
}

// Handle runs the query.
func (h PreviewClone) Handle(ctx context.Context, in ClonePreviewInput) (out ClonePreview, err error) {
	ctx, done := observability.UseCase(ctx, "learning.query.PreviewClone")
	defer func() { done(err) }()
	if _, err := platformOp(ctx, authz.PermPlatformTenantDataClone); err != nil {
		return out, err
	}
	rt, err := contentmodel.ParseResourceType(in.ResourceType)
	if err != nil {
		return out, problem.Invalid("resource_type", problem.SubInvalid, "is not a resource type of module learning")
	}
	switch {
	case in.SourceTenant == uuid.Nil || in.TargetTenant == uuid.Nil || in.SourceTenant == in.TargetTenant:
		return out, problem.Invalid("target_tenant_id", problem.SubInvalid, "source and target must be two different tenants")
	case len(in.ResourceIDs) == 0 || len(in.ResourceIDs) > MaxPreviewRoots:
		return out, problem.Invalid("resource_ids", problem.SubInvalid, "must hold 1–500 ids")
	}
	bctx, err := tenancy.Bypass(tenancy.WithModule(ctx, module), tenancy.ReasonTenantClone, tenancy.WithTenantIDs(in.SourceTenant, in.TargetTenant),
		tenancy.WithMode(tenancy.ModeRead))
	if err != nil {
		return out, err
	}
	out = ClonePreview{ResourceType: string(rt), Nodes: []PreviewNode{}, Edges: []PreviewEdge{}}
	err = h.Session.Read(bctx, func(ctx context.Context) error {
		active, err := h.Tenants.ActiveTenants(ctx, []uuid.UUID{in.TargetTenant})
		if err != nil {
			return err
		}
		if len(active) == 0 {
			return problem.Invalid("target_tenant_id", problem.SubInvalid, "is not an active tenant")
		}
		g := graph{h: h, in: in, out: &out, seen: map[nodeKey]bool{}, edges: map[PreviewEdge]bool{}}
		return g.build(ctx, rt)
	})
	return out, err
}

// graph builds one preview breadth first.
type graph struct {
	h     PreviewClone
	in    ClonePreviewInput
	out   *ClonePreview
	seen  map[nodeKey]bool
	edges map[PreviewEdge]bool
	queue []nodeKey // cloned nodes whose dependencies are still to list
}

func (g *graph) add(n PreviewNode) bool {
	k := nodeKey{contentmodel.ResourceType(n.ResourceType), n.ID}
	if g.seen[k] {
		return false
	}
	if len(g.out.Nodes) >= MaxPreviewNodes {
		g.out.Truncated = true
		return false
	}
	g.seen[k] = true
	g.out.Nodes = append(g.out.Nodes, n)
	if n.Action == NodeClone {
		g.queue = append(g.queue, k)
	}
	return true
}

func (g *graph) edge(from, to nodeKey) {
	e := PreviewEdge{FromType: string(from.rt), FromID: from.id, ToType: string(to.rt), ToID: to.id}
	if g.edges[e] {
		return
	}
	if len(g.out.Edges) >= MaxPreviewEdges {
		g.out.Truncated = true
		return
	}
	g.edges[e] = true
	g.out.Edges = append(g.out.Edges, e)
}

func (g *graph) build(ctx context.Context, rt contentmodel.ResourceType) error {
	handler, ok := g.h.Resources.Get(rt)
	if !ok {
		for _, id := range g.in.ResourceIDs {
			g.add(PreviewNode{ResourceType: string(rt), ID: id, Action: NodeConflict, Root: true, Reason: ReasonNoCloner})
		}
		return nil
	}
	owners, err := handler.Owners(ctx, g.in.ResourceIDs)
	if err != nil {
		return err
	}
	for _, id := range g.in.ResourceIDs {
		n := PreviewNode{ResourceType: string(rt), ID: id, Action: NodeClone, Root: true}
		if o, ok := owners[id]; !ok || o.TenantID == nil || *o.TenantID != g.in.SourceTenant {
			n.Action, n.Reason = NodeConflict, ReasonNotInSourceTenant
		}
		g.add(n)
	}
	for len(g.queue) > 0 && !g.out.Truncated {
		k := g.queue[0]
		g.queue = g.queue[1:]
		if err := g.expand(ctx, k); err != nil {
			return err
		}
	}
	return nil
}

// expand lists the dependencies of a cloned node and classifies each one.
func (g *graph) expand(ctx context.Context, from nodeKey) error {
	h, ok := g.h.Resources.Get(from.rt)
	if !ok {
		return nil
	}
	lister, ok := h.(port.CloneDependencyLister)
	if !ok {
		return nil
	}
	deps, err := lister.CloneDependencies(ctx, from.id)
	if err != nil {
		return err
	}
	for _, d := range deps {
		to := nodeKey{d.ResourceType, d.ID}
		n, err := g.classify(ctx, d)
		if err != nil {
			return err
		}
		g.add(n)
		if g.seen[to] {
			g.edge(from, to)
		}
	}
	return nil
}

// classify decides the action of one dependency of a cloned item.
func (g *graph) classify(ctx context.Context, d port.CloneDependency) (PreviewNode, error) {
	n := PreviewNode{ResourceType: string(d.ResourceType), ID: d.ID, Action: NodeConflict}
	a, ok := g.h.Resources.Assignable(d.ResourceType)
	if !ok {
		n.Reason = ReasonNotFound
		return n, nil
	}
	owners, err := a.Owners(ctx, []uuid.UUID{d.ID})
	if err != nil {
		return n, err
	}
	o, ok := owners[d.ID]
	switch {
	case !ok:
		n.Reason = ReasonNotFound
	case o.Platform():
		assigned, err := g.h.Assignments.Assigned(ctx, d.ResourceType, d.ID, g.in.TargetTenant)
		if err != nil {
			return n, err
		}
		if assigned {
			n.Action = NodeKeepReference
		} else {
			n.Reason = ReasonPlatformNotAssigned
		}
	case o.TenantID != nil && *o.TenantID == g.in.SourceTenant:
		if d.Follow {
			n.Action = NodeClone
		} else {
			n.Reason = ReasonSourceTenantReference
		}
	default:
		n.Reason = ReasonOtherTenantReference
	}
	return n, nil
}
