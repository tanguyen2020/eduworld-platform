//go:build e2e

package stack

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx/httpxtest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/ids"
	"github.com/tanguyen2020/eduworld-platform/src/backend/tools/gameclient/wsclient"
)

// AdminUsername is the account of the System Admin.
const AdminUsername = "sa.e2e"

const (
	clientVersion = "0.9.0"
	platform      = "android"
)

// projected are the modules that keep ref.students.
var projected = []string{"learning", "game", "competition", "chat"}

// seed creates what the platform has before its first login: the Organization of the common tenant and the System Admin.
func (s *Stack) seed(t *tb) {
	db := s.DB("identity")
	must := func(err error) {
		if err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	must(db.QueryRowContext(context.Background(), `SELECT tenant_id FROM platform.tenants WHERE tenant_type = 'common' AND deleted_at IS NULL`).Scan(&s.Common))
	must(db.QueryRowContext(context.Background(), `SELECT school_id FROM org.schools WHERE tenant_id = $1 AND deleted_at IS NULL`, s.Common).Scan(&s.CommonSchool))
	exec := func(q string, args ...any) {
		_, err := db.ExecContext(context.Background(), q, args...)
		must(err)
	}
	exec(`UPDATE platform.tenants SET keycloak_org_id = $1 WHERE tenant_id = $2`, uuid.New(), s.Common)
	sa := ids.New()
	exec(`INSERT INTO identity.users (user_id, created_at, updated_at, provisioned_at, status, user_type, username, email, display_name)
		VALUES ($1, now(), now(), now(), 'active', 'staff', $2::varchar, $3::varchar, $2::varchar)`, sa, AdminUsername, AdminUsername+"@test.vn")
	s.KC.AddUser(s.adminSub, AdminUsername)
	exec(`INSERT INTO identity.external_identities (external_identity_id, created_at, updated_at, issuer, subject, user_id)
		VALUES ($1, now(), now(), $2, $3, $4)`, ids.New(), s.IDP.Issuer(), s.adminSub, sa)
	exec(`INSERT INTO identity.user_roles (user_role_id, created_at, updated_at, user_id, role_id, scope_type, valid_from, granted_by, source)
		SELECT $1, now(), now(), $2, role_id, 'platform', now() - interval '1 day', $2, 'manual' FROM identity.roles
		WHERE code = 'system_admin' AND deleted_at IS NULL`, ids.New(), sa)
}

// Response is an answer of core-api.
type Response struct {
	Status int
	Raw    string
	Body   map[string]any
	Header http.Header
}

// Str returns the string at path ("" when absent).
func (r Response) Str(path ...string) string {
	v, _ := r.Get(path...).(string)
	return v
}

// Get returns the value at path (nil when absent).
func (r Response) Get(path ...string) any {
	var cur any = r.Body
	for _, p := range path {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = m[p]
	}
	return cur
}

// Want fails the test when the status is not want.
func (r Response) Want(t *testing.T, what string, want int) Response {
	t.Helper()
	if r.Status != want {
		t.Fatalf("%s: %d %s, want %d", what, r.Status, r.Raw, want)
	}
	return r
}

// call sends a request to core-api; every POST carries a new Idempotency-Key.
func (s *Stack) call(t *testing.T, method, path string, header map[string]string, body any) Response {
	t.Helper()
	var rd io.Reader = http.NoBody
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		rd = bytes.NewReader(b)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, s.Core+path, rd)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
		if method == http.MethodPatch {
			req.Header.Set("Content-Type", "application/merge-patch+json")
		}
	}
	req.Header.Set("Accept-Language", "vi-VN")
	if method == http.MethodPost {
		req.Header.Set("Idempotency-Key", ids.New().String())
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer func() { _ = res.Body.Close() }()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	out := Response{Status: res.StatusCode, Raw: string(b), Header: res.Header}
	_ = json.Unmarshal(b, &out.Body)
	return out
}

