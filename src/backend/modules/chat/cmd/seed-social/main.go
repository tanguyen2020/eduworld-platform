// Command seed-social loads the DEV-ONLY club data of module chat (seed/social/clubs.dev.json, F111 quickstart #13–14)
// through the public API of the running stack — the same use cases as the portal and the game client, never SQL:
//
//   - school_settings: the school admin of each school sets student_club_creation (updateSchoolSettings, If-Match);
//   - clubs: a student owner creates the club (createClub) while the policy of its school is requires_approval — set for
//     the run only when it was off and restored afterwards (a staff-created school_club has no operation yet, F120
//     Clarifications) — the school admin approves it (approveClub), the owner invites the members (inviteToClub) and
//     each member accepts with its own login (acceptClubInvitation).
//
// Running it again changes nothing: a club is found by name among the clubs of its owner, a club whose member_count
// already counts every member logs no member in, a setting already at its value is not written. Every account logs in
// at most once per run (the demo accounts have a small login budget; game sessions end with gameLogout).
// LOCAL_DEVELOPMENT §5: `make seed-social` after `make seed-check`.
//
// Configuration (no default URL in code, AGENTS R3): EW_SEED_API_URL (public gateway, …/api/v1), EW_SEED_PASSWORD
// (demo password, never logged), EW_SEED_CLIENT_VERSION (client_version of the game logins, ≥ EW_GAME_MIN_CLIENT_VERSION),
// EW_ENV=local.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/google/uuid"
)

func main() {
	file := flag.String("file", filepath.Join("modules", "chat", "seed", "social", "clubs.dev.json"), "social seed file")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, *file); err != nil {
		slog.Error("social seed failed", "error", err)
		os.Exit(1)
	}
}

// File is the social seed file.
type File struct {
	SchoolSettings []SchoolSetting `json:"school_settings"`
	Clubs          []ClubSeed      `json:"clubs"`
}

// SchoolSetting is student_club_creation of one school, written by its school admin.
type SchoolSetting struct {
	TenantCode          string `json:"tenant_code"`
	SchoolCode          string `json:"school_code"`
	SchoolAdmin         string `json:"school_admin"`
	StudentClubCreation bool   `json:"student_club_creation"`
}

