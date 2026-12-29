//go:build e2e

package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/test/e2e/stack"
)

const (
	refreshCookie = "__Secure-ew_portal_rt"
	csrfCookie    = "__Host-ew_portal_csrf"
)

// portalCall is a POST of the portal; each one comes from a new device (the limits per device have their own counter).
func portalCall(t *testing.T, base, op string, body any, cookies ...*http.Cookie) stack.Response {
	t.Helper()
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, base+"/api/v1/auth/portal/"+op, bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Device-Id", uuid.NewString())
	for _, c := range cookies {
		req.AddCookie(&http.Cookie{Name: c.Name, Value: c.Value})
		if c.Name == csrfCookie {
			req.Header.Set("X-EW-CSRF", c.Value)
		}
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	out := stack.Response{Status: res.StatusCode, Raw: string(raw), Header: res.Header}
	_ = json.Unmarshal(raw, &out.Body)
	return out
}

// attributes are the Set-Cookie lines without the values, in the order received.
func attributes(res stack.Response) string {
	var out []string
	for _, line := range res.Header.Values("Set-Cookie") {
		name, rest, _ := strings.Cut(line, "=")
		_, attrs, _ := strings.Cut(rest, ";")
		out = append(out, name+";"+attrs)
	}
	return strings.Join(out, "\n")
}

// F004 T044 — F004-AC-28 (TC-AUTH-099, TC-AUTH-100, gateway part): the public APISIX of the repository in front of
// core-api. The refresh and CSRF cookies of a login, a refresh and a logout reach the browser exactly as core-api sent them
// and work on the way back; the eleventh login of a username within a minute is refused by the gateway with 429
// RATE_LIMITED while another username from the same address goes through.
func TestPortalLoginThroughGateway(t *testing.T) {
	gateway := env.Gateway(t)
	direct := strings.TrimSuffix(env.Core, "/api/v1")
	login := func(username string) map[string]any {
		return map[string]any{"username": username, "password": "Test-double-1", "device_id": uuid.New(), "locale": "vi-VN"}
	}

	want := portalCall(t, direct, "login", login(stack.AdminUsername))
	got := portalCall(t, gateway, "login", login(stack.AdminUsername))
	if want.Status != http.StatusOK || got.Status != http.StatusOK {
		t.Fatalf("portalLogin: direct %d, gateway %d %v", want.Status, got.Status, got.Str("code"))
	}
	if a, b := attributes(want), attributes(got); a != b {
		t.Fatalf("Set-Cookie changed on the way:\ncore-api: %s\ngateway:  %s", a, b)
	}
	cookies := map[string]*http.Cookie{}
	for _, c := range (&http.Response{Header: got.Header}).Cookies() {
		cookies[c.Name] = c
	}
	rt, csrf := cookies[refreshCookie], cookies[csrfCookie]
	if len(cookies) != 2 || rt == nil || csrf == nil || rt.Value == "" || csrf.Value == "" {
		t.Fatalf("cookies of the login: %s", attributes(got))
	}
	if !rt.HttpOnly || !rt.Secure || rt.SameSite != http.SameSiteStrictMode || rt.Path != "/api/v1/auth/portal" || rt.MaxAge <= 0 {
		t.Fatalf("refresh cookie: %s", attributes(got))
	}
	if csrf.HttpOnly || !csrf.Secure || csrf.SameSite != http.SameSiteStrictMode || csrf.Path != "/" || csrf.Domain != "" {
		t.Fatalf("CSRF cookie: %s", attributes(got))
	}

	res := portalCall(t, gateway, "token:refresh", nil, rt, csrf)
	if res.Status != http.StatusOK || attributes(res) != attributes(got) {
		t.Fatalf("refresh with the cookies of the gateway: %d %v, Set-Cookie %s", res.Status, res.Str("code"), attributes(res))
	}
	if res = portalCall(t, gateway, "token:refresh", nil, rt); res.Status != http.StatusForbidden || res.Str("code") != "CSRF_TOKEN_INVALID" {
		t.Fatalf("refresh without X-EW-CSRF: %d %v", res.Status, res.Str("code"))
	}
	res = portalCall(t, gateway, "logout", nil, rt, csrf)
	if res.Status != http.StatusNoContent || strings.Count(attributes(res), "Max-Age=0") != 2 {
		t.Fatalf("logout: %d %v, Set-Cookie %s", res.Status, res.Str("code"), attributes(res))
	}

	// The limiter: a username that does not exist, a new device each time.
	username := "e2e.khong-co." + uuid.NewString()[:8]
	for i := 1; i <= 11; i++ {
		name := username
		if i%2 == 0 {
			name = " " + strings.ToUpper(username) + " " // the same normalized username
		}
		res := portalCall(t, gateway, "login", login(name))
		if i <= 10 {
			if res.Status != http.StatusUnauthorized || res.Str("code") != "INVALID_CREDENTIALS" {
				t.Fatalf("login %d: %d %v, want 401 INVALID_CREDENTIALS", i, res.Status, res.Str("code"))
			}
			continue
		}
		if res.Status != http.StatusTooManyRequests || res.Str("code") != "RATE_LIMITED" || res.Header.Get("Retry-After") == "" {
			t.Fatalf("login 11: %d %v (Retry-After %q), want 429 RATE_LIMITED", res.Status, res.Str("code"), res.Header.Get("Retry-After"))
		}
		if res.Header.Get("RateLimit-Limit") != "10" || res.Header.Get("RateLimit-Remaining") != "0" { // set by the plugin only
			t.Fatalf("login 11 was not refused by the gateway: %v", res.Header)
		}
	}
	if res := portalCall(t, gateway, "login", login(username+".khac")); res.Status != http.StatusUnauthorized {
		t.Fatalf("another username from the same address: %d %v", res.Status, res.Str("code"))
	}
}