// Admin sends a request as the System Admin; tenant is the X-Tenant-Id (uuid.Nil: none).
func (s *Stack) Admin(t *testing.T, method, path string, tenant uuid.UUID, body any, header ...string) Response {
	t.Helper()
	h := map[string]string{"Authorization": "Bearer " + s.IDP.Token(s.adminSub, httpxtest.PortalClient, time.Now())}
	if tenant != uuid.Nil {
		h["X-Tenant-Id"] = tenant.String()
	}
	for i := 0; i+1 < len(header); i += 2 {
		h[header[i]] = header[i+1]
	}
	return s.call(t, method, path, h, body)
}

// Student is one student account.
type Student struct {
	s        *Stack
	ID       uuid.UUID
	Username string
	Tenant   uuid.UUID
	password string
}

// Students creates n students of a grade in the common tenant (createCommonTenantStudents) and waits until every module
// projected them.
func (s *Stack) Students(t *testing.T, n, grade int) []*Student {
	t.Helper()
	tag := uuid.NewString()[:8]
	rows := make([]any, n)
	out := make([]*Student, n)
	for i := range rows {
		out[i] = &Student{s: s, Username: fmt.Sprintf("hs.%s.%d", tag, i), Tenant: s.Common}
		rows[i] = map[string]any{"username": out[i].Username, "display_name": "Học sinh thử", "grade_level": grade}
	}
	r := s.Admin(t, http.MethodPost, "/admin/common-tenant/students", s.Common, map[string]any{"students": rows}).
		Want(t, "createCommonTenantStudents", http.StatusOK)
	results, _ := r.Body["results"].([]any)
	if len(results) != n {
		t.Fatalf("createCommonTenantStudents: %d results, want %d", len(results), n) // never print the body: initial passwords
	}
	for i, x := range results {
		out[i].password, _ = x.(map[string]any)["initial_password"].(string)
	}
	s.awaitStudents(t, out)
	return out
}

// awaitStudents reads the ids of the students and waits for ref.students in every module.
func (s *Stack) awaitStudents(t *testing.T, students []*Student) {
	t.Helper()
	for _, st := range students {
		if err := s.DB("identity").QueryRowContext(context.Background(), `SELECT user_id FROM identity.users WHERE username = $1`, st.Username).Scan(&st.ID); err != nil {
			t.Fatalf("%s: %v", st.Username, err)
		}
	}
	for _, m := range projected {
		for _, st := range students {
			if !Until(90*time.Second, 100*time.Millisecond, func() bool {
				return s.Count(t, m, `SELECT count(*) FROM ref.students WHERE student_id = $1 AND deleted_at IS NULL`, st.ID) == 1
			}) {
				t.Fatalf("%s did not project %s", m, st.Username)
			}
		}
	}
}

// Count runs a count query on the database of a module.
func (s *Stack) Count(t *testing.T, module, q string, args ...any) int {
	t.Helper()
	var n int
	if err := s.DB(module).QueryRowContext(context.Background(), q, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", module, err)
	}
	return n
}

// Device is a student signed in on one device, with a game session once StartSession succeeded.
type Device struct {
	*Student
	id            uuid.UUID
	access, renew string
	GameSessionID string
}

// DeviceID is the id the device signed in with.
func (d *Device) DeviceID() uuid.UUID { return d.id }

// Login signs the student in on a new device (gameLogin).
func (st *Student) Login(t *testing.T) *Device {
	t.Helper()
	d := &Device{Student: st, id: uuid.Must(uuid.NewV7())}
	r := st.TryLogin(t, d.id)
	if r.Status != http.StatusOK {
		t.Fatalf("gameLogin of %s: %d %s", st.Username, r.Status, r.Str("code"))
	}
	d.access, d.renew = r.Str("tokens", "access_token"), r.Str("tokens", "refresh_token")
	if d.access == "" || d.renew == "" {
		t.Fatalf("gameLogin of %s: no tokens", st.Username)
	}
	return d
}

// TryLogin is gameLogin on a device, whatever the answer.
func (st *Student) TryLogin(t *testing.T, device uuid.UUID) Response {
	t.Helper()
	return st.s.call(t, http.MethodPost, "/auth/game/login", nil, map[string]any{"username": st.Username, "password": st.password,
		"device_id": device, "client_version": clientVersion, "platform": platform})
}

