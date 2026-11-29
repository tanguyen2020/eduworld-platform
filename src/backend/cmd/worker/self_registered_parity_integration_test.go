//go:build integration

package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/cmd/internal/wiring"
	"github.com/tanguyen2020/eduworld-platform/src/backend/cmd/internal/wiring/wiringtest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/bootstrap"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx/httpxtest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/ids"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/module"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/testkit"
)

// F135 T033 — F135-AC-27, F135-AC-28 (data side), R16 (TC-AUTH-102, TC-CHAT-047), end to end across the binaries:
// core-api (every module, real HTTP chain, identity Principal resolution) and worker --profile=events (outbox relays →
// NATS JetStream → projection consumers of learning, game, competition and chat) run in this process on real module
// databases, NATS and Valkey. Only Keycloak is a TEST DOUBLE (fakeKeycloak below, R17) and the OIDC issuer is
// httpxtest.IDP: a student self-registers (registerStudent) and a control student of the same grade is created by a System
// Admin (createCommonTenantStudents, account_source = platform_common), both sign in through gameLogin (password grant of
// the double, tokens of the test issuer). Both must be projected into ref.students of the
// four modules by the real event path (user.provisioned + student.placement_changed + tenant_membership.changed), then the
// same permission checks must give the same answer to both (bootstrap social flags, game session, quests, practice,
// "Nhà trường giao" empty, friends ON by default in the common tenant, chat channels, clubs, competition, party), and the
// birth date, parent email and username of the self-registered student must not be stored by any module but identity.
func TestSelfRegisteredStudentParity(t *testing.T) {
	ctx := context.Background()
	cluster := testkit.StartCluster(ctx, t, true)
	_, vkAddr := testkit.StartValkey(ctx, t)
	_, natsURL := testkit.StartNATS(ctx, t)
	idp := httpxtest.NewIDP(t)
	kc := newFakeKeycloak(t, func(sub, sid string) string { return idp.TokenSID(sub, httpxtest.GameClient, sid, time.Now()) })

	env := wiringtest.Env(wiringtest.Options{RepoRoot: testkit.RepoRoot(t), DSN: cluster.ModuleDSN, Issuer: idp.Issuer(),
		ValkeyAddr: vkAddr, NATSURL: natsURL, SecretsDir: t.TempDir()})
	env["EW_KC_ADMIN_BASE_URL"] = kc.srv.URL + "/admin/realms/eduworld"
	env["EW_IDENTITY_DEVICE_HASH_KEY"] = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{1}, 32)) // TEST FIXTURE key
	env["EW_IDENTITY_PII_KEY"] = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{2}, 32))         // TEST FIXTURE key
	// The platform curfew is a one-minute window twelve hours away, so the test never depends on the hour it runs at
	// (EW_PLATFORM_CURFEW is the start-up default of every module before identity projects platform_curfew).
	ict := time.FixedZone("ICT", 7*3600)
	far := time.Now().In(ict).Add(12 * time.Hour)
	env["EW_PLATFORM_CURFEW"] = fmt.Sprintf("%s-%s", far.Format("15:04"), far.Add(time.Minute).Format("15:04"))
	getenv := func(k string) string { return env[k] }

	super := func(m string) *sql.DB { return open(t, cluster.DSN("postgres", "eduworld_"+m)) }
	identityDB := super("identity")
	if _, err := identity.SyncAuthzCatalog(ctx, open(t, cluster.ModuleDSN("identity", "migrator"))); err != nil {
		t.Fatal(err)
	}
	var common, commonSchool uuid.UUID
	if err := identityDB.QueryRow(`SELECT tenant_id FROM platform.tenants WHERE tenant_type = 'common' AND deleted_at IS NULL`).Scan(&common); err != nil {
		t.Fatal(err)
	}
	if err := identityDB.QueryRow(`SELECT school_id FROM org.schools WHERE tenant_id = $1 AND deleted_at IS NULL`, common).Scan(&commonSchool); err != nil {
		t.Fatal(err)
	}
	exec(t, identityDB, `UPDATE platform.tenants SET keycloak_org_id = $1 WHERE tenant_id = $2`, uuid.New(), common)
	// The System Admin of the control student: a platform user with its local identity (seeded like the demo seed does).
	sa := ids.New()
	exec(t, identityDB, `INSERT INTO identity.users (user_id, created_at, updated_at, provisioned_at, status, user_type, username, email, display_name)
		VALUES ($1, now(), now(), now(), 'active', 'staff', 'sa.parity', 'sa.parity@test.vn', 'sa.parity')`, sa)
	exec(t, identityDB, `INSERT INTO identity.external_identities (external_identity_id, created_at, updated_at, issuer, subject, user_id)
		VALUES ($1, now(), now(), $2, 'kc-sa-parity', $3)`, ids.New(), idp.Issuer(), sa)
	exec(t, identityDB, `INSERT INTO identity.user_roles (user_role_id, created_at, updated_at, user_id, role_id, scope_type, valid_from, granted_by, source)
		SELECT $1, now(), now(), $2, role_id, 'platform', now() - interval '1 day', $2, 'manual' FROM identity.roles WHERE code = 'system_admin' AND deleted_at IS NULL`,
		ids.New(), sa)

	coreHTTP := startBinary(t, "core-api", func(ctx context.Context, ready func(a, h string)) error {
		return bootstrap.Run(ctx, bootstrap.Options{Binary: "core-api", DefaultAdminAddr: ":0", DefaultHTTPAddr: ":0", Modules: wiring.Modules,
			Register: func(r *module.Registry) error { _, err := wiring.ComposeCoreAPI(ctx, r); return err },
			Getenv:   getenv, Stdout: io.Discard, Ready: ready})
	})
	startBinary(t, "worker events", func(ctx context.Context, ready func(a, h string)) error {
		return run(ctx, "events", getenv, ready)
	})
	api := &apiClient{t: t, base: "http://" + coreHTTP + "/api/v1", common: common}
	now := time.Now()
	saTok := idp.Token("kc-sa-parity", httpxtest.PortalClient, now)

	// The self-registered student (public route, no token) and the control student of the same grade (System Admin).
	const grade = 4
	dob := fmt.Sprintf("%04d-03-01", schoolYear(now, ict)-(grade+5))
	selfName, parentEmail := "lan.parity", "me.lan.parity@example.vn"
	device := uuid.Must(uuid.NewV7())
	reg := api.call("POST", "/auth/game/register", "", true, map[string]any{"username": selfName, "password": "Mat-khau-2026",
		"grade_level": grade, "date_of_birth": dob, "device_id": device.String(), "platform": "android", "client_version": "0.9.0",
		"parent_email": parentEmail, "parent_consent": map[string]any{"accepted": true, "terms_version": "2026-11-28"}})
	if reg.status != http.StatusCreated {
		t.Fatalf("registerStudent: %d %s", reg.status, reg.raw)
	}
	selfID := uuid.MustParse(reg.str("user_id"))
	ctl := api.call("POST", "/admin/common-tenant/students", saTok, true, map[string]any{"students": []any{
		map[string]any{"username": "binh.parity", "display_name": "Binh Doi Chung", "grade_level": grade}}})
	if ctl.status != http.StatusOK || !strings.Contains(ctl.raw, `"created"`) {
		t.Fatalf("createCommonTenantStudents: %d %s", ctl.status, ctl.raw)
	}
	var ctlID uuid.UUID
	if err := identityDB.QueryRow(`SELECT user_id FROM identity.users WHERE username = 'binh.parity'`).Scan(&ctlID); err != nil {
		t.Fatal(err)
	}
	var src string
	if err := identityDB.QueryRow(`SELECT string_agg(account_source, ',' ORDER BY username) FROM identity.users WHERE user_id IN ($1, $2)`,
		ctlID, selfID).Scan(&src); err != nil || src != "platform_common,self_registration" {
		t.Fatalf("account_source of the two students: %q %v", src, err)
	}

	// Both students reach ref.students of every module through the relays, NATS and the projection consumers, with the
	// same tenant, school, grade and status (the projection never knows the account source).
	for _, m := range wiring.IdentityProjectionModules {
		db := super(m)
		var rows []string
		if !until(90*time.Second, func() bool {
			rows = nil
			r, err := db.Query(`SELECT concat_ws('|', tenant_id, school_id, grade_level, status, coalesce(deleted_at::text, 'live'))
				FROM ref.students WHERE student_id IN ($1, $2) ORDER BY student_id = $1`, selfID, ctlID)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = r.Close() }()
			for r.Next() {
				var s string
				if err := r.Scan(&s); err != nil {
					t.Fatal(err)
				}
				rows = append(rows, s)
			}
			if err := r.Err(); err != nil {
				t.Fatal(err)
			}
			return len(rows) == 2
		}) {
			t.Fatalf("%s: ref.students not projected for both students: %v", m, rows)
		}
		want := fmt.Sprintf("%s|%s|%d|active|live", common, commonSchool, grade)
		if rows[0] != want || rows[1] != want {
			t.Fatalf("%s: projected students differ\nself    %s\ncontrol %s\nwant    %s", m, rows[1], rows[0], want)
		}
	}

	// Both students sign in like the game client (gameLogin: password grant through the Keycloak TEST DOUBLE, tokens
	// signed by the issuer of the test), each on its own device; the PlayerBootstrap must carry the same tenant, grade
	// band, policies and feature flags (friends ON by default in the common tenant).
	type student struct {
		name   string
		id     uuid.UUID
		tok    string
		device uuid.UUID
		boot   resp
	}
	login := func(name string, id uuid.UUID, username, password string) student {
		t.Helper()
		dev := uuid.Must(uuid.NewV7())
		r := api.call("POST", "/auth/game/login", "", false, map[string]any{"username": username, "password": password,
			"device_id": dev.String(), "client_version": "0.9.0", "platform": "android"})
		tok, _ := r.dig("tokens", "access_token").(string)
		if r.status != http.StatusOK || tok == "" {
			t.Fatalf("gameLogin of %s: %d %s", name, r.status, r.raw)
		}
		return student{name: name, id: id, tok: tok, device: dev, boot: r}
	}
	ctlPassword, _ := ctl.dig("results").([]any)
	var initial string
	if len(ctlPassword) == 1 {
		initial, _ = ctlPassword[0].(map[string]any)["initial_password"].(string)
	}
	self := login("self_registration", selfID, selfName, "Mat-khau-2026")
	ctrl := login("platform_common", ctlID, "binh.parity", initial)
	pair := []student{self, ctrl}
	bootShape := func(r resp) string {
		b, _ := r.body["bootstrap"].(map[string]any)
		pick := map[string]any{}
		for _, k := range []string{"tenant_id", "tenant_type", "is_common_tenant", "grade_band", "policies", "feature_flags", "supported_locales"} {
			pick[k] = b[k]
		}
		pick["school_id"] = r.dig("bootstrap", "school", "school_id")
		pick["user_type"] = r.dig("bootstrap", "user", "user_type")
		raw, _ := json.Marshal(pick)
		return string(raw)
	}
	if a, b := bootShape(self.boot), bootShape(ctrl.boot); a != b {
		t.Errorf("PlayerBootstrap differs\nself_registration %s\nplatform_common   %s", a, b)
	}
	if self.boot.dig("bootstrap", "feature_flags", "social.friends_enabled") != true || self.boot.dig("bootstrap", "is_common_tenant") != true {
		t.Errorf("bootstrap: common tenant with friends ON by default expected: %s", bootShape(self.boot))
	}
	t.Logf("parity %-38s %d (both)", "gameLogin bootstrap", self.boot.status)

	// The same permission checks, the same answers (F135-AC-27) with the tokens of gameLogin.
	type check struct {
		name, method, path string
		idem               bool
		body               any
		want               int
		shape              func(r resp) string // the part of the answer that must be equal for both students
	}
	keys := func(r resp) string { return strings.Join(sortedKeys(r.body), ",") }
	list := func(r resp) []any {
		if v, ok := r.body["data"].([]any); ok {
			return v
		}
		v, _ := r.body["items"].([]any)
		return v
	}
	count := func(r resp) string { return fmt.Sprintf("n=%d", len(list(r))) }
	checks := []check{
		{name: "game session", method: "POST", path: "/game/sessions", idem: true, want: 201,
			body:  map[string]any{"client_platform": "android", "client_version": "0.9.0"},
			shape: func(r resp) string { return fmt.Sprintf("status=%v", r.body["status"]) }},
		{name: "game profile", method: "GET", path: "/game/profile", want: -1, shape: keys},
		{name: "quests", method: "GET", path: "/game/quests", want: 200, shape: count},
		// progression/xp answer 503 UNAVAILABLE for both in this throwaway database (no published progression config — the
		// demo seed publishes one on the stack): only the equality of the answers is asserted.
		{name: "progression", method: "GET", path: "/game/progression", want: -1, shape: keys},
		{name: "xp", method: "GET", path: "/game/xp", want: -1, shape: keys},
		{name: "practice progress", method: "GET", path: "/learning/progress/me", want: -1, shape: keys},
		{name: "Nhà trường giao", method: "GET", path: "/learning/my-assignments", want: 200, shape: count},
		{name: "friends", method: "GET", path: "/social/friends", want: 200, shape: count},
		{name: "friend code (friends ON by default)", method: "POST", path: "/social/friend-codes", idem: true, want: 201, shape: keys},
		{name: "chat channels", method: "GET", path: "/chat/channels", want: 200, shape: func(r resp) string {
			var types []string
			for _, it := range list(r) {
				if m, ok := it.(map[string]any); ok {
					types = append(types, fmt.Sprint(m["channel_type"]))
				}
			}
			sort.Strings(types)
			return strings.Join(types, ",")
		}},
		{name: "clubs", method: "GET", path: "/social/clubs", want: 200, shape: count},
		{name: "competition modes", method: "GET", path: "/competition/modes", want: -1, shape: count},
		{name: "ratings", method: "GET", path: "/competition/ratings/me", want: -1, shape: keys},
		{name: "party", method: "GET", path: "/multiplayer/parties/me", want: -1, shape: nil},
	}
	for _, c := range checks {
		var got [2]resp
		for i, s := range pair {
			got[i] = api.callAs(c.method, c.path, s.tok, c.idem, c.body, s.device)
		}
		if got[0].status != got[1].status {
			t.Errorf("%s: self_registration %d %s, platform_common %d %s", c.name, got[0].status, got[0].raw, got[1].status, got[1].raw)
			continue
		}
		if c.want > 0 && got[0].status != c.want {
			t.Errorf("%s: both %d, want %d: %s", c.name, got[0].status, c.want, got[0].raw)
			continue
		}
		if c.shape != nil && got[0].status < 300 {
			if a, b := c.shape(got[0]), c.shape(got[1]); a != b {
				t.Errorf("%s: self_registration %q, platform_common %q", c.name, a, b)
			}
		}
		t.Logf("parity %-38s %d (both)", c.name, got[0].status)
		if c.name == "Nhà trường giao" && (count(got[0]) != "n=0" || got[0].body["data"] == nil) { // F135-AC-28: an empty list, not an error
			t.Errorf("Nhà trường giao must be an empty list for a self-registered student: %s", got[0].raw)
		}
	}

	// A friend request between the two students works (common tenant social defaults, F120 + ADR-0104 item 10).
	fr := api.callAs("POST", "/social/friend-requests", self.tok, true, map[string]any{"addressee_id": ctrl.id}, self.device)
	if fr.status != http.StatusCreated {
		t.Fatalf("friend request self → control: %d %s", fr.status, fr.raw)
	}
	if acc := api.callAs("POST", "/social/friend-requests/"+fr.str("request_id")+":accept", ctrl.tok, true, nil, ctrl.device); acc.status >= 300 {
		t.Fatalf("accept by control: %d %s", acc.status, acc.raw)
	}
	for _, s := range pair {
		if r := api.callAs("GET", "/social/friends", s.tok, false, nil, s.device); r.status != 200 || count(r) != "n=1" {
			t.Fatalf("%s friends after accept: %d %s", s.name, r.status, r.raw)
		}
	}

	// F135-AC-04, R10: the audit user.self_registered (tenant common) reaches the central audit log through the real path
	// (outbox relay → EVT_IDENTITY → identity.audit_sink of worker events), not the dead letters.
	var audited int
	if !until(60*time.Second, func() bool {
		if err := identityDB.QueryRow(`SELECT count(*) FROM audit.audit_logs WHERE action = 'user.self_registered' AND target_id = $1
			AND tenant_id = $2`, selfID.String(), common).Scan(&audited); err != nil {
			t.Fatal(err)
		}
		return audited == 1
	}) {
		var dead string
		_ = identityDB.QueryRow(`SELECT coalesce(string_agg(DISTINCT left(error, 120), ' | '), '') FROM infra.dead_letters
			WHERE consumer = 'identity.audit_sink'`).Scan(&dead)
		t.Errorf("audit user.self_registered not in audit.audit_logs (dead letters: %q)", dead)
	}

	// R16, F135-AC-04: the birth date, the parent email and the username of the self-registered student exist only in
	// module identity (encrypted / hashed there); no row of learning, game, competition or chat carries them.
	for _, m := range wiring.IdentityProjectionModules {
		for _, needle := range []string{dob, parentEmail, "gmail", selfName} {
			if hits := scanDatabase(t, super(m), needle); len(hits) > 0 {
				t.Errorf("%s stores %q of the self-registered student in %v", m, needle, hits)
			}
		}
	}
	if hits := scanDatabase(t, identityDB, dob); len(hits) > 0 { // identity keeps it encrypted (org.students.date_of_birth_enc)
		t.Errorf("identity stores the birth date in clear in %v", hits)
	}
}

