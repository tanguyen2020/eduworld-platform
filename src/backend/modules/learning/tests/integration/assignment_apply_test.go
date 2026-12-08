//go:build integration

package integration

import (
	"context"
	"slices"
	"testing"

	"github.com/google/uuid"

	learningapi "github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/api"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/query"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/contentmodel"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/infrastructure/observability"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/infrastructure/persistence/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/infrastructure/persistence/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/tests/integration/fixtures"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/page"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
)

func activeAssignments(ctx context.Context, t *testing.T, e *env, item uuid.UUID) int {
	t.Helper()
	return count(ctx, t, e.platform, `SELECT count(*) FROM infra.tenant_resource_assignments WHERE resource_id = $1 AND deleted_at IS NULL`, item)
}

// F020-AC-15 (TC-TEN-019): applyTenantAssignments creates one active assignment per (resource, tenant) not yet
// assigned and returns them; the same Idempotency-Key replays the first result; assigning again creates nothing.
func TestApplyTenantAssignments(t *testing.T) {
	ctx := context.Background()
	e := setup(ctx, t, true)
	f := e.facadeOf(t, nil)
	sa, saP := systemAdmin(ctx)
	item := platformItem(ctx, t, e, "p-1")

	key := newKey()
	first, err := apply(sa, f, key, "question", item, e.tenantA, e.tenantB)
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Data) != 2 || first.Data[0].TenantId != e.tenantA || first.Data[1].TenantId != e.tenantB ||
		first.Data[0].Status != "active" || first.Data[0].AssignedBy != saP.UserID {
		t.Fatalf("apply = %+v", first.Data)
	}
	for _, d := range first.Data { // F045 Clarifications 2026-11-28: created = true for each new assignment
		if d.Created == nil || !*d.Created {
			t.Fatalf("first apply created = %v", d.Created)
		}
	}
	if n := activeAssignments(ctx, t, e, item); n != 2 {
		t.Fatalf("active assignments = %d", n)
	}
	for _, tn := range []uuid.UUID{e.tenantA, e.tenantB} {
		if n := e.audits(ctx, t, "tenant_data.assigned", &tn); n != 1 {
			t.Fatalf("audit tenant_data.assigned for %s = %d", tn, n)
		}
	}
	if !visibleTo(ctx, t, e, e.tenantA, item) || !visibleTo(ctx, t, e, e.tenantB, item) {
		t.Fatal("assigned tenants do not see the resource")
	}

	// Same key: the stored result is replayed (same assignment ids), nothing is written.
	again, err := apply(sa, f, key, "question", item, e.tenantA, e.tenantB)
	if err != nil || !slices.Equal([]uuid.UUID{again.Data[0].AssignmentId, again.Data[1].AssignmentId},
		[]uuid.UUID{first.Data[0].AssignmentId, first.Data[1].AssignmentId}) {
		t.Fatalf("replay = %+v %v", again.Data, err)
	}
	// Same key with another request → 422 IDEMPOTENCY_KEY_REUSED.
	if _, err := apply(sa, f, key, "question", item, e.tenantA); code(err) != problem.IdempotencyKeyReused {
		t.Fatalf("key reused: %v", err)
	}
	// New key, already assigned tenant: no new row, the existing assignment is returned.
	re, err := apply(sa, f, newKey(), "question", item, e.tenantA)
	if err != nil || len(re.Data) != 1 || re.Data[0].AssignmentId != first.Data[0].AssignmentId || re.Data[0].Created == nil || *re.Data[0].Created {
		t.Fatalf("re-assign = %+v %v", re.Data, err)
	}
	if n := activeAssignments(ctx, t, e, item); n != 2 {
		t.Fatalf("active assignments after re-assign = %d", n)
	}
	if n := e.audits(ctx, t, "tenant_data.assigned", nil); n != 2 {
		t.Fatalf("audits after replay/re-assign = %d", n)
	}

	// listResourceAssignments returns the active assignments across tenants (bypass audited).
	res, err := asIdentity(sa, "listResourceAssignments", "", func(ctx context.Context) (any, error) {
		return f.ListResourceAssignments(ctx, listReq(item))
	})
	if err != nil || len(listData(res)) != 2 {
		t.Fatalf("list = %+v %v", res, err)
	}
}

