package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeStack is a MOCK (TEST FAKE, R17) of the public API the social seed calls: portal/game logins, listMyTenants,
// catalog schools, school settings (ETag, merge patch), clubs (listClubs, createClub refused while the policy written
// has not reached module chat yet, approveClub, members, invitations).
type fakeStack struct {
	mu        sync.Mutex
	settings  map[string]bool // school id → student_club_creation
	lagCalls  int             // createClub answers 403 this many times after the policy opened (projection lag)
	clubs     []map[string]any
	members   map[string][]string // club id → user ids (owner first)
	invites   map[string]string   // invitation id → club id|invitee
	writes    []string
	logins    map[string]int
	logouts   int
	tenantHdr bool // every tenant call carried X-Tenant-Id
}

func newFake() *fakeStack {
	return &fakeStack{settings: map[string]bool{"school-a": false, "school-b": false}, lagCalls: 1, members: map[string][]string{},
		invites: map[string]string{}, logins: map[string]int{}, tenantHdr: true}
}

func (f *fakeStack) handler(t *testing.T) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		p := strings.TrimPrefix(r.URL.Path, "/api/v1")
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		write := func(v any) { _ = json.NewEncoder(w).Encode(v) }
		user := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer tok-")
		needTenant := func() {
			if r.Header.Get("X-Tenant-Id") == "" {
				f.tenantHdr = false
			}
		}
		if r.Method != http.MethodGet && r.Header.Get("Idempotency-Key") == "" {
			t.Errorf("%s %s without Idempotency-Key", r.Method, p)
		}
		switch {
		case p == "/auth/portal/login" || p == "/auth/game/login":
			u, _ := body["username"].(string)
			if body["password"] != "pw" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			f.logins[u]++
			if p == "/auth/portal/login" {
				write(map[string]any{"access_token": "tok-" + u})
				return
			}
			if body["client_version"] != "0.1.0" || body["platform"] != "web" {
				w.WriteHeader(http.StatusUpgradeRequired)
				return
			}
			write(map[string]any{"tokens": map[string]any{"access_token": "tok-" + u, "refresh_token": "r-" + u},
				"bootstrap": map[string]any{"tenant_id": "tenant-a", "user": map[string]any{"user_id": "id-" + u},
					"student": map[string]any{"student_id": "id-" + u, "school_id": "school-a"}}})
		case p == "/auth/game/logout":
			f.logouts++
			w.WriteHeader(http.StatusNoContent)
		case p == "/me/tenants":
			code, id := "th-demo-a", "tenant-a"
			if user == "ad.truong.b" {
				code, id = "pgd-demo", "tenant-b"
			}
			write(map[string]any{"items": []any{map[string]any{"tenant_id": id, "code": code}}, "has_platform_role": false})
		case p == "/catalog/schools":
			needTenant()
			write(map[string]any{"items": []any{map[string]any{"code": "DEMOA1", "school_id": "school-a"},
				map[string]any{"code": "DEMOB1", "school_id": "school-b"}}})
		case strings.HasPrefix(p, "/schools/") && strings.HasSuffix(p, "/settings"):
			needTenant()
			id := strings.Split(p, "/")[2]
			if r.Method == http.MethodPatch {
				if r.Header.Get("If-Match") != "\"e1\"" || r.Header.Get("Content-Type") != "application/merge-patch+json" {
					w.WriteHeader(http.StatusPreconditionFailed)
					return
				}
				f.settings[id] = body["student_club_creation"].(bool)
				f.writes = append(f.writes, "settings:"+id)
			}
			w.Header().Set("ETag", "\"e1\"")
			write(map[string]any{"school_id": id, "student_club_creation": f.settings[id]})
		case p == "/social/clubs" && r.Method == http.MethodGet:
			needTenant()
			var mine []any
			for _, c := range f.clubs {
				for _, m := range f.members[c["club_id"].(string)] {
					if m == "id-"+user {
						c["member_count"] = float64(len(f.members[c["club_id"].(string)]))
						mine = append(mine, c)
					}
				}
			}
			write(map[string]any{"data": mine, "page": map[string]any{"has_more": false}})
		case p == "/social/clubs" && r.Method == http.MethodPost:
			needTenant()
			if !f.settings["school-a"] || f.lagCalls > 0 {
				if f.settings["school-a"] {
					f.lagCalls--
				}
				w.WriteHeader(http.StatusForbidden)
				write(map[string]any{"code": "PERMISSION_DENIED"})
				return
			}
			c := map[string]any{"club_id": "club-1", "club_type": body["club_type"], "name": body["name"], "status": "pending_approval",
				"member_count": float64(1), "max_members": float64(50)}
			f.clubs = append(f.clubs, c)
			f.members["club-1"] = []string{"id-" + user}
			f.writes = append(f.writes, "create")
			w.WriteHeader(http.StatusCreated)
			write(c)
		case strings.HasSuffix(p, ":approve"):
			needTenant()
			if user != "ad.truong.a" {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			f.clubs[0]["status"] = "active"
			f.writes = append(f.writes, "approve")
			write(f.clubs[0])
		case strings.HasSuffix(p, "/members"):
			var data []any
			for _, m := range f.members["club-1"] {
				data = append(data, map[string]any{"user_id": m})
			}
			write(map[string]any{"data": data, "page": map[string]any{"has_more": false}})
		case strings.HasSuffix(p, "/invitations"):
			for _, id := range body["invitee_ids"].([]any) {
				f.invites["inv-"+id.(string)] = "club-1|" + id.(string)
			}
			f.writes = append(f.writes, "invite")
			w.WriteHeader(http.StatusCreated)
			write(map[string]any{"data": []any{}})
		case p == "/social/club-invitations":
			var data []any
			for id, v := range f.invites {
				if strings.HasSuffix(v, "|id-"+user) {
					data = append(data, map[string]any{"invitation_id": id, "club_id": "club-1"})
				}
			}
			write(map[string]any{"data": data, "page": map[string]any{"has_more": false}})
		case strings.HasPrefix(p, "/social/club-invitations/") && strings.HasSuffix(p, ":accept"):
			id := strings.TrimSuffix(strings.TrimPrefix(p, "/social/club-invitations/"), ":accept")
			if f.invites[id] != "club-1|id-"+user {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			delete(f.invites, id)
			f.members["club-1"] = append(f.members["club-1"], "id-"+user)
			f.writes = append(f.writes, "accept:"+user)
			write(map[string]any{"club_id": "club-1", "user_id": "id-" + user})
		default:
			t.Errorf("unexpected %s %s", r.Method, p)
			w.WriteHeader(http.StatusNotFound)
		}
	})
}

