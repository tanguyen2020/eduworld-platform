package devseed

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
)

// The content hash of a seed body is the SHA-256 of its canonical JSON: the order the keys were written in does not
// matter, any authored value does.
func TestContentHashStable(t *testing.T) {
	a := map[string]any{"type": "single_choice", "stem": map[string]any{"blocks": []any{map[string]any{"type": "paragraph", "text": "7 × 8"}}},
		"max_score": 1.0, "grade_levels": []int{3}}
	b := map[string]any{}
	for _, k := range []string{"grade_levels", "max_score", "stem", "type"} {
		b[k] = a[k]
	}
	ha, err := ContentHash(a)
	if err != nil {
		t.Fatal(err)
	}
	hb, _ := ContentHash(b)
	if ha != hb || len(ha) != 64 {
		t.Fatalf("hash of the same body: %q vs %q", ha, hb)
	}
	c := map[string]any{"type": "single_choice", "stem": map[string]any{"blocks": []any{map[string]any{"type": "paragraph", "text": "7 × 9"}}},
		"max_score": 1.0, "grade_levels": []int{3}}
	if hc, _ := ContentHash(c); hc == ha {
		t.Fatal("a changed stem keeps the hash")
	}
	d := map[string]any{}
	for k, v := range a {
		d[k] = v
	}
	d["worked_example_ref"] = map[string]any{"content_item_id": uuid.NewString(), "block_id": "we"}
	if hd, _ := ContentHash(d); hd == ha {
		t.Fatal("an added worked_example_ref keeps the hash")
	}
}

// The mark of a version made by the seed is its change_note; any other note (a correction, a CMS edit) is no mark.
func TestSeedMark(t *testing.T) {
	h := strings.Repeat("ab", 32)
	if got := markOf(seedMark(h)); got != h {
		t.Fatalf("markOf(seedMark) = %q", got)
	}
	if n := seedMark(h); len([]rune(n)) > 500 {
		t.Fatalf("mark longer than change_note maxLength 500: %d", len(n))
	}
	for _, note := range []string{"", "dev seed: corrected answer key", "difficulty_calibration", seedMarkPrefix + "xyz"} {
		if got := markOf(note); got != "" {
			t.Fatalf("markOf(%q) = %q, want none", note, got)
		}
	}
}

// covers: every authored value of the seed is in the server document; keys the server adds are ignored; numbers
// compare by value.
func TestCovers(t *testing.T) {
	server := map[string]any{"stem": map[string]any{"blocks": []any{map[string]any{"type": "math", "latex": "7", "math_ref": "math/x.svg"}}},
		"max_score": 1.0, "difficulty": 2.0, "tags": []any{"k"}, "worked_example_ref": nil}
	cases := []struct {
		name string
		want any
		ok   bool
	}{
		{"subset with an added server key", map[string]any{"stem": map[string]any{"blocks": []any{map[string]any{"type": "math", "latex": "7"}}}}, true},
		{"int against float", map[string]any{"difficulty": 2, "max_score": 1}, true},
		{"changed value", map[string]any{"difficulty": 3}, false},
		{"missing key", map[string]any{"hints": []any{}}, false},
		{"longer array", map[string]any{"tags": []any{"k", "l"}}, false},
		{"seed key the server lacks", map[string]any{"worked_example_ref": map[string]any{"block_id": "we"}}, false},
	}
	for _, tc := range cases {
		if got := covers(normalizeJSON(server), normalizeJSON(tc.want)); got != tc.ok {
			t.Fatalf("%s: covers = %v", tc.name, got)
		}
	}
}

