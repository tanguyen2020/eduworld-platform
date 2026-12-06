//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	gameapi "github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/api"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/modules"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/presentation/consumer"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/modcall"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/outbox"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
)

// fakeGameBosses is a TEST DOUBLE (R17) of the tenant assignment operations of the game facade (F078) for bosses: it
// imitates the rules of command.GameAssignments the F145 flows rely on — platform principal, 422 VALIDATION_FAILED on
// resource_id for an unknown boss (F078),
// 409 CONTENT_NOT_PUBLISHED for a boss without a published version, one active assignment per (boss, tenant), revoke
// keeps the row (soft-delete), list answers the active ones — and records the caller, resource types and keys. The real
// facade on the game database is tested by module game (tests/integration/f145_boss_assignment_test.go).
type fakeGameBosses struct {
	mu        sync.Mutex
	published map[uuid.UUID]bool               // boss → published (absent = unknown)
	rows      map[[2]uuid.UUID]*fakeAssignment // (boss, tenant) → assignment (active = deleted_at IS NULL)
	types     []string                         // resource_type of every call
	callers   []string                         // modcall caller of every call
	keys      []string                         // Idempotency-Key of every write
}

func newFakeGameBosses() *fakeGameBosses {
	return &fakeGameBosses{published: map[uuid.UUID]bool{}, rows: map[[2]uuid.UUID]*fakeAssignment{}}
}

func (f *fakeGameBosses) record(ctx context.Context, rt gameapi.CommonInternalCommonV1ResourceType, write bool) {
	f.types = append(f.types, string(rt))
	f.callers = append(f.callers, modcall.CallerFrom(ctx))
	if k, ok := modcall.IdempotencyKeyFrom(ctx); write && ok {
		f.keys = append(f.keys, k)
	}
}

func (f *fakeGameBosses) check(id uuid.UUID) error {
	pub, ok := f.published[id]
	switch {
	case !ok:
		return problem.Invalid("resource_id", problem.SubInvalid, "is not a live platform resource of module game")
	case !pub:
		return problem.New(problem.ContentNotPublished, "")
	}
	return nil
}

func (f *fakeGameBosses) view(rt gameapi.CommonInternalCommonV1ResourceType, id, tenant uuid.UUID, a *fakeAssignment) gameapi.CommonInternalCommonV1TenantAssignment {
	st := gameapi.CommonInternalCommonV1TenantAssignmentStatus("active")
	if !a.active {
		st = "revoked"
	}
	return gameapi.CommonInternalCommonV1TenantAssignment{AssignmentId: a.id, ResourceType: rt, ResourceId: id, TenantId: tenant,
		AssignedBy: a.by, AssignedAt: a.at, Status: st}
}

func (f *fakeGameBosses) ApplyTenantAssignments(ctx context.Context, req gameapi.ApplyTenantAssignmentsRequestObject) (gameapi.ApplyTenantAssignmentsResponseObject, error) {
	p, err := platformPrincipal(ctx)
	if err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record(ctx, req.Body.ResourceType, true)
	if err := f.check(req.Body.ResourceId); err != nil {
		return nil, err
	}
	out := gameapi.CommonInternalCommonV1TenantAssignmentList{Data: []gameapi.CommonInternalCommonV1TenantAssignment{}}
	for _, tn := range req.Body.TenantIds {
		k := [2]uuid.UUID{req.Body.ResourceId, tn}
		created := false
		if a, ok := f.rows[k]; !ok || !a.active {
			f.rows[k] = &fakeAssignment{id: uuid.Must(uuid.NewV7()), active: true, by: p.UserID, at: time.Now().UTC()}
			created = true
		}
		v := f.view(req.Body.ResourceType, req.Body.ResourceId, tn, f.rows[k])
		v.Created = &created
		out.Data = append(out.Data, v)
	}
	return gameapi.ApplyTenantAssignments200JSONResponse(out), nil
}

