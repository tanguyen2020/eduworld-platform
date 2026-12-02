package localadmin

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

func TestGuardAndIsBot(t *testing.T) {
	for _, e := range []string{"", "dev", "staging", "production"} {
		if !errors.Is(Guard(e), ErrNotLocal) {
			t.Fatalf("Guard(%q) accepted", e)
		}
	}
	if Guard(" local ") != nil {
		t.Fatal("local refused")
	}
	for _, tc := range []struct {
		u, p string
		ok   bool
	}{{"lb.chat.001", "lb.", true}, {"LB.chat.001", "lb.", true}, {"hs.an.3a", "lb.", false}, {"lb.", "lb.", false},
		{"lbx.1", "lb", false}, {"a.1", "a.", false}} {
		if IsBot(tc.u, tc.p) != tc.ok {
			t.Fatalf("IsBot(%q, %q) != %v", tc.u, tc.p, tc.ok)
		}
	}
}

// The admin flow on a stand-in of the gateways: portal login, common tenant, creation (USERNAME_TAKEN kept as failed),
// lookup and reset; a reset of a non-bot username never reaches the server.
func TestClient(t *testing.T) {
	var resets atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/auth/portal/login" {
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok"})
			return
		}
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Method != http.MethodGet && r.Header.Get("Idempotency-Key") == "" {
			w.WriteHeader(http.StatusPreconditionRequired)
			return
		}
		switch {
		case r.URL.Path == "/api/v1/admin/tenants":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"tenant_id": "T", "code": "common", "status": "active"}}})
		case r.URL.Path == "/api/v1/admin/common-tenant/students" && r.Header.Get("X-Tenant-Id") == "T":
			_ = json.NewEncoder(w).Encode(map[string]any{"results": []map[string]any{
				{"status": "created", "user_id": "U1", "username": "lb.chat.001", "initial_password": "ignored"},
				{"status": "failed", "username": "lb.chat.002", "error_code": "USERNAME_TAKEN"}}})
		case r.URL.Path == "/api/v1/admin/users":
			_ = json.NewEncoder(w).Encode(map[string]any{"items": []map[string]any{{"user_id": "U2", "username": "lb.chat.002"}}})
		case strings.HasSuffix(r.URL.Path, "/password:reset") && r.Header.Get("X-Tenant-Id") == "T":
			resets.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{"username": "lb.chat.002", "initial_password": "p@ss"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	ctx := context.Background()
	c := &Client{HTTP: srv.Client(), PublicURL: srv.URL + "/api/v1", InternalURL: srv.URL + "/api/v1"}
	if err := c.PortalLogin(ctx, "sa.admin", "x"); err != nil {
		t.Fatal(err)
	}
	tenant, err := c.CommonTenant(ctx)
	if err != nil || tenant != "T" {
		t.Fatalf("tenant %q %v", tenant, err)
	}
	res, err := c.CreateCommon(ctx, tenant, []Student{{Username: "lb.chat.001", DisplayName: "Bot 1", GradeLevel: 3}, {Username: "lb.chat.002", DisplayName: "Bot 2", GradeLevel: 3}})
	if err != nil || len(res) != 2 || res[0].UserID != "U1" || res[1].UserID != "" || res[1].ErrorCode != "USERNAME_TAKEN" {
		t.Fatalf("create %+v %v", res, err)
	}
	if id, err := c.FindStudent(ctx, tenant, "lb.chat.002"); err != nil || id != "U2" {
		t.Fatalf("find %q %v", id, err)
	}
	if pw, err := c.ResetPassword(ctx, tenant, "U2", "lb.chat.002", "lb."); err != nil || pw != "p@ss" {
		t.Fatalf("reset %q %v", pw, err)
	}
	if _, err := c.ResetPassword(ctx, tenant, "U9", "hs.an.3a", "lb."); !errors.Is(err, ErrNotBot) || resets.Load() != 1 {
		t.Fatalf("non-bot reset: %v (resets %d)", err, resets.Load())
	}
	c.Token = "bad"
	var se *StatusError
	if _, err := c.CommonTenant(ctx); !errors.As(err, &se) || se.Status != http.StatusUnauthorized {
		t.Fatalf("bad token %v", err)
	}
}

