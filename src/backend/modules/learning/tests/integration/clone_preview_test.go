//go:build integration

package integration

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"

	learningapi "github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/api"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/query"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/infrastructure/persistence/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/infrastructure/persistence/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/presentation/facade"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/modcall"
)

func previewClone(ctx context.Context, f facade.Facade, source, target uuid.UUID, rt string, items ...uuid.UUID) (learningapi.PreviewTenantDataClone200JSONResponse, error) {
	res, err := modcall.Call(ctx, modcall.Op{Caller: "identity", Callee: "learning", Operation: "previewTenantDataClone", Kind: modcall.Read,
		AllowedCallers: learningapi.AllowedCallers["previewTenantDataClone"], ContextRequired: learningapi.ContextRequired["previewTenantDataClone"]},
		func(ctx context.Context) (learningapi.PreviewTenantDataCloneResponseObject, error) {
			return f.PreviewTenantDataClone(ctx, learningapi.PreviewTenantDataCloneRequestObject{Body: &learningapi.PreviewTenantDataCloneJSONRequestBody{
				SourceTenantId: source, TargetTenantId: target, ResourceType: learningapi.CommonInternalCommonV1ResourceType(rt), ResourceIds: items}})
		})
	if err != nil {
		return learningapi.PreviewTenantDataClone200JSONResponse{}, err
	}
	return res.(learningapi.PreviewTenantDataClone200JSONResponse), nil
}

// F045 T058 (OQ F057-1, ADMIN_PORTAL §3.7 step 3) on the real handlers of F022/F024 and the database: the preview of a
// question set of tenant A to tenant B says what executeTenantCloneStep does — the set and its tenant question cloned,
// the platform question assigned to B kept, the platform question assigned to A only a conflict platform_not_assigned —
// and a set that is not of the source tenant (a platform set) is not_in_source_tenant. It reads under tenancy.Bypass(tenant_clone) (audit
// cross_tenant.accessed) and writes nothing in the content tables; a tenant user is refused.
func TestClonePreview(t *testing.T) {
	ctx := context.Background()
	c := newCurEnv(ctx, t)
	qc := c.qbSetup(ctx, t)
	reg, err := port.NewRegistry(append([]port.ResourceHandler{command.QuestionResource{Store: write.QuestionRepo{}}},
		command.DocResources(write.DocRepo{}, write.QuestionRepo{})...)...)
	if err != nil {
		t.Fatal(err)
	}
	f := facade.Facade{Preview: query.PreviewClone{Session: c.read, Resources: reg, Assignments: read.AssignmentReadModel{}, Tenants: read.TenantDirectory{}}}
	sa, _ := systemAdmin(ctx)

	onlyA, onlyAv := c.question(t, cmNoidung, qc, map[string]any{"owner_scope": "platform"})
	both, bothV := c.question(t, cmNoidung, qc, map[string]any{"owner_scope": "platform"})
	c.assignResource(ctx, t, "question", onlyA, c.tenantA)
	c.assignResource(ctx, t, "question", both, c.tenantA)
	c.assignResource(ctx, t, "question", both, c.tenantB)
	aq, aqv := c.question(t, qlcmA, qc, nil)
	set := must(t, c.do(t, http.MethodPost, setsPath, qlcmA, idem(), setBody(qc, staticDef(aqv, onlyAv, bothV))), http.StatusCreated, "set A").str("content_id")
	platformSet := must(t, c.do(t, http.MethodPost, setsPath, cmNoidung, idem(), setBody(qc, staticDef(bothV))), http.StatusCreated, "platform set").str("content_id")
	before := count(ctx, t, c.platform, `SELECT count(*) FROM content.questions`) + count(ctx, t, c.platform, `SELECT count(*) FROM content.question_sets`)
	bypasses := c.audits(ctx, t, "cross_tenant.accessed", nil)

	res, err := previewClone(sa, f, c.tenantA, c.tenantB, "question_set", uuid.MustParse(set), uuid.MustParse(platformSet))
	if err != nil {
		t.Fatal(err)
	}
	type node struct{ rt, id, action, reason string }
	var got []node
	for _, n := range res.Nodes {
		r := ""
		if n.ReasonCode != nil {
			r = string(*n.ReasonCode)
		}
		got = append(got, node{string(n.ResourceType), n.ResourceId.String(), string(n.Action), r})
	}
	want := []node{{"question_set", set, "clone", ""}, {"question_set", platformSet, "conflict", "not_in_source_tenant"},
		{"question", aq, "clone", ""}, {"question", onlyA, "conflict", "platform_not_assigned"}, {"question", both, "keep_reference", ""}}
	if len(got) != len(want) {
		t.Fatalf("nodes %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("node %d = %+v, want %+v", i, got[i], want[i])
		}
	}
	if len(res.Edges) != 3 || res.Edges[0].FromId.String() != set || res.Edges[0].ToId.String() != aq || res.Truncated {
		t.Fatalf("edges %+v", res.Edges)
	}
	// Read-only: nothing written in the content tables; the bypass is audited.
	if after := count(ctx, t, c.platform, `SELECT count(*) FROM content.questions`) + count(ctx, t, c.platform, `SELECT count(*) FROM content.question_sets`); after != before {
		t.Fatalf("the preview wrote content: %d → %d rows", before, after)
	}
	if c.audits(ctx, t, "cross_tenant.accessed", nil) <= bypasses {
		t.Fatal("the tenant_clone bypass was not audited")
	}
	// A tenant user (even through modcall) is refused.
	editorA := authztest.Ctx(ctx, authztest.Staff(c.tenantA, "tenant_content_editor"))
	if _, err := previewClone(editorA, f, c.tenantA, c.tenantB, "question_set", uuid.MustParse(set)); err == nil {
		t.Fatal("a tenant user previewed a clone")
	}
}
