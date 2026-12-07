//go:build integration

package integration

import (
	"context"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/query"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/featuretoggle"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/persistence/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/persistence/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/portalcatalog"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/presentation/facade"
	identityhttp "github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/presentation/http"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx/httpxtest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/idempotency"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/ids"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/page"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/testkit"
)

// matrixEnv is the harness of the F002 T060 authorization matrix of module identity (the operations listed in
// test/authz/uncovered_baseline.txt when the check moved to the mounted routes): the F010/F011/F012/F015/F016 route
// groups behind the real httpx chain (authentication, X-Tenant-Id, principal, guards, OpenAPI validation,
// idempotency) with the real Principal resolution (roles read from identity.user_roles), the use cases on the real
// repositories, outbox and read models. Keycloak (kcUsers), object storage (memStorage), the school import queue
// (schoolQueueSpy) and the game session revoker (revokeRecorder) are TEST DOUBLES of this package (R17).
//
// Actors (portal tokens; hs.a holds a game-client token):
//
//	sa    system_admin            ca    content_admin (platform, no platform.*/tenant.* permission)
//	sm    safety_moderator        ad.a  tenant_admin of A          ad.b  tenant_admin of B
//	sc.a  school_admin of A limited to a.school                     am.a  academic_manager of A
//	nr.a  staff of A without any role                               hs.a  student of A
type matrixEnv struct {
	*httpEnv
	idp   *httpxtest.IDP
	a, b  fixture
	users map[string]uuid.UUID
}

