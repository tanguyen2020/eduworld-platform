//go:build integration

package integration

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
)

// F045 T058 (OQ F057-1, ADMIN_PORTAL §3.7 step 3): previewTenantClone answers the dependency graph of the owning module
// (learning facade TEST DOUBLE behind the real gateway and pkg/modcall) with the checks of createTenantClone, read-only:
// no job, no saga, no outbox event, no Idempotency-Key. Only System Admin: content_admin, safety_moderator and the
// Tenant Admin of the source tenant are refused before the facade is called.
func TestPlatformAdminClonePreview(t *testing.T) {
	ctx := context.Background()
	e := setup(ctx, t)
	p := platformHTTP(ctx, t, e, nil)
	a := seedTenant(ctx, t, e.platform, "pgd-cp-a")
	b := seedTenant(ctx, t, e.platform, "pgd-cp-b")
	off := seedTenant(ctx, t, e.platform, "pgd-cp-off")
	if _, err := e.platform.ExecContext(ctx, `UPDATE platform.tenants SET status = 'disabled' WHERE tenant_id = $1`, off.tenant); err != nil {
		t.Fatal(err)
	}
	ta, tb := uuid.MustParse(a.tenant), uuid.MustParse(b.tenant)
	platformUsers(ctx, t, p, a, "cp")
	sa := p.token("sa.cp")
	q1, qB := p.learn.add(&ta, "cp-1", false), p.learn.add(&tb, "cp-b", false)
	preview := func(body map[string]any, tok string, headers map[string]string) httpResp {
		return p.do(t, "POST", "/admin/tenant-clones:preview", tok, headers, body)
	}
	body := map[string]any{"source_tenant_id": a.tenant, "target_tenant_id": b.tenant, "resource_type": "question",
		"resource_ids": []string{q1.String(), qB.String()}}
	jobs := count(ctx, t, e.platform, `SELECT count(*) FROM platform.tenant_clone_jobs`)
	sagas := count(ctx, t, e.platform, `SELECT count(*) FROM platform.saga_runs`)
	events := count(ctx, t, p.relay, `SELECT count(*) FROM infra.outbox_events WHERE event_type <> 'audit.recorded'`)

	// 200 without Idempotency-Key: the root of the source tenant is cloned, the one of another tenant is a conflict.
	r := preview(body, sa, nil)
	if r.status != 200 || r.body["source_tenant_id"] != a.tenant || r.body["target_tenant_id"] != b.tenant || r.body["resource_type"] != "question" ||
		r.body["conflict_count"] != float64(1) || r.body["truncated"] != false {
		t.Fatalf("preview: %d %s", r.status, r.raw)
	}
	nodes := r.body["nodes"].([]any)
	n0, n1 := nodes[0].(map[string]any), nodes[1].(map[string]any)
	if len(nodes) != 2 || n0["resource_id"] != q1.String() || n0["action"] != "clone" || n0["root"] != true || n0["reason_code"] != nil ||
		n1["resource_id"] != qB.String() || n1["action"] != "conflict" || n1["reason_code"] != "not_in_source_tenant" || len(r.body["edges"].([]any)) != 0 {
		t.Fatalf("nodes: %s", r.raw)
	}
	// System Admin in a tenant session (X-Tenant-Id optional, like createTenantClone) previews too.
	if r = preview(body, sa, map[string]string{"X-Tenant-Id": a.tenant}); r.status != 200 {
		t.Fatalf("system admin in a tenant session: %d %s", r.status, r.raw)
	}
	// identity's own settings type: the settings themselves, no facade call.
	calls := p.learn.previewCalls
	if r = preview(map[string]any{"source_tenant_id": a.tenant, "target_tenant_id": b.tenant, "resource_type": "tenant_settings",
		"resource_ids": []string{a.tenant}}, sa, nil); r.status != 200 || len(r.body["nodes"].([]any)) != 1 || r.body["conflict_count"] != float64(0) ||
		p.learn.previewCalls != calls {
		t.Fatalf("tenant_settings: %d %s", r.status, r.raw)
	}

	// F045 T067 (OQ F030): activity is clonable, so its preview reaches module learning (no longer 422).
	calls = p.learn.previewCalls
	act := p.learn.add(&ta, "cp-act", false)
	if r = preview(map[string]any{"source_tenant_id": a.tenant, "target_tenant_id": b.tenant, "resource_type": "activity",
		"resource_ids": []string{act.String()}}, sa, nil); r.status != 200 || r.body["resource_type"] != "activity" ||
		r.body["conflict_count"] != float64(0) || p.learn.previewCalls != calls+1 {
		t.Fatalf("activity: %d %s", r.status, r.raw)
	}

	// The checks of createTenantClone → 422, before the facade.
	calls = p.learn.previewCalls
	for name, bad := range map[string]map[string]any{
		"same tenant": {"source_tenant_id": a.tenant, "target_tenant_id": a.tenant, "resource_type": "question", "resource_ids": []string{q1.String()}},
		"not allowed": {"source_tenant_id": a.tenant, "target_tenant_id": b.tenant, "resource_type": "quest", "resource_ids": []string{q1.String()}},
		"student":     {"source_tenant_id": a.tenant, "target_tenant_id": b.tenant, "resource_type": "student", "resource_ids": []string{q1.String()}},
		"disabled":    {"source_tenant_id": a.tenant, "target_tenant_id": off.tenant, "resource_type": "question", "resource_ids": []string{q1.String()}},
		"unknown":     {"source_tenant_id": a.tenant, "target_tenant_id": uuid.NewString(), "resource_type": "question", "resource_ids": []string{q1.String()}},
		"too many":    {"source_tenant_id": a.tenant, "target_tenant_id": b.tenant, "resource_type": "question", "resource_ids": manyIDs(501)},
	} {
		if r = preview(bad, sa, nil); r.status != 422 || r.body["code"] != "VALIDATION_FAILED" {
			t.Fatalf("%s: %d %s", name, r.status, r.raw)
		}
	}
	// F045 T065 [Confirmed — owner "chốt hết", 2026-12-08]: competition has no clone step → challenge_template is 422 on
	// resource_type (like createTenantClone), no longer 503.
	r = preview(map[string]any{"source_tenant_id": a.tenant, "target_tenant_id": b.tenant, "resource_type": "challenge_template",
		"resource_ids": []string{uuid.NewString()}}, sa, nil)
	wantField422(t, "challenge_template preview", r)
	if msg, _ := r.body["errors"].([]any)[0].(map[string]any)["message"].(string); !strings.Contains(msg, "cannot be cloned yet") {
		t.Fatalf("challenge_template preview message: %s", r.raw)
	}
	if p.learn.previewCalls != calls {
		t.Fatal("an invalid preview reached the facade")
	}

	// Only System Admin: platform roles without platform.tenant_data.clone and the Tenant Admin of the source tenant
	// (cross tenant, R22) are refused before the facade.
	for name, req := range map[string]struct {
		tok     string
		headers map[string]string
	}{
		"content_admin":    {p.token("ca.cp"), nil},
		"safety_moderator": {p.token("sm.cp"), nil},
		"tenant admin":     {p.token("ad.donvi.cp"), map[string]string{"X-Tenant-Id": a.tenant}},
		"school admin":     {p.token("ad.truong.cp"), map[string]string{"X-Tenant-Id": a.tenant}},
	} {
		if r = preview(body, req.tok, req.headers); r.status != 403 {
			t.Fatalf("%s: %d %s", name, r.status, r.raw)
		}
	}
	if p.learn.previewCalls != calls {
		t.Fatal("a denied preview reached the facade")
	}
	authztest.Cover(t, "previewTenantClone", authztest.CrossTenant, authztest.RoleDenied)

	// The owning module down → 503 UNAVAILABLE, never a guessed graph.
	p.learn.down = true
	if r = preview(body, sa, nil); r.status != 503 {
		t.Fatalf("module down: %d %s", r.status, r.raw)
	}
	p.learn.down = false

	// Read-only: no job, no saga, no event other than audit.
	if count(ctx, t, e.platform, `SELECT count(*) FROM platform.tenant_clone_jobs`) != jobs ||
		count(ctx, t, e.platform, `SELECT count(*) FROM platform.saga_runs`) != sagas ||
		count(ctx, t, p.relay, `SELECT count(*) FROM infra.outbox_events WHERE event_type <> 'audit.recorded'`) != events {
		t.Fatal("the preview wrote a job, a saga or an event")
	}
	if len(p.learn.clones(tb)) != 0 {
		t.Fatal("the preview cloned")
	}
}
