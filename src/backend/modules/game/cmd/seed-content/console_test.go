package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/infrastructure/bossschema"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/infrastructure/liveopsschema"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/infrastructure/questschema"
)

var consoleDir = filepath.Join("..", "..", "seed", "console")

// The console seed (F110, F111) loads in publish order — boss before the quest, the festival last — and its tenant
// codes; boss assignments go through the System Admin API like quest assignments (F145).
func TestConsoleSeedLoad(t *testing.T) {
	d, err := load(consoleDir)
	if err != nil {
		t.Fatal(err)
	}
	var order []string
	for _, it := range d.items {
		order = append(order, it.configType)
	}
	if strings.Join(order, ",") != "bosses,quests,events" {
		t.Fatalf("order %v", order)
	}
	if len(d.assign) != 2 || d.assign["0193a5f4-6c1e-7b2a-9d1f-000000110201"][0] != "th-demo-a" || d.assign["0193a5f4-6c1e-7b2a-9d1f-000000110101"][0] != "th-demo-a" {
		t.Fatalf("assignments %v", d.assign)
	}
	if d.resourceType("0193a5f4-6c1e-7b2a-9d1f-000000110201") != "quest" || d.resourceType("0193a5f4-6c1e-7b2a-9d1f-000000110101") != "boss" {
		t.Fatal("resource types")
	}
	codes, err := tenantRefs(consoleDir)
	if err != nil || codes["0193a5f4-6c1e-7b2a-9d1f-0000001100f1"] != "th-demo-a" {
		t.Fatalf("tenant refs %v %v", codes, err)
	}
	if !hasRelativeTime(d.items[2].payload) || hasRelativeTime(d.items[0].payload) || hasRelativeTime(d.items[1].payload) {
		t.Fatal("only the festival follows the run time")
	}
}

// "now±n[mhd]" strings become RFC 3339 times of the run; other strings are kept.
func TestResolveTimes(t *testing.T) {
	now := time.Date(2026, 12, 5, 2, 7, 46, 500, time.UTC)
	in := map[string]any{"schedule": map[string]any{"start_at": "now-10m", "end_at": "now+14d", "at": "now", "h": "now+2h"},
		"keep": []any{"nowhere", "now+1y", "x"}}
	out := resolveTimes(in, now).(map[string]any)
	s := out["schedule"].(map[string]any)
	if s["start_at"] != "2026-12-05T01:57:46Z" || s["end_at"] != "2026-12-19T02:07:46Z" || s["at"] != "2026-12-05T02:07:46Z" ||
		s["h"] != "2026-12-05T04:07:46Z" {
		t.Fatalf("times %v", s)
	}
	if k := out["keep"].([]any); k[0] != "nowhere" || k[1] != "now+1y" {
		t.Fatalf("kept %v", k)
	}
	if in["schedule"].(map[string]any)["start_at"] != "now-10m" {
		t.Fatal("input changed")
	}
}

