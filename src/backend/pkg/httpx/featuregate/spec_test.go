package featuregate_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/clock"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx/featuregate/gatetest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx/httpxtest"
)

const mergedSpec = "../../../../../specs/openapi/eduworld-api.v1.yaml"

// SC-006, F012-AC-40 (test generated from OpenAPI): every operation of the merged spec with x-portal-action
// is gated — action or parent menu disabled → 403 FEATURE_DISABLED with feature_key, except can_disable =
// false actions, which are never blocked. Registration also proves every x-portal-action is in the catalog.
func TestEveryPortalOperation(t *testing.T) {
	if testing.Short() {
		t.Skip("loads the merged spec")
	}
	doc, err := httpx.LoadSpec(context.Background(), mergedSpec)
	if err != nil {
		t.Fatal(err)
	}
	cat := loadCatalog(t)
	idp := httpxtest.NewIDP(t)
	clk := clock.NewFake(time.Now().UTC())
	src := &fakeSource{}
	gate := newGate(t, src, clk)
	res := &httpxtest.Resolver{}
	srv, err := httpx.NewServer(httpx.Deps{Auth: idp.AuthConfig(), Keys: idp.JWKS(t), Resolver: res, Clock: clk, Spec: doc, FeatureGate: gate})
	if err != nil {
		t.Fatal(err)
	}
	res.Set("sa", authz.PrincipalData{UserID: uuid.New(), UserType: authz.UserTypeStaff, IsSystemAdmin: true,
		Grants: []authz.Grant{{Role: "system_admin", ScopeKind: authz.RoleScopePlatform}}})
	token := idp.Token("sa", httpxtest.PortalClient, clk.Now())

	cases, _ := gatetest.Register(t, srv, doc, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))

	call := func(c gatetest.Case) (int, string, string) {
		req := httptest.NewRequest(c.Method, c.URL, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		var body map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		code, _ := body["code"].(string)
		fk, _ := body["feature_key"].(string)
		return rec.Code, code, fk
	}
	protected := 0
	for _, c := range cases {
		a, found := cat.Action(c.Action)
		if !found {
			t.Fatalf("%s: action %s not in catalog", c.OpID, c.Action)
		}
		for _, off := range []struct{ menus, actions []string }{{[]string{a.Menu}, nil}, {nil, []string{c.Action}}} {
			src.set(nil, off.menus, off.actions)
			gate.Invalidate(nil)
			status, code, fk := call(c)
			want := c.Action
			if off.menus != nil {
				want = a.Menu
			}
			if !a.CanDisable {
				if code == "FEATURE_DISABLED" {
					t.Errorf("%s %s: protected action %s blocked", c.Method, c.URL, c.Action)
				}
				continue
			}
			if status != http.StatusForbidden || code != "FEATURE_DISABLED" || fk != want {
				t.Errorf("%s (%s %s): status %d code %q feature_key %q, want 403 FEATURE_DISABLED %q", c.OpID, c.Method, c.URL, status, code, fk, want)
			}
		}
		if !a.CanDisable {
			protected++
		}
	}
	t.Logf("%d portal operation/action pairs checked (%d with can_disable = false)", len(cases), protected)
}