// Call sends a request of the game client.
func (d *Device) Call(t *testing.T, method, path string, body any) Response {
	t.Helper()
	return d.s.call(t, method, path, map[string]string{"Authorization": "Bearer " + d.access, "X-Tenant-Id": d.Tenant.String(),
		"X-Device-Id": d.id.String()}, body)
}

// StartSession is createGameSession; takeover confirms the replacement of the session of another device.
func (d *Device) StartSession(t *testing.T, takeover bool) Response {
	t.Helper()
	body := map[string]any{"client_platform": platform, "client_version": clientVersion}
	if takeover {
		body["takeover"] = true
	}
	r := d.Call(t, http.MethodPost, "/game/sessions", body)
	if r.Status == http.StatusCreated {
		d.GameSessionID = r.Str("game_session_id")
	}
	return r
}

// Refresh is refreshGameToken with the current refresh token; a success rotates the tokens of the device.
func (d *Device) Refresh(t *testing.T) Response {
	t.Helper()
	r := d.s.call(t, http.MethodPost, "/auth/game/token:refresh", map[string]string{"X-Tenant-Id": d.Tenant.String()},
		map[string]any{"refresh_token": d.renew, "device_id": d.id, "mode": "renew"})
	if r.Status == http.StatusOK {
		d.access, d.renew = r.Str("access_token"), r.Str("refresh_token")
		if d.access == "" || d.renew == "" {
			t.Fatal("refreshGameToken: no tokens")
		}
	}
	return r
}

// Conn is a realtime connection that keeps every message of the types it was opened for.
type Conn struct {
	*wsclient.Conn
	mu   sync.Mutex
	msgs []Message
	news chan struct{}
}

// Message is a received message.
type Message struct {
	Type    string
	Payload map[string]any
	At      time.Time
}

// Dial asks a realtime ticket and opens the WebSocket on a node; types are the server messages to keep.
func (d *Device) Dial(t *testing.T, url string, types ...string) (*Conn, error) {
	t.Helper()
	r := d.Call(t, http.MethodPost, "/game/sessions/"+d.GameSessionID+"/realtime-tickets", nil)
	if r.Status != http.StatusCreated {
		t.Fatalf("createRealtimeTicket: %d %s", r.Status, r.Str("code"))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ws, err := wsclient.Dial(ctx, url, r.Str("ticket"))
	if err != nil {
		return nil, err
	}
	c := &Conn{Conn: ws, news: make(chan struct{}, 1)}
	for _, typ := range types {
		ws.On(typ, func(e wsclient.Envelope) {
			m := Message{Type: e.Type, At: time.Now()}
			_ = json.Unmarshal(e.Payload, &m.Payload)
			c.mu.Lock()
			c.msgs = append(c.msgs, m)
			c.mu.Unlock()
			select {
			case c.news <- struct{}{}:
			default:
			}
		})
	}
	t.Cleanup(func() { _ = ws.Close() })
	return c, nil
}

// Connect is Dial that must succeed.
func (d *Device) Connect(t *testing.T, url string, types ...string) *Conn {
	t.Helper()
	c, err := d.Dial(t, url, types...)
	if err != nil {
		t.Fatalf("realtime connection of %s: %v", d.Username, err)
	}
	return c
}

// Messages returns the kept messages of a type.
func (c *Conn) Messages(typ string) []Message {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []Message
	for _, m := range c.msgs {
		if m.Type == typ {
			out = append(out, m)
		}
	}
	return out
}

// Await returns the first kept message of a type that match accepts (nil: any).
func (c *Conn) Await(t *testing.T, typ string, within time.Duration, match func(p map[string]any) bool) Message {
	t.Helper()
	timeout := time.After(within)
	for {
		for _, m := range c.Messages(typ) {
			if match == nil || match(m.Payload) {
				return m
			}
		}
		select {
		case <-c.news:
		case <-timeout:
			t.Fatalf("no %s within %s; got %v", typ, within, c.Messages(typ))
		}
	}
}

// Open reports whether the connection is still open.
func (c *Conn) Open() bool { return c.Err() == nil }
