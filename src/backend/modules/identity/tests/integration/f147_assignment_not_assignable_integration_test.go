//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/presentation/consumer"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/outbox"
)

// ownerCallRecorder wraps the real owner gateway and records the assignment calls by resource type (TEST DOUBLE
// instrumentation, R17): a refused request must never reach the owner module.
type ownerCallRecorder struct {
	port.OwnerServiceGateway
	mu    sync.Mutex
	calls []string
}

func (r *ownerCallRecorder) record(op, rt string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = append(r.calls, op+":"+rt)
}

func (r *ownerCallRecorder) seen(rt string) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []string
	for _, c := range r.calls {
		if len(c) > len(rt) && c[len(c)-len(rt)-1:] == ":"+rt {
			out = append(out, c)
		}
	}
	return out
}

func (r *ownerCallRecorder) ApplyAssignments(ctx context.Context, module, rt string, id uuid.UUID, tenants []uuid.UUID) ([]port.ResourceAssignment, error) {
	r.record("apply", rt)
	return r.OwnerServiceGateway.ApplyAssignments(ctx, module, rt, id, tenants)
}

func (r *ownerCallRecorder) RevokeAssignments(ctx context.Context, module, rt string, id uuid.UUID, tenants []uuid.UUID, reason string) ([]port.ResourceAssignment, error) {
	r.record("revoke", rt)
	return r.OwnerServiceGateway.RevokeAssignments(ctx, module, rt, id, tenants, reason)
}

func (r *ownerCallRecorder) ListAssignments(ctx context.Context, module, rt string, id uuid.UUID, cursor string, limit int) (port.AssignmentPage, error) {
	r.record("list", rt)
	return r.OwnerServiceGateway.ListAssignments(ctx, module, rt, id, cursor, limit)
}

func f147Platform(ctx context.Context, t *testing.T, e *env) (*platformEnv, *ownerCallRecorder) {
	t.Helper()
	rec := &ownerCallRecorder{}
	p := platformHTTP(ctx, t, e, func(g port.OwnerServiceGateway) port.OwnerServiceGateway {
		rec.OwnerServiceGateway = g
		return rec
	})
	return p, rec
}

// wantField422 fails unless r is 422 VALIDATION_FAILED with an error on resource_type.
func wantField422(t *testing.T, what string, r httpResp) {
	t.Helper()
	if r.status != 422 || r.body["code"] != "VALIDATION_FAILED" {
		t.Fatalf("%s: %d %s", what, r.status, r.raw)
	}
	errs, _ := r.body["errors"].([]any)
	if len(errs) != 1 || errs[0].(map[string]any)["field"] != "resource_type" {
		t.Fatalf("%s: want one error on resource_type: %s", what, r.raw)
	}
}

