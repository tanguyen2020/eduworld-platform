//go:build integration

package integration

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/ids"
)

// readyAudio inserts a ready audio asset of tenant (ew-media-private) with its Ogg Vorbis variant — TEST helper: the row
// the media pipeline of F027 writes, without the object storage.
func (c *curEnv) readyAudio(ctx context.Context, t *testing.T, tenant uuid.UUID) string {
	t.Helper()
	id := ids.New()
	sha := strings.ReplaceAll(id.String()+id.String(), "-", "")[:64]
	variants := `{"ogg": {"key": "media/` + sha + `/ogg.ogg", "bytes": 2048, "mime": "audio/ogg"}, "mp3": {"key": "media/` + sha +
		`/mp3.mp3", "bytes": 2048, "mime": "audio/mpeg"}}`
	// tenancyguard:ok TEST helper under learning_platform: the row of the media pipeline
	if _, err := c.platform.ExecContext(ctx, `INSERT INTO content.media_assets (asset_id, tenant_id, created_at, updated_at, owner_scope, kind,
		original_filename, mime_type, size_bytes, duration_ms, sha256, bucket, variants, license, status, quarantine_key, uploaded_by)
		VALUES ($1, $2, now(), now(), 'tenant', 'audio', 'buoc-1.ogg', 'audio/ogg', 2048, 3000, $3, 'ew-media-private', $4::jsonb, 'CC BY 4.0',
		'ready', $5, $1)`, id, tenant, sha, variants, "q/"+id.String()); err != nil {
		t.Fatal(err)
	}
	return id.String()
}

// weStep is a worked example step with content blocks and an optional voice-over.
func weStep(audio string, blocks ...any) map[string]any {
	s := map[string]any{"content": map[string]any{"blocks": blocks}}
	if audio != "" {
		s["audio_ref"] = audio
	}
	return s
}

func paragraph(text string) map[string]any { return map[string]any{"type": "paragraph", "text": text} }