// F020-AC-16: a resource that is not a live platform resource, or a tenant that is unknown or not active, is
// 422 VALIDATION_FAILED listing every element, and no assignment is written.
func TestApplyTenantAssignmentsInvalid(t *testing.T) {
	ctx := context.Background()
	e := setup(ctx, t, true)
	f := e.facadeOf(t, nil)
	sa, _ := systemAdmin(ctx)
	platform := platformItem(ctx, t, e, "p-1")
	own := tenantItem(ctx, t, e, e.tenantA, "a-1")
	gone := platformItem(ctx, t, e, "p-gone")
	if err := e.uow.Do(authztest.Ctx(ctx, authztest.Platform("content_admin")), func(ctx context.Context) error {
		return fixtures.Client(ctx).FixtureContent.DeleteOneID(gone).Exec(ctx)
	}); err != nil {
		t.Fatal(err)
	}
	fieldsOf := func(err error) []string {
		var pe *problem.Error
		if !asProblem(err, &pe) || pe.Code != problem.ValidationFailed {
			t.Fatalf("want 422, got %v", err)
		}
		var out []string
		for _, f := range pe.Fields {
			out = append(out, f.Field)
		}
		return out
	}
	for _, id := range []uuid.UUID{own, gone, uuid.New()} {
		_, err := apply(sa, f, newKey(), "question", id, e.tenantA)
		if got := fieldsOf(err); !slices.Equal(got, []string{"resource_id"}) {
			t.Fatalf("resource %s: %v", id, got)
		}
	}
	_, err := apply(sa, f, newKey(), "question", platform, e.tenantA, e.tenantOff, uuid.New())
	if got := fieldsOf(err); !slices.Equal(got, []string{"tenant_ids[1]", "tenant_ids[2]"}) {
		t.Fatalf("tenants: %v", got)
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM infra.tenant_resource_assignments`); n != 0 {
		t.Fatalf("%d assignments written by invalid requests", n)
	}
	// A resource type of another module or without a registered handler.
	if _, err := apply(sa, f, newKey(), "quest", platform, e.tenantA); code(err) != problem.ValidationFailed {
		t.Fatalf("quest: %v", err)
	}
	if _, err := apply(sa, f, newKey(), "lesson", platform, e.tenantA); code(err) != problem.ValidationFailed {
		t.Fatalf("lesson without handler: %v", err)
	}
}

// F147-AC-05 (TC-TEN-019, second line of defence, regression — no learning code change): with the resource registry
// composed as module.go composes it, applyTenantAssignments for resource_type assignment (a school assignment is tenant
// data, never platform data — ADR-0029 §1) is 422 on resource_type, and none of applyTenantAssignments,
// revokeTenantAssignments or listResourceAssignments ever writes or returns an assignment row for it.
func TestApplyTenantAssignmentsRefusesAssignment(t *testing.T) {
	ctx := context.Background()
	e := setup(ctx, t, true)
	// Same composition as module.go (production registry): assignment is registered neither as a full handler nor as
	// an assignable.
	reg, err := port.NewRegistry(append([]port.ResourceHandler{
		command.CurriculumResource{Store: write.CurriculumRepo{}, Trash: write.CurriculumTrash{}},
		command.QuestionResource{Store: write.QuestionRepo{}, Curricula: write.CurriculumRepo{}}}, command.DocResources(write.DocRepo{}, write.QuestionRepo{}, write.CurriculumRepo{})...)...)
	if err != nil {
		t.Fatal(err)
	}
	if err := reg.RegisterAssignable(command.MediaResource{Store: write.MediaRepo{}}); err != nil {
		t.Fatal(err)
	}
	if _, ok := reg.Assignable(contentmodel.ResourceAssignment); ok {
		t.Fatal("assignment must not be registered as assignable in module learning")
	}
	codec, err := page.NewCodec([]byte("test-cursor-key-of-32-bytes-0123456789"))
	if err != nil {
		t.Fatal(err)
	}
	deps := command.AssignmentDeps{UoW: e.uow, Assignments: write.AssignmentRepo{}, Tenants: read.TenantDirectory{}, Resources: reg,
		Audit: write.Auditor{R: e.rec}, Metrics: observability.AssignmentCounter{}}
	f := e.facadeOf(t, nil)
	f.Apply, f.Revoke = command.ApplyTenantAssignments{AssignmentDeps: deps}, command.RevokeTenantAssignments{AssignmentDeps: deps}
	f.Assignments = query.ListResourceAssignments{Session: e.read, Assignments: read.AssignmentReadModel{}, Cursors: codec}
	sa, _ := systemAdmin(ctx)
	id := uuid.New()

	_, err = apply(sa, f, newKey(), "assignment", id, e.tenantA, e.tenantB)
	var pe *problem.Error
	if !asProblem(err, &pe) || pe.Code != problem.ValidationFailed || len(pe.Fields) != 1 || pe.Fields[0].Field != "resource_type" {
		t.Fatalf("apply assignment: want 422 on resource_type, got %v", err)
	}
	res, err := asIdentity(sa, "revokeTenantAssignments", newKey(), func(ctx context.Context) (learningapi.RevokeTenantAssignmentsResponseObject, error) {
		return f.RevokeTenantAssignments(ctx, learningapi.RevokeTenantAssignmentsRequestObject{Body: &learningapi.RevokeTenantAssignmentsJSONRequestBody{
			ResourceType: "assignment", ResourceId: id, TenantIds: []uuid.UUID{e.tenantA}, Reason: "hết năm học"}})
	})
	if err == nil && len(res.(learningapi.RevokeTenantAssignments200JSONResponse).Data) != 0 {
		t.Fatalf("revoke assignment returned rows: %+v", res)
	}
	list, err := asIdentity(sa, "listResourceAssignments", "", func(ctx context.Context) (any, error) {
		return f.ListResourceAssignments(ctx, learningapi.ListResourceAssignmentsRequestObject{
			Params: learningapi.ListResourceAssignmentsParams{ResourceType: "assignment", ResourceId: id}})
	})
	if err == nil && len(listData(list)) != 0 {
		t.Fatalf("list assignment returned rows: %+v", list)
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM infra.tenant_resource_assignments WHERE resource_type = 'assignment'`); n != 0 {
		t.Fatalf("%d assignment rows written", n)
	}
	if n := e.audits(ctx, t, "tenant_data.assigned", nil) + e.audits(ctx, t, "tenant_data.unassigned", nil); n != 0 {
		t.Fatalf("%d tenant_data audits for assignment", n)
	}
}