func seedFile(t *testing.T) File {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "seed", "social", "clubs.dev.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f File
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	if err := f.Validate(); err != nil {
		t.Fatal(err)
	}
	return f
}

// The DEV social seed through the API: DEMOB1 gets requires_approval; the club of DEMOA1 is created while the policy is
// opened for the run (createClub retried through the projection lag), the policy of DEMOA1 is restored, the school admin
// approves, the members accept the owner's invitations; each account logs in once and every game session ends. A second
// run writes nothing and logs no member in.
func TestSocialSeedCreatesTheDevClubAndRestoresThePolicy(t *testing.T) {
	f := seedFile(t)
	fake := newFake()
	srv := httptest.NewServer(fake.handler(t))
	defer srv.Close()
	ctx := context.Background()
	run := func() result {
		s := newSeeder(srv.Client(), srv.URL+"/api/v1", "pw", "0.1.0")
		s.sleep = func(context.Context, time.Duration) error { return nil }
		res, err := s.seed(ctx, f)
		s.close(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	res := run()
	if res.settings != 1 || res.created != 1 || res.approved != 1 || res.joined != 2 {
		t.Fatalf("first run: %+v", res)
	}
	if !fake.settings["school-b"] || fake.settings["school-a"] {
		t.Fatalf("settings after the run: %v (DEMOB1 requires_approval, DEMOA1 restored)", fake.settings)
	}
	if fake.clubs[0]["status"] != "active" || len(fake.members["club-1"]) != 3 || fake.members["club-1"][0] != "id-hs.phuc.5" {
		t.Fatalf("club %v members %v", fake.clubs[0], fake.members["club-1"])
	}
	for _, u := range []string{"ad.truong.a", "ad.truong.b", "hs.phuc.5", "hs.chi.3b", "hs.binh.3a"} {
		if fake.logins[u] != 1 {
			t.Fatalf("logins %v: one per account", fake.logins)
		}
	}
	if fake.logouts != 3 || !fake.tenantHdr {
		t.Fatalf("logouts %d (every game session ends), tenant header %v", fake.logouts, fake.tenantHdr)
	}
	writes := len(fake.writes)
	if res := run(); res != (result{}) || len(fake.writes) != writes {
		t.Fatalf("second run wrote: %+v %v", res, fake.writes[writes:])
	}
	if fake.logins["hs.chi.3b"] != 1 || fake.logins["hs.binh.3a"] != 1 || fake.logins["ad.truong.a"] != 1 {
		t.Fatalf("second run logged members or the approver in: %v", fake.logins)
	}
}

// A file naming the owner among the members, or a staff-only club type, is refused before any call.
func TestSocialSeedFileValidation(t *testing.T) {
	f := seedFile(t)
	bad := f
	bad.Clubs = []ClubSeed{f.Clubs[0]}
	bad.Clubs[0].ClubType = "school_club"
	if bad.Validate() == nil {
		t.Fatal("school_club accepted for a student owner")
	}
	bad.Clubs[0] = f.Clubs[0]
	bad.Clubs[0].Members = append([]string{bad.Clubs[0].Owner}, bad.Clubs[0].Members...)
	if bad.Validate() == nil {
		t.Fatal("owner listed as a member accepted")
	}
}
