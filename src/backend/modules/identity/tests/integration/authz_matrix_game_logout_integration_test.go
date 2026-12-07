//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/gamelogin"
	identityhttp "github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/presentation/http"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx/httpxtest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/testkit"
)

// F002 T060 authorization matrix of gameLogout (F013-AC-14) through the real httpx chain: only a student through
// the game client reaches it (game_player guard, R23), the X-Tenant-Id must be the student's tenant, and a student
// never revokes the game session of another student, even when holding that student's refresh token.
func TestAuthzMatrixGameLogout(t *testing.T) {
	ctx := context.Background()
	g := newGameIntegration(ctx, t, gameOpts{})
	a := seedTenant(ctx, t, g.platform, "mx-gl-a")
	b := seedTenant(ctx, t, g.platform, "mx-gl-b")
	an := g.student(ctx, t, a, "hs.mx.logout")
	other := g.student(ctx, t, a, "hs.mx.other")
	dev := uuid.New()
	r := g.login(t, "hs.mx.logout", dev)
	if r.code != 200 {
		t.Fatalf("login: %d %v", r.code, r.body)
	}
	rt := tokensOf(t, r)["refresh_token"].(string)
	var sid string
	if err := g.platform.QueryRowContext(ctx, `SELECT keycloak_sid FROM identity.game_auth_sessions WHERE refresh_token_hash = $1`,
		gamelogin.HashToken(rt)).Scan(&sid); err != nil {
		t.Fatal(err)
	}

	// The game auth routes behind the real chain; principals of the test resolver (the use case is the real one).
	idp := httpxtest.NewIDP(t)
	res := &httpxtest.Resolver{}
	spec, err := httpx.LoadSpec(ctx, filepath.Join(testkit.RepoRoot(t), "specs", "openapi", "eduworld-api.v1.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	s, err := httpx.NewServer(httpx.Deps{Auth: idp.AuthConfig(), Keys: idp.JWKS(t), Resolver: res, Spec: spec})
	if err != nil {
		t.Fatal(err)
	}
	if err := identityhttp.RegisterGameAuth(s, identityhttp.GameAuthHandlers{Session: g.auth, IPHashKey: []byte("ip-hash-key")}); err != nil {
		t.Fatal(err)
	}
	hs := httptest.NewServer(s)
	t.Cleanup(hs.Close)
	ta := uuid.MustParse(a.tenant)
	student := func(id uuid.UUID) {
		d := authztest.Student(ta).PrincipalData
		d.UserID = id
		res.Set("sub-"+id.String(), d)
	}
	student(an)
	student(other)
	staff := authztest.Staff(ta, "tenant_admin").PrincipalData
	staff.UserID = uuid.New()
	res.Set("sub-staff", staff)
	sa := authztest.Platform("system_admin").PrincipalData
	sa.UserID = uuid.New()
	res.Set("sub-sa", sa)

	logout := func(token, tenant string) int {
		t.Helper()
		body, _ := json.Marshal(map[string]any{"refresh_token": rt})
		req, _ := http.NewRequest(http.MethodPost, hs.URL+"/api/v1/auth/game/logout", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Tenant-Id", tenant)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		return resp.StatusCode
	}
	live := func() int {
		return count(ctx, t, g.platform, `SELECT count(*) FROM identity.game_auth_sessions WHERE keycloak_sid = $1 AND revoked_at IS NULL`, sid)
	}
	now := time.Now()

	// role_denied: staff (portal or game client) and the System Admin never reach the student route (R23).
	for _, tok := range []string{idp.TokenSID("sub-staff", httpxtest.PortalClient, sid, now), idp.TokenSID("sub-staff", httpxtest.GameClient, sid, now),
		idp.TokenSID("sub-sa", httpxtest.PortalClient, sid, now)} {
		if c := logout(tok, a.tenant); c != 403 {
			t.Fatalf("staff logout: %d", c)
		}
	}
	// cross_tenant: the student's token with tenant B's header is refused before the use case.
	own := idp.TokenSID("sub-"+an.String(), httpxtest.GameClient, sid, now)
	if c := logout(own, b.tenant); c != 403 {
		t.Fatalf("other tenant header: %d", c)
	}
	// Another student holding this student's refresh token: 204 (idempotent contract) but nothing is revoked.
	if c := logout(idp.Token("sub-"+other.String(), httpxtest.GameClient, now), a.tenant); c != 204 {
		t.Fatalf("other student: %d", c)
	}
	if live() != 1 {
		t.Fatal("a refused or foreign logout revoked the session")
	}
	authztest.Cover(t, "gameLogout", authztest.CrossTenant, authztest.RoleDenied)

	// The student themself: 204 and the session is revoked with reason logout.
	if c := logout(own, a.tenant); c != 204 {
		t.Fatalf("own logout: %d", c)
	}
	if live() != 0 || count(ctx, t, g.platform, `SELECT count(*) FROM identity.game_auth_sessions WHERE keycloak_sid = $1 AND revoke_reason = 'logout'`, sid) != 1 {
		t.Fatal("own logout did not revoke")
	}
}