// startBinary runs one binary in this process until the end of the test and returns its public listener ("" when none).
func startBinary(t *testing.T, name string, run func(ctx context.Context, ready func(a, h string)) error) string {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	type addrs struct{ admin, http string }
	ch := make(chan addrs, 1)
	done := make(chan error, 1)
	go func() { done <- run(ctx, func(a, h string) { ch <- addrs{a, h} }) }()
	var a addrs
	select {
	case a = <-ch:
	case err := <-done:
		cancel()
		t.Fatalf("%s exited: %v", name, err)
	case <-time.After(60 * time.Second):
		cancel()
		t.Fatalf("%s did not start", name)
	}
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Logf("%s stopped: %v", name, err)
		}
	})
	return a.http
}

func until(d time.Duration, cond func() bool) bool {
	deadline := time.Now().Add(d)
	for {
		if cond() {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(500 * time.Millisecond)
	}
}

// schoolYear is the school year that starts on 5 September (ICT) — the rule of the birth date check (F135 Clarifications).
func schoolYear(now time.Time, loc *time.Location) int {
	n := now.In(loc)
	if n.Month() > time.September || (n.Month() == time.September && n.Day() >= 5) {
		return n.Year()
	}
	return n.Year() - 1
}

// scanDatabase returns the tables of db (every schema but the system ones) with a row whose text contains needle.
func scanDatabase(t *testing.T, db *sql.DB, needle string) []string {
	t.Helper()
	tables := func() []string {
		rows, err := db.Query(`SELECT quote_ident(table_schema) || '.' || quote_ident(table_name) FROM information_schema.tables
			WHERE table_type = 'BASE TABLE' AND table_schema NOT IN ('pg_catalog', 'information_schema') ORDER BY 1`)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = rows.Close() }()
		var out []string
		for rows.Next() {
			var s string
			if err := rows.Scan(&s); err != nil {
				t.Fatal(err)
			}
			out = append(out, s)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		return out
	}()
	var hits []string
	for _, tb := range tables {
		var n int
		// The table name comes from the catalog (quote_ident), the needle is a bind parameter.
		if err := db.QueryRow(`SELECT count(*) FROM `+tb+` x WHERE strpos(lower(x::text), lower($1)) > 0`, needle).Scan(&n); err != nil {
			t.Fatalf("scan %s: %v", tb, err)
		}
		if n > 0 {
			hits = append(hits, tb)
		}
	}
	return hits
}

// ---------- HTTP client of the in-process core-api ----------

type resp struct {
	status int
	raw    string
	body   map[string]any
}

func (r resp) str(k string) string { s, _ := r.body[k].(string); return s }

func (r resp) dig(path ...string) any {
	var cur any = r.body
	for _, p := range path {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = m[p]
	}
	return cur
}

type apiClient struct {
	t      *testing.T
	base   string
	common uuid.UUID
}

// call sends a request as a portal/public client (X-Tenant-Id = the common tenant when a token is given).
func (c *apiClient) call(method, path, tok string, idem bool, body any) resp {
	return c.do(method, path, tok, idem, body, uuid.Nil)
}

// callAs sends a request of the game client of a student (token, X-Tenant-Id of the common tenant, X-Device-Id).
func (c *apiClient) callAs(method, path, tok string, idem bool, body any, device uuid.UUID) resp {
	return c.do(method, path, tok, idem, body, device)
}

func (c *apiClient) do(method, path, tok string, idem bool, body any, device uuid.UUID) resp {
	c.t.Helper()
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			c.t.Fatal(err)
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, c.base+path, rd)
	if err != nil {
		c.t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
		if path != "/auth/session" {
			req.Header.Set("X-Tenant-Id", c.common.String())
		}
	}
	if device != uuid.Nil {
		req.Header.Set("X-Device-Id", device.String())
	}
	if idem {
		req.Header.Set("Idempotency-Key", ids.New().String())
	}
	req.Header.Set("Accept-Language", "vi-VN")
	res, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		c.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer func() { _ = res.Body.Close() }()
	b, _ := io.ReadAll(res.Body)
	out := resp{status: res.StatusCode, raw: string(b)}
	_ = json.Unmarshal(b, &out.body)
	return out
}

