//go:build integration

package integration

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"
)

// F063-AC-18, F027-AC-16/18 (ADR-0055 §5): the formulas of a question carry svg_url — the CDN URL of their SVG in the
// public bucket — wherever the question reaches a client: the preview item and the explanation of a preview try, and the
// explanation of the student review. The LaTeX never leaves the server in those answers.
func TestMathExplanationSVGURL(t *testing.T) {
	ctx := context.Background()
	c := newCurEnv(ctx, t, withMedia)
	qc := c.qbSetup(ctx, t)
	c.enroll(ctx, t, hsAn, 3)
	frac := `\frac{3}{4}`
	fx := qbFixture(t, "single_choice")
	fx["explanation"] = map[string]any{"blocks": []any{map[string]any{"type": "paragraph", "text": "Ta có"}, map[string]any{"type": "math", "latex": frac}}}
	q := must(t, c.createQ(t, qlcmA, mathQuestion(qc, fx, frac, map[string]any{"latex": frac, "svg": mathSVG, "speech_text": "ba phần tư"})),
		http.StatusCreated, "formula question")
	id := q.str("content_id")
	check := func(name, raw string, min int) {
		t.Helper()
		bad, seen := formulasWithoutSVGURL(raw)
		if len(bad) > 0 || seen < min {
			t.Fatalf("%s: %d formulas, without svg_url %v: %s", name, seen, bad, raw)
		}
		if strings.Contains(raw, "latex") || strings.Contains(raw, "frac") {
			t.Fatalf("%s: LaTeX reached the client: %s", name, raw)
		}
	}
	p := must(t, c.do(t, http.MethodPost, "/cms/learning/preview/sessions", qlcmA, idem(), map[string]any{"content_type": "question",
		"content_id": id, "version": 1}), http.StatusCreated, "preview")
	check("preview item", p.raw, 1)
	try := must(t, c.do(t, http.MethodPost, "/cms/learning/preview/sessions/"+p.str("preview_session_id")+"/responses", qlcmA, nil,
		map[string]any{"position": 1, "response": map[string]any{"option_id": "o_3b2e"}}), http.StatusOK, "preview try")
	if !strings.Contains(try.raw, `"explanation"`) {
		t.Fatalf("preview try without explanation: %s", try.raw)
	}
	check("preview explanation", try.raw, 1)
	qv := c.publishQuestion(ctx, t, id, 1)
	act := c.createActivity(t, qlcmA, activityBody(qc, "quiz", quizConfig(qv)))
	c.publishActivity(ctx, t, act, 1)
	r := must(t, c.start(t, hsAn, act, nil, nil), http.StatusCreated, "start")
	check("attempt items", r.raw, 1)
	aid := r.str("attempt_id")
	right, _ := correctOption()
	ans := must(t, c.answer(t, hsAn, aid, 1, map[string]any{"option_id": right}, nil), http.StatusOK, "answer")
	// Immediate feedback: the plain explanation keeps its text, its formula is a placeholder at its place (ADR-0111) with
	// its MathAssetRef in explanation_math_assets.
	if !strings.HasPrefix(ans.str("explanation"), "Ta có [[math-block:") || strings.Contains(ans.raw, "latex") || strings.Contains(ans.raw, "frac") {
		t.Fatalf("answer explanation: %s", ans.raw)
	}
	assets := ans.items("explanation_math_assets")
	if len(assets) != 1 {
		t.Fatalf("explanation_math_assets: %s", ans.raw)
	}
	sha, _ := assets[0]["sha256"].(string)
	if want, _ := testSigner.URL("ew-media-public", "math/"+sha+".svg", time.Time{}); len(sha) != 64 || assets[0]["math_id"] != sha ||
		assets[0]["svg_url"] != want || assets[0]["speech_text"] != "ba phần tư" || ans.str("explanation") != "Ta có [[math-block:"+sha+"]]" {
		t.Fatalf("explanation formula: %v", assets[0])
	}
	must(t, c.do(t, http.MethodPost, "/learning/activity-attempts/"+aid+":submit", hsAn, idem(), nil), http.StatusOK, "submit")
	rv := must(t, c.do(t, http.MethodGet, "/learning/activity-attempts/"+aid+"/review", hsAn, nil, nil), http.StatusOK, "review")
	if !strings.Contains(rv.raw, `"explanation":{`) {
		t.Fatalf("review without explanation: %s", rv.raw)
	}
	check("review", rv.raw, 2) // the stem and the explanation
}

