package query_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/query"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
)

// fakePlatformAdminModel serves TenantNames only (the other reads are not reached by listTenantAssignments).
type fakePlatformAdminModel struct {
	read.PlatformAdminReadModel
	names     map[uuid.UUID]string
	nameCalls int
	asked     []uuid.UUID
}

func (m *fakePlatformAdminModel) TenantNames(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	m.nameCalls++
	m.asked = append([]uuid.UUID(nil), ids...)
	out := map[uuid.UUID]string{}
	for _, id := range ids {
		if n, ok := m.names[id]; ok {
			out[id] = n
		}
	}
	return out, nil
}

// fakeOwners answers ListAssignments with a fixed page (the other facade calls are not reached).
type fakeOwners struct {
	port.OwnerServiceGateway
	page  port.AssignmentPage
	calls int
}

func (o *fakeOwners) ListAssignments(context.Context, string, string, uuid.UUID, string, int) (port.AssignmentPage, error) {
	o.calls++
	return o.page, nil
}

// F045 T026 + F057-AC-05 (F145 live run): the Tenant column of "Tenant được gán" shows the tenant name: identity fills
// tenant_name of each active assignment from its own platform.tenants in one batched lookup per page (no N+1, R13);
// a tenant without a live row keeps tenant_name absent (the portal shows a short label, never a raw UUID).
func TestListTenantAssignmentsFillsTenantNames(t *testing.T) {
	ctx := context.Background()
	resource, gone, revoked := uuid.New(), uuid.New(), uuid.New()
	at := time.Date(2026, 12, 6, 3, 43, 0, 0, time.UTC)
	owners := &fakeOwners{page: port.AssignmentPage{Data: []port.ResourceAssignment{
		{ResourceType: "boss", ResourceID: resource, TenantID: authztest.TenantA, AssignedAt: at, Active: true},
		{ResourceType: "boss", ResourceID: resource, TenantID: authztest.TenantB, AssignedAt: at, Active: true},
		{ResourceType: "boss", ResourceID: resource, TenantID: gone, AssignedAt: at, Active: true},
		{ResourceType: "boss", ResourceID: resource, TenantID: revoked, AssignedAt: at, Active: false},
	}}}
	model := &fakePlatformAdminModel{names: map[uuid.UUID]string{authztest.TenantA: "TH Demo A", authztest.TenantB: "THCS Demo B", revoked: "Revoked"}}
	q := query.PlatformAdmin{Model: model, Owners: owners, Cursors: codec(t)}

	// A tenant user never reaches the owner nor the tenant names (System Admin only, R20).
	if _, err := q.ListTenantAssignments(authztest.Ctx(ctx, authztest.Staff(authztest.TenantA, "tenant_admin")),
		query.AssignmentsInput{ResourceType: "boss", ResourceID: resource}); err == nil {
		t.Fatal("tenant user listed assignments")
	}
	if owners.calls != 0 || model.nameCalls != 0 {
		t.Fatalf("rejected request reached owner=%d names=%d", owners.calls, model.nameCalls)
	}

	out, err := q.ListTenantAssignments(authztest.Ctx(ctx, authztest.Platform("system_admin")),
		query.AssignmentsInput{ResourceType: "boss", ResourceID: resource})
	if err != nil {
		t.Fatal(err)
	}
	if model.nameCalls != 1 {
		t.Fatalf("tenant names looked up %d times for one page, want 1", model.nameCalls)
	}
	if len(model.asked) != 3 {
		t.Fatalf("names asked for %v, want the 3 active tenants only", model.asked)
	}
	got := map[uuid.UUID]string{}
	for _, a := range out.Data {
		got[a.TenantID] = a.TenantName
	}
	if len(out.Data) != 3 || got[authztest.TenantA] != "TH Demo A" || got[authztest.TenantB] != "THCS Demo B" || got[gone] != "" {
		t.Fatalf("tenant names: %+v", out.Data)
	}
	b, err := json.Marshal(out.Data)
	if err != nil {
		t.Fatal(err)
	}
	if s := string(b); !strings.Contains(s, `"tenant_name":"TH Demo A"`) || strings.Count(s, `"tenant_name"`) != 2 {
		t.Fatalf("wire shape: %s", s)
	}

	// An empty page needs no lookup.
	owners.page = port.AssignmentPage{}
	model.nameCalls = 0
	if out, err = q.ListTenantAssignments(authztest.Ctx(ctx, authztest.Platform("system_admin")),
		query.AssignmentsInput{ResourceType: "boss", ResourceID: resource}); err != nil || len(out.Data) != 0 || model.nameCalls != 0 {
		t.Fatalf("empty page: %+v %v names=%d", out, err, model.nameCalls)
	}
}

// F147-AC-03, F147-AC-04 (TC-TEN-019, TC-TEN-004): listTenantAssignments with resource_type assignment is 422 on
// resource_type for System Admin without calling module learning (a school assignment is tenant data, never assigned);
// a caller that is not System Admin is refused with 403 first.
func TestListTenantAssignmentsRefusesAssignment(t *testing.T) {
	ctx := context.Background()
	owners := &fakeOwners{}
	model := &fakePlatformAdminModel{}
	q := query.PlatformAdmin{Model: model, Owners: owners, Cursors: codec(t)}
	in := query.AssignmentsInput{ResourceType: "assignment", ResourceID: uuid.New()}

	_, err := q.ListTenantAssignments(authztest.Ctx(ctx, authztest.Platform("system_admin")), in)
	var pe *problem.Error
	if !errors.As(err, &pe) || pe.Code != problem.ValidationFailed || len(pe.Fields) != 1 || pe.Fields[0].Field != "resource_type" {
		t.Fatalf("want 422 on resource_type, got %v", err)
	}
	for _, p := range []authz.Principal{authztest.Staff(authztest.TenantA, "school_admin"), authztest.Platform("content_admin"),
		authztest.Platform("game_designer")} {
		_, err := q.ListTenantAssignments(authztest.Ctx(ctx, p), in)
		if !errors.As(err, &pe) || pe.Code != problem.PermissionDenied {
			t.Fatalf("want 403, got %v", err)
		}
	}
	if owners.calls != 0 || model.nameCalls != 0 {
		t.Fatalf("refused list reached the owner (%d) or the tenant names (%d)", owners.calls, model.nameCalls)
	}
}
