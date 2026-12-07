package facade

import (
	"context"

	learningapi "github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/api"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/query"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/modcall"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
)

// PreviewTenantDataClone implements previewTenantDataClone (x-allowed-callers: identity, F045 T058, OQ F057-1): the
// dependency graph executeTenantCloneStep would follow, read-only (no Idempotency-Key, no write, no event). Only module
// identity may call it (checked again here, besides pkg/modcall); no route serves it.
func (f Facade) PreviewTenantDataClone(ctx context.Context, req learningapi.PreviewTenantDataCloneRequestObject) (learningapi.PreviewTenantDataCloneResponseObject, error) {
	if modcall.CallerFrom(ctx) != "identity" {
		return nil, problem.New(problem.CallerNotAllowed, "")
	}
	if req.Body == nil {
		return nil, problem.New(problem.BadRequest, "body is required")
	}
	if f.Preview == nil {
		return nil, problem.New(problem.Unavailable, "").Retry()
	}
	b := *req.Body
	p, err := f.Preview.Handle(ctx, query.ClonePreviewInput{SourceTenant: b.SourceTenantId, TargetTenant: b.TargetTenantId,
		ResourceType: string(b.ResourceType), ResourceIDs: b.ResourceIds})
	if err != nil {
		return nil, err
	}
	out := learningapi.PreviewTenantDataClone200JSONResponse{ResourceType: learningapi.CommonInternalCommonV1ResourceType(p.ResourceType),
		Nodes: make([]learningapi.TenantDataClonePreviewNode, 0, len(p.Nodes)), Edges: make([]learningapi.TenantDataClonePreviewEdge, 0, len(p.Edges)),
		Truncated: p.Truncated}
	for _, n := range p.Nodes {
		v := learningapi.TenantDataClonePreviewNode{ResourceType: learningapi.CommonInternalCommonV1ResourceType(n.ResourceType), ResourceId: n.ID,
			Action: learningapi.TenantDataClonePreviewNodeAction(n.Action), Root: n.Root}
		if n.Reason != "" {
			r := learningapi.TenantDataClonePreviewNodeReasonCode(n.Reason)
			v.ReasonCode = &r
		}
		out.Nodes = append(out.Nodes, v)
	}
	for _, e := range p.Edges {
		out.Edges = append(out.Edges, learningapi.TenantDataClonePreviewEdge{FromResourceType: learningapi.CommonInternalCommonV1ResourceType(e.FromType),
			FromId: e.FromID, ToResourceType: learningapi.CommonInternalCommonV1ResourceType(e.ToType), ToId: e.ToID})
	}
	return out, nil
}
