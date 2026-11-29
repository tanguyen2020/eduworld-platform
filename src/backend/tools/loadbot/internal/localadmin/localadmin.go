// Package localadmin gives the loadbot tools synthetic student accounts on a LOCAL stack only (T036, F115 quickstart):
// the System Admin creates them in the common tenant through createCommonTenantStudents and, before each run, gives
// each a fresh password through resetStudentPassword (module identity: random password returned once, sessions
// revoked, audit). Passwords live in memory only — never written to bots.json, a flag or a log (AGENTS R4, R14) — so
// no shared bot password exists and no demo account is ever logged into with a guessed password. Only accounts whose
// username starts with the bot prefix are ever reset (IsBot), whatever bots.json says.
package localadmin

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
	"time"

	"github.com/tanguyen2020/eduworld-platform/src/backend/tools/gameclient/ids"
)

// CommonTenantCode is the code of the common tenant (EduWorld chung, ADR-0063) where the bots are created.
const CommonTenantCode = "common"

// ErrNotLocal: synthetic accounts are created and reset only when EW_ENV=local.
var ErrNotLocal = errors.New("localadmin: refused, EW_ENV must be local")

// ErrNotBot: a reset was asked for an account outside the bot prefix.
var ErrNotBot = errors.New("localadmin: not a bot account")

// Guard accepts only EW_ENV=local (dev and staging use the bot secret of their environment, never a reset).
func Guard(env string) error {
	if strings.ToLower(strings.TrimSpace(env)) != "local" {
		return fmt.Errorf("%w (got %q)", ErrNotLocal, env)
	}
	return nil
}

// IsBot reports whether username belongs to the synthetic bots of prefix (prefix must end with a dot, e.g. "lb.").
func IsBot(username, prefix string) bool {
	return strings.HasSuffix(prefix, ".") && len(prefix) >= 3 && strings.HasPrefix(strings.ToLower(username), strings.ToLower(prefix)) &&
		len(username) > len(prefix)
}

// Client calls the System Admin API of the local gateways.
type Client struct {
	HTTP        *http.Client
	PublicURL   string // …/api/v1 (portalLogin)
	InternalURL string // …/api/v1 of the internal gateway (/admin/*, password resets of the common tenant)
	Token       string
}

// StatusError is a non-2xx answer (problem code only, never the body).
type StatusError struct {
	Status int
	Code   string
}

func (e *StatusError) Error() string { return fmt.Sprintf("status %d %s", e.Status, e.Code) }

// PortalLogin signs the System Admin in (password only, ADR-0094) and keeps the access token.
func (c *Client) PortalLogin(ctx context.Context, username, password string) error {
	var out struct {
		AccessToken string `json:"access_token"`
	}
	body := map[string]any{"username": username, "password": password, "device_id": ids.V4(), "locale": "vi-VN"}
	if err := c.do(ctx, c.PublicURL, http.MethodPost, "/auth/portal/login", nil, body, &out); err != nil {
		return fmt.Errorf("localadmin: portal login: %w", err)
	}
	if out.AccessToken == "" {
		return errors.New("localadmin: portal login: no access token")
	}
	c.Token = out.AccessToken
	return nil
}

// CommonTenant returns the id of the common tenant.
func (c *Client) CommonTenant(ctx context.Context) (string, error) {
	var out struct {
		Data []struct {
			TenantID string `json:"tenant_id"`
			Code     string `json:"code"`
			Status   string `json:"status"`
		} `json:"data"`
	}
	if err := c.do(ctx, c.InternalURL, http.MethodGet, "/admin/tenants?limit=100&q="+CommonTenantCode, nil, nil, &out); err != nil {
		return "", fmt.Errorf("localadmin: listTenants: %w", err)
	}
	for _, t := range out.Data {
		if t.Code == CommonTenantCode && t.Status == "active" {
			return t.TenantID, nil
		}
	}
	return "", errors.New("localadmin: common tenant not found")
}

// Student is one bot to create.
type Student struct {
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	GradeLevel  int    `json:"grade_level"`
}

// Created is the outcome of one row (user_id empty when the row failed; initial passwords are dropped here).
type Created struct {
	Username  string
	UserID    string
	ErrorCode string
}

// CreateCommon creates students in the common tenant (one request, ≤ common_student_batch_max rows). The initial
// passwords of the answer are discarded: the run resets them.
func (c *Client) CreateCommon(ctx context.Context, tenant string, students []Student) ([]Created, error) {
	var out struct {
		Results []struct {
			Status    string `json:"status"`
			UserID    string `json:"user_id"`
			Username  string `json:"username"`
			ErrorCode string `json:"error_code"`
		} `json:"results"`
	}
	h := map[string]string{"X-Tenant-Id": tenant}
	if err := c.do(ctx, c.InternalURL, http.MethodPost, "/admin/common-tenant/students", h, map[string]any{"students": students}, &out); err != nil {
		return nil, fmt.Errorf("localadmin: createCommonTenantStudents: %w", err)
	}
	res := make([]Created, 0, len(out.Results))
	for _, r := range out.Results {
		x := Created{Username: r.Username, ErrorCode: r.ErrorCode}
		if r.Status == "created" {
			x.UserID = r.UserID
		}
		res = append(res, x)
	}
	return res, nil
}

// FindStudent returns the user id of the student username of tenant (exact match), "" when unknown.
func (c *Client) FindStudent(ctx context.Context, tenant, username string) (string, error) {
	var out struct {
		Items []struct {
			UserID   string `json:"user_id"`
			Username string `json:"username"`
		} `json:"items"`
	}
	q := "/admin/users?limit=20&user_type=student&tenant_ids=" + url.QueryEscape(tenant) + "&q=" + url.QueryEscape(username)
	if err := c.do(ctx, c.InternalURL, http.MethodGet, q, nil, nil, &out); err != nil {
		return "", fmt.Errorf("localadmin: listPlatformUsers: %w", err)
	}
	for _, u := range out.Items {
		if strings.EqualFold(u.Username, username) {
			return u.UserID, nil
		}
	}
	return "", nil
}

// ResetPassword gives the bot a new random password (resetStudentPassword) and returns it; it is never logged.
func (c *Client) ResetPassword(ctx context.Context, tenant, userID, username, prefix string) (string, error) {
	if !IsBot(username, prefix) {
		return "", fmt.Errorf("%w: %q", ErrNotBot, username)
	}
	var out struct {
		Username        string `json:"username"`
		InitialPassword string `json:"initial_password"`
	}
	h := map[string]string{"X-Tenant-Id": tenant}
	body := map[string]any{"reason": "loadbot local run (synthetic bot account)"}
	if err := c.do(ctx, c.InternalURL, http.MethodPost, "/tenant/students/"+url.PathEscape(userID)+"/password:reset", h, body, &out); err != nil {
		return "", fmt.Errorf("localadmin: resetStudentPassword: %w", err)
	}
	if out.InitialPassword == "" || !strings.EqualFold(out.Username, username) {
		return "", errors.New("localadmin: resetStudentPassword: no password for this bot")
	}
	return out.InitialPassword, nil
}

func (c *Client) do(ctx context.Context, base, method, path string, h map[string]string, body, out any) error {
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
		req.Header.Set("Idempotency-Key", ids.V7(time.Now())) // UUIDv7 (API_DESIGN)
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	for k, v := range h {
		req.Header.Set(k, v)
	}
	hc := c.HTTP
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
