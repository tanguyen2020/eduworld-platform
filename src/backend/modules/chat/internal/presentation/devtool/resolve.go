package devtool

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/google/uuid"
)

// Admin resolves tenant codes and student usernames through the System Admin API of the local internal gateway
// (listTenants, listPlatformUsers with tenant_ids — module identity owns both; module chat stores no username). The
// token comes from PortalLogin; nothing is logged.
type Admin struct {
	HTTP        *http.Client
	PublicURL   string // …/api/v1 of the public gateway (portalLogin)
	InternalURL string // …/api/v1 of the internal gateway (/admin/*)
	Token       string
}

// PortalLogin signs the System Admin in (POST /auth/portal/login, password only — ADR-0094) and keeps the token.
func (a *Admin) PortalLogin(ctx context.Context, username, password string) error {
	var out struct {
		AccessToken string `json:"access_token"`
	}
	body := map[string]any{"username": username, "password": password, "device_id": uuid.NewString(), "locale": "vi-VN"}
	if err := a.do(ctx, a.PublicURL, http.MethodPost, "/auth/portal/login", body, &out); err != nil {
		return fmt.Errorf("devtool: portal login %s: %w", username, err)
	}
	if out.AccessToken == "" {
		return errors.New("devtool: portal login: no access token")
	}
	a.Token = out.AccessToken
	return nil
}

// Tenant returns the id of an active tenant: s itself when it is a UUID, else the tenant with code s.
func (a *Admin) Tenant(ctx context.Context, s string) (uuid.UUID, error) {
	if id, err := uuid.Parse(s); err == nil {
		return id, nil
	}
	var out struct {
		Data []struct {
			TenantID uuid.UUID `json:"tenant_id"`
			Code     string    `json:"code"`
			Status   string    `json:"status"`
		} `json:"data"`
	}
	if err := a.do(ctx, a.InternalURL, http.MethodGet, "/admin/tenants?limit=100&q="+url.QueryEscape(s), nil, &out); err != nil {
		return uuid.Nil, fmt.Errorf("devtool: tenant %s: %w", s, err)
	}
	for _, t := range out.Data {
		if t.Code == s && t.Status == "active" {
			return t.TenantID, nil
		}
	}
	return uuid.Nil, fmt.Errorf("devtool: tenant %s not found or not active", s)
}

// Students returns the ids of the students of tenant, in the order given: a UUID is taken as is, a username is looked
// up (exact match, case-insensitive) among the students with a membership in tenant.
func (a *Admin) Students(ctx context.Context, tenant uuid.UUID, refs []string) ([]uuid.UUID, error) {
	out := make([]uuid.UUID, 0, len(refs))
	for _, r := range refs {
		r = strings.TrimSpace(r)
		if r == "" {
			continue
		}
		if id, err := uuid.Parse(r); err == nil {
			out = append(out, id)
			continue
		}
		id, err := a.student(ctx, tenant, r)
		if err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, nil
}

func (a *Admin) student(ctx context.Context, tenant uuid.UUID, username string) (uuid.UUID, error) {
	var out struct {
		Items []struct {
			UserID   uuid.UUID `json:"user_id"`
			Username string    `json:"username"`
			UserType string    `json:"user_type"`
		} `json:"items"`
	}
	q := "/admin/users?limit=20&user_type=student&tenant_ids=" + tenant.String() + "&q=" + url.QueryEscape(username)
	if err := a.do(ctx, a.InternalURL, http.MethodGet, q, nil, &out); err != nil {
		return uuid.Nil, fmt.Errorf("devtool: student %s: %w", username, err)
	}
	for _, u := range out.Items {
		if strings.EqualFold(u.Username, username) && u.UserType == "student" {
			return u.UserID, nil
		}
	}
	return uuid.Nil, fmt.Errorf("devtool: no student %s in tenant %s", username, tenant)
}

// StatusError is a non-2xx answer (problem code only, never the body).
type StatusError struct {
	Status int
	Code   string
}

func (e *StatusError) Error() string { return fmt.Sprintf("status %d %s", e.Status, e.Code) }

func (a *Admin) do(ctx context.Context, base, method, path string, body, out any) error {
	var rd io.Reader = http.NoBody
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimSuffix(base, "/")+path, rd)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", uuid.Must(uuid.NewV7()).String())
	}
	if a.Token != "" {
		req.Header.Set("Authorization", "Bearer "+a.Token)
	}
	hc := a.HTTP
	if hc == nil {
		hc = http.DefaultClient
	}
	res, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return err
	}
	if res.StatusCode >= 300 {
		var p struct {
			Code string `json:"code"`
		}
		_ = json.Unmarshal(raw, &p)
		return &StatusError{Status: res.StatusCode, Code: p.Code}
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(raw, out)
}