// The nickname step of localbots on a stand-in of the gateways: the System Admin reads which bots already have a
// nickname (listTenantStudentNicknames, batches of ≤ 100 ids); a bot without one picks a suggestion of suggestNicknames
// (as itself, game token) through updateGameProfile — a suggestion taken meanwhile (409 NICKNAME_UNAVAILABLE) is replaced
// by a fresh one; a non-bot username never reaches the server.
func TestNicknames(t *testing.T) {
	var suggests, patches atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v1/tenant/students/game-nicknames" && r.Header.Get("Authorization") == "Bearer tok" &&
			r.Header.Get("X-Tenant-Id") == "T":
			ids := r.URL.Query()["student_id"]
			if len(ids) == 0 || len(ids) > 100 {
				w.WriteHeader(http.StatusUnprocessableEntity)
				return
			}
			data := []map[string]any{}
			for _, id := range ids {
				if id == "U1" {
					data = append(data, map[string]any{"student_id": id, "nickname": "Mèo Xanh 12"})
				} else {
					data = append(data, map[string]any{"student_id": id, "nickname": nil})
				}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
		case r.URL.Path == "/api/v1/game/profile/nickname-suggestions" && r.Header.Get("Authorization") == "Bearer bot" &&
			r.Header.Get("X-Tenant-Id") == "T":
			n := suggests.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{
				{"nickname_option_id": "O" + strconv.Itoa(int(n)), "nickname": "Cáo Vàng " + strconv.Itoa(int(n))}}})
		case r.URL.Path == "/api/v1/game/profile" && r.Method == http.MethodPatch && r.Header.Get("Authorization") == "Bearer bot" &&
			r.Header.Get("Content-Type") == "application/merge-patch+json":
			patches.Add(1)
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			if len(b) != 1 || b["nickname_option_id"] == nil {
				w.WriteHeader(http.StatusUnprocessableEntity)
				return
			}
			if b["nickname_option_id"] == "O1" { // taken by another student meanwhile
				w.Header().Set("Content-Type", "application/problem+json")
				w.WriteHeader(http.StatusConflict)
				_ = json.NewEncoder(w).Encode(map[string]any{"code": "NICKNAME_UNAVAILABLE"})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"nickname": "Cáo Vàng 2"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	ctx := context.Background()
	c := &Client{HTTP: srv.Client(), PublicURL: srv.URL + "/api/v1", InternalURL: srv.URL + "/api/v1", Token: "tok"}
	ids := []string{"U1", "U2"}
	for i := 3; i <= 150; i++ {
		ids = append(ids, "X"+string(rune('0'+i%10))+string(rune('a'+i%26))+string(rune('A'+i/26)))
	}
	has, err := c.HasNickname(ctx, "T", ids)
	if err != nil || !has["U1"] || has["U2"] || len(has) != 1 {
		t.Fatalf("has nickname %v %v", has, err)
	}
	if _, err := SetBotNickname(ctx, srv.Client(), srv.URL+"/api/v1", "T", "bot", "hs.an.3a", "lb."); !errors.Is(err, ErrNotBot) || suggests.Load() != 0 {
		t.Fatalf("non-bot nickname: %v (suggestions %d)", err, suggests.Load())
	}
	nick, err := SetBotNickname(ctx, srv.Client(), srv.URL+"/api/v1", "T", "bot", "lb.chat.002", "lb.")
	if err != nil || nick != "Cáo Vàng 2" || suggests.Load() != 2 || patches.Load() != 2 {
		t.Fatalf("set nickname %q %v (suggestions %d, patches %d)", nick, err, suggests.Load(), patches.Load())
	}
}
