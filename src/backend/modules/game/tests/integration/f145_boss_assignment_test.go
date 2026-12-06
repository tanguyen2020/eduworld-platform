//go:build integration

package integration

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/api"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/presentation/facade"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
)

const (
	bossF145      = "0193a5f4-6c1e-7b2a-9d1f-000000145101" // solo-friendly grade-3 boss assigned through the facade
	bossF145Draft = "0193a5f4-6c1e-7b2a-9d1f-000000145102" // published then unpublished: no current version
)

// F145-AC-02 … AC-06 (receiving side, TC-TEN-019, TC-TEN-001): module game assigns a boss through the facade operations
// module identity calls (applyTenantAssignments/revokeTenantAssignments/listResourceAssignments, resource_type boss) on
// the game database: a published boss gets one active row of infra.tenant_resource_assignments per tenant + audit
// tenant_data.assigned; a boss without a current version is 409 CONTENT_NOT_PUBLISHED and an unknown one 422
// VALIDATION_FAILED on resource_id like every game resource (F078 contract; spec Clarifications 2026-12-06), nothing
// written. Only the assigned tenant sees the boss (listBosses) and may create an encounter (other tenant 404, not
// revealed); revoking soft-deletes the row (deleted_at, deleted_by) + audit tenant_data.unassigned, hides the boss and
// refuses new encounters, while the encounter already running keeps playing on its pinned version.
func TestF145BossAssignmentThroughFacade(t *testing.T) {
	ctx := context.Background()
	e := setup(ctx, t, envOpts{})
	e.publishWorld(ctx, t)
	e.publishBosses(ctx, t, []command.ContentItem{
		bossItem(bossF145, "math.boss.f145", []int{3}, "party_optional", soloBossEdit),
		bossItem(bossF145Draft, "math.boss.f145_draft", []int{3}, "solo", nil),
	}) // no tenant: assigned below through the facade only
	a := e.actors()
	if r := e.adminCall(t, http.MethodPost, "/game-admin/bosses/"+bossF145Draft+":unpublish", a.liveops, "", map[string]any{"reason": "Gỡ để sửa"}); r.status != http.StatusOK {
		t.Fatalf("unpublish: %d %s", r.status, r.raw)
	}
	fa := facade.GameAdmin{Assignments: e.assignUC(), Catalog: e.adminQueries()}
	sa := authztest.Ctx(ctx, authztest.Platform("system_admin"))
	boss := api.CommonInternalCommonV1ResourceTypeBoss
	apply := func(id string, tenants ...uuid.UUID) (api.ApplyTenantAssignmentsResponseObject, error) {
		return fa.ApplyTenantAssignments(sa, api.ApplyTenantAssignmentsRequestObject{Body: &api.ApplyTenantAssignmentsJSONRequestBody{
			ResourceType: boss, ResourceId: uuid.MustParse(id), TenantIds: tenants}})
	}
	rows := func(id string, active bool) int {
		cond := "deleted_at IS NULL"
		if !active {
			cond = "deleted_at IS NOT NULL AND deleted_by IS NOT NULL"
		}
		return count(ctx, t, e.platform, `SELECT count(*) FROM infra.tenant_resource_assignments WHERE resource_type = 'boss'
			AND resource_id = $1 AND tenant_id = $2 AND `+cond, id, e.tenantA)
	}

	// AC-03: no current version → 409 CONTENT_NOT_PUBLISHED; unknown → 422 on resource_id (F078); nothing written.
	if _, err := apply(bossF145Draft, e.tenantA); !codeIs(err, "CONTENT_NOT_PUBLISHED") {
		t.Fatalf("assign unpublished boss: %v", err)
	}
	if _, err := apply(uuid.NewString(), e.tenantA); !codeIs(err, "VALIDATION_FAILED") {
		t.Fatalf("assign unknown boss: %v", err)
	}
	if rows(bossF145Draft, true) != 0 || e.audits(ctx, t, "tenant_data.assigned") != 0 {
		t.Fatal("a refused assignment wrote something")
	}

	// AC-02: one active row for A + audit; a second apply creates nothing (created = false).
	res, err := apply(bossF145, e.tenantA)
	if err != nil {
		t.Fatal(err)
	}
	out := res.(api.ApplyTenantAssignments200JSONResponse)
	if len(out.Data) != 1 || out.Data[0].ResourceType != boss || out.Data[0].TenantId != e.tenantA || !createdFlag(out.Data[0].Created, true) {
		t.Fatalf("assign: %+v", out)
	}
	if res, err = apply(bossF145, e.tenantA); err != nil || !createdFlag(res.(api.ApplyTenantAssignments200JSONResponse).Data[0].Created, false) {
		t.Fatalf("assign again: %v", err)
	}
	if rows(bossF145, true) != 1 || e.audits(ctx, t, "tenant_data.assigned") != 1 || e.events(ctx, t, "tenant_data.assigned") != 0 {
		t.Fatal("one active row + one audit; the domain event is module identity's")
	}

	// AC-06: listResourceAssignments answers the active tenants.
	listed := func() int {
		r, err := fa.ListResourceAssignments(sa, api.ListResourceAssignmentsRequestObject{Params: api.ListResourceAssignmentsParams{
			ResourceType: boss, ResourceId: uuid.MustParse(bossF145)}})
		if err != nil {
			t.Fatal(err)
		}
		return len(r.(api.ListResourceAssignments200JSONResponse).Data)
	}
	if listed() != 1 {
		t.Fatal("list assignments of the boss")
	}

	// AC-04: tenant A sees the boss and plays it; tenant B neither sees it nor can create an encounter (404).
	an := e.studentOfGrade(ctx, t, e.tenantA, e.schoolA, 3)
	bao := e.studentOfGrade(ctx, t, e.tenantB, e.schoolB, 3)
	tokA, tokB := e.device(an).token, e.device(bao).token
	sees := func(s student, tok string) bool {
		r := e.do(t, http.MethodGet, "/game/bosses?limit=50", tok, map[string]string{"X-Tenant-Id": s.tenant.String()}, nil)
		if r.status != http.StatusOK {
			t.Fatalf("listBosses: %d %s", r.status, r.raw)
		}
		return strings.Contains(r.raw, bossF145)
	}
	if !sees(an, tokA) || sees(bao, tokB) || strings.Contains(e.do(t, http.MethodGet, "/game/bosses?limit=50", tokA,
		map[string]string{"X-Tenant-Id": an.tenant.String()}, nil).raw, bossF145Draft) {
		t.Fatal("listBosses: only the assigned, published boss for tenant A")
	}
	if r := e.createSolo(t, bao, tokB, bossF145); r.status != http.StatusNotFound {
		t.Fatalf("tenant B create: %d %s", r.status, r.raw)
	}
	r := e.createSolo(t, an, tokA, bossF145)
	if r.status != http.StatusCreated {
		t.Fatalf("tenant A create: %d %s", r.status, r.raw)
	}
	enc := r.body["encounter_id"].(string)
	replyOK(t, e.bossReady(t, an, enc), "ready")

	// AC-05: revoke soft-deletes the row + audit; the boss disappears for A and new encounters are 404, the running
	// encounter still takes answers on its pinned version.
	rv, err := fa.RevokeTenantAssignments(sa, api.RevokeTenantAssignmentsRequestObject{Body: &api.RevokeTenantAssignmentsJSONRequestBody{
		ResourceType: boss, ResourceId: uuid.MustParse(bossF145), TenantIds: []uuid.UUID{e.tenantA}, Reason: "Hết mùa sự kiện"}})
	if err != nil || rv.(api.RevokeTenantAssignments200JSONResponse).Data[0].Status != "revoked" {
		t.Fatalf("revoke: %+v %v", rv, err)
	}
	if rows(bossF145, true) != 0 || rows(bossF145, false) != 1 || e.audits(ctx, t, "tenant_data.unassigned") != 1 {
		t.Fatal("revoke must soft-delete the row (deleted_at, deleted_by) with an audit")
	}
	if listed() != 0 || sees(an, tokA) {
		t.Fatal("the revoked boss is still listed for tenant A")
	}
	if r := e.createSolo(t, an, tokA, bossF145); r.status != http.StatusNotFound {
		t.Fatalf("create after revoke: %d %s", r.status, r.raw)
	}
	q := e.questions(t, an, "p1")[0]
	replyOK(t, e.bossAnswer(t, an, enc, q.phase, q.req, q.inst, answerOK), "answer of the running encounter")
	if status, _, _, _, _, _ := e.encounterRow(ctx, t, enc); status == "" {
		t.Fatal("the running encounter is gone")
	}
}
