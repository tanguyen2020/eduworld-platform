//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/modules"
)

// tenantDataEvents counts the tenant_data.* events of one (resource_type, resource, tenant) announced with owner_module.
func tenantDataEvents(ctx context.Context, t *testing.T, p *platformEnv, typ, rt, owner string, id uuid.UUID, tenant string) int {
	t.Helper()
	return count(ctx, t, p.relay, `SELECT count(*) FROM infra.outbox_events WHERE event_type = $1
		AND envelope->'payload'->>'resource_type' = $2 AND envelope->'payload'->>'owner_module' = $3
		AND envelope->'payload'->>'resource_id' = $4 AND envelope->'payload'->>'tenant_id' = $5`, typ, rt, owner, id.String(), tenant)
}

// F146 US2 (TC-TEN-019): F146-AC-09 — System Admin assigns, lists and unassigns a learning_material and an activity
// through /admin/tenant-assignments with the httpx chain and the real Principal resolution; module identity routes both
// to the learning facade (TEST DOUBLE fakeLearningFacade behind the real gateway and pkg/modcall) and announces
// tenant_data.assigned / unassigned with owner_module learning. Regression: no backend code changes in F146.
func TestF146LearningTypesAssignments(t *testing.T) {
	ctx := context.Background()
	e := setup(ctx, t)
	p := platformHTTP(ctx, t, e, nil)
	a := seedTenant(ctx, t, e.platform, "pgd-f146-a")
	b := seedTenant(ctx, t, e.platform, "pgd-f146-b")
	ta, tb := uuid.MustParse(a.tenant), uuid.MustParse(b.tenant)
	platformUsers(ctx, t, p, a, "f146")
	sa := p.token("sa.f146")
	for _, rt := range []string{"learning_material", "activity"} {
		t.Run(rt, func(t *testing.T) {
			id := p.learn.add(nil, "f146-"+rt, false)
			r := p.do(t, "POST", "/admin/tenant-assignments", sa, map[string]string{"Idempotency-Key": newKey()},
				map[string]any{"resource_type": rt, "resource_id": id, "tenant_ids": []string{a.tenant}})
			if r.status != 200 || len(r.body["data"].([]any)) != 1 || r.body["data"].([]any)[0].(map[string]any)["resource_type"] != rt {
				t.Fatalf("assign: %d %s", r.status, r.raw)
			}
			if !p.learn.visible(ta, id) || p.learn.visible(tb, id) {
				t.Fatal("visibility after assign")
			}
			if tenantDataEvents(ctx, t, p, "tenant_data.assigned", rt, "learning", id, a.tenant) != 1 {
				t.Fatal("tenant_data.assigned owner_module learning")
			}
			r = p.do(t, "GET", "/admin/tenant-assignments?resource_type="+rt+"&resource_id="+id.String(), sa, nil, nil)
			if r.status != 200 || len(r.body["data"].([]any)) != 1 || r.body["data"].([]any)[0].(map[string]any)["tenant_id"] != a.tenant {
				t.Fatalf("list: %d %s", r.status, r.raw)
			}
			r = p.do(t, "DELETE", "/admin/tenant-assignments", sa, map[string]string{"Idempotency-Key": newKey()},
				map[string]any{"resource_type": rt, "resource_id": id, "tenant_ids": []string{a.tenant}, "reason": "Hết hợp đồng nội dung"})
			if r.status != 204 {
				t.Fatalf("unassign: %d %s", r.status, r.raw)
			}
			if p.learn.visible(ta, id) || p.learn.assignments[[2]uuid.UUID{id, ta}] == nil {
				t.Fatal("unassign must soft-delete at the owner, not remove")
			}
			if tenantDataEvents(ctx, t, p, "tenant_data.unassigned", rt, "learning", id, a.tenant) != 1 {
				t.Fatal("tenant_data.unassigned owner_module learning")
			}
		})
	}
}

// F146 US2 (TC-TEN-004): F146-AC-11 — tenant roles (Tenant Admin, School Admin, Academic Manager) and the other platform
// roles (Content Admin, Game Designer, Safety Moderator) get 403 PERMISSION_DENIED + audit authz.denied on assign,
// unassign and list of every type F146 adds to the portal picker; no owner module is called and nothing is announced.
func TestF146TenantDataTypesDenied(t *testing.T) {
	ctx := context.Background()
	e := setup(ctx, t)
	game := newFakeGameBosses() // records every resource_type it is called with
	p := platformHTTP(ctx, t, e, func(g port.OwnerServiceGateway) port.OwnerServiceGateway {
		gw := g.(modules.Gateway)
		gw.GameAssign = game
		return gw
	})
	a := seedTenant(ctx, t, e.platform, "pgd-f146-x")
	platformUsers(ctx, t, p, a, "f146x")
	iss := p.idp.Issuer()
	portalUser(ctx, t, p.env, iss, "am.f146x", "academic_manager", &a.tenant, "tenant", nil)
	portalUser(ctx, t, p.env, iss, "gd.f146x", "game_designer", nil, "platform", nil)
	before := outboxCount(ctx, t, p, "audit.recorded", "authz.denied")
	for _, rt := range []string{"learning_material", "activity", "shop_item", "event_template", "sticker_pack"} {
		id := uuid.Must(uuid.NewV7())
		if rt == "learning_material" || rt == "activity" {
			id = p.learn.add(nil, "f146x-"+rt, false)
		} else {
			game.published[id] = true
		}
		for _, user := range []string{"ad.donvi.f146x", "ad.truong.f146x", "am.f146x", "ca.f146x", "gd.f146x", "sm.f146x"} {
			tok := p.token(user)
			for _, r := range []httpResp{
				p.do(t, "POST", "/admin/tenant-assignments", tok, map[string]string{"Idempotency-Key": newKey()},
					map[string]any{"resource_type": rt, "resource_id": id, "tenant_ids": []string{a.tenant}}),
				p.do(t, "DELETE", "/admin/tenant-assignments", tok, map[string]string{"Idempotency-Key": newKey()},
					map[string]any{"resource_type": rt, "resource_id": id, "tenant_ids": []string{a.tenant}}),
				p.do(t, "GET", "/admin/tenant-assignments?resource_type="+rt+"&resource_id="+id.String(), tok, nil, nil),
			} {
				if r.status != 403 || r.body["code"] != "PERMISSION_DENIED" {
					t.Fatalf("%s %s: %d %s", rt, user, r.status, r.raw)
				}
			}
		}
		if rt == "learning_material" || rt == "activity" {
			if p.learn.assignments[[2]uuid.UUID{id, uuid.MustParse(a.tenant)}] != nil {
				t.Fatalf("%s: a denied call reached module learning", rt)
			}
		}
		if outboxCount(ctx, t, p, "tenant_data.assigned", id.String()) != 0 {
			t.Fatalf("%s: a denied call announced an assignment", rt)
		}
	}
	if outboxCount(ctx, t, p, "audit.recorded", "authz.denied") <= before {
		t.Fatal("audit authz.denied")
	}
	if len(game.types) != 0 {
		t.Fatalf("a denied call reached module game: %v", game.types)
	}
}