// ClubSeed is one student club of a school.
type ClubSeed struct {
	TenantCode  string   `json:"tenant_code"`
	SchoolCode  string   `json:"school_code"`
	SchoolAdmin string   `json:"school_admin"`
	Owner       string   `json:"owner"`
	ClubType    string   `json:"club_type"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Members     []string `json:"members"`
}

// Validate checks the file before any call.
func (f File) Validate() error {
	for _, s := range f.SchoolSettings {
		if s.TenantCode == "" || s.SchoolCode == "" || s.SchoolAdmin == "" {
			return errors.New("school_settings: tenant_code, school_code and school_admin are required")
		}
	}
	for _, c := range f.Clubs {
		switch {
		case c.TenantCode == "" || c.SchoolCode == "" || c.SchoolAdmin == "" || c.Owner == "" || c.Name == "":
			return fmt.Errorf("club %q: tenant_code, school_code, school_admin, owner and name are required", c.Name)
		case c.ClubType != "interest_group" && c.ClubType != "competition_team":
			return fmt.Errorf("club %q: a student creates interest_group or competition_team only", c.Name)
		case slices.Contains(c.Members, c.Owner):
			return fmt.Errorf("club %q: the owner is not listed as a member", c.Name)
		}
	}
	return nil
}

func env(k string) (string, error) {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return "", fmt.Errorf("set %s", k)
	}
	return v, nil
}

func run(ctx context.Context, path string) error {
	if os.Getenv("EW_ENV") != "local" {
		return errors.New("seed-social is a local dev seed: EW_ENV must be local")
	}
	base, err := env("EW_SEED_API_URL")
	if err != nil {
		return err
	}
	pw, err := env("EW_SEED_PASSWORD")
	if err != nil {
		return err
	}
	version, err := env("EW_SEED_CLIENT_VERSION")
	if err != nil {
		return err
	}
	b, err := os.ReadFile(path) //nolint:gosec // seed file of the repository
	if err != nil {
		return err
	}
	var f File
	if err := json.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if err := f.Validate(); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	s := newSeeder(&http.Client{Timeout: 30 * time.Second}, base, pw, version)
	defer s.close(ctx)
	res, err := s.seed(ctx, f)
	slog.InfoContext(ctx, "social seed done", "settings_written", res.settings, "clubs_created", res.created, "clubs_approved", res.approved,
		"members_joined", res.joined, "logins", s.loginCounts())
	return err
}

// seeder holds the sessions of one run: every account logs in at most once.
type seeder struct {
	hc       *http.Client
	base     string
	password string
	version  string
	wait     time.Duration // longest wait for a setting to reach module chat (projection of school.updated)
	sleep    func(ctx context.Context, d time.Duration) error
	staff    map[string]*staffSession
	students map[string]*studentSession
	logins   map[string]int
}

func newSeeder(hc *http.Client, base, password, version string) *seeder {
	return &seeder{hc: hc, base: strings.TrimSuffix(base, "/"), password: password, version: version, wait: 90 * time.Second,
		sleep: func(ctx context.Context, d time.Duration) error {
			t := time.NewTimer(d)
			defer t.Stop()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-t.C:
				return nil
			}
		},
		staff: map[string]*staffSession{}, students: map[string]*studentSession{}, logins: map[string]int{}}
}

type result struct{ settings, created, approved, joined int }

// staffSession is a portal session with the tenants of the staff member (listMyTenants).
type staffSession struct {
	token   string
	tenants map[string]string // code → tenant_id
}

// studentSession is a game session (one device).
type studentSession struct {
	token, refresh, tenantID, userID, schoolID string
	headers                                    map[string]string
}

func (s *studentSession) h() map[string]string {
	out := map[string]string{"X-Tenant-Id": s.tenantID}
	for k, v := range s.headers {
		out[k] = v
	}
	return out
}

// httpError is a non-2xx answer (problem code and detail, never the request body).
type httpError struct {
	method, path string
	status       int
	code, detail string
}

func (e *httpError) Error() string {
	return fmt.Sprintf("%s %s: %d %s %s", e.method, e.path, e.status, e.code, e.detail)
}

func isStatus(err error, status int) bool {
	var he *httpError
	return errors.As(err, &he) && he.status == status
}

// do sends one request (an Idempotency-Key on every write unless h names one) and decodes the JSON answer; it returns
// the ETag.
func (s *seeder) do(ctx context.Context, token, method, path string, h map[string]string, body, out any) (string, error) {
	var rd io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return "", err
		}
		rd = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, s.base+path, rd)
	if err != nil {
		return "", err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if method != http.MethodGet {
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", uuid.Must(uuid.NewV7()).String())
	}
	for k, v := range h {
		req.Header.Set(k, v)
	}
	res, err := s.hc.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return "", err
	}
	if res.StatusCode >= 300 {
		var p struct {
			Code   string `json:"code"`
			Detail string `json:"detail"`
		}
		_ = json.Unmarshal(raw, &p)
		return "", &httpError{method: method, path: strings.SplitN(path, "?", 2)[0], status: res.StatusCode, code: p.Code, detail: p.Detail}
	}
	if out != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			return "", fmt.Errorf("%s %s: %w", method, path, err)
		}
	}
	return res.Header.Get("ETag"), nil
}

// portal returns the portal session of user (one password login per run).
func (s *seeder) portal(ctx context.Context, user string) (*staffSession, error) {
	if ss, ok := s.staff[user]; ok {
		return ss, nil
	}
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	s.logins[user]++
	body := map[string]any{"username": user, "password": s.password, "device_id": uuid.NewString(), "locale": "vi-VN"}
	if _, err := s.do(ctx, "", http.MethodPost, "/auth/portal/login", nil, body, &tok); err != nil {
		return nil, fmt.Errorf("portal login %s: %w", user, err)
	}
	var mine struct {
		Items []struct {
			TenantID string `json:"tenant_id"`
			Code     string `json:"code"`
		} `json:"items"`
	}
	if _, err := s.do(ctx, tok.AccessToken, http.MethodGet, "/me/tenants", nil, nil, &mine); err != nil {
		return nil, fmt.Errorf("tenants of %s: %w", user, err)
	}
	ss := &staffSession{token: tok.AccessToken, tenants: map[string]string{}}
	for _, t := range mine.Items {
		ss.tenants[t.Code] = t.TenantID
	}
	s.staff[user] = ss
	return ss, nil
}

// game returns the game session of a student (one password login per run; gameLogout at close).
func (s *seeder) game(ctx context.Context, user string) (*studentSession, error) {
	if st, ok := s.students[user]; ok {
		return st, nil
	}
	device := uuid.NewString()
	var out struct {
		Tokens struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
		} `json:"tokens"`
		Bootstrap struct {
			TenantID string `json:"tenant_id"`
			User     struct {
				UserID string `json:"user_id"`
			} `json:"user"`
			Student struct {
				StudentID string `json:"student_id"`
				SchoolID  string `json:"school_id"`
			} `json:"student"`
		} `json:"bootstrap"`
	}
	s.logins[user]++
	body := map[string]any{"username": user, "password": s.password, "device_id": device, "client_version": s.version,
		"platform": "web", "locale": "vi-VN"}
	if _, err := s.do(ctx, "", http.MethodPost, "/auth/game/login", nil, body, &out); err != nil {
		return nil, fmt.Errorf("game login %s: %w", user, err)
	}
	st := &studentSession{token: out.Tokens.AccessToken, refresh: out.Tokens.RefreshToken, tenantID: out.Bootstrap.TenantID,
		userID: out.Bootstrap.User.UserID, schoolID: out.Bootstrap.Student.SchoolID,
		headers: map[string]string{"X-Device-Id": device, "X-Client-Version": s.version, "X-Client-Platform": "web"}}
	if st.userID == "" {
		st.userID = out.Bootstrap.Student.StudentID
	}
	if st.token == "" || st.tenantID == "" || st.userID == "" {
		return nil, fmt.Errorf("game login %s: no token, tenant or user", user)
	}
	s.students[user] = st
	return st, nil
}

// close ends the game sessions of the run (gameLogout revokes the refresh token).
func (s *seeder) close(ctx context.Context) {
	for user, st := range s.students {
		if _, err := s.do(ctx, st.token, http.MethodPost, "/auth/game/logout", st.h(), map[string]any{"refresh_token": st.refresh}, nil); err != nil {
			slog.WarnContext(ctx, "student logout failed", "student", user, "error", err)
		}
	}
	s.students = map[string]*studentSession{}
}

func (s *seeder) loginCounts() string {
	users := make([]string, 0, len(s.logins))
	for u := range s.logins {
		users = append(users, u)
	}
	slices.Sort(users)
	parts := make([]string, 0, len(users))
	for _, u := range users {
		parts = append(parts, fmt.Sprintf("%s=%d", u, s.logins[u]))
	}
	return strings.Join(parts, ",")
}

func (s *seeder) seed(ctx context.Context, f File) (result, error) {
	var res result
	for _, set := range f.SchoolSettings {
		ss, err := s.portal(ctx, set.SchoolAdmin)
		if err != nil {
			return res, err
		}
		tenant, school, err := s.school(ctx, ss, set.TenantCode, set.SchoolCode)
		if err != nil {
			return res, err
		}
		_, changed, err := s.setCreation(ctx, ss, tenant, school, set.StudentClubCreation)
		if err != nil {
			return res, fmt.Errorf("%s: %w", set.SchoolCode, err)
		}
		if changed {
			res.settings++
		}
	}
	for _, c := range f.Clubs {
		if err := s.club(ctx, c, &res); err != nil {
			return res, fmt.Errorf("club %q: %w", c.Name, err)
		}
	}
	return res, nil
}

// school resolves the tenant and school ids of a school admin's school (listMyTenants, /catalog/schools).
func (s *seeder) school(ctx context.Context, ss *staffSession, tenantCode, schoolCode string) (string, string, error) {
	tenant := ss.tenants[tenantCode]
	if tenant == "" {
		return "", "", fmt.Errorf("tenant %s is not a tenant of the school admin: run make seed-identity first", tenantCode)
	}
	var schools struct {
		Items []map[string]any `json:"items"`
	}
	if _, err := s.do(ctx, ss.token, http.MethodGet, "/catalog/schools?limit=100&q="+url.QueryEscape(schoolCode),
		map[string]string{"X-Tenant-Id": tenant}, nil, &schools); err != nil {
		return "", "", err
	}
	for _, sc := range schools.Items {
		if sc["code"] == schoolCode {
			id, _ := sc["school_id"].(string)
			return tenant, id, nil
		}
	}
	return "", "", fmt.Errorf("school %s not found in tenant %s: run make seed-identity first", schoolCode, tenantCode)
}

// setCreation writes student_club_creation of a school when it differs from want; it returns the value before.
func (s *seeder) setCreation(ctx context.Context, ss *staffSession, tenant, school string, want bool) (prev, changed bool, err error) {
	h := map[string]string{"X-Tenant-Id": tenant}
	path := "/schools/" + url.PathEscape(school) + "/settings"
	var cur map[string]any
	etag, err := s.do(ctx, ss.token, http.MethodGet, path, h, nil, &cur)
	if err != nil {
		return false, false, err
	}
	prev, _ = cur["student_club_creation"].(bool)
	if prev == want {
		return prev, false, nil
	}
	h["If-Match"], h["Content-Type"] = etag, "application/merge-patch+json"
	body := map[string]any{"student_club_creation": want, "reason": "DEV seed: club data of F111 quickstart"}
	if _, err := s.do(ctx, ss.token, http.MethodPatch, path, h, body, nil); err != nil {
		return prev, false, err
	}
	slog.InfoContext(ctx, "school setting written", "school_id", school, "student_club_creation", want)
	return prev, true, nil
}

// findClub returns the club named name among the clubs of the student (listClubs scope=mine, every page).
func (s *seeder) findClub(ctx context.Context, st *studentSession, name string) (map[string]any, error) {
	cursor := ""
	for range 20 {
		q := url.Values{"scope": {"mine"}, "limit": {"100"}}
		if cursor != "" {
			q.Set("cursor", cursor)
		}
		var p struct {
			Data []map[string]any `json:"data"`
			Page struct {
				NextCursor *string `json:"next_cursor"`
				HasMore    bool    `json:"has_more"`
			} `json:"page"`
		}
		if _, err := s.do(ctx, st.token, http.MethodGet, "/social/clubs?"+q.Encode(), st.h(), nil, &p); err != nil {
			return nil, err
		}
		for _, c := range p.Data {
			if c["name"] == name {
				return c, nil
			}
		}
		if !p.Page.HasMore || p.Page.NextCursor == nil || *p.Page.NextCursor == "" {
			return nil, nil
		}
		cursor = *p.Page.NextCursor
	}
	return nil, errors.New("listClubs: too many pages")
}

func count(c map[string]any) int {
	n, _ := c["member_count"].(float64)
	return int(n)
}

// club creates (policy opened for the run only), approves and fills one club.
func (s *seeder) club(ctx context.Context, c ClubSeed, res *result) error {
	owner, err := s.game(ctx, c.Owner)
	if err != nil {
		return err
	}
	club, err := s.findClub(ctx, owner, c.Name)
	if err != nil {
		return err
	}
	if club == nil || club["status"] == "pending_approval" {
		ss, err := s.portal(ctx, c.SchoolAdmin)
		if err != nil {
			return err
		}
		tenant, school, err := s.school(ctx, ss, c.TenantCode, c.SchoolCode)
		if err != nil {
			return err
		}
		if club == nil {
			prev, changed, err := s.setCreation(ctx, ss, tenant, school, true)
			if err != nil {
				return err
			}
			club, err = s.create(ctx, owner, c)
			if changed {
				// The school's own value comes back whatever happened (tests read it: disabled → createClub 403).
				if _, _, rerr := s.setCreation(ctx, ss, tenant, school, prev); rerr != nil {
					return errors.Join(err, fmt.Errorf("restore student_club_creation of %s: %w", c.SchoolCode, rerr))
				}
			}
			if err != nil {
				return err
			}
			res.created++
		}
		if club["status"] == "pending_approval" {
			id, _ := club["club_id"].(string)
			if _, err := s.do(ctx, ss.token, http.MethodPost, "/social/clubs/"+url.PathEscape(id)+":approve",
				map[string]string{"X-Tenant-Id": tenant}, nil, &club); err != nil {
				return err
			}
			res.approved++
		}
	}
	if club["status"] != "active" {
		return fmt.Errorf("club is %v, not active", club["status"])
	}
	if count(club) >= 1+len(c.Members) {
		return nil // owner + every member: no member logs in
	}
	id, _ := club["club_id"].(string)
	var members struct {
		Data []struct {
			UserID string `json:"user_id"`
		} `json:"data"`
	}
	if _, err := s.do(ctx, owner.token, http.MethodGet, "/social/clubs/"+url.PathEscape(id)+"/members?limit=100", owner.h(), nil, &members); err != nil {
		return err
	}
	in := map[string]bool{}
	for _, m := range members.Data {
		in[m.UserID] = true
	}
	for _, user := range c.Members {
		m, err := s.game(ctx, user)
		if err != nil {
			return err
		}
		if in[m.userID] {
			continue
		}
		if err := s.join(ctx, owner, m, id); err != nil {
			return fmt.Errorf("member %s: %w", user, err)
		}
		res.joined++
	}
	return nil
}

// create sends createClub until the policy written for the run reaches module chat (projection of school.updated):
// 403 PERMISSION_DENIED while module chat still reads the old value.
func (s *seeder) create(ctx context.Context, owner *studentSession, c ClubSeed) (map[string]any, error) {
	h := owner.h()
	h["Idempotency-Key"] = uuid.Must(uuid.NewV7()).String() // one key: a retry after a lost answer replays
	body := map[string]any{"club_type": c.ClubType, "name": c.Name}
	if c.Description != "" {
		body["description"] = c.Description
	}
	end := time.Now().Add(s.wait)
	for {
		var club map[string]any
		_, err := s.do(ctx, owner.token, http.MethodPost, "/social/clubs", h, body, &club)
		if err == nil {
			slog.InfoContext(ctx, "club created", "club_id", club["club_id"], "status", club["status"])
			return club, nil
		}
		if !isStatus(err, http.StatusForbidden) || time.Now().After(end) {
			return nil, err
		}
		if err := s.sleep(ctx, 3*time.Second); err != nil {
			return nil, err
		}
	}
}

// join: the owner invites the member (inviteToClub), the member accepts its pending invitation of the club.
func (s *seeder) join(ctx context.Context, owner, m *studentSession, clubID string) error {
	if _, err := s.do(ctx, owner.token, http.MethodPost, "/social/clubs/"+url.PathEscape(clubID)+"/invitations", owner.h(),
		map[string]any{"invitee_ids": []string{m.userID}}, nil); err != nil {
		return err
	}
	var inv struct {
		Data []struct {
			InvitationID string `json:"invitation_id"`
			ClubID       string `json:"club_id"`
		} `json:"data"`
	}
	if _, err := s.do(ctx, m.token, http.MethodGet, "/social/club-invitations?status=pending&limit=100", m.h(), nil, &inv); err != nil {
		return err
	}
	for _, i := range inv.Data {
		if i.ClubID == clubID {
			_, err := s.do(ctx, m.token, http.MethodPost, "/social/club-invitations/"+url.PathEscape(i.InvitationID)+":accept", m.h(), nil, nil)
			return err
		}
	}
	return errors.New("no pending invitation of the club after inviteToClub")
}