// F147 US1 (TC-TEN-019): F147-AC-02, F147-AC-03 — through the httpx chain with the real Principal resolution, System
// Admin's assignToTenants (tenant_ids, apply_to_all_tenants, apply_to_new_tenants), unassignFromTenants (with and without
// remove_default) and listTenantAssignments with resource_type assignment answer 422 on resource_type; module learning
// (TEST DOUBLE fakeLearningFacade, which would accept the id) is never called, and nothing is written: no
// platform.tenant_default_assignments row, no assignment, no tenant_data.* event, no tenant_data.* audit.
func TestF147AssignmentNotAssignable(t *testing.T) {
	ctx := context.Background()
	e := setup(ctx, t)
	p, rec := f147Platform(ctx, t, e)
	a := seedTenant(ctx, t, e.platform, "pgd-f147-a")
	b := seedTenant(ctx, t, e.platform, "pgd-f147-b")
	platformUsers(ctx, t, p, a, "f147")
	sa := p.token("sa.f147")
	id := p.learn.add(nil, "f147-assignment", false) // the double would assign it: only identity can stop the call

	for name, body := range map[string]map[string]any{
		"tenant_ids":           {"resource_type": "assignment", "resource_id": id, "tenant_ids": []string{b.tenant}},
		"apply_to_all_tenants": {"resource_type": "assignment", "resource_id": id, "apply_to_all_tenants": true},
		"apply_to_new_tenants": {"resource_type": "assignment", "resource_id": id, "apply_to_new_tenants": true},
	} {
		key := newKey()
		for range 2 { // resent with the same key: refused again, nothing stored
			wantField422(t, "assign "+name, p.do(t, "POST", "/admin/tenant-assignments", sa, map[string]string{"Idempotency-Key": key}, body))
		}
	}
	for _, removeDefault := range []bool{false, true} {
		wantField422(t, "unassign", p.do(t, "DELETE", "/admin/tenant-assignments", sa, map[string]string{"Idempotency-Key": newKey()},
			map[string]any{"resource_type": "assignment", "resource_id": id, "tenant_ids": []string{a.tenant}, "reason": "hết năm học",
				"remove_default": removeDefault}))
	}
	wantField422(t, "list", p.do(t, "GET", "/admin/tenant-assignments?resource_type=assignment&resource_id="+id.String(), sa, nil, nil))

	if got := rec.seen("assignment"); len(got) != 0 {
		t.Fatalf("module learning was called for assignment: %v", got)
	}
	for _, tn := range []string{a.tenant, b.tenant} {
		if p.learn.assignments[[2]uuid.UUID{id, uuid.MustParse(tn)}] != nil {
			t.Fatalf("assignment written for tenant %s", tn)
		}
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM platform.tenant_default_assignments WHERE resource_type = 'assignment'`); n != 0 {
		t.Fatalf("%d default assignment rules stored for assignment", n)
	}
	for _, ev := range []string{"tenant_data.assigned", "tenant_data.unassigned"} {
		if n := outboxCount(ctx, t, p, ev, id.String()); n != 0 {
			t.Fatalf("%d %s events for the refused assignment", n, ev)
		}
	}
	for _, action := range []string{"tenant_data.assigned", "tenant_data.unassigned", "tenant_data.default_assignment_added", "tenant_data.default_assignment_removed"} {
		if n := outboxCount(ctx, t, p, "audit.recorded", action); n != 0 {
			t.Fatalf("%d audits %s for the refused assignment", n, action)
		}
	}

	// Control: a platform type still goes through to module learning on the same harness.
	qs := p.learn.add(nil, "f147-qs", false)
	if r := p.do(t, "POST", "/admin/tenant-assignments", sa, map[string]string{"Idempotency-Key": newKey()},
		map[string]any{"resource_type": "question_set", "resource_id": qs, "tenant_ids": []string{b.tenant}}); r.status != 200 ||
		len(rec.seen("question_set")) != 1 {
		t.Fatalf("question_set control: %d %s %v", r.status, r.raw, rec.calls)
	}
}

// F147 US1 (TC-TEN-004): F147-AC-04 — tenant roles (Tenant Admin, School Admin, Academic Manager) and the other platform
// roles (Content Admin, Game Designer, Safety Moderator) get 403 PERMISSION_DENIED, each call audited as authz.denied, on
// assign, unassign and list of assignment; module learning is never called.
func TestF147AssignmentDenied(t *testing.T) {
	ctx := context.Background()
	e := setup(ctx, t)
	p, rec := f147Platform(ctx, t, e)
	a := seedTenant(ctx, t, e.platform, "pgd-f147-x")
	platformUsers(ctx, t, p, a, "f147x")
	iss := p.idp.Issuer()
	portalUser(ctx, t, p.env, iss, "am.f147x", "academic_manager", &a.tenant, "tenant", nil)
	portalUser(ctx, t, p.env, iss, "gd.f147x", "game_designer", nil, "platform", nil)
	id := p.learn.add(nil, "f147x-assignment", false)
	for _, user := range []string{"ad.donvi.f147x", "ad.truong.f147x", "am.f147x", "ca.f147x", "gd.f147x", "sm.f147x"} {
		tok := p.token(user)
		for op, call := range map[string]func() httpResp{
			"assign": func() httpResp {
				return p.do(t, "POST", "/admin/tenant-assignments", tok, map[string]string{"Idempotency-Key": newKey()},
					map[string]any{"resource_type": "assignment", "resource_id": id, "apply_to_new_tenants": true})
			},
			"unassign": func() httpResp {
				return p.do(t, "DELETE", "/admin/tenant-assignments", tok, map[string]string{"Idempotency-Key": newKey()},
					map[string]any{"resource_type": "assignment", "resource_id": id, "tenant_ids": []string{a.tenant}})
			},
			"list": func() httpResp {
				return p.do(t, "GET", "/admin/tenant-assignments?resource_type=assignment&resource_id="+id.String(), tok, nil, nil)
			},
		} {
			before := outboxCount(ctx, t, p, "audit.recorded", "authz.denied")
			if r := call(); r.status != 403 || r.body["code"] != "PERMISSION_DENIED" {
				t.Fatalf("%s %s: %d %s", user, op, r.status, r.raw)
			}
			if outboxCount(ctx, t, p, "audit.recorded", "authz.denied") <= before {
				t.Fatalf("%s %s: no audit authz.denied", user, op)
			}
		}
	}
	if len(rec.calls) != 0 {
		t.Fatalf("a denied call reached an owner module: %v", rec.calls)
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM platform.tenant_default_assignments`); n != 0 {
		t.Fatalf("%d default rules written by denied calls", n)
	}
}