func matrixHTTP(ctx context.Context, t *testing.T, prefix string) *matrixEnv {
	t.Helper()
	e := setup(ctx, t)
	// Composition-root hook: denials are audited as authz.denied through the outbox.
	authz.Configure(authz.Hooks{Recorder: e.deps.Audit})
	t.Cleanup(func() { authz.Configure(authz.Hooks{}) })
	idp := httpxtest.NewIDP(t)
	model := read.PrincipalModel{Session: e.read}
	res := facadeResolver{f: facade.Principals{Resolve: query.ResolvePrincipal{Model: model}}}
	spec, err := httpx.LoadSpec(ctx, filepath.Join(testkit.RepoRoot(t), "specs", "openapi", "eduworld-api.v1.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	srv, err := httpx.NewServer(httpx.Deps{Auth: idp.AuthConfig(), Keys: idp.JWKS(t), Resolver: res, Spec: spec,
		Idempotency: idempotency.NewStore(e.app, 0, nil)})
	if err != nil {
		t.Fatal(err)
	}
	ws, err := portalcatalog.Load(filepath.Join(testkit.RepoRoot(t), "specs", "portal", "menu-catalog.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	codec, _ := page.NewCodec([]byte(strings.Repeat("k", 32)))
	toggles := featuretoggle.Source{Reader: read.FeatureFlagModel{Session: e.read}}
	kc := newKCUsers()
	sd := command.SchoolDeps{UoW: e.uow, Tenants: write.TenantRepo{}, Schools: write.SchoolRepo{}, Catalog: write.CatalogRepo{},
		Events: e.deps.Events, Audit: e.deps.Audit}
	userRoles := command.UserRoles{UoW: e.uow, Repo: write.UserRoleRepo{}, Events: e.deps.Events, Audit: e.deps.Audit}
	h := identityhttp.Handlers{
		CreateTenant: command.CreateTenant{TenantDeps: e.deps}, UpdateTenant: command.UpdateTenant{TenantDeps: e.deps},
		ListTenants:       query.ListTenants{Model: read.TenantModel{Session: e.read}, Cursors: codec},
		CreateAdminSchool: command.CreateAdminTenantSchool{SchoolDeps: sd}, UpdateAdminSchool: command.UpdateAdminTenantSchool{SchoolDeps: sd},
		UpdateTenantSchool: command.UpdateTenantSchool{SchoolDeps: sd}, ApproveTenantSchool: command.ApproveTenantSchool{SchoolDeps: sd},
		CreateCommonStudents: command.CreateCommonStudents{UoW: e.uow, Tenants: write.TenantRepo{}, Accounts: write.AccountRepo{}, Students: write.StudentRepo{},
			KC: kc, Events: e.deps.Events, Audit: e.deps.Audit, LocalIssuer: localIssuer},
		Catalog:         command.Catalog{CatalogDeps: command.CatalogDeps{UoW: e.uow, Catalog: write.CatalogWriter{}, Events: e.deps.Events, Audit: e.deps.Audit}},
		Org:             query.Org{Model: read.OrgModel{Session: e.read}, Cursors: codec, Audit: e.deps.Audit},
		Sis:             query.Sis{Issues: read.SisIssueModel{Session: e.read}, Cursors: codec},
		ResolveSisIssue: command.ResolveSisIssue{UoW: e.uow, Issues: write.SisSyncRepo{}, Events: e.deps.Events, Audit: e.deps.Audit},
		CreateSisImport: command.CreateSisImport{UoW: e.uow, Imports: write.SisSyncRepo{}, Storage: &memStorage{objects: map[string][]byte{}}, Audit: e.deps.Audit},
		SisImports:      query.SisImports{Model: read.SisImportModel{Session: e.read}},
		CreateSchoolImport: command.CreateSchoolImport{UoW: e.uow, Imports: write.SchoolImportRepo{}, Storage: &memStorage{objects: map[string][]byte{}},
			Jobs: &schoolQueueSpy{}, Audit: e.deps.Audit},
		SchoolImports:  query.SchoolImports{Model: read.SchoolImportModel{Session: e.read}},
		SisAdmin:       query.SisAdmin{Model: read.SisAdminModel{Session: e.read}, Cursors: codec},
		SisConnections: command.SisConnections{UoW: e.uow, Connections: write.SisConnectionRepo{}, Audit: e.deps.Audit, Cursors: codec},
		Me:             query.Me{Model: model, Workspaces: ws, Toggles: toggles, Features: toggles},
		UserRoles:      userRoles, UserRoleList: query.UserRoles{Model: model, Cursors: codec},
		Staff: command.Staff{UoW: e.uow, Repo: write.StaffRepo{}, Roles: userRoles, KC: kc, Events: e.deps.Events, Audit: e.deps.Audit,
			LocalIssuer: localIssuer},
		UserList: query.TenantUsers{Model: model, Cursors: codec},
		Roles:    command.Roles{UoW: e.uow, Repo: write.RoleRepo{}, Events: e.deps.Events, Audit: e.deps.Audit},
		RoleList: query.Roles{Model: model, Cursors: codec},
	}
	if err := identityhttp.Register(srv, h); err != nil {
		t.Fatal(err)
	}
	if err := identityhttp.RegisterSettings(srv, settingsHandlers(e, codec)); err != nil {
		t.Fatal(err)
	}
	rec := &revokeRecorder{}
	if err := identityhttp.RegisterLifecycle(srv, lifecycleHandlers(e, kc, rec, codec)); err != nil {
		t.Fatal(err)
	}
	hs := httptest.NewServer(srv)
	t.Cleanup(hs.Close)
	m := &matrixEnv{httpEnv: &httpEnv{env: e, srv: hs, idp: idp, kc: kc, revoker: rec}, idp: idp, users: map[string]uuid.UUID{}}
	m.a = seedTenant(ctx, t, e.platform, prefix+"-a")
	m.b = seedTenant(ctx, t, e.platform, prefix+"-b")
	iss := idp.Issuer()
	staff := func(name, role string, tenant *string, scope string, school *string) {
		portalUser(ctx, t, e, iss, name, role, tenant, scope, school)
		m.users[name] = m.userID(ctx, t, name)
	}
	staff("sa", "system_admin", nil, "platform", nil)
	staff("ca", "content_admin", nil, "platform", nil)
	staff("sm", "safety_moderator", nil, "platform", nil)
	staff("ad.a", "tenant_admin", &m.a.tenant, "tenant", nil)
	staff("ad.b", "tenant_admin", &m.b.tenant, "tenant", nil)
	staff("sc.a", "school_admin", &m.a.tenant, "school", &m.a.school)
	staff("am.a", "academic_manager", &m.a.tenant, "tenant", nil)
	m.users["nr.a"] = staffUser(ctx, t, e, "nr.a", &m.a.tenant)
	m.link(ctx, t, "nr.a")
	m.users["hs.a"] = enrolled(ctx, t, e.platform, m.a, "hs.a")
	m.link(ctx, t, "hs.a")
	// An active account: a pending one is refused ACCOUNT_DEACTIVATED before any permission check, which would hide
	// what the matrix is about.
	if _, err := e.platform.ExecContext(ctx, `UPDATE identity.users SET status = 'active' WHERE user_id = $1`, m.users["hs.a"]); err != nil {
		t.Fatal(err)
	}
	return m
}

func (m *matrixEnv) userID(ctx context.Context, t *testing.T, username string) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := m.platform.QueryRowContext(ctx, `SELECT user_id FROM identity.users WHERE username = $1`, username).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// link binds the user to the subject sub-<username> of the test IDP.
func (m *matrixEnv) link(ctx context.Context, t *testing.T, username string) {
	t.Helper()
	if _, err := m.platform.ExecContext(ctx, `INSERT INTO identity.external_identities (external_identity_id, created_at, updated_at, issuer, subject, user_id)
		VALUES ($1, now(), now(), $2, $3, $4)`, uuid.New(), m.idp.Issuer(), "sub-"+username, m.users[username]); err != nil {
		t.Fatal(err)
	}
}

// tok is a fresh access token of the actor: students sign in through the game client, staff through the portal.
func (m *matrixEnv) tok(user string) string {
	if strings.HasPrefix(user, "hs.") {
		return m.idp.Token("sub-"+user, httpxtest.GameClient, time.Now())
	}
	return m.idp.Token("sub-"+user, httpxtest.PortalClient, time.Now())
}

// hdrs builds request headers: "tenant" sets X-Tenant-Id, "key" a fresh Idempotency-Key, "if" an If-Match version,
// "patch" the JSON Merge Patch content type, "json" application/json (an /admin PATCH of the spec in plain JSON).
type hdrs struct {
	tenant, ifMatch  string
	key, patch, json bool
}

func (h hdrs) build() map[string]string {
	m := map[string]string{}
	if h.tenant != "" {
		m["X-Tenant-Id"] = h.tenant
	}
	if h.key {
		m["Idempotency-Key"] = ids.New().String()
	}
	if h.ifMatch != "" {
		m["If-Match"] = h.ifMatch
	}
	if h.patch {
		m["Content-Type"] = "application/merge-patch+json"
	}
	if h.json {
		m["Content-Type"] = "application/json"
	}
	return m
}

// call runs one request as user.
func (m *matrixEnv) call(t *testing.T, user, method, path string, h hdrs, body any) httpResp {
	t.Helper()
	return m.do(t, method, path, m.tok(user), h.build(), body)
}

// expect asserts that every user gets want; a 403 must be PERMISSION_DENIED or a guard/tenant refusal, never a
// validation answer.
func (m *matrixEnv) expect(t *testing.T, want int, users []string, method, path string, h hdrs, body any) {
	t.Helper()
	for _, u := range users {
		r := m.call(t, u, method, path, h, body)
		if r.status != want {
			t.Fatalf("%s %s as %s: want %d, got %d %s", method, path, u, want, r.status, r.raw)
		}
		if r.body["code"] == "ACCOUNT_DEACTIVATED" { // the actor itself is refused: proves nothing about the operation
			t.Fatalf("%s %s as %s: account refused, not the operation: %s", method, path, u, r.raw)
		}
	}
}

// ok asserts a 2xx answer and returns it.
func (m *matrixEnv) ok(t *testing.T, user, method, path string, h hdrs, body any) httpResp {
	t.Helper()
	r := m.call(t, user, method, path, h, body)
	if r.status < 200 || r.status > 299 {
		t.Fatalf("%s %s as %s: %d %s", method, path, user, r.status, r.raw)
	}
	return r
}

// countRows counts rows of a platform-role query.
func (m *matrixEnv) countRows(ctx context.Context, t *testing.T, q string, args ...any) int {
	t.Helper()
	return count(ctx, t, m.platform, q, args...)
}

// etagOf returns the ETag of a response, failing when absent.
func etagOf(t *testing.T, r httpResp) string {
	t.Helper()
	v := r.header.Get("ETag")
	if v == "" {
		t.Fatalf("no ETag: %d %s", r.status, r.raw)
	}
	return v
}

// platformOnly lists the actors refused on a platform route: the platform role without the permission, the tenant
// roles (R20) and the student.
var platformOnly = []string{"ca", "sm", "ad.a", "sc.a", "nr.a", "hs.a"}