func (f *fakeGameBosses) RevokeTenantAssignments(ctx context.Context, req gameapi.RevokeTenantAssignmentsRequestObject) (gameapi.RevokeTenantAssignmentsResponseObject, error) {
	if _, err := platformPrincipal(ctx); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record(ctx, req.Body.ResourceType, true)
	if _, ok := f.published[req.Body.ResourceId]; !ok {
		return nil, problem.Invalid("resource_id", problem.SubInvalid, "is not a live platform resource of module game")
	}
	out := gameapi.CommonInternalCommonV1TenantAssignmentList{Data: []gameapi.CommonInternalCommonV1TenantAssignment{}}
	for _, tn := range req.Body.TenantIds {
		if a, ok := f.rows[[2]uuid.UUID{req.Body.ResourceId, tn}]; ok {
			a.active = false // soft-delete: the row stays
			out.Data = append(out.Data, f.view(req.Body.ResourceType, req.Body.ResourceId, tn, a))
		}
	}
	return gameapi.RevokeTenantAssignments200JSONResponse(out), nil
}

func (f *fakeGameBosses) ListResourceAssignments(ctx context.Context, req gameapi.ListResourceAssignmentsRequestObject) (gameapi.ListResourceAssignmentsResponseObject, error) {
	if _, err := platformPrincipal(ctx); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record(ctx, req.Params.ResourceType, false)
	out := gameapi.CommonInternalCommonV1TenantAssignmentList{Data: []gameapi.CommonInternalCommonV1TenantAssignment{}}
	for k, a := range f.rows {
		if k[0] == req.Params.ResourceId && a.active {
			out.Data = append(out.Data, f.view(req.Params.ResourceType, k[0], k[1], a))
		}
	}
	return gameapi.ListResourceAssignments200JSONResponse(out), nil
}

// active is the number of active assignments of boss for tenant; total counts the soft-deleted ones too.
func (f *fakeGameBosses) active(boss, tenant uuid.UUID) (active, total int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if a, ok := f.rows[[2]uuid.UUID{boss, tenant}]; ok {
		total = 1
		if a.active {
			active = 1
		}
	}
	return active, total
}

// bossEvents counts the outbox events of type about boss for tenant, announced by module identity with owner_module game.
func bossEvents(ctx context.Context, t *testing.T, p *platformEnv, typ string, boss uuid.UUID, tenant string) int {
	t.Helper()
	return count(ctx, t, p.relay, `SELECT count(*) FROM infra.outbox_events WHERE event_type = $1
		AND envelope->'payload'->>'resource_type' = 'boss' AND envelope->'payload'->>'owner_module' = 'game'
		AND envelope->'payload'->>'resource_id' = $2 AND envelope->'payload'->>'tenant_id' = $3`, typ, boss.String(), tenant)
}

