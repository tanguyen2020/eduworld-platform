//go:build integration

package integration

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/infrastructure/persistence"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx/httpxtest"
)

// TestF142AuthzIsolation covers F142-AC-11 (the nine operations: System Admin only — a tenant role, competition_admin,
// liveops, safety_moderator, a student game token and a platform role through the game client are refused) and
// F142-AC-12 (X-Tenant-Id of another tenant is 404; the repositories see the rows of the session tenant only).
func TestF142AuthzIsolation(t *testing.T) {
	v := setupVoid(t)
	a, b := v.kidA(), v.kidA()
	m, _ := v.playedMatch(v.tenantA, []line{{a, 0, "win", 5}, {b, 1, "loss", 2}}, ranked())
	v.signal(v.tenantA, m, []kid{a, b}, "fast_answer", 1)
	var review uuid.UUID
	if err := v.su.QueryRowContext(context.Background(), `SELECT review_id FROM competition.integrity_reviews WHERE match_id = $1`, m).
		Scan(&review); err != nil {
		t.Fatal(err)
	}
	void := uuid.MustParse(v.propose(v.tenantA, m))
	m2, _ := v.playedMatch(v.tenantA, []line{{a, 0, "win", 4}, {b, 1, "loss", 2}}, ranked())

	type op struct {
		method, path string
		idem         bool
		body         any
	}
	ops := map[string]op{
		"listIntegrityReviews":   {http.MethodGet, "/game-admin/integrity-reviews", false, nil},
		"createIntegrityReview":  {http.MethodPost, "/game-admin/integrity-reviews", true, map[string]any{"match_id": m2, "note": "Mở xem xét thủ công trận này"}},
		"getIntegrityReview":     {http.MethodGet, "/game-admin/integrity-reviews/" + review.String(), false, nil},
		"dismissIntegrityReview": {http.MethodPost, "/game-admin/integrity-reviews/" + review.String() + ":dismiss", true, map[string]any{"note": "Không có bất thường nào cả"}},
		"listMatchVoids":         {http.MethodGet, "/game-admin/match-voids", false, nil},
		"createMatchVoid":        {http.MethodPost, "/game-admin/match-voids", true, voidBody(m2)},
		"getMatchVoid":           {http.MethodGet, "/game-admin/match-voids/" + void.String(), false, nil},
		"approveMatchVoid":       {http.MethodPost, "/game-admin/match-voids/" + void.String() + ":approve", true, nil},
		"rejectMatchVoid":        {http.MethodPost, "/game-admin/match-voids/" + void.String() + ":reject", true, map[string]any{"note": "Bằng chứng chưa đủ để vô hiệu"}},
	}
	tokens := map[string]string{"school_admin": v.staffToken(v.tenantA, "school_admin"), "student": a.token}
	for _, role := range []string{"competition_admin", "liveops", "safety_moderator", "game_designer"} {
		tokens[role], _ = v.admin(role)
	}
	{
		// A System Admin through the game client (public gateway): the portal guard refuses it.
		p := authztest.Platform("system_admin")
		sub := "kc-platform-" + uuid.NewString()
		v.res.Set(sub, p.PrincipalData)
		tokens["system_admin@game"] = v.idp.Token(sub, httpxtest.GameClient, time.Now())
	}
	for name, o := range ops {
		for who, tok := range tokens {
			idem := ""
			if o.idem {
				idem = key()
			}
			r := v.sa(tok, v.tenantA, o.method, o.path, idem, o.body)
			if r.status != http.StatusForbidden && r.status != http.StatusUnauthorized {
				t.Fatalf("%s as %s: %d %s", name, who, r.status, r.raw)
			}
		}
		// Without a token: 401.
		if r := v.sa("", v.tenantA, o.method, o.path, "", o.body); r.status != http.StatusUnauthorized {
			t.Fatalf("%s anonymous: %d", name, r.status)
		}
	}
	if n := v.count(`SELECT count(*) FROM competition.match_voids`); n != 1 {
		t.Fatalf("a refused request changed the voids: %d", n)
	}
	if n := v.count(`SELECT count(*) FROM competition.match_voids WHERE status = 'pending_approval'`); n != 1 {
		t.Fatal("a refused request decided the void")
	}

	// X-Tenant-Id of another tenant: the rows of A do not exist (404, no leak); writes too — a review or a void of a match
	// of A opened in tenant B is 404 (the match does not exist there) and writes nothing.
	for name, o := range ops {
		if strings.HasPrefix(name, "list") {
			continue
		}
		idem := ""
		if o.idem {
			idem = key()
		}
		if r := v.sa(v.sa2, v.tenantB, o.method, o.path, idem, o.body); r.status != http.StatusNotFound {
			t.Fatalf("%s in tenant B: %d %s", name, r.status, r.raw)
		}
	}
	if n := v.count(`SELECT count(*) FROM competition.match_voids WHERE tenant_id = $1`, v.tenantB); n != 0 {
		t.Fatalf("a void of a match of A written in tenant B: %d", n)
	}
	if n := v.count(`SELECT count(*) FROM competition.integrity_reviews WHERE tenant_id = $1`, v.tenantB); n != 0 {
		t.Fatalf("a review of a match of A written in tenant B: %d", n)
	}
	// A list with tenant_ids of B only does not show A.
	if r := v.sa(v.sa1, uuid.Nil, http.MethodGet, "/game-admin/match-voids?tenant_ids="+v.tenantB.String(), "", nil); r.status != http.StatusOK ||
		len(r.data()) != 0 {
		t.Fatalf("voids of B: %d %s", r.status, r.raw)
	}
	// Repository (RLS + infra.current_tenant_id()): tenant B sees neither the review nor the void of A.
	sc, err := authz.EventScope(v.tenantB)
	if err != nil {
		t.Fatal(err)
	}
	if err := v.uow.InTenantTx(jobCtx(), sc, func(ctx context.Context) error {
		r, err := persistence.IntegrityStore{}.Review(ctx, review)
		if err != nil || r != nil {
			t.Errorf("review of A in B: %v %v", r, err)
		}
		vv, err := persistence.IntegrityStore{}.Void(ctx, void)
		if err != nil || vv != nil {
			t.Errorf("void of A in B: %v %v", vv, err)
		}
		mm, err := persistence.IntegrityStore{}.Match(ctx, m)
		if err != nil || mm != nil {
			t.Errorf("match of A in B: %v %v", mm, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if len(v.audits("authz.denied")) == 0 {
		t.Fatal("the refusals are not audited")
	}
	authztest.Cover(t, "listIntegrityReviews", authztest.RoleDenied)
	authztest.Cover(t, "listMatchVoids", authztest.RoleDenied)
	authztest.Cover(t, "createIntegrityReview", authztest.CrossTenant, authztest.RoleDenied)
	authztest.Cover(t, "getIntegrityReview", authztest.CrossTenant, authztest.RoleDenied)
	authztest.Cover(t, "dismissIntegrityReview", authztest.CrossTenant, authztest.RoleDenied)
	authztest.Cover(t, "createMatchVoid", authztest.CrossTenant, authztest.RoleDenied)
	authztest.Cover(t, "getMatchVoid", authztest.CrossTenant, authztest.RoleDenied)
	authztest.Cover(t, "approveMatchVoid", authztest.CrossTenant, authztest.RoleDenied)
	authztest.Cover(t, "rejectMatchVoid", authztest.CrossTenant, authztest.RoleDenied)
}
