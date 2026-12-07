package modules

import (
	"context"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port"
	learningapi "github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/api"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/modcall"
)

// PreviewClone implements port.ClonePreviewGateway through previewTenantDataClone (F045 T058): module learning only —
// game, competition and chat have no clone preview (nor clone step) yet, so the call is 503 UNAVAILABLE, never a
// guessed graph. Read kind: no Idempotency-Key, the original Principal and scope of ctx.
func (g Gateway) PreviewClone(ctx context.Context, module string, req port.ClonePreviewRequest) (port.ClonePreview, error) {
	if module != "learning" || g.Learning == nil {
		return port.ClonePreview{}, notWired(module, "previewTenantDataClone")
	}
	body := learningapi.PreviewTenantDataCloneJSONRequestBody{ResourceType: learningapi.CommonInternalCommonV1ResourceType(req.ResourceType),
		ResourceIds: req.ResourceIDs, SourceTenantId: req.Source, TargetTenantId: req.Target}
	res, err := call(ctx, g.learningOp("previewTenantDataClone", modcall.Read), func(ctx context.Context) (learningapi.PreviewTenantDataCloneResponseObject, error) {
		return g.Learning.PreviewTenantDataClone(ctx, learningapi.PreviewTenantDataCloneRequestObject{Body: &body})
	})
	if err != nil {
		return port.ClonePreview{}, err
	}
	r, ok := res.(learningapi.PreviewTenantDataClone200JSONResponse)
	if !ok {
		return port.ClonePreview{}, unexpected(module, "previewTenantDataClone", res)
	}
	out := port.ClonePreview{Nodes: make([]port.ClonePreviewNode, 0, len(r.Nodes)), Edges: make([]port.ClonePreviewEdge, 0, len(r.Edges)),
		Truncated: r.Truncated}
	for _, n := range r.Nodes {
		v := port.ClonePreviewNode{ResourceType: string(n.ResourceType), ResourceID: n.ResourceId, Action: string(n.Action), Root: n.Root}
		if n.ReasonCode != nil {
			v.Reason = string(*n.ReasonCode)
		}
		out.Nodes = append(out.Nodes, v)
	}
	for _, e := range r.Edges {
		out.Edges = append(out.Edges, port.ClonePreviewEdge{FromType: string(e.FromResourceType), FromID: e.FromId, ToType: string(e.ToResourceType),
			ToID: e.ToId})
	}
	return out, nil
}
