package devtool

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
)

func fakeAdmin(t *testing.T, tenant, an uuid.UUID) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v1/auth/portal/login" && r.Method == http.MethodPost:
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok"})
		case r.Header.Get("Authorization") != "Bearer tok":
			w.WriteHeader(http.StatusUnauthorized)
		case r.URL.Path == "/api/v1/admin/tenants":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{
				{"tenant_id": uuid.New(), "code": "common-old", "status": "active"},
				{"tenant_id": tenant, "code": "common", "status": "active"}}})
		case r.URL.Path == "/api/v1/admin/users":
			if r.URL.Query().Get("tenant_ids") != tenant.String() || r.URL.Query().Get("user_type") != "student" {
				w.WriteHeader(http.StatusUnprocessableEntity)
				return
			}
			items := []map[string]any{{"user_id": uuid.New(), "username": "hs.an.3ab", "user_type": "student"}}
			if r.URL.Query().Get("q") == "hs.an.3a" {
				items = append(items, map[string]any{"user_id": an, "username": "HS.An.3a", "user_type": "student"})
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"items": items})
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NOT_FOUND"}`))
		}
	}))
}

// Tenant codes and usernames are resolved through the System Admin API (exact match); UUIDs are taken as they are.
func TestAdminResolve(t *testing.T) {
	tenant, an, raw := uuid.New(), uuid.New(), uuid.New()
	srv := fakeAdmin(t, tenant, an)
	defer srv.Close()
	ctx := context.Background()
	a := &Admin{HTTP: srv.Client(), PublicURL: srv.URL + "/api/v1", InternalURL: srv.URL + "/api/v1"}
	if err := a.PortalLogin(ctx, "sa.admin", "pw"); err != nil || a.Token != "tok" {
		t.Fatalf("login: %v", err)
	}
	got, err := a.Tenant(ctx, "common")
	if err != nil || got != tenant {
		t.Fatalf("Tenant(common) = %v, %v", got, err)
	}
	if got, err := a.Tenant(ctx, tenant.String()); err != nil || got != tenant {
		t.Fatalf("Tenant(uuid) = %v, %v", got, err)
	}
	if _, err := a.Tenant(ctx, "missing"); err == nil {
		t.Fatal("unknown tenant accepted")
	}
	ids, err := a.Students(ctx, tenant, []string{"hs.an.3a", " " + raw.String(), ""})
	if err != nil || len(ids) != 2 || ids[0] != an || ids[1] != raw {
		t.Fatalf("Students = %v, %v", ids, err)
	}
	if _, err := a.Students(ctx, tenant, []string{"hs.nobody"}); err == nil {
		t.Fatal("unknown username accepted")
	}
	a.Token = "bad"
	var se *StatusError
	if _, err := a.Tenant(ctx, "common"); !errors.As(err, &se) || se.Status != http.StatusUnauthorized {
		t.Fatalf("bad token: %v", err)
	}
}