// F149-AC-01, AC-02, AC-03, AC-04, AC-05, AC-06 (TC-LRN-001, TC-LRN-007, TC-TEN-001): getLesson gives the worked examples of
// the returned version in block order — formulas as math_ref + speech_text from the stored math_assets, no LaTeX, no
// objective_ids, no other block; signed URLs for the live ready media only (a soft-deleted asset has no entry). Tenant B is 404, staff 403. A student whose lesson
// session pinned version 1 keeps its examples after version 2 is released, a student without session gets version 2. A
// wrong answer to a question pointing at the second example gives worked_example_block_id, in the response and the review.
func TestStudentLessonWorkedExamples(t *testing.T) {
	authztest.Cover(t, "getLesson", authztest.CrossTenant, authztest.RoleDenied)
	ctx := context.Background()
	c := newCurEnv(ctx, t, withMedia) // math_assets are validated and stored (svg_asset) by the F027 pipeline
	s := c.attemptSetup(ctx, t, nil)  // hsAn, hsBinh (tenant A, grade 3), hsDung (tenant B)
	audio := c.readyAudio(ctx, t, c.tenantA)
	gone := c.readyAudio(ctx, t, c.tenantA) // soft-deleted after the publish (submit_review refuses media that is not ready)

	formula := map[string]any{"kind": "worked_example", "id": "we_formula", "title": map[string]any{"vi": "Phân số"},
		"problem": rich("Tô màu 3 phần của hình chia 4 phần bằng nhau."), "objective_ids": []string{s.qc.lo},
		"steps": []any{weStep("", paragraph("Hình có 4 phần bằng nhau.")), weStep("", paragraph("Phần tô màu là"),
			map[string]any{"type": "math", "latex": `\frac{3}{4}`})}}
	voiced := map[string]any{"kind": "worked_example", "id": "we_voiced", "problem": rich("Có 3 túi, mỗi túi 6 quả cam."),
		"objective_ids": []string{s.qc.lo}, "self_explain_prompt": rich("Vì sao ta nhân?"),
		"steps": []any{weStep(audio, paragraph("Mỗi túi 6 quả.")), weStep(gone, paragraph("6 lấy 3 lần.")), weStep("", paragraph("18 quả."))}}
	body := lessonBody(s.qc, map[string]any{"kind": "rich_text", "content": rich("Mở đầu bài học")}, formula, voiced,
		map[string]any{"kind": "activity", "activity_id": s.activityID})
	// Grade 4 like lessonOf: no voice-over required for every step (CONTENT_MODEL §8.1 asks it for grades 1–3).
	body["completion_rule"], body["grade_level"] = "all_required_activities", 4
	body["math_assets"] = []any{map[string]any{"latex": `\frac{3}{4}`, "svg": mathSVG, "speech_text": "ba phần tư"}}
	lessonID := must(t, c.do(t, http.MethodPost, lessonsPath, qlcmA, idem(), body), http.StatusCreated, "lesson").str("content_id")
	c.approve(ctx, t, qlcmA, "lesson", lessonID, 1)
	must(t, c.publishV(ctx, t, qlcmA, "lesson", lessonID, 1, nil, nil), http.StatusOK, "publish lesson")
	path := "/learning/lessons/" + lessonID
	// tenancyguard:ok TEST: the asset is soft-deleted (Trash) after the lesson was published — no media entry (F149-AC-03).
	if _, err := c.platform.ExecContext(ctx, `UPDATE content.media_assets SET deleted_at = now(), deleted_by = uploaded_by WHERE asset_id = $1`, gone); err != nil {
		t.Fatal(err)
	}

	// AC-01…AC-04: the released version 1 before any session.
	g := must(t, c.do(t, http.MethodGet, path, hsAn, nil, nil), http.StatusOK, "lesson")
	wes := g.items("worked_examples")
	if g.body["version"] != float64(1) || len(wes) != 2 || wes[0]["id"] != "we_formula" || wes[1]["id"] != "we_voiced" {
		t.Fatalf("worked_examples: %s", g.raw)
	}
	steps, _ := wes[0]["steps"].([]any)
	if len(steps) != 2 {
		t.Fatalf("steps of we_formula: %v", wes[0])
	}
	blocks, _ := steps[1].(map[string]any)["content"].(map[string]any)["blocks"].([]any)
	m, _ := blocks[1].(map[string]any)
	if ref, _ := m["math_ref"].(string); m["type"] != "math" || !strings.HasPrefix(ref, "math/") || m["speech_text"] != "ba phần tư" {
		t.Fatalf("formula of step 2: %v", m)
	}
	if bad, seen := formulasWithoutSVGURL(g.raw); seen == 0 || len(bad) > 0 {
		t.Fatalf("worked example formulas without their CDN svg_url (%d seen): %v", seen, bad)
	}
	vs, _ := wes[1]["steps"].([]any)
	if len(vs) != 3 || vs[0].(map[string]any)["audio_ref"] != audio || vs[1].(map[string]any)["audio_ref"] != gone {
		t.Fatalf("steps of we_voiced: %v", wes[1])
	}
	media, _ := wes[1]["media"].([]any)
	if len(media) != 1 {
		t.Fatalf("media of we_voiced: want the live ready audio only: %v", wes[1]["media"])
	}
	entry, _ := media[0].(map[string]any)
	if url, _ := entry["url"].(string); entry["asset_id"] != audio || entry["kind"] != "audio" || !strings.Contains(url, "/ogg.ogg") ||
		!strings.Contains(url, "expires=") || !strings.Contains(url, "md5=") {
		t.Fatalf("signed audio entry: %v", entry)
	}
	if wes[0]["media"] != nil {
		t.Fatalf("we_formula has no media: %v", wes[0])
	}
	if keys := answerKeysIn(g.raw); len(keys) != 0 {
		t.Fatalf("answer keys %v in %s", keys, g.raw)
	}
	for _, banned := range []string{`"latex"`, `\\frac`, "<svg", "Mở đầu bài học", `"kind":"worked_example"`, `"kind":"activity"`, "correct_option", "explanation", `"hints"`} {
		if strings.Contains(g.raw, banned) {
			t.Fatalf("getLesson contains %s: %s", banned, g.raw)
		}
	}
	if strings.Count(g.raw, s.qc.lo) != 1 { // the lesson objective_ids only, never the objectives of a block
		t.Fatalf("objective_ids of a block leaked: %s", g.raw)
	}

	// AC-04: tenant B 404, staff 403 (unchanged).
	if r := c.do(t, http.MethodGet, path, hsDung, nil, nil); r.status != http.StatusNotFound || strings.Contains(r.raw, "we_voiced") {
		t.Fatalf("tenant B: %d %s", r.status, r.raw)
	}
	if r := c.do(t, http.MethodGet, path, qlcmA, nil, nil); r.status != http.StatusForbidden {
		t.Fatalf("staff: %d", r.status)
	}

	// A question of the shared objective points at we_voiced while version 1 is current (F024 checks the reference then).
	qid, _ := c.question(t, qlcmA, s.qc, map[string]any{"worked_example_ref": map[string]any{"content_item_id": lessonID, "block_id": "we_voiced"}})
	withRef := c.publishQuestion(ctx, t, qid, 1)
	quiz := c.quizOf(ctx, t, s, withRef)

	// AC-05: hsAn pins version 1 (first attempt in the lesson context); version 2 replaces the worked examples.
	must(t, c.start(t, hsAn, s.activityID, nil, map[string]any{"context_type": "lesson", "context_id": lessonID}), http.StatusCreated,
		"start in lesson")
	nv := must(t, c.do(t, http.MethodPost, lessonsPath+"/"+lessonID+"/versions", qlcmA, idem(), map[string]any{"from_version": 1}),
		http.StatusCreated, "v2")
	v2 := map[string]any{"kind": "worked_example", "id": "we_new", "problem": rich("Đề mới"), "objective_ids": []string{s.qc.lo},
		"steps": []any{weStep("", paragraph("Bước mới"))}}
	must(t, c.do(t, http.MethodPatch, lessonsPath+"/"+lessonID+"/versions/2", qlcmA, ifm(nv.header.Get("ETag")),
		map[string]any{"blocks": []any{v2, map[string]any{"kind": "activity", "activity_id": s.activityID}}}), http.StatusOK, "patch v2")
	c.approve(ctx, t, qlcmA, "lesson", lessonID, 2)
	must(t, c.publishV(ctx, t, qlcmA, "lesson", lessonID, 2, nil, nil), http.StatusOK, "publish v2")
	g = must(t, c.do(t, http.MethodGet, path, hsAn, nil, nil), http.StatusOK, "pinned lesson")
	if wes := g.items("worked_examples"); g.body["version"] != float64(1) || len(wes) != 2 || wes[0]["id"] != "we_formula" {
		t.Fatalf("pinned version 1: %s", g.raw)
	}
	g = must(t, c.do(t, http.MethodGet, path, hsBinh, nil, nil), http.StatusOK, "released v2")
	if wes := g.items("worked_examples"); g.body["version"] != float64(2) || len(wes) != 1 || wes[0]["id"] != "we_new" {
		t.Fatalf("released version 2: %s", g.raw)
	}

	// AC-06: a wrong answer to a question pointing at we_voiced names the block, in the response and in the review.
	id := must(t, c.start(t, hsBinh, quiz, nil, nil), http.StatusCreated, "start quiz").str("attempt_id")
	_, wrong := correctOption()
	r := must(t, c.answer(t, hsBinh, id, 1, map[string]any{"option_id": wrong}, nil), http.StatusOK, "wrong answer")
	if r.str("feedback", "worked_example_ref") != lessonID || r.str("feedback", "worked_example_block_id") != "we_voiced" {
		t.Fatalf("feedback: %s", r.raw)
	}
	must(t, c.do(t, http.MethodPost, "/learning/activity-attempts/"+id+":submit", hsBinh, idem(), nil), http.StatusOK, "submit")
	rv := must(t, c.do(t, http.MethodGet, "/learning/activity-attempts/"+id+"/review", hsBinh, nil, nil), http.StatusOK, "review")
	if ri := rv.items("items"); len(ri) != 1 {
		t.Fatalf("review: %s", rv.raw)
	} else if fb, _ := ri[0]["feedback"].(map[string]any); fb == nil || fb["worked_example_block_id"] != "we_voiced" {
		t.Fatalf("review feedback: %v", ri[0])
	}
}