// The legacy view of a question is its authored body without the SVG of the formulas (stored as svg_asset by the
// server, ADR-0055); of a composed item, its authored fields without the metadata columns, description as summary.
func TestAuthoredViews(t *testing.T) {
	q := authoredQuestion(map[string]any{"type": "single_choice", "math_assets": []any{map[string]any{"latex": "7", "svg": "<svg/>", "speech_text": "bảy"}}})
	asset := q["math_assets"].([]any)[0].(map[string]any)
	if _, ok := asset["svg"]; ok || asset["latex"] != "7" || asset["speech_text"] != "bảy" {
		t.Fatalf("question legacy view: %v", q)
	}
	d := authoredDoc(map[string]any{"title": map[string]any{"vi": "[DEV] A"}, "description": map[string]any{"vi": "d"}, "config": map[string]any{"x": 1},
		"owner_scope": "platform", "subject_id": "s", "grade_levels": []int{3}, "topic_id": "t", "objective_ids": []string{"o"},
		"content_language": "vi", "audio_exempt_reason": "r", "activity_type": "quiz", "difficulty": 2})
	for _, k := range []string{"owner_scope", "subject_id", "grade_levels", "topic_id", "objective_ids", "content_language", "audio_exempt_reason",
		"activity_type", "description"} {
		if _, ok := d[k]; ok {
			t.Fatalf("doc legacy view keeps %s: %v", k, d)
		}
	}
	if d["summary"] == nil || d["config"] == nil || d["title"] == nil || d["difficulty"] == nil {
		t.Fatalf("doc legacy view: %v", d)
	}
}

// plan: what a run does to an item that already exists.
func TestPlan(t *testing.T) {
	want := strings.Repeat("1", 64)
	other := strings.Repeat("2", 64)
	legacy := func(ok bool) func(int) (bool, error) { return func(int) (bool, error) { return ok, nil } }
	noLegacy := func(int) (bool, error) { t.Fatal("legacy compare called"); return false, nil }
	pub := func(n int, cur bool, note string) versionInfo {
		return versionInfo{Version: n, ID: "v" + strconv.Itoa(n), Status: "published", IsCurrent: cur, ChangeNote: note}
	}
	cases := []struct {
		name   string
		vs     []versionInfo
		legacy func(int) (bool, error)
		step   step
		n      int
		err    bool
	}{
		{"current marked with the seed hash: nothing", []versionInfo{pub(2, true, seedMark(want)), pub(1, false, "")}, noLegacy, stepKeep, 2, false},
		{"current marked with another hash: new version", []versionInfo{pub(2, true, seedMark(other)), pub(1, false, "")}, noLegacy, stepNewVersion, 2, false},
		{"unmarked v1 equal to the seed: nothing", []versionInfo{pub(1, true, "")}, legacy(true), stepKeep, 1, false},
		{"unmarked v1 different from the seed: new version", []versionInfo{pub(1, true, "")}, legacy(false), stepNewVersion, 1, false},
		{"first run stopped before publishing v1", []versionInfo{{Version: 1, ID: "v1", Status: "approved"}}, noLegacy, stepPublishOpen, 1, false},
		{"seed version stopped in review", []versionInfo{{Version: 2, ID: "v2", Status: "in_review", ChangeNote: seedMark(want)}, pub(1, true, "")},
			noLegacy, stepPublishOpen, 2, false},
		{"open draft of someone else", []versionInfo{{Version: 2, ID: "v2", Status: "draft", ChangeNote: "CMS edit"}, pub(1, true, "")},
			noLegacy, 0, 0, true},
		{"open draft of an older seed file", []versionInfo{{Version: 3, ID: "v3", Status: "draft", ChangeNote: seedMark(other)}, pub(2, true, seedMark(other))},
			noLegacy, 0, 0, true},
		{"newer published version not current (rolled back): compare the current one",
			[]versionInfo{pub(2, false, seedMark(want)), pub(1, true, "")}, legacy(false), stepNewVersion, 1, false},
		{"unordered history", []versionInfo{pub(1, false, ""), pub(3, true, seedMark(want)), pub(2, false, seedMark(other))}, noLegacy, stepKeep, 3, false},
		{"no version", nil, noLegacy, 0, 0, true},
	}
	for _, tc := range cases {
		d, err := plan(tc.vs, want, tc.legacy)
		if (err != nil) != tc.err {
			t.Fatalf("%s: err %v", tc.name, err)
		}
		if err != nil {
			continue
		}
		if d.step != tc.step || d.version != tc.n {
			t.Fatalf("%s: plan %+v, want step %d version %d", tc.name, d, tc.step, tc.n)
		}
		if d.step == stepKeep && d.versionID != "v"+strconv.Itoa(tc.n) {
			t.Fatalf("%s: kept version id %q", tc.name, d.versionID)
		}
	}
}