func sortedKeys(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// ---------- fakeKeycloak: TEST DOUBLE of the Keycloak Admin REST API (R17) ----------

// fakeKeycloak answers the Admin API calls of module identity (client-credentials token, users with attributes,
// passwords, realm roles, Organization members, logout) in memory. It is never a production path.
type fakeKeycloak struct {
	srv   *httptest.Server
	mu    sync.Mutex
	users map[string]map[string]any // id → user representation
}

// newFakeKeycloak starts the double; issue signs the access token of a password grant (sub = Keycloak id, sid).
func newFakeKeycloak(t *testing.T, issue func(sub, sid string) string) *fakeKeycloak {
	t.Helper()
	k := &fakeKeycloak{users: map[string]map[string]any{}}
	mux := http.NewServeMux()
	mux.HandleFunc("/realms/eduworld/protocol/openid-connect/token", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			w.WriteHeader(400)
			return
		}
		switch r.PostForm.Get("grant_type") {
		case "client_credentials":
			writeJSONResp(w, 200, map[string]any{"access_token": "test-double-admin-token", "expires_in": 300})
		case "password": // the password of a created user is accepted as is (the double keeps no password)
			id := k.idOf(r.PostForm.Get("username"))
			if id == "" {
				writeJSONResp(w, 401, map[string]any{"error": "invalid_grant", "error_description": "Invalid user credentials"})
				return
			}
			sid := "sid-" + id[:8]
			writeJSONResp(w, 200, map[string]any{"access_token": issue(id, sid), "refresh_token": "test-double-refresh-" + sid,
				"expires_in": 300, "refresh_expires_in": 1800, "session_state": sid, "token_type": "Bearer"})
		default:
			writeJSONResp(w, 400, map[string]any{"error": "unsupported_grant_type"})
		}
	})
	const admin = "/admin/realms/eduworld"
	mux.HandleFunc(admin+"/users", func(w http.ResponseWriter, r *http.Request) {
		k.mu.Lock()
		defer k.mu.Unlock()
		switch r.Method {
		case http.MethodPost:
			var u map[string]any
			if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
				w.WriteHeader(400)
				return
			}
			for _, o := range k.users {
				if o["username"] == u["username"] {
					w.WriteHeader(409)
					return
				}
			}
			delete(u, "credentials") // the password is accepted and never kept
			id := uuid.NewString()
			u["id"] = id
			k.users[id] = u
			w.Header().Set("Location", "http://"+r.Host+admin+"/users/"+id)
			w.WriteHeader(201)
		case http.MethodGet:
			q := r.URL.Query()
			out := []any{}
			for _, u := range k.users {
				switch {
				case q.Get("username") != "" && u["username"] == q.Get("username"):
					out = append(out, u)
				case q.Get("q") != "":
					name, value, _ := strings.Cut(q.Get("q"), ":")
					if attrs, ok := u["attributes"].(map[string]any); ok {
						if v, ok := attrs[name].([]any); ok && len(v) > 0 && v[0] == value {
							out = append(out, u)
						}
					}
				}
			}
			writeJSONResp(w, 200, out)
		}
	})
	mux.HandleFunc(admin+"/users/", func(w http.ResponseWriter, r *http.Request) {
		k.mu.Lock()
		defer k.mu.Unlock()
		rest := strings.TrimPrefix(r.URL.Path, admin+"/users/")
		id, sub, _ := strings.Cut(rest, "/")
		u, ok := k.users[id]
		if !ok {
			w.WriteHeader(404)
			return
		}
		switch {
		case sub == "" && r.Method == http.MethodGet:
			writeJSONResp(w, 200, u)
		case sub == "" && r.Method == http.MethodPut:
			var nu map[string]any
			if err := json.NewDecoder(r.Body).Decode(&nu); err == nil {
				nu["id"] = id
				k.users[id] = nu
			}
			w.WriteHeader(204)
		default: // reset-password, role-mappings/realm, logout, execute-actions-email
			w.WriteHeader(204)
		}
	})
	mux.HandleFunc(admin+"/roles/", func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, admin+"/roles/")
		writeJSONResp(w, 200, map[string]any{"id": "role-" + name, "name": name})
	})
	mux.HandleFunc(admin+"/organizations/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			writeJSONResp(w, 200, []any{})
			return
		}
		w.WriteHeader(201)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		t.Logf("fake Keycloak: unhandled %s %s", r.Method, r.URL.Path)
		w.WriteHeader(204)
	})
	k.srv = httptest.NewServer(mux)
	t.Cleanup(k.srv.Close)
	return k
}

func (k *fakeKeycloak) idOf(username string) string {
	k.mu.Lock()
	defer k.mu.Unlock()
	for id, u := range k.users {
		if u["username"] == username {
			return id
		}
	}
	return ""
}

func writeJSONResp(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