// F147 US1 (TC-TEN-019): F147-AC-06 — a live default rule for assignment stored before F147 (inserted directly, TEST
// FIXTURE) is skipped when tenant.created is handled through the durable consumer's transaction: module learning is not
// called for it and the new tenant gets no such assignment, the other default (question_set) is still applied, the
// handler returns nil (no dead letter) and the old rule is kept as is (no data migration, R12/R21).
func TestF147LegacyAssignmentDefaultRule(t *testing.T) {
	ctx := context.Background()
	e := setup(ctx, t)
	p, rec := f147Platform(ctx, t, e)
	a := seedTenant(ctx, t, e.platform, "pgd-f147-l")
	platformUsers(ctx, t, p, a, "f147l")
	qs := p.learn.add(nil, "f147l-qs", false)
	if r := p.do(t, "POST", "/admin/tenant-assignments", p.token("sa.f147l"), map[string]string{"Idempotency-Key": newKey()},
		map[string]any{"resource_type": "question_set", "resource_id": qs, "apply_to_new_tenants": true}); r.status != 200 {
		t.Fatalf("question_set default: %d %s", r.status, r.raw)
	}
	legacy := p.learn.add(nil, "f147l-legacy", false) // the double would assign it if identity called module learning
	if _, err := e.platform.ExecContext(ctx, `INSERT INTO platform.tenant_default_assignments (default_assignment_id, resource_type,
		resource_id, owner_module, created_by) VALUES ($1, 'assignment', $2, 'learning', $3)`, uuid.Must(uuid.NewV7()), legacy, uuid.New()); err != nil {
		t.Fatal(err)
	}

	d := seedTenant(ctx, t, e.platform, "pgd-f147-d")
	td := uuid.MustParse(d.tenant)
	payload, _ := json.Marshal(map[string]any{"tenant_id": d.tenant})
	opts := consumer.DefaultAssignmentsOptions(consumer.DefaultAssignments{Apply: command.ApplyDefaultAssignments{PlatformAdminDeps: p.deps}},
		e.uow, e.app, nil)
	env := outbox.Envelope{EventID: uuid.Must(uuid.NewV7()), EventType: "tenant.created", OccurredAt: time.Now().UTC(), TenantID: &td,
		Payload: payload}
	if err := outbox.Replay(ctx, opts, &td, []outbox.Envelope{env}); err != nil {
		t.Fatalf("tenant.created must not fail (dead letter) on the legacy rule: %v", err)
	}
	if !p.learn.visible(td, qs) {
		t.Fatal("the question_set default was not applied to the new tenant")
	}
	if p.learn.visible(td, legacy) || p.learn.assignments[[2]uuid.UUID{legacy, td}] != nil {
		t.Fatal("the legacy assignment rule was applied to the new tenant")
	}
	if got := rec.seen("assignment"); len(got) != 0 {
		t.Fatalf("module learning was called for the legacy assignment rule: %v", got)
	}
	if outboxCount(ctx, t, p, "tenant_data.assigned", legacy.String()) != 0 {
		t.Fatal("tenant_data.assigned announced for the legacy rule")
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM platform.tenant_default_assignments WHERE resource_type = 'assignment'
		AND resource_id = $1 AND deleted_at IS NULL`, legacy); n != 1 {
		t.Fatalf("the legacy rule must be kept as is (no data migration): %d live", n)
	}
}
