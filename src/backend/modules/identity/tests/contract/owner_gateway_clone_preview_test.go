package contract

import (
	"context"
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/modules"
	learningapi "github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/api"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/modcall"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/testkit/contract"
)

// PreviewTenantDataClone answers the 200 example of previewTenantDataClone in the internal spec of module learning
// and records the request body it got.
func (f *fakeLearning) PreviewTenantDataClone(ctx context.Context, req learningapi.PreviewTenantDataCloneRequestObject) (learningapi.PreviewTenantDataCloneResponseObject, error) {
	if err := f.record(ctx, "previewTenantDataClone"); err != nil {
		return nil, err
	}
	f.previewBody = req.Body
	spec, err := contract.LoadFacade("learning")
	if err != nil {
		return nil, err
	}
	_, examples, err := spec.Examples("previewTenantDataClone")
	if err != nil || len(examples[200]) == 0 {
		return nil, problem.New(problem.Internal, "no spec example")
	}
	raw, err := json.Marshal(examples[200][0])
	if err != nil {
		return nil, err
	}
	var out learningapi.PreviewTenantDataClone200JSONResponse
	return out, json.Unmarshal(raw, &out)
}

// Caller-side facade test of previewTenantDataClone (F045 T058, TC-SVC-006): the gateway calls module learning in process
// through pkg/modcall — caller identity (the only one in x-allowed-callers), the original Principal and scope, the read
// deadline, no Idempotency-Key needed — sends the body of the public request and maps the spec example to the port;
// another module (no preview yet) or a learning facade down is 503 UNAVAILABLE; a 4xx of the callee passes through.
func TestOwnerGatewayClonePreviewFacade(t *testing.T) {
	if !slices.Equal(learningapi.AllowedCallers["previewTenantDataClone"], []string{"identity"}) || len(learningapi.ContextRequired["previewTenantDataClone"]) != 0 {
		t.Fatalf("x-allowed-callers %v, x-context-required %v", learningapi.AllowedCallers["previewTenantDataClone"], learningapi.ContextRequired["previewTenantDataClone"])
	}
	sa := authztest.Platform("system_admin")
	sc, err := authz.PlatformScope(sa)
	if err != nil {
		t.Fatal(err)
	}
	ctx := tenancy.WithScope(authztest.Ctx(context.Background(), sa), sc) // a read: no Idempotency-Key
	fake := &fakeLearning{}
	g := modules.Gateway{Learning: fake}
	src, dst, id := uuid.New(), uuid.New(), uuid.New()
	got, err := g.PreviewClone(ctx, "learning", port.ClonePreviewRequest{Source: src, Target: dst, ResourceType: "question_set", ResourceIDs: []uuid.UUID{id}})
	if err != nil {
		t.Fatal(err)
	}
	b := fake.previewBody
	if b == nil || b.SourceTenantId != src || b.TargetTenantId != dst || b.ResourceType != "question_set" || len(b.ResourceIds) != 1 || b.ResourceIds[0] != id {
		t.Fatalf("request body: %+v", b)
	}
	setID, qID := uuid.MustParse("0193a5f4-6c1e-7b2a-9d1f-0000000000a1"), uuid.MustParse("0193a5f4-6c1e-7b2a-9d1f-0000000000b1")
	mediaID := uuid.MustParse("0193a5f4-6c1e-7b2a-9d1f-0000000000c1")
	if len(got.Nodes) != 4 || got.Nodes[0] != (port.ClonePreviewNode{ResourceType: "question_set", ResourceID: setID, Action: "clone", Root: true}) ||
		got.Nodes[2].Action != "keep_reference" ||
		got.Nodes[3] != (port.ClonePreviewNode{ResourceType: "media", ResourceID: mediaID, Action: "conflict", Reason: "platform_not_assigned"}) ||
		len(got.Edges) != 3 || got.Edges[2] != (port.ClonePreviewEdge{FromType: "question", FromID: qID, ToType: "media", ToID: mediaID}) || got.Truncated {
		t.Fatalf("mapped graph: %+v", got)
	}
	c := fake.seen[0]
	if c.op != "previewTenantDataClone" || c.caller != "identity" || c.principal.UserID != sa.UserID || !c.scope || c.key != "" ||
		c.deadline <= 0 || c.deadline > modcall.DefaultDeadlines[modcall.Read] {
		t.Fatalf("call context: %+v", c)
	}

	for _, m := range []string{"game", "competition", "chat", "identity"} {
		if _, err := g.PreviewClone(ctx, m, port.ClonePreviewRequest{Source: src, Target: dst, ResourceType: "challenge_template", ResourceIDs: []uuid.UUID{id}}); probCode(err) != problem.Unavailable {
			t.Fatalf("%s: %v", m, err)
		}
	}
	if _, err := (modules.Gateway{}).PreviewClone(ctx, "learning", port.ClonePreviewRequest{}); probCode(err) != problem.Unavailable {
		t.Fatalf("not wired: %v", err)
	}
	down := modules.Gateway{Learning: &fakeLearning{err: problem.New(problem.Internal, "database unavailable")}}
	if _, err := down.PreviewClone(ctx, "learning", port.ClonePreviewRequest{}); probCode(err) != problem.Unavailable {
		t.Fatalf("callee down: %v", err)
	}
	slow := modules.Gateway{Learning: &fakeLearning{sleep: time.Second}, Deadlines: map[modcall.Kind]time.Duration{modcall.Read: 20 * time.Millisecond}}
	if _, err := slow.PreviewClone(ctx, "learning", port.ClonePreviewRequest{}); probCode(err) != problem.Unavailable {
		t.Fatalf("deadline: %v", err)
	}
	invalid := modules.Gateway{Learning: &fakeLearning{err: problem.Invalid("resource_type", problem.SubInvalid, "x")}}
	if _, err := invalid.PreviewClone(ctx, "learning", port.ClonePreviewRequest{}); probCode(err) != problem.ValidationFailed {
		t.Fatalf("4xx pass-through: %v", err)
	}
}
