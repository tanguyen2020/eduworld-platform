package command_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
)

// recordingOwners is a TEST DOUBLE (R17) of the owner facades: it records every call as "<op>:<resource_type>" and
// assigns each requested tenant (it never refuses a type, so a call that reaches it is visible).
type recordingOwners struct {
	port.OwnerServiceGateway
	calls []string
}

func (o *recordingOwners) ApplyAssignments(_ context.Context, _, rt string, id uuid.UUID, tenants []uuid.UUID) ([]port.ResourceAssignment, error) {
	o.calls = append(o.calls, "apply:"+rt)
	out := make([]port.ResourceAssignment, 0, len(tenants))
	for _, t := range tenants {
		out = append(out, port.ResourceAssignment{AssignmentID: uuid.New(), ResourceType: rt, ResourceID: id, TenantID: t,
			AssignedBy: uuid.New(), AssignedAt: time.Now().UTC(), Active: true})
	}
	return out, nil
}

func (o *recordingOwners) RevokeAssignments(_ context.Context, _, rt string, _ uuid.UUID, _ []uuid.UUID, _ string) ([]port.ResourceAssignment, error) {
	o.calls = append(o.calls, "revoke:"+rt)
	return nil, nil
}

// fakePlatformRepo is a TEST DOUBLE (R17) of write.PlatformAdminRepository for the assignment use cases.
type fakePlatformRepo struct {
	write.PlatformAdminRepository
	active   []uuid.UUID
	defaults []write.DefaultAssignment
	added    []write.DefaultAssignment
	removed  int
}

func (r *fakePlatformRepo) InactiveTenants(context.Context, []uuid.UUID) ([]uuid.UUID, error) {
	return nil, nil
}
func (r *fakePlatformRepo) ActiveTenantIDs(context.Context) ([]uuid.UUID, error) {
	return r.active, nil
}
func (r *fakePlatformRepo) DefaultAssignments(context.Context) ([]write.DefaultAssignment, error) {
	return r.defaults, nil
}

func (r *fakePlatformRepo) AddDefaultAssignment(_ context.Context, d write.DefaultAssignment) error {
	r.added = append(r.added, d)
	return nil
}

func (r *fakePlatformRepo) RemoveDefaultAssignment(context.Context, string, uuid.UUID, uuid.UUID, time.Time) (bool, error) {
	r.removed++
	return true, nil
}

type assignHarness struct {
	uow    *fakeUoW
	repo   *fakePlatformRepo
	owners *recordingOwners
	events *fakeEvents
	audit  *fakeAudit
	deps   command.PlatformAdminDeps
}

func newAssignHarness() *assignHarness {
	h := &assignHarness{uow: &fakeUoW{}, repo: &fakePlatformRepo{active: []uuid.UUID{authztest.TenantA, authztest.TenantB}},
		owners: &recordingOwners{}, events: &fakeEvents{}, audit: &fakeAudit{}}
	h.deps = command.PlatformAdminDeps{UoW: h.uow, Repo: h.repo, Owners: h.owners, Events: h.events, Audit: h.audit}
	return h
}

// nothingWritten fails when a refused request reached an owner facade, opened a transaction or wrote anything.
func (h *assignHarness) nothingWritten(t *testing.T) {
	t.Helper()
	if len(h.owners.calls) != 0 || h.uow.calls != 0 || len(h.repo.added) != 0 || h.repo.removed != 0 ||
		len(h.events.events) != 0 || len(h.audit.events) != 0 {
		t.Fatalf("refused request had effects: owners=%v uow=%d defaults=%d removed=%d events=%d audit=%d", h.owners.calls,
			h.uow.calls, len(h.repo.added), h.repo.removed, len(h.events.events), len(h.audit.events))
	}
}

// wantResourceType422 fails unless err is 422 VALIDATION_FAILED on the field resource_type.
func wantResourceType422(t *testing.T, err error) {
	t.Helper()
	var pe *problem.Error
	if !errors.As(err, &pe) || pe.Code != problem.ValidationFailed {
		t.Fatalf("want 422 VALIDATION_FAILED, got %v", err)
	}
	if len(pe.Fields) != 1 || pe.Fields[0].Field != "resource_type" {
		t.Fatalf("want one error on resource_type, got %+v", pe.Fields)
	}
}

func wantDenied(t *testing.T, err error) {
	t.Helper()
	var pe *problem.Error
	if !errors.As(err, &pe) || pe.Code != problem.PermissionDenied {
		t.Fatalf("want 403 PERMISSION_DENIED, got %v", err)
	}
}

// F147-AC-02 (TC-TEN-019): assignToTenants with resource_type assignment — by tenant_ids, apply_to_all_tenants or
// apply_to_new_tenants alone — is 422 on resource_type before any facade call, transaction or write: no default rule, no
// tenant_data.assigned, no audit. A resent request (same body, unknown resource id) is refused the same way.
func TestAssignToTenantsRefusesAssignment(t *testing.T) {
	sa := authztest.Ctx(context.Background(), authztest.Platform("system_admin"))
	id := uuid.New() // any id: the type is checked before the record
	for name, in := range map[string]command.AssignInput{
		"tenant_ids":           {ResourceType: "assignment", ResourceID: id, TenantIDs: []uuid.UUID{authztest.TenantB}},
		"apply_to_all_tenants": {ResourceType: "assignment", ResourceID: id, ApplyToAll: true},
		"apply_to_new_tenants": {ResourceType: "assignment", ResourceID: id, ApplyToNew: true},
		"all_and_new":          {ResourceType: "assignment", ResourceID: id, ApplyToAll: true, ApplyToNew: true},
	} {
		t.Run(name, func(t *testing.T) {
			h := newAssignHarness()
			for range 2 {
				_, err := command.AssignToTenants{PlatformAdminDeps: h.deps}.Handle(sa, in)
				wantResourceType422(t, err)
			}
			h.nothingWritten(t)
		})
	}
	// Control: a platform type goes through to its owner (the refusal is about assignment only).
	h := newAssignHarness()
	if _, err := (command.AssignToTenants{PlatformAdminDeps: h.deps}).Handle(sa, command.AssignInput{ResourceType: "question_set", ResourceID: id,
		TenantIDs: []uuid.UUID{authztest.TenantB}}); err != nil || len(h.owners.calls) != 1 || h.owners.calls[0] != "apply:question_set" {
		t.Fatalf("question_set: %v %v", err, h.owners.calls)
	}
}