// MOCK (TEST FAKE) of the CMS lists: activities and learning materials of the console seed are found by their [DEV]
// title among the platform content (a tenant copy with the same title is never taken).
func TestLearningRefsByTitle(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/cms/learning/curricula":
			_, _ = w.Write([]byte(`{"data":[{"code":"GDPT2018_SAMPLE","current_version":{"curriculum_version_id":"v-1"}}],"page":{"has_more":false}}`))
		case "/api/v1/cms/learning/subjects":
			_, _ = w.Write([]byte(`{"data":[{"code":"math","subject_id":"s-math"}],"page":{"has_more":false}}`))
		case "/api/v1/cms/learning/objectives":
			_, _ = w.Write([]byte(`{"data":[{"code":"MATH.G3.NUM.MUL_TABLE.2","objective_id":"o-mul"}],"page":{"has_more":false}}`))
		case "/api/v1/cms/learning/activities":
			_, _ = w.Write([]byte(`{"data":[{"activity_id":"a-tenant","owner_scope":"tenant","title":{"vi":"[DEV] Quiz bảng nhân 6–9"}},` +
				`{"activity_id":"a-quiz","owner_scope":"platform","title":{"vi":"[DEV] Quiz bảng nhân 6–9"}}],"page":{"has_more":false}}`))
		case "/api/v1/cms/learning/learning-materials":
			_, _ = w.Write([]byte(`{"data":[{"content_id":"m-1","owner_scope":"platform","title":{"vi":"[DEV] Thẻ dữ kiện: số đèn mỗi dây"}},` +
				`{"content_id":"m-2","title":{"vi":"[DEV] Thẻ dữ kiện: số dây đèn"}}],"page":{"has_more":false}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	ids, err := learningRefs(context.Background(), srv.Client(), srv.URL+"/api/v1", "tok", consoleDir)
	if err != nil {
		t.Fatal(err)
	}
	if ids["0193a5f4-6c1e-7b2a-9d1f-0000001100a1"] != "a-quiz" || ids["0193a5f4-6c1e-7b2a-9d1f-0000001100c1"] != "m-1" ||
		ids["0193a5f4-6c1e-7b2a-9d1f-0000001100c2"] != "m-2" || ids["0193a5f4-6c1e-7b2a-9d1f-0000000720f1"] != "s-math" {
		t.Fatalf("ids %v", ids)
	}
	d, _ := load(consoleDir)
	ids["0193a5f4-6c1e-7b2a-9d1f-0000001100f1"] = "t-a"
	for _, it := range d.items {
		raw, _ := json.Marshal(replaceIDs(it.payload, ids))
		if strings.Contains(string(raw), "0193a5f4-6c1e-7b2a-9d1f-00000011000") || strings.Contains(string(raw), "-0000001100") ||
			strings.Contains(string(raw), "0000000720f1") {
			t.Fatalf("%s: placeholder left: %s", it.configType, raw)
		}
	}
}

// A window still open for more than liveMinLeft is kept; ending sooner (or ended) gets a new one.
func TestNeedsNewWindow(t *testing.T) {
	now := time.Date(2026, 12, 5, 2, 0, 0, 0, time.UTC)
	at := func(d time.Duration) any {
		return map[string]any{"schedule": map[string]any{"end_at": now.Add(d).Format(time.RFC3339)}}
	}
	if needsNewWindow(at(72*time.Hour), now) || !needsNewWindow(at(47*time.Hour), now) || !needsNewWindow(at(-time.Hour), now) ||
		!needsNewWindow(map[string]any{}, now) {
		t.Fatal("window decision")
	}
}

// MOCK (TEST FAKE) of the Game Operations Console: the live festival whose published window ends within liveMinLeft
// gets a version from it, with the payload of this run in the draft, through submit_review → approve → publish by the
// three roles; a window still long enough is left alone.
func TestRefreshLiveCreatesANewWindowOnce(t *testing.T) {
	var mu sync.Mutex
	end := time.Now().UTC().Add(24 * time.Hour)
	versions := []map[string]any{{"version": float64(1), "status": "published", "is_current": true}}
	var calls []string
	var patched map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		p := strings.TrimPrefix(r.URL.Path, "/api/v1/game-admin/events/ev")
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		calls = append(calls, r.Method+" "+p+" "+tok)
		w.Header().Set("ETag", `"e"`)
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		switch {
		case r.Method == http.MethodGet && p == "/versions":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": versions, "page": map[string]any{"has_more": false}})
		case r.Method == http.MethodGet && p == "/versions/1":
			_ = json.NewEncoder(w).Encode(map[string]any{"version": 1, "status": "published",
				"payload": map[string]any{"schedule": map[string]any{"end_at": end.Format(time.RFC3339)}}})
		case r.Method == http.MethodPost && p == "/versions":
			if body["based_on_version"] != float64(1) || body["change_note"] != liveRefreshNote {
				w.WriteHeader(http.StatusUnprocessableEntity)
				return
			}
			versions = append(versions, map[string]any{"version": float64(2), "status": "draft", "change_note": liveRefreshNote})
			_ = json.NewEncoder(w).Encode(map[string]any{"version": 2, "status": "draft"})
		case r.Method == http.MethodPatch && p == "/versions/2":
			if r.Header.Get("Content-Type") != "application/merge-patch+json" || r.Header.Get("If-Match") == "" {
				w.WriteHeader(http.StatusPreconditionFailed)
				return
			}
			patched = body["payload"].(map[string]any)
			_ = json.NewEncoder(w).Encode(map[string]any{"version": 2, "status": "draft"})
		case r.Method == http.MethodPost && p == "/versions/2:transition":
			next := map[string]string{"submit_review": "in_review", "approve": "approved"}[body["action"].(string)]
			_ = json.NewEncoder(w).Encode(map[string]any{"version": 2, "status": next})
		case r.Method == http.MethodPost && p == "/versions/2:publish":
			versions[1]["status"], versions[0]["is_current"], versions[1]["is_current"] = "published", false, true
			_ = json.NewEncoder(w).Encode(map[string]any{"version": 2, "status": "published"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	now := time.Now().UTC()
	it := seedItem{configType: "events", idField: "event_id", payload: resolveTimes(map[string]any{"event_id": "ev",
		"schedule": map[string]any{"start_at": "now-10m", "end_at": "now+14d"}}, now).(map[string]any)}
	r := roles{author: "author", reviewer: "reviewer", publisher: "publisher"}
	n, err := refreshLive(context.Background(), srv.Client(), srv.URL+"/api/v1", r, it, now)
	if err != nil || n != 1 {
		t.Fatalf("refresh: %d %v (%v)", n, err, calls)
	}
	if s := patched["schedule"].(map[string]any); s["end_at"] != now.Truncate(time.Second).Add(14*24*time.Hour).Format(time.RFC3339) {
		t.Fatalf("draft payload %v", patched)
	}
	want := []string{"POST /versions/2:transition author", "POST /versions/2:transition reviewer", "POST /versions/2:publish publisher"}
	got := strings.Join(calls, "\n")
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Fatalf("missing %q in %v", w, calls)
		}
	}
	end = now.Add(14 * 24 * time.Hour)
	versions = versions[:1]
	versions[0]["is_current"] = true
	if n, err := refreshLive(context.Background(), srv.Client(), srv.URL+"/api/v1", r, it, now); err != nil || n != 0 {
		t.Fatalf("a long window refreshed: %d %v", n, err)
	}
}

// The console seed files pass the JSON Schemas of module game once their placeholders are replaced the way run
// replaces them (learning ids, tenant id, "now±…" times), so a schema break shows here and not on a stack.
func TestConsoleSeedMatchesSchemas(t *testing.T) {
	d, err := load(consoleDir)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]string{
		"0193a5f4-6c1e-7b2a-9d1f-0000001100a1": "0193a5f4-6c1e-7b2a-9d1f-00000000a1a1",
		"0193a5f4-6c1e-7b2a-9d1f-0000001100c1": "0193a5f4-6c1e-7b2a-9d1f-00000000c1c1",
		"0193a5f4-6c1e-7b2a-9d1f-0000001100c2": "0193a5f4-6c1e-7b2a-9d1f-00000000c2c2",
		"0193a5f4-6c1e-7b2a-9d1f-0000001100f1": "0193a5f4-6c1e-7b2a-9d1f-00000000f1f1",
	}
	validators := map[string]interface{ Validate([]byte) error }{
		"bosses": bossschema.Validator{}, "quests": questschema.Validator{}, "events": liveopsschema.Event{},
	}
	// the server fields of the stored form, set by the release core before its schema check
	versionField := map[string]string{"bosses": "boss_version_id", "quests": "quest_version_id", "events": "event_version_id"}
	now := time.Now().UTC()
	for _, it := range d.items {
		stored, _ := resolveTimes(replaceIDs(it.payload, ids), now).(map[string]any)
		stored[versionField[it.configType]], stored["version"], stored["status"] = "00000000-0000-0000-0000-000000000000", 1, "published"
		raw, err := json.Marshal(stored)
		if err != nil {
			t.Fatal(err)
		}
		if err := validators[it.configType].Validate(raw); err != nil {
			t.Errorf("%s: %v", it.configType, err)
		}
	}
}
