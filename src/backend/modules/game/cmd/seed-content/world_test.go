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

	"github.com/google/uuid"
)

func TestClassifyArea(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	old := now.Add(-8 * 24 * time.Hour)
	recent := now.Add(-time.Hour)
	week := 7 * 24 * time.Hour
	cases := []struct {
		name string
		at   time.Time
		p    *projectedArea
		want string
	}{
		{"projected at the current release", old, &projectedArea{Status: "active", SourceVersion: old.UnixMicro()}, "projected"},
		{"projected at a newer release", old, &projectedArea{Status: "active", SourceVersion: old.UnixMicro() + 1}, "projected"},
		{"missing, event gone", old, nil, "republish"},
		{"stale projection, event gone", old, &projectedArea{Status: "active", SourceVersion: old.UnixMicro() - 1}, "republish"},
		{"inactive projection, event gone", old, &projectedArea{Status: "inactive", SourceVersion: old.UnixMicro()}, "republish"},
		{"missing, event still in the stream", recent, nil, "in_stream"},
		{"stale, event still in the stream", recent, &projectedArea{Status: "active", SourceVersion: 1}, "in_stream"},
	}
	for _, c := range cases {
		p, ok := projectedArea{}, c.p != nil
		if ok {
			p = *c.p
		}
		if got := classifyArea(worldArea{publishedAt: c.at}, p, ok, now, week); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}

// MOCK (TEST FAKE) of the Game Operations Console (portal login, world-areas list, version history, createGameConfigVersion,
// transition, publish): -republish-world creates a new version of the unprojected areas only, identical in payload,
// through the three roles, and a second run once they are projected writes nothing.
type fakeConsole struct {
	mu        sync.Mutex
	logins    []string
	writes    []string
	keys      []string
	versions  map[string][]map[string]any // config id → versions (index = version - 1)
	areaByCfg map[string]string
}

func newFakeConsole(old time.Time) *fakeConsole {
	f := &fakeConsole{versions: map[string][]map[string]any{}, areaByCfg: map[string]string{}}
	for i, a := range []string{"main_hub", "arena", "exam_zone"} {
		cfg := uuid.NewString()
		f.areaByCfg[cfg] = a
		payload := map[string]any{"area_id": a, "capacity": float64(20 + i), "bounds": map[string]any{"min": []any{0.0, 0.0, 0.0}}}
		f.versions[cfg] = []map[string]any{{"config_id": cfg, "version": 1.0, "status": "published", "is_current": true,
			"published_at": old.Format(time.RFC3339Nano), "payload": payload, "change_note": "seed world v1"}}
	}
	return f
}

func (f *fakeConsole) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	path := strings.TrimPrefix(r.URL.Path, "/api/v1")
	var body map[string]any
	_ = json.NewDecoder(r.Body).Decode(&body)
	if r.Method == http.MethodPost {
		f.keys = append(f.keys, r.Header.Get("Idempotency-Key"))
	}
	if path == "/auth/portal/login" {
		u, _ := body["username"].(string)
		f.logins = append(f.logins, u)
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok-" + u})
		return
	}
	who := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer tok-")
	if path == "/game-admin/world-areas" && r.Method == http.MethodGet {
		var data []map[string]any
		for _, vs := range f.versions {
			for _, v := range vs {
				if v["is_current"] == true && v["status"] == "published" {
					data = append(data, v)
				}
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data, "page": map[string]any{"has_more": false}})
		return
	}
	rest, ok := strings.CutPrefix(path, "/game-admin/world-areas/")
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	cfg, tail, _ := strings.Cut(rest, "/")
	vs := f.versions[cfg]
	switch {
	case tail == "versions" && r.Method == http.MethodGet:
		_ = json.NewEncoder(w).Encode(map[string]any{"item_id": cfg, "data": vs, "page": map[string]any{"has_more": false}})
	case tail == "versions" && r.Method == http.MethodPost:
		if who != "gd.thietke" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		src := vs[int(body["based_on_version"].(float64))-1]
		v := map[string]any{"config_id": cfg, "version": float64(len(vs) + 1), "status": "draft", "payload": src["payload"],
			"change_note": body["change_note"]}
		f.versions[cfg] = append(vs, v)
		f.writes = append(f.writes, who+" create "+f.areaByCfg[cfg])
		w.Header().Set("ETag", `"1"`)
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(v)
	case strings.HasPrefix(tail, "versions/"):
		no, action, _ := strings.Cut(strings.TrimPrefix(tail, "versions/"), ":")
		var v map[string]any
		for _, x := range vs {
			if x["version"] == float64(atoi(no)) {
				v = x
			}
		}
		if v == nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.Header.Get("If-Match") == "" && r.Method == http.MethodPost {
			w.WriteHeader(http.StatusPreconditionRequired)
			return
		}
		switch action {
		case "":
		case "transition":
			next := map[string]string{"submit_review": "in_review", "approve": "approved"}[body["action"].(string)]
			if (body["action"] == "approve") != (who == "cm.duyet") {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			v["status"] = next
			f.writes = append(f.writes, who+" "+body["action"].(string)+" "+f.areaByCfg[cfg])
		case "publish":
			if who != "lo.vanhanh" {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			for _, x := range vs {
				x["is_current"] = false
			}
			v["status"], v["is_current"], v["published_at"] = "published", true, time.Now().UTC().Format(time.RFC3339Nano)
			f.writes = append(f.writes, who+" publish "+f.areaByCfg[cfg])
		}
		w.Header().Set("ETag", `"2"`)
		_ = json.NewEncoder(w).Encode(v)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		n = n*10 + int(c-'0')
	}
	return n
}

func writeProjected(t *testing.T, areas ...projectedArea) string {
	t.Helper()
	b, err := json.Marshal(map[string]any{"areas": areas})
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "projected.json")
	if err := os.WriteFile(p, b, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestRepublishWorldOnlyUnprojectedAreas(t *testing.T) {
	now := time.Now().UTC()
	old := now.Add(-9 * 24 * time.Hour).Truncate(time.Microsecond)
	f := newFakeConsole(old)
	srv := httptest.NewServer(f)
	defer srv.Close()
	t.Setenv("EW_ENV", "local")
	t.Setenv("EW_SEED_API_URL", srv.URL+"/api/v1")
	t.Setenv("EW_SEED_INTERNAL_API_URL", srv.URL+"/api/v1")
	t.Setenv("EW_SEED_PASSWORD", "pw")
	ctx := context.Background()

	// main_hub projected at its release; arena missing; exam_zone stale: both events left the stream.
	proj := writeProjected(t, projectedArea{AreaID: "main_hub", Status: "active", SourceVersion: old.UnixMicro()},
		projectedArea{AreaID: "exam_zone", Status: "active", SourceVersion: 1})
	if err := republishWorld(ctx, proj, now); err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{}
	for _, a := range []string{"arena", "exam_zone"} {
		for _, w := range []string{"gd.thietke create ", "gd.thietke submit_review ", "cm.duyet approve ", "lo.vanhanh publish "} {
			want[w+a] = true
		}
	}
	if len(f.writes) != len(want) {
		t.Fatalf("writes %v", f.writes)
	}
	for _, w := range f.writes {
		if !want[w] {
			t.Fatalf("unexpected write %q (all: %v)", w, f.writes)
		}
	}
	for _, k := range f.keys {
		u, err := uuid.Parse(k)
		if err != nil || u.Version() != 7 {
			t.Fatalf("Idempotency-Key %q is not a UUIDv7", k)
		}
	}
	for cfg, vs := range f.versions {
		if f.areaByCfg[cfg] == "main_hub" {
			if len(vs) != 1 {
				t.Fatalf("main_hub got a new version")
			}
			continue
		}
		if len(vs) != 2 || vs[1]["status"] != "published" || vs[1]["change_note"] != republishNote {
			t.Fatalf("%s versions %v", f.areaByCfg[cfg], vs)
		}
		a, _ := json.Marshal(vs[0]["payload"])
		b, _ := json.Marshal(vs[1]["payload"])
		if string(a) != string(b) {
			t.Fatalf("%s payload changed: %s → %s", f.areaByCfg[cfg], a, b)
		}
	}

	// Second run right away: the new releases are still in the stream (not projected yet) → nothing is written, and only
	// the author logs in to read the list.
	f.writes, f.logins = nil, nil
	if err := republishWorld(ctx, proj, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(f.writes) != 0 || len(f.logins) != 1 {
		t.Fatalf("second run wrote %v, logins %v", f.writes, f.logins)
	}

	// Once projected, even past the retention, nothing is written either.
	var all []projectedArea
	for _, vs := range f.versions {
		cur := vs[len(vs)-1]
		at, _ := time.Parse(time.RFC3339Nano, cur["published_at"].(string))
		all = append(all, projectedArea{AreaID: cur["payload"].(map[string]any)["area_id"].(string), Status: "active", SourceVersion: at.UnixMicro()})
	}
	f.writes = nil
	if err := republishWorld(ctx, writeProjected(t, all...), now.Add(30*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if len(f.writes) != 0 {
		t.Fatalf("projected run wrote %v", f.writes)
	}
}

func TestRepublishWorldResumesItsOwnOpenVersion(t *testing.T) {
	now := time.Now().UTC()
	old := now.Add(-9 * 24 * time.Hour)
	f := newFakeConsole(old)
	for cfg, vs := range f.versions { // an earlier run stopped after creating arena v2
		if f.areaByCfg[cfg] == "arena" {
			f.versions[cfg] = append(vs, map[string]any{"config_id": cfg, "version": 2.0, "status": "in_review", "payload": vs[0]["payload"],
				"change_note": republishNote})
		}
	}
	srv := httptest.NewServer(f)
	defer srv.Close()
	t.Setenv("EW_ENV", "local")
	t.Setenv("EW_SEED_API_URL", srv.URL+"/api/v1")
	t.Setenv("EW_SEED_INTERNAL_API_URL", srv.URL+"/api/v1")
	t.Setenv("EW_SEED_PASSWORD", "pw")
	proj := writeProjected(t, projectedArea{AreaID: "main_hub", Status: "active", SourceVersion: now.UnixMicro()},
		projectedArea{AreaID: "exam_zone", Status: "active", SourceVersion: now.UnixMicro()})
	if err := republishWorld(context.Background(), proj, now); err != nil {
		t.Fatal(err)
	}
	if strings.Join(f.writes, ";") != "cm.duyet approve arena;lo.vanhanh publish arena" {
		t.Fatalf("writes %v", f.writes)
	}

	// An open version someone else authored is never taken over.
	f2 := newFakeConsole(old)
	for cfg, vs := range f2.versions {
		if f2.areaByCfg[cfg] == "arena" {
			f2.versions[cfg] = append(vs, map[string]any{"config_id": cfg, "version": 2.0, "status": "draft", "payload": map[string]any{"area_id": "arena"},
				"change_note": "designer work"})
		}
	}
	srv2 := httptest.NewServer(f2)
	defer srv2.Close()
	t.Setenv("EW_SEED_API_URL", srv2.URL+"/api/v1")
	t.Setenv("EW_SEED_INTERNAL_API_URL", srv2.URL+"/api/v1")
	if err := republishWorld(context.Background(), proj, now); err == nil || !strings.Contains(err.Error(), "open version 2") {
		t.Fatalf("someone's draft: %v", err)
	}
	if len(f2.writes) != 0 {
		t.Fatalf("wrote %v", f2.writes)
	}
}

func TestRepublishWorldRefusals(t *testing.T) {
	t.Setenv("EW_SEED_API_URL", "http://127.0.0.1:1/api/v1")
	t.Setenv("EW_SEED_INTERNAL_API_URL", "http://127.0.0.1:1/api/v1")
	t.Setenv("EW_SEED_PASSWORD", "pw")
	for _, e := range []string{"", "dev", "production"} {
		t.Setenv("EW_ENV", e)
		if err := republishWorld(context.Background(), writeProjected(t), time.Now()); err == nil || !strings.Contains(err.Error(), "EW_ENV") {
			t.Fatalf("EW_ENV=%q: %v", e, err)
		}
	}
	t.Setenv("EW_ENV", "local")
	if err := republishWorld(context.Background(), "", time.Now()); err == nil || !strings.Contains(err.Error(), "-projected") {
		t.Fatalf("no -projected: %v", err)
	}
	bad := filepath.Join(t.TempDir(), "bad.json")
	_ = os.WriteFile(bad, []byte(`{"areas":[{"area_id":""}]}`), 0o600)
	if err := republishWorld(context.Background(), bad, time.Now()); err == nil {
		t.Fatal("projected entry without area_id accepted")
	}
}