// F147-AC-03 (TC-TEN-019): unassignFromTenants with resource_type assignment is 422 on resource_type: no revoke call to
// module learning, no tenant_data.unassigned, and remove_default soft-deletes no rule.
func TestUnassignFromTenantsRefusesAssignment(t *testing.T) {
	sa := authztest.Ctx(context.Background(), authztest.Platform("system_admin"))
	for _, removeDefault := range []bool{false, true} {
		h := newAssignHarness()
		err := command.UnassignFromTenants{PlatformAdminDeps: h.deps}.Handle(sa, command.UnassignInput{ResourceType: "assignment",
			ResourceID: uuid.New(), TenantIDs: []uuid.UUID{authztest.TenantA}, Reason: "hết năm học", RemoveDefault: removeDefault})
		wantResourceType422(t, err)
		h.nothingWritten(t)
	}
}

// F147-AC-04 (TC-TEN-004): a caller that is not System Admin — a tenant role, or another platform role — is refused
// with 403 before the type is checked (no hint of which types are assignable), and nothing reaches an owner.
func TestTenantDataAssignmentDeniedBeforeTypeCheck(t *testing.T) {
	ctx := context.Background()
	for name, p := range map[string]authz.Principal{
		"school_admin":     authztest.Staff(authztest.TenantA, "school_admin"),
		"tenant_admin":     authztest.Staff(authztest.TenantA, "tenant_admin"),
		"academic_manager": authztest.Staff(authztest.TenantA, "academic_manager"),
		"content_admin":    authztest.Platform("content_admin"),
		"game_designer":    authztest.Platform("game_designer"),
	} {
		t.Run(name, func(t *testing.T) {
			h := newAssignHarness()
			pctx := authztest.Ctx(ctx, p)
			_, err := command.AssignToTenants{PlatformAdminDeps: h.deps}.Handle(pctx, command.AssignInput{ResourceType: "assignment",
				ResourceID: uuid.New(), TenantIDs: []uuid.UUID{authztest.TenantA}, ApplyToNew: true})
			wantDenied(t, err)
			err = command.UnassignFromTenants{PlatformAdminDeps: h.deps}.Handle(pctx, command.UnassignInput{ResourceType: "assignment",
				ResourceID: uuid.New(), TenantIDs: []uuid.UUID{authztest.TenantA}})
			wantDenied(t, err)
			h.nothingWritten(t)
		})
	}
}

// F147-AC-06: a live default rule for assignment written before F147 is skipped when a tenant is created — no call to
// the owner for it, a WARN without PII (resource_type and code only) — while the other rules are still applied and the
// handler returns no error (the event is not dead-lettered).
func TestApplyDefaultAssignmentsSkipsLegacyAssignmentRule(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelWarn})))
	t.Cleanup(func() { slog.SetDefault(prev) })

	h := newAssignHarness()
	legacy, qs, admin := uuid.New(), uuid.New(), uuid.New()
	h.repo.defaults = []write.DefaultAssignment{
		{ID: uuid.New(), ResourceType: "assignment", ResourceID: legacy, OwnerModule: "learning", CreatedBy: admin}, // TEST FIXTURE: pre-F147 rule
		{ID: uuid.New(), ResourceType: "question_set", ResourceID: qs, OwnerModule: "learning", CreatedBy: admin},
	}
	newTenant := uuid.New()
	n, err := command.ApplyDefaultAssignments{PlatformAdminDeps: h.deps}.Handle(context.Background(), newTenant, uuid.New(), time.Now().UTC())
	if err != nil {
		t.Fatalf("handler error (would dead-letter tenant.created): %v", err)
	}
	if n != 1 || len(h.owners.calls) != 1 || h.owners.calls[0] != "apply:question_set" {
		t.Fatalf("applied %d, owner calls %v; want only question_set", n, h.owners.calls)
	}
	if len(h.events.events) != 1 || h.events.events[0].Type != "tenant_data.assigned" {
		t.Fatalf("events %+v", h.events.events)
	}
	log := buf.String()
	if !strings.Contains(log, `"msg":"default assignment skipped"`) || !strings.Contains(log, `"resource_type":"assignment"`) ||
		!strings.Contains(log, `"code":"VALIDATION_FAILED"`) || !strings.Contains(log, `"level":"WARN"`) {
		t.Fatalf("WARN log: %s", log)
	}
	for _, leak := range []string{legacy.String(), admin.String(), newTenant.String()} {
		if strings.Contains(log, leak) {
			t.Fatalf("WARN log carries an identifier %s: %s", leak, log)
		}
	}
}