// F063-AC-18 (ADR-0055 §5): the `\( … \)` formula of an option feedback is a placeholder at its place in
// AnswerFeedback.text (ADR-0111) and comes as AnswerFeedback.math_assets — svg_url on the public CDN bucket, speech_text —
// in the immediate feedback of the answer and in the review; the LaTeX never reaches the student.
func TestMathOptionFeedbackAssets(t *testing.T) {
	ctx := context.Background()
	c := newCurEnv(ctx, t, withMedia)
	qc := c.qbSetup(ctx, t)
	c.enroll(ctx, t, hsAn, 3)
	frac := `\frac{3}{4}`
	right, _ := correctOption()
	fx := qbFixture(t, "single_choice")
	options, _ := fx["render_payload"].(map[string]any)["options"].([]any)
	for _, o := range options {
		if opt := o.(map[string]any); opt["id"] == right {
			opt["feedback"] = `Đúng rồi: \(` + frac + `\) là ba phần tư.`
		}
	}
	q := must(t, c.createQ(t, qlcmA, mathQuestion(qc, fx, frac, map[string]any{"latex": frac, "svg": mathSVG, "speech_text": "ba phần tư"})),
		http.StatusCreated, "formula question")
	qv := c.publishQuestion(ctx, t, q.str("content_id"), 1)
	act := c.createActivity(t, qlcmA, activityBody(qc, "quiz", quizConfig(qv)))
	c.publishActivity(ctx, t, act, 1)
	aid := must(t, c.start(t, hsAn, act, nil, nil), http.StatusCreated, "start").str("attempt_id")
	checkFeedback := func(name string, fb map[string]any, raw string) {
		t.Helper()
		if fb == nil || !strings.HasPrefix(fb["text"].(string), "Đúng rồi: [[math:") || !strings.HasSuffix(fb["text"].(string), "]] là ba phần tư.") || strings.Contains(raw, "latex") || strings.Contains(raw, "frac") {
			t.Fatalf("%s feedback: %s", name, raw)
		}
		assets, _ := fb["math_assets"].([]any)
		if len(assets) != 1 {
			t.Fatalf("%s math_assets: %s", name, raw)
		}
		m, _ := assets[0].(map[string]any)
		sha, _ := m["sha256"].(string)
		if want, _ := testSigner.URL("ew-media-public", "math/"+sha+".svg", time.Time{}); len(sha) != 64 || m["math_id"] != sha ||
			m["svg_url"] != want || m["speech_text"] != "ba phần tư" || fb["text"] != "Đúng rồi: [[math:"+sha+"]] là ba phần tư." {
			t.Fatalf("%s formula: %v", name, m)
		}
	}
	ans := must(t, c.answer(t, hsAn, aid, 1, map[string]any{"option_id": right}, nil), http.StatusOK, "answer")
	fb, _ := ans.body["feedback"].(map[string]any)
	checkFeedback("answer", fb, ans.raw)
	must(t, c.do(t, http.MethodPost, "/learning/activity-attempts/"+aid+":submit", hsAn, idem(), nil), http.StatusOK, "submit")
	rv := must(t, c.do(t, http.MethodGet, "/learning/activity-attempts/"+aid+"/review", hsAn, nil, nil), http.StatusOK, "review")
	items := rv.items("items")
	if len(items) != 1 {
		t.Fatalf("review items: %s", rv.raw)
	}
	fb, _ = items[0]["feedback"].(map[string]any)
	checkFeedback("review", fb, rv.raw)
}