// F145 US1 (TC-TEN-019): F145-AC-02, AC-03, AC-05, AC-06, AC-07, AC-08 — System Admin assigns, lists and unassigns a boss
// through /admin/tenant-assignments with the httpx chain and the real Principal resolution; module identity routes boss to
// the game facade (TEST DOUBLE fakeGameBosses behind the real gateway and pkg/modcall), announces tenant_data.assigned /
// unassigned with owner_module game, stores the default assignment of new tenants and replays an Idempotency-Key.
func TestF145BossAssignments(t *testing.T) {
	ctx := context.Background()
	e := setup(ctx, t)
	game := newFakeGameBosses()
	p := platformHTTP(ctx, t, e, func(g port.OwnerServiceGateway) port.OwnerServiceGateway {
		gw := g.(modules.Gateway)
		gw.GameAssign = game
		return gw
	})
	a := seedTenant(ctx, t, e.platform, "pgd-f145-a")
	b := seedTenant(ctx, t, e.platform, "pgd-f145-b")
	ta, tb := uuid.MustParse(a.tenant), uuid.MustParse(b.tenant)
	platformUsers(ctx, t, p, a, "f145")
	sa := p.token("sa.f145")
	boss, draft, unknown := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	game.published[boss], game.published[draft] = true, false
	assign := func(key string, body map[string]any) httpResp {
		return p.do(t, "POST", "/admin/tenant-assignments", sa, map[string]string{"Idempotency-Key": key}, body)
	}
	body := map[string]any{"resource_type": "boss", "resource_id": boss, "tenant_ids": []string{a.tenant}}

	// AC-02: one active assignment for A at module game, tenant_data.assigned (owner_module game) + audit; B not assigned.
	k1 := newKey()
	r := assign(k1, body)
	if r.status != 200 || len(r.body["data"].([]any)) != 1 || r.body["data"].([]any)[0].(map[string]any)["tenant_id"] != a.tenant ||
		r.body["data"].([]any)[0].(map[string]any)["resource_type"] != "boss" {
		t.Fatalf("assign boss: %d %s", r.status, r.raw)
	}
	if n, _ := game.active(boss, ta); n != 1 {
		t.Fatal("no active assignment of the boss for tenant A at module game")
	}
	if n, _ := game.active(boss, tb); n != 0 {
		t.Fatal("tenant B was assigned")
	}
	if bossEvents(ctx, t, p, "tenant_data.assigned", boss, a.tenant) != 1 || outboxCount(ctx, t, p, "audit.recorded", "tenant_data.assigned") != 1 {
		t.Fatal("event tenant_data.assigned (owner_module game) + audit")
	}
	if len(game.callers) == 0 || game.callers[0] != "identity" || len(game.keys) == 0 || game.keys[0] == "" {
		t.Fatalf("facade call context: callers %v keys %v", game.callers, game.keys)
	}
	// AC-08: replay → stored result, no new event; same key, other payload → 409 IDEMPOTENCY_KEY_REUSED.
	if r = assign(k1, body); r.status != 200 || r.header.Get("Idempotent-Replayed") != "true" {
		t.Fatalf("replay: %d %v", r.status, r.header)
	}
	if r = assign(k1, map[string]any{"resource_type": "boss", "resource_id": boss, "tenant_ids": []string{b.tenant}}); r.status != 409 ||
		r.body["code"] != "IDEMPOTENCY_KEY_REUSED" {
		t.Fatalf("key reuse: %d %s", r.status, r.raw)
	}
	// A new key for an already assigned tenant creates no second row nor event (F045 Clarifications 2026-11-28).
	if r = assign(newKey(), body); r.status != 200 || bossEvents(ctx, t, p, "tenant_data.assigned", boss, a.tenant) != 1 {
		t.Fatalf("re-assign: %d %s", r.status, r.raw)
	}
	if _, total := game.active(boss, ta); total != 1 {
		t.Fatal("duplicate assignment row")
	}
	// AC-03: not published → 409 CONTENT_NOT_PUBLISHED, nothing written; unknown → 422 VALIDATION_FAILED (F078 owner rule).
	if r = assign(newKey(), map[string]any{"resource_type": "boss", "resource_id": draft, "tenant_ids": []string{a.tenant}}); r.status != 409 ||
		r.body["code"] != "CONTENT_NOT_PUBLISHED" {
		t.Fatalf("draft boss: %d %s", r.status, r.raw)
	}
	if _, total := game.active(draft, ta); total != 0 || bossEvents(ctx, t, p, "tenant_data.assigned", draft, a.tenant) != 0 {
		t.Fatal("a draft boss was assigned")
	}
	if r = assign(newKey(), map[string]any{"resource_type": "boss", "resource_id": unknown, "tenant_ids": []string{a.tenant}}); r.status != 422 || r.body["code"] != "VALIDATION_FAILED" {
		t.Fatalf("unknown boss: %d %s", r.status, r.raw)
	}

	// AC-06: listTenantAssignments of the boss answers the active tenants from module game.
	list := func() []any {
		r := p.do(t, "GET", "/admin/tenant-assignments?resource_type=boss&resource_id="+boss.String(), sa, nil, nil)
		if r.status != 200 {
			t.Fatalf("list: %d %s", r.status, r.raw)
		}
		return r.body["data"].([]any)
	}
	// tenant_name from identity's own platform.tenants (the name, not the code; F145 live run): the portal Tenant column.
	if _, err := e.platform.ExecContext(ctx, `UPDATE platform.tenants SET name = 'Phòng GD F145 A' WHERE tenant_id = $1`, a.tenant); err != nil {
		t.Fatal(err)
	}
	if l := list(); len(l) != 1 || l[0].(map[string]any)["tenant_id"] != a.tenant ||
		l[0].(map[string]any)["tenant_name"] != "Phòng GD F145 A" {
		t.Fatalf("list boss: %v", l)
	}

	// AC-05: unassign soft-deletes the row at module game, tenant_data.unassigned + audit; the list no longer has A.
	uk := newKey()
	unassign := map[string]any{"resource_type": "boss", "resource_id": boss, "tenant_ids": []string{a.tenant}, "reason": "Hết mùa sự kiện"}
	if r = p.do(t, "DELETE", "/admin/tenant-assignments", sa, map[string]string{"Idempotency-Key": uk}, unassign); r.status != 204 {
		t.Fatalf("unassign: %d %s", r.status, r.raw)
	}
	if n, total := game.active(boss, ta); n != 0 || total != 1 {
		t.Fatal("unassign must soft-delete the row, not remove it")
	}
	if bossEvents(ctx, t, p, "tenant_data.unassigned", boss, a.tenant) != 1 || outboxCount(ctx, t, p, "audit.recorded", "tenant_data.unassigned") != 1 {
		t.Fatal("event tenant_data.unassigned (owner_module game) + audit")
	}
	if l := list(); len(l) != 0 {
		t.Fatalf("list after unassign: %v", l)
	}
	// AC-08 for unassign: replaying the key answers the stored result without a new event.
	if r = p.do(t, "DELETE", "/admin/tenant-assignments", sa, map[string]string{"Idempotency-Key": uk}, unassign); r.status != 204 ||
		bossEvents(ctx, t, p, "tenant_data.unassigned", boss, a.tenant) != 1 {
		t.Fatalf("unassign replay: %d %s", r.status, r.raw)
	}

	// AC-07: apply_to_new_tenants stores a default assignment owned by game; tenant.created assigns the boss to the new
	// tenant (tenant_data.assigned via default_for_new_tenant).
	if r = assign(newKey(), map[string]any{"resource_type": "boss", "resource_id": boss, "apply_to_new_tenants": true}); r.status != 200 {
		t.Fatalf("default assignment: %d %s", r.status, r.raw)
	}
	if count(ctx, t, e.platform, `SELECT count(*) FROM platform.tenant_default_assignments WHERE resource_type = 'boss' AND resource_id = $1
		AND owner_module = 'game' AND deleted_at IS NULL`, boss) != 1 {
		t.Fatal("default assignment row of the boss")
	}
	d := seedTenant(ctx, t, e.platform, "pgd-f145-d")
	td := uuid.MustParse(d.tenant)
	payload, _ := json.Marshal(map[string]any{"tenant_id": d.tenant})
	cons := consumer.DefaultAssignments{Apply: command.ApplyDefaultAssignments{PlatformAdminDeps: p.deps}}
	if err := cons.Handle(ctx, outbox.Envelope{EventID: uuid.Must(uuid.NewV7()), EventType: "tenant.created", OccurredAt: time.Now().UTC(),
		TenantID: &td, Payload: payload}); err != nil {
		t.Fatal(err)
	}
	if n, _ := game.active(boss, td); n != 1 || bossEvents(ctx, t, p, "tenant_data.assigned", boss, d.tenant) != 1 ||
		count(ctx, t, p.relay, `SELECT count(*) FROM infra.outbox_events WHERE event_type = 'tenant_data.assigned'
			AND envelope->'payload'->>'tenant_id' = $1 AND envelope->'payload'->>'via' = 'default_for_new_tenant'`, d.tenant) != 1 {
		t.Fatal("default assignment of the boss for the new tenant")
	}
	for _, rt := range game.types {
		if rt != "boss" {
			t.Fatalf("the game facade was called with resource_type %q", rt)
		}
	}
}

