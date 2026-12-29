//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/valkey-io/valkey-go"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/featuretoggle"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/persistence/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/persistence/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/clock"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/entx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx/featuregate"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx/featuregate/gatetest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx/httpxtest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/testkit"
)

// F012 T051 — F012-AC-40, F012-AC-41 (TC-CMS-MENU-02, TC-CMS-MENU-04) with the real featuregate.Source of module identity
// (PostgreSQL rows, Valkey cache) behind the real pkg/httpx chain, over every operation of the merged spec that has
// x-portal-action or x-portal-shell. The handler of every operation refuses a missing permission and the requests have no
// body, so a request that passes the gate ends with PERMISSION_DENIED or, before the handler, with what the spec refuses in it
// (VALIDATION_FAILED, BAD_REQUEST, PRECONDITION_REQUIRED); the gate comes before both.
func TestFeatureGateEveryPortalOperation(t *testing.T) {
	const ttl = time.Minute // feature_toggle_cache_ttl
	ctx := context.Background()
	e := setup(ctx, t)
	a := uuid.MustParse(seedTenant(ctx, t, e.platform, "pgd-gate-a").tenant)
	b := uuid.MustParse(seedTenant(ctx, t, e.platform, "pgd-gate-b").tenant)
	_, addr := testkit.StartValkey(ctx, t)
	vk, err := valkey.NewClient(valkey.ClientOption{InitAddress: []string{addr}, DisableCache: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(vk.Close)
	src := featuretoggle.Source{Reader: read.FeatureFlagModel{Session: e.read}, C: vk, TTL: ttl}
	flags := command.FeatureFlags{UoW: e.uow, Repo: write.FeatureFlagRepo{}, Events: e.deps.Events, Audit: e.deps.Audit, Cache: src}

	root := testkit.RepoRoot(t)
	catalog, err := featuregate.LoadCatalog(filepath.Join(root, "specs", "portal", "menu-catalog.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := httpx.LoadSpec(ctx, filepath.Join(root, "specs", "openapi", "eduworld-api.v1.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	idp, clk, users := httpxtest.NewIDP(t), clock.NewFake(time.Now().UTC()), &httpxtest.Resolver{}
	server := func(src featuregate.Source) (*httpx.Server, *featuregate.Gate, []gatetest.Case, []gatetest.Case) {
		gate, err := featuregate.New(featuregate.Options{Source: src, Catalog: catalog, TTL: ttl, PrincipalTTL: ttl, Clock: clk,
			Registerer: prometheus.NewRegistry()})
		if err != nil {
			t.Fatal(err)
		}
		srv, err := httpx.NewServer(httpx.Deps{Auth: idp.AuthConfig(), Keys: idp.JWKS(t), Resolver: users, Clock: clk, Spec: doc,
			FeatureGate: gate, Registerer: prometheus.NewRegistry()})
		if err != nil {
			t.Fatal(err)
		}
		actions, shell := gatetest.Register(t, srv, doc, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p, _ := authz.PrincipalFrom(r.Context())
			httpx.WriteError(w, r, authz.Require(r.Context(), p, authz.PermPlatformSettingsWrite, authz.Resource{}))
		}))
		return srv, gate, actions, shell
	}
	srv, gate, actions, shell := server(src)

	// Nobody holds a permission; the role without permission lets the System Admin into the platform routes.
	users.Set("sa", authz.PrincipalData{UserID: uuid.New(), UserType: authz.UserTypeStaff, IsSystemAdmin: true,
		Grants: []authz.Grant{{Role: "system_admin", ScopeKind: authz.RoleScopePlatform}}})
	users.Set("staff-a", authz.PrincipalData{UserID: uuid.New(), UserType: authz.UserTypeStaff, TenantID: &a})
	users.Set("staff-b", authz.PrincipalData{UserID: uuid.New(), UserType: authz.UserTypeStaff, TenantID: &b})
	users.Set("student-a", authz.PrincipalData{UserID: uuid.New(), UserType: authz.UserTypeStudent, TenantID: &a})
	type answer struct {
		status    int
		code, key string
	}
	call := func(h http.Handler, c gatetest.Case, sub, azp string, tenant *uuid.UUID) answer {
		req := httptest.NewRequest(c.Method, c.URL, nil)
		if sub != "" {
			req.Header.Set("Authorization", "Bearer "+idp.Token(sub, azp, clk.Now()))
		}
		if tenant != nil {
			req.Header.Set(httpx.TenantHeader, tenant.String())
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		var body struct {
			Code string `json:"code"`
			Key  string `json:"feature_key"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		return answer{rec.Code, body.Code, body.Key}
	}
	off := func(key string) answer { return answer{http.StatusForbidden, "FEATURE_DISABLED", key} }
	passed := answer{code: "past the gate"}
	past := map[string]int{"PERMISSION_DENIED": 0, "VALIDATION_FAILED": 0, "BAD_REQUEST": 0, "PRECONDITION_REQUIRED": 0}
	// The guard platform_role of /admin and /game-admin (F002-AC-18) comes before the gate: staff of a tenant never gets as
	// far as learning what is off there.
	platformRoute := func(c gatetest.Case) bool {
		return strings.HasPrefix(c.URL, httpx.BasePath+"/admin/") || strings.HasPrefix(c.URL, httpx.BasePath+"/game-admin/")
	}
	denied := answer{http.StatusForbidden, "PERMISSION_DENIED", ""}
	staff := func(c gatetest.Case, want answer) answer {
		if platformRoute(c) {
			return denied
		}
		return want
	}
	expect := func(what string, c gatetest.Case, got, want answer) {
		t.Helper()
		if _, ok := past[got.code]; ok && want == passed {
			past[got.code]++
			return
		}
		if got != want {
			t.Errorf("%s: %s %s (%s): %+v, want %+v", what, c.OpID, c.URL, c.Action, got, want)
		}
	}

	saCtx := authz.WithPrincipal(ctx, authz.NewPrincipal(authz.PrincipalData{UserID: uuid.New(), UserType: authz.UserTypeStaff, IsSystemAdmin: true,
		Grants: []authz.Grant{{Role: "system_admin", ScopeKind: authz.RoleScopePlatform, Permissions: []authz.Permission{authz.PermPlatformFeatureFlagWrite}}}}))
	versions := map[string]int64{}
	put := func(key, state string, tenant *uuid.UUID) {
		t.Helper()
		in := command.FeatureFlagWrite{Scope: "platform", State: state, Reason: "Kiểm thử featuregate", TenantID: tenant}
		if tenant != nil {
			in.Scope = "tenant"
		}
		f, _, err := flags.Put(saCtx, key, in, versions[key])
		if err != nil {
			t.Fatalf("putFeatureFlag %s: %v", key, err)
		}
		versions[key] = f.Version
	}
	var actionKeys, menuKeys []string
	seen := map[string]bool{}
	for _, c := range actions {
		x, ok := catalog.Action(c.Action)
		if !ok {
			t.Fatalf("%s: %s not in the catalog", c.OpID, c.Action)
		}
		if !x.CanDisable {
			continue
		}
		if !seen[x.Key] {
			actionKeys = append(actionKeys, x.Key)
		}
		if !seen[x.Menu] {
			menuKeys = append(menuKeys, x.Menu)
		}
		seen[x.Key], seen[x.Menu] = true, true
	}
	// everyCase checks every operation for the staff of tenant A (state off), the staff of tenant B and the System Admin
	// without tenant (both on), a request without token, and a game token of tenant A.
	everyCase := func(what string, key func(featuregate.Action) string) (blocked, protected int) {
		t.Helper()
		for _, c := range actions {
			x, _ := catalog.Action(c.Action)
			want := passed
			if x.CanDisable {
				want = off(key(x))
				blocked++
			} else {
				protected++
			}
			expect(what+", tenant A", c, call(srv, c, "staff-a", httpxtest.PortalClient, &a), staff(c, want))
			expect(what+", System Admin in tenant A", c, call(srv, c, "sa", httpxtest.PortalClient, &a), want)
			expect(what+", tenant B", c, call(srv, c, "staff-b", httpxtest.PortalClient, &b), passed)
			expect(what+", System Admin on the platform", c, call(srv, c, "sa", httpxtest.PortalClient, nil), passed)
			if got := call(srv, c, "", "", &a); got.status != http.StatusUnauthorized {
				t.Errorf("%s, no token: %s: %+v, want 401 before the gate", what, c.OpID, got)
			}
			if got := call(srv, c, "student-a", httpxtest.GameClient, &a); got.code == "FEATURE_DISABLED" {
				t.Errorf("%s, game token: %s blocked", what, c.OpID)
			}
		}
		for _, c := range shell {
			if got := call(srv, c, "staff-a", httpxtest.PortalClient, &a); got.code == "FEATURE_DISABLED" {
				t.Errorf("%s: shell operation %s blocked", what, c.OpID)
			}
		}
		return blocked, protected
	}

	for _, k := range actionKeys {
		put(k, "disabled", &a)
	}
	blocked, protected := everyCase("actions off", func(x featuregate.Action) string { return x.Key })
	for _, k := range actionKeys {
		put(k, "inherit", &a)
	}
	for _, k := range menuKeys {
		put(k, "disabled", &a)
	}
	gate.Invalidate(&a) // what the consumer of platform_settings.changed does
	everyCase("menus off", func(x featuregate.Action) string { return x.Menu })
	if past["PERMISSION_DENIED"] == 0 || past["VALIDATION_FAILED"] == 0 {
		t.Errorf("requests past the gate: %v, want some at the handler and some at the validation", past)
	}
	t.Logf("%d operation/action pairs (%d disabled, %d can_disable = false), %d shell operations, %d action and %d menu flags; past the gate: %v",
		len(actions), blocked, protected, len(shell), len(actionKeys), len(menuKeys), past)

	// The platform default reaches the System Admin without X-Tenant-Id, and a change without its event is in force at the
	// latest after the TTL.
	var probe gatetest.Case
	for _, c := range actions {
		if x, _ := catalog.Action(c.Action); x.CanDisable && !platformRoute(c) {
			probe = c
			break
		}
	}
	x, _ := catalog.Action(probe.Action)
	put(x.Menu, "inherit", &a)
	put(x.Menu, "disabled", nil)
	expect("cached state before the TTL", probe, call(srv, probe, "sa", httpxtest.PortalClient, nil), passed)
	clk.Advance(ttl)
	expect("platform default after the TTL", probe, call(srv, probe, "sa", httpxtest.PortalClient, nil), off(x.Menu))
	expect("platform default inherited by tenant B after the TTL", probe, call(srv, probe, "staff-b", httpxtest.PortalClient, &b), off(x.Menu))
	put(x.Menu, "enabled", nil)
	clk.Advance(ttl)
	expect("enabled again after the TTL", probe, call(srv, probe, "sa", httpxtest.PortalClient, nil), passed)

	// The state cannot be read (database closed) and no cache has it: 503 for what can be turned off, nothing else.
	app, platform := open(t, e.cl.ModuleDSN("identity", "app")), open(t, e.cl.ModuleDSN("identity", "platform"))
	down, err := entx.NewReadSession("identity", entx.DBs{App: app, Platform: platform})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = app.Close(), platform.Close()
	srvDown, _, _, _ := server(featuretoggle.Source{Reader: read.FeatureFlagModel{Session: down}})
	for _, c := range actions {
		want := passed
		if x, _ := catalog.Action(c.Action); x.CanDisable {
			want = answer{http.StatusServiceUnavailable, "UNAVAILABLE", ""}
		}
		expect("state unreadable", c, call(srvDown, c, "sa", httpxtest.PortalClient, &a), want)
	}
}
