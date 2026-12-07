package facade

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/google/uuid"

	learningapi "github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/api"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/query"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/modcall"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/testkit/contract"
)

// fakePreview is a TEST DOUBLE of query.ClonePreviewHandler (R17): answers the graph of the spec example and records
// the input and whether a Principal reached it.
type fakePreview struct {
	graph     query.ClonePreview
	in        query.ClonePreviewInput
	principal bool
}

func (f *fakePreview) Handle(ctx context.Context, in query.ClonePreviewInput) (query.ClonePreview, error) {
	f.in = in
	_, f.principal = authz.PrincipalFrom(ctx)
	return f.graph, nil
}

func previewCall(t *testing.T, f Facade, caller string, body *learningapi.PreviewTenantDataCloneJSONRequestBody) (learningapi.PreviewTenantDataCloneResponseObject, error) {
	t.Helper()
	sa := authztest.Platform("system_admin")
	sc, err := authz.PlatformScope(sa)
	if err != nil {
		t.Fatal(err)
	}
	op := modcall.Op{Caller: caller, Callee: "learning", Operation: "previewTenantDataClone", Kind: modcall.Read,
		AllowedCallers: learningapi.AllowedCallers["previewTenantDataClone"], ContextRequired: learningapi.ContextRequired["previewTenantDataClone"]}
	ctx := tenancy.WithScope(authztest.Ctx(context.Background(), sa), sc)
	return modcall.Call(ctx, op, func(ctx context.Context) (learningapi.PreviewTenantDataCloneResponseObject, error) {
		return f.PreviewTenantDataClone(ctx, learningapi.PreviewTenantDataCloneRequestObject{Body: body})
	})
}

// Receiver-side facade test of previewTenantDataClone (F045 T058, TC-SVC-005/006): the graph of the spec example comes
// back unchanged and matches the schema of the internal spec; the request reaches the use case with the Principal; only
// module identity may call it (module game → CALLER_NOT_ALLOWED, also without modcall); no body → 400; not wired → 503.
func TestPreviewTenantDataCloneFacade(t *testing.T) {
	spec, err := contract.LoadFacade("learning")
	if err != nil {
		t.Fatal(err)
	}
	_, examples, err := spec.Examples("previewTenantDataClone")
	if err != nil || len(examples[200]) == 0 {
		t.Fatalf("spec example: %v", err)
	}
	if c := learningapi.AllowedCallers["previewTenantDataClone"]; len(c) != 1 || c[0] != "identity" {
		t.Fatalf("x-allowed-callers: %v", c)
	}
	raw, err := json.Marshal(examples[200][0])
	if err != nil {
		t.Fatal(err)
	}
	var ex learningapi.TenantDataClonePreview
	if err := json.Unmarshal(raw, &ex); err != nil {
		t.Fatal(err)
	}
	fake := &fakePreview{graph: query.ClonePreview{ResourceType: string(ex.ResourceType), Truncated: ex.Truncated}}
	for _, n := range ex.Nodes {
		pn := query.PreviewNode{ResourceType: string(n.ResourceType), ID: n.ResourceId, Action: string(n.Action), Root: n.Root}
		if n.ReasonCode != nil {
			pn.Reason = string(*n.ReasonCode)
		}
		fake.graph.Nodes = append(fake.graph.Nodes, pn)
	}
	for _, e := range ex.Edges {
		fake.graph.Edges = append(fake.graph.Edges, query.PreviewEdge{FromType: string(e.FromResourceType), FromID: e.FromId,
			ToType: string(e.ToResourceType), ToID: e.ToId})
	}
	f := Facade{Preview: fake}
	src, dst, set := uuid.New(), uuid.New(), uuid.New()
	body := &learningapi.PreviewTenantDataCloneJSONRequestBody{SourceTenantId: src, TargetTenantId: dst, ResourceType: "question_set",
		ResourceIds: []uuid.UUID{set}}
	resp, err := previewCall(t, f, "identity", body)
	v, ok := resp.(learningapi.PreviewTenantDataClone200JSONResponse)
	if err != nil || !ok {
		t.Fatalf("preview: %+v %v", resp, err)
	}
	if err := spec.CheckResponse("previewTenantDataClone", 200, v); err != nil {
		t.Fatalf("answer breaks the contract: %v", err)
	}
	got, _ := json.Marshal(v)
	var gotDoc, wantDoc any
	_ = json.Unmarshal(got, &gotDoc)
	_ = json.Unmarshal(raw, &wantDoc)
	if !reflect.DeepEqual(gotDoc, wantDoc) {
		t.Fatalf("answer %s, want the example %s", got, raw)
	}
	if fake.in.SourceTenant != src || fake.in.TargetTenant != dst || fake.in.ResourceType != "question_set" || len(fake.in.ResourceIDs) != 1 ||
		fake.in.ResourceIDs[0] != set || !fake.principal {
		t.Fatalf("use case input: %+v principal %v", fake.in, fake.principal)
	}
	code := func(err error) problem.Code {
		var pe *problem.Error
		if !errors.As(err, &pe) {
			return ""
		}
		return pe.Code
	}
	if _, err := previewCall(t, f, "game", body); code(err) != problem.CallerNotAllowed {
		t.Fatalf("caller game: %v", err)
	}
	if _, err := f.PreviewTenantDataClone(context.Background(), learningapi.PreviewTenantDataCloneRequestObject{Body: body}); code(err) != problem.CallerNotAllowed {
		t.Fatalf("no modcall caller: %v", err)
	}
	if _, err := previewCall(t, f, "identity", nil); code(err) != problem.BadRequest {
		t.Fatalf("no body: %v", err)
	}
	if _, err := previewCall(t, Facade{}, "identity", body); code(err) != problem.Unavailable {
		t.Fatalf("not wired: %v", err)
	}
}