// F145 US1 (TC-TEN-004): F145-AC-09, AC-10 — tenant roles (Tenant Admin, School Admin, Academic Manager) and the other
// platform roles (Content Admin, Game Designer, Safety Moderator) get 403 PERMISSION_DENIED + audit authz.denied on
// assign/unassign/list of a boss and module game is never called; createTenantClone with boss is 422 VALIDATION_FAILED
// without a clone job (R22).
func TestF145BossAssignmentsDenied(t *testing.T) {
	ctx := context.Background()
	e := setup(ctx, t)
	game := newFakeGameBosses()
	p := platformHTTP(ctx, t, e, func(g port.OwnerServiceGateway) port.OwnerServiceGateway {
		gw := g.(modules.Gateway)
		gw.GameAssign = game
		return gw
	})
	a := seedTenant(ctx, t, e.platform, "pgd-f145-x")
	b := seedTenant(ctx, t, e.platform, "pgd-f145-y")
	platformUsers(ctx, t, p, a, "f145x")
	iss := p.idp.Issuer()
	portalUser(ctx, t, p.env, iss, "am.f145x", "academic_manager", &a.tenant, "tenant", nil)
	portalUser(ctx, t, p.env, iss, "gd.f145x", "game_designer", nil, "platform", nil)
	boss := uuid.Must(uuid.NewV7())
	game.published[boss] = true
	before := outboxCount(ctx, t, p, "audit.recorded", "authz.denied")
	for _, user := range []string{"ad.donvi.f145x", "ad.truong.f145x", "am.f145x", "ca.f145x", "gd.f145x", "sm.f145x"} {
		tok := p.token(user)
		h := map[string]string{"Idempotency-Key": newKey()}
		for _, r := range []httpResp{
			p.do(t, "POST", "/admin/tenant-assignments", tok, h, map[string]any{"resource_type": "boss", "resource_id": boss, "tenant_ids": []string{a.tenant}}),
			p.do(t, "DELETE", "/admin/tenant-assignments", tok, map[string]string{"Idempotency-Key": newKey()},
				map[string]any{"resource_type": "boss", "resource_id": boss, "tenant_ids": []string{a.tenant}}),
			p.do(t, "GET", "/admin/tenant-assignments?resource_type=boss&resource_id="+boss.String(), tok, nil, nil),
		} {
			if r.status != 403 || r.body["code"] != "PERMISSION_DENIED" {
				t.Fatalf("%s: %d %s", user, r.status, r.raw)
			}
		}
	}
	if outboxCount(ctx, t, p, "audit.recorded", "authz.denied") <= before {
		t.Fatal("audit authz.denied")
	}
	if len(game.types) != 0 || bossEvents(ctx, t, p, "tenant_data.assigned", boss, a.tenant) != 0 {
		t.Fatalf("a denied call reached module game or announced an assignment: %v", game.types)
	}
	// AC-10: boss is never cloned.
	jobs := count(ctx, t, e.platform, `SELECT count(*) FROM platform.tenant_clone_jobs`)
	r := p.do(t, "POST", "/admin/tenant-clones", p.token("sa.f145x"), map[string]string{"Idempotency-Key": newKey()},
		map[string]any{"source_tenant_id": a.tenant, "target_tenant_id": b.tenant, "resource_type": "boss", "resource_ids": []string{boss.String()}})
	if r.status != 422 || r.body["code"] != "VALIDATION_FAILED" || count(ctx, t, e.platform, `SELECT count(*) FROM platform.tenant_clone_jobs`) != jobs {
		t.Fatalf("clone boss: %d %s", r.status, r.raw)
	}
}
