package contract

import (
	"context"
	"encoding/json"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/api"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/presentation/facade"
)

// commonSchema loads a schema of specs/openapi/modules/common/internal-common.v1.yaml (the platform-ops library).
func commonSchema(t *testing.T, name string) *openapi3.Schema {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..", "..", "..")
	doc, err := openapi3.NewLoader().LoadFromFile(filepath.Join(root, "specs", "openapi", "modules", "common", "internal-common.v1.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	s := doc.Components.Schemas[name]
	if s == nil || s.Value == nil {
		t.Fatalf("no schema %s", name)
	}
	return s.Value
}

// valid checks v (marshalled to JSON) against schema name of the platform-ops library.
func valid(t *testing.T, name string, v any) {
	t.Helper()
	b, _ := json.Marshal(v)
	var doc any
	_ = json.Unmarshal(b, &doc)
	if err := commonSchema(t, name).VisitJSON(doc); err != nil {
		t.Fatalf("%s: %v\n%s", name, err, b)
	}
}

// F145-AC-01, F145-AC-02 (receiving side, AGENTS R29): resource_type boss is a value of the shared ResourceType of the
// facade contract; applyTenantAssignments/revokeTenantAssignments/listResourceAssignments of module game take a boss
// request valid against TenantAssignmentApplyRequest and answer a TenantAssignmentList valid against the library. The
// assignment rules on the database (published boss, 404, 409 CONTENT_NOT_PUBLISHED, audit) are covered by
// tests/integration/f145_boss_assignment_test.go.
func TestBossTenantAssignmentsFacade(t *testing.T) {
	boss, ta := uuid.New(), uuid.New()
	req := api.ApplyTenantAssignmentsJSONRequestBody{ResourceType: api.CommonInternalCommonV1ResourceTypeBoss, ResourceId: boss, TenantIds: []uuid.UUID{ta}}
	if !req.ResourceType.Valid() {
		t.Fatal("boss is not a value of the generated ResourceType")
	}
	valid(t, "TenantAssignmentApplyRequest", req)
	f := facade.GameAdmin{Assignments: fakeAssignments{}}
	ap, err := f.ApplyTenantAssignments(context.Background(), api.ApplyTenantAssignmentsRequestObject{Body: &req})
	if err != nil {
		t.Fatal(err)
	}
	out := ap.(api.ApplyTenantAssignments200JSONResponse)
	if len(out.Data) != 1 || out.Data[0].ResourceType != api.CommonInternalCommonV1ResourceTypeBoss || out.Data[0].TenantId != ta {
		t.Fatalf("apply: %+v", out)
	}
	valid(t, "TenantAssignmentList", out)
	rv, err := f.RevokeTenantAssignments(context.Background(), api.RevokeTenantAssignmentsRequestObject{Body: &api.RevokeTenantAssignmentsJSONRequestBody{
		ResourceType: api.CommonInternalCommonV1ResourceTypeBoss, ResourceId: boss, TenantIds: []uuid.UUID{ta}, Reason: "Hết mùa sự kiện"}})
	if err != nil {
		t.Fatal(err)
	}
	valid(t, "TenantAssignmentList", rv.(api.RevokeTenantAssignments200JSONResponse))
	ls, err := f.ListResourceAssignments(context.Background(), api.ListResourceAssignmentsRequestObject{Params: api.ListResourceAssignmentsParams{
		ResourceType: api.CommonInternalCommonV1ResourceTypeBoss, ResourceId: boss}})
	if err != nil {
		t.Fatal(err)
	}
	valid(t, "TenantAssignmentList", ls.(api.ListResourceAssignments200JSONResponse))
}