// fakeCMS is a MOCK (TEST FAKE) of the content endpoints of the public CMS API for one question: version history with
// change_note, getCmsQuestionVersion, createQuestionVersion, updateQuestionDraft and the workflow of publish.
type fakeCMS struct {
	mu       sync.Mutex
	id       string
	versions []map[string]any // index = version-1: status, change_note, content (authoring fields)
	current  int
	writes   []string
}

func (f *fakeCMS) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.Method != http.MethodGet {
		f.writes = append(f.writes, r.Method+" "+r.URL.Path)
	}
	p := strings.TrimPrefix(r.URL.Path, "/api/v1")
	content := "/cms/learning/content/question/" + f.id + "/versions"
	question := "/cms/learning/questions/" + f.id + "/versions"
	versionOf := func(s string) (int, map[string]any) {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > len(f.versions) {
			return 0, nil
		}
		return n, f.versions[n-1]
	}
	write := func(n int, v map[string]any) {
		w.Header().Set("ETag", fmt.Sprintf(`"%d-%s"`, n, v["status"]))
		out := map[string]any{"content_type": "question", "content_id": f.id, "version": n, "status": v["status"],
			"content_version_id": fmt.Sprintf("qv%d", n)}
		for k, x := range v["content"].(map[string]any) {
			out[k] = x
		}
		if note, _ := v["change_note"].(string); note != "" {
			out["change_note"] = note
		}
		_ = json.NewEncoder(w).Encode(out)
	}
	switch {
	case r.Method == http.MethodGet && p == content:
		var data []map[string]any
		for i := len(f.versions) - 1; i >= 0; i-- {
			v := f.versions[i]
			e := map[string]any{"version": i + 1, "content_version_id": fmt.Sprintf("qv%d", i+1), "status": v["status"], "is_current": f.current == i+1}
			if note, _ := v["change_note"].(string); note != "" {
				e["change_note"] = note
			}
			data = append(data, e)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"item_id": f.id, "data": data, "page": map[string]any{"has_more": false}})
	case r.Method == http.MethodGet && (strings.HasPrefix(p, content+"/") || strings.HasPrefix(p, question+"/")):
		n, v := versionOf(p[strings.LastIndex(p, "/")+1:])
		if v == nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		write(n, v)
	case r.Method == http.MethodPost && p == question:
		var in map[string]any
		_ = json.NewDecoder(r.Body).Decode(&in)
		from := int(in["from_version"].(float64))
		src := f.versions[from-1]["content"].(map[string]any)
		c := map[string]any{}
		for k, x := range src {
			c[k] = x
		}
		note, _ := in["note"].(string)
		f.versions = append(f.versions, map[string]any{"status": "draft", "change_note": note, "content": c})
		w.WriteHeader(http.StatusCreated)
		write(len(f.versions), f.versions[len(f.versions)-1])
	case r.Method == http.MethodPatch && strings.HasPrefix(p, question+"/"):
		n, v := versionOf(p[strings.LastIndex(p, "/")+1:])
		if v == nil || v["status"] != "draft" || r.Header.Get("If-Match") != fmt.Sprintf(`"%d-draft"`, n) ||
			r.Header.Get("Content-Type") != "application/merge-patch+json" {
			w.WriteHeader(http.StatusConflict)
			return
		}
		var in map[string]any
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &in)
		if _, ok := in["owner_scope"]; ok {
			w.WriteHeader(http.StatusUnprocessableEntity)
			return
		}
		c := v["content"].(map[string]any)
		for k, x := range in {
			if x == nil {
				delete(c, k)
			} else {
				c[k] = x
			}
		}
		write(n, v)
	case r.Method == http.MethodPost && strings.HasPrefix(p, content+"/"):
		rest := p[len(content)+1:]
		num, action, _ := strings.Cut(rest, ":")
		n, v := versionOf(num)
		if v == nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		var in map[string]any
		_ = json.NewDecoder(r.Body).Decode(&in)
		tok := r.Header.Get("Authorization")
		switch {
		case action == "transition" && in["action"] == "submit_review" && v["status"] == "draft" && tok == "Bearer author":
			v["status"] = "in_review"
		case action == "transition" && in["action"] == "approve" && v["status"] == "in_review" && tok == "Bearer reviewer":
			v["status"] = "approved"
		case action == "publish" && v["status"] == "approved" && tok == "Bearer reviewer":
			v["status"], f.current = "published", n
		default:
			w.WriteHeader(http.StatusConflict)
			return
		}
		write(n, v)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// MOCK (TEST FAKE) CMS: a published version 1 made before the seed marked its versions and lacking an authored field
// gets exactly one new version — created from the current one with the seed mark, patched to the seed body (optional
// authored fields the seed no longer has are cleared), submitted by the author, approved and published by the
// reviewer —; the next run writes nothing.
func TestConvergeQuestion(t *testing.T) {
	id := uuid.NewString()
	lesson := uuid.NewString()
	authored := map[string]any{"type": "single_choice", "stem": map[string]any{"blocks": []any{map[string]any{"type": "paragraph", "text": "[DEV] 7 × 8"}}},
		"answer_key": map[string]any{"correct_option_id": "o_b"}, "max_score": 1.0}
	v1 := map[string]any{"owner_scope": "platform", "tags": []any{"devseed-x"}, "explanation": map[string]any{"blocks": []any{}}}
	for k, v := range authored {
		v1[k] = v
	}
	cms := &fakeCMS{id: id, versions: []map[string]any{{"status": "published", "content": v1}}, current: 1}
	srv := httptest.NewServer(cms)
	defer srv.Close()
	c := Client{BaseURL: srv.URL + "/api/v1", HTTP: srv.Client(), Author: "author", Reviewer: "reviewer"}
	ctx := context.Background()

	seed := map[string]any{"worked_example_ref": map[string]any{"content_item_id": lesson, "block_id": "we_mul7_add"}}
	for k, v := range authored {
		seed[k] = v
	}
	body := map[string]any{"owner_scope": "platform", "tags": []string{"devseed-x"}}
	for k, v := range seed {
		body[k] = v
	}
	tg := target{ctype: "question", id: id, body: body, legacy: authoredQuestion(seed)}

	// Unchanged against the seed it was made from: no write.
	same := target{ctype: "question", id: id, body: v1, legacy: authoredQuestion(authored)}
	if vid, n, err := c.converge(ctx, same); err != nil || n != 0 || vid != "qv1" || len(cms.writes) != 0 {
		t.Fatalf("unchanged: %q %d %v, writes %v", vid, n, err, cms.writes)
	}

	vid, n, err := c.converge(ctx, tg)
	if err != nil || n != 1 || vid != "qv2" || cms.current != 2 || len(cms.versions) != 2 {
		t.Fatalf("changed: %q %d %v, current %d, versions %d, writes %v", vid, n, err, cms.current, len(cms.versions), cms.writes)
	}
	want, _ := ContentHash(body)
	v2 := cms.versions[1]
	if v2["change_note"] != seedMark(want) || cms.versions[0]["status"] != "published" {
		t.Fatalf("v2 note %v, v1 %v", v2["change_note"], cms.versions[0]["status"])
	}
	c2 := v2["content"].(map[string]any)
	if ref, _ := c2["worked_example_ref"].(map[string]any); ref["content_item_id"] != lesson {
		t.Fatalf("v2 has no worked_example_ref: %v", c2)
	}
	if _, ok := c2["explanation"]; ok {
		t.Fatalf("v2 keeps the explanation the seed dropped: %v", c2)
	}
	if len(cms.writes) != 5 { // createQuestionVersion, updateQuestionDraft, submit_review, approve, publish
		t.Fatalf("writes %v", cms.writes)
	}

	cms.writes = nil
	if vid, n, err := c.converge(ctx, tg); err != nil || n != 0 || vid != "qv2" || len(cms.writes) != 0 {
		t.Fatalf("third run: %q %d %v, writes %v", vid, n, err, cms.writes)
	}
}
