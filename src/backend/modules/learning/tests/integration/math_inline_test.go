//go:build integration

package integration

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"
)

// mathSVG2 is a second formula SVG (another sha256 than mathSVG).
const mathSVG2 = `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" viewBox="0 -1000 928 1458">` +
	`<defs><path id="MJX-2-TEX-I-78" d="M52 289Q59 331 106 386T222 442"></path></defs>` +
	`<g stroke="currentColor" fill="currentColor"><use data-c="78" xlink:href="#MJX-2-TEX-I-78"></use></g></svg>`

// inlineMathQuestion is a single_choice question whose stem, options, option feedback, hints and explanation write
// their formulas inside the text (`\( … \)` / `\[ … \]`, as the docx/CSV import and the portal editor store them).
func inlineMathQuestion(t *testing.T, qc qbCurriculum) map[string]any {
	t.Helper()
	right, wrong := correctOption()
	fx := qbFixture(t, "single_choice")
	para := func(text string) map[string]any {
		return map[string]any{"blocks": []any{map[string]any{"type": "paragraph", "text": text}}}
	}
	fx["stem"] = map[string]any{"blocks": []any{
		map[string]any{"type": "paragraph", "text": `Tính \(\frac{3}{4}\) của 8 quả táo, rồi so với \[x^2\] nhé.`},
		map[string]any{"type": "list", "items": []any{`Gợi nhớ: \(x^2\) là x nhân x`}},
	}}
	options, _ := fx["render_payload"].(map[string]any)["options"].([]any)
	for _, o := range options {
		opt := o.(map[string]any)
		switch opt["id"] {
		case right:
			opt["content"] = para(`Bằng \(x^2\) quả`)
			opt["feedback"] = `Đúng: \(\frac{3}{4}\) của 8 là 6, nhé.`
		case wrong:
			opt["feedback"] = map[string]any{"vi": `Chưa đúng: \[x^2\] khác \( \frac{3}{4} \).`}
		}
	}
	fx["hints"] = []any{para(`Gợi ý: lấy \(\frac{3}{4}\) của 8 trước.`), map[string]any{"blocks": []any{
		map[string]any{"type": "paragraph", "text": map[string]any{"vi": `Gợi ý 2: \(x^2\) là x nhân x.`}}}}}
	fx["explanation"] = map[string]any{"blocks": []any{
		map[string]any{"type": "paragraph", "text": `Vì \(x^2\) ở đây bằng 6.`},
		map[string]any{"type": "math", "latex": `\frac{3}{4}`},
	}}
	return qc.body(fx, map[string]any{"math_assets": []any{
		map[string]any{"latex": `\frac{3}{4}`, "svg": mathSVG, "speech_text": "ba phần tư"},
		map[string]any{"latex": `x^2`, "svg": mathSVG2, "speech_text": "x bình phương"},
	}})
}

// latexLeaks lists the LaTeX traces found in a response (raw JSON: a backslash is written \\).
func latexLeaks(raw string) []string {
	var out []string
	for _, s := range []string{`\\(`, `\\)`, `\\[`, `\\]`, `\\frac`, `frac{`, `x^2`, `"latex"`} {
		if strings.Contains(raw, s) {
			out = append(out, s)
		}
	}
	return out
}

var placeholderRE = regexp.MustCompile(`\[\[math(-block)?:([0-9a-f]{64})\]\]`)

// placeholdersResolve checks that every formula placeholder of raw names a MathAssetRef of the same response with the
// CDN URL of its SVG (math_id = sha256, svg_url on the public bucket); it returns the number of placeholders.
func placeholdersResolve(t *testing.T, name, raw string) int {
	t.Helper()
	ms := placeholderRE.FindAllStringSubmatch(raw, -1)
	for _, m := range ms {
		want, _ := testSigner.URL("ew-media-public", "math/"+m[2]+".svg", time.Time{})
		if !strings.Contains(raw, `"math_id":"`+m[2]+`"`) || !strings.Contains(raw, `"svg_url":"`+want+`"`) {
			t.Fatalf("%s: placeholder %s has no MathAssetRef: %s", name, m[0], raw)
		}
	}
	return len(ms)
}

// F063-AC-18, ADR-0055 §5, ADR-0111 (CONTENT_MODEL §9.1): formulas written inside the texts of a question never reach a
// student nor a preview as LaTeX — preview item and try (explanation, option feedback, hints), attempt start/get, hint,
// immediate answer (feedback + explanation), review, exam start and result. Each formula is a placeholder at its place
// whose MathAssetRef (svg_url + speech_text) comes in the same response.
func TestMathInlineNoLatex(t *testing.T) {
	ctx := context.Background()
	c := newCurEnv(ctx, t, withMedia)
	qc := c.qbSetup(ctx, t)
	c.enroll(ctx, t, hsAn, 3)
	right, _ := correctOption()
	check := func(name string, r resp, min int) {
		t.Helper()
		if bad := latexLeaks(r.raw); len(bad) > 0 {
			t.Fatalf("%s: LaTeX reached the client %v: %s", name, bad, r.raw)
		}
		if n := placeholdersResolve(t, name, r.raw); n < min {
			t.Fatalf("%s: %d placeholders, want ≥ %d: %s", name, n, min, r.raw)
		}
	}
	q := must(t, c.createQ(t, qlcmA, inlineMathQuestion(t, qc)), http.StatusCreated, "inline formula question")
	id := q.str("content_id")

	// Preview (CMS): same no-LaTeX rule; the option feedback is {text, math_assets}.
	p := must(t, c.do(t, http.MethodPost, "/cms/learning/preview/sessions", qlcmA, idem(), map[string]any{"content_type": "question",
		"content_id": id, "version": 1}), http.StatusCreated, "preview")
	check("preview item", p, 4)
	try := must(t, c.do(t, http.MethodPost, "/cms/learning/preview/sessions/"+p.str("preview_session_id")+"/responses", qlcmA, nil,
		map[string]any{"position": 1, "response": map[string]any{"option_id": right}}), http.StatusOK, "preview try")
	check("preview try", try, 3)
	fbs := try.items("feedback")
	if len(fbs) != 1 {
		t.Fatalf("preview feedback: %s", try.raw)
	}
	if pf, _ := fbs[0]["feedback"].(map[string]any); pf == nil || !strings.HasPrefix(pf["text"].(string), "Đúng: [[math:") {
		t.Fatalf("preview option feedback: %s", try.raw)
	}
	// A hint whose paragraph is a bilingual text is localized; its formula keeps its place and table.
	if hs := try.items("hint_levels"); len(hs) != 2 || !strings.Contains(fmt.Sprint(hs[1]["hint"]), "Gợi ý 2: [[math:") {
		t.Fatalf("preview text hint: %s", try.raw)
	}

	qv := c.publishQuestion(ctx, t, id, 1)
	act := c.createActivity(t, qlcmA, activityBody(qc, "quiz", quizConfig(qv)))
	c.publishActivity(ctx, t, act, 1)
	st := must(t, c.start(t, hsAn, act, nil, nil), http.StatusCreated, "start")
	check("start", st, 4)
	items := st.items("items")
	stem, _ := items[0]["render_payload"].(map[string]any)["stem"].(map[string]any)
	blocks, _ := stem["blocks"].([]any)
	if text, _ := blocks[0].(map[string]any)["text"].(string); !strings.HasPrefix(text, "Tính [[math:") || !strings.Contains(text, "của 8 quả táo, rồi so với [[math-block:") {
		t.Fatalf("stem text keeps the formula places: %q", text)
	}
	if table, _ := stem["math_assets"].([]any); len(table) != 2 {
		t.Fatalf("stem formula table: %v", stem)
	}
	aid := st.str("attempt_id")
	check("get", must(t, c.do(t, http.MethodGet, "/learning/activity-attempts/"+aid, hsAn, nil, nil), http.StatusOK, "get"), 4)

	// HintResult.math_assets is filled (it was never).
	h := must(t, c.do(t, http.MethodPost, hintPath(aid, 1), hsAn, idem(), nil), http.StatusOK, "hint")
	check("hint", h, 1)
	if !strings.HasPrefix(h.str("hint", "text"), "Gợi ý: lấy [[math:") || !strings.Contains(h.raw, `"speech_text":"ba phần tư"`) {
		t.Fatalf("hint: %s", h.raw)
	}

	ans := must(t, c.answer(t, hsAn, aid, 1, map[string]any{"option_id": right}, nil), http.StatusOK, "answer")
	check("answer", ans, 3)
	if fb, _ := ans.body["feedback"].(map[string]any); fb == nil || !strings.HasPrefix(fb["text"].(string), "Đúng: [[math:") ||
		!strings.HasSuffix(fb["text"].(string), "]] của 8 là 6, nhé.") {
		t.Fatalf("answer feedback keeps the formula place: %s", ans.raw)
	}
	if exp := ans.str("explanation"); !strings.HasPrefix(exp, "Vì [[math:") || !strings.Contains(exp, "bằng 6. [[math-block:") ||
		len(ans.items("explanation_math_assets")) != 2 {
		t.Fatalf("answer explanation: %s", ans.raw)
	}
	must(t, c.do(t, http.MethodPost, "/learning/activity-attempts/"+aid+":submit", hsAn, idem(), nil), http.StatusOK, "submit")
	check("review", must(t, c.do(t, http.MethodGet, "/learning/activity-attempts/"+aid+"/review", hsAn, nil, nil), http.StatusOK, "review"), 5)
}

// F063-AC-18, ADR-0111: an exam item with formulas in its texts reaches the student without LaTeX — start and the
// released result and analysis.
func TestMathInlineExamNoLatex(t *testing.T) {
	ctx := context.Background()
	c := newCurEnv(ctx, t, withMedia)
	k := examKit{asgKit: c.asgSetup(ctx, t)}
	q := must(t, c.createQ(t, qlcmA, inlineMathQuestion(t, k.s.qc)), http.StatusCreated, "inline formula question")
	c.publishQuestion(ctx, t, q.str("content_id"), 1)
	// Every question of the LO (the 3 of the kit and this one) is drawn.
	k = c.examSetupOn(ctx, t, k, 4, []any{k.loRule(4, 1)}, nil)
	session := c.createSession(t, k, map[string]any{"type": "chapter"})
	a := must(t, c.startExam(t, hsAn, session, devA, nil), http.StatusCreated, "start exam")
	if bad := latexLeaks(a.raw); len(bad) > 0 || placeholdersResolve(t, "exam start", a.raw) < 4 {
		t.Fatalf("exam start %v: %s", bad, a.raw)
	}
	id := a.str("attempt_id")
	must(t, c.answerExam(t, hsAn, a, devA, true, idem()), http.StatusOK, "submit exam")
	c.gradeExams(ctx, t, id, 1)
	c.clk.Advance(2 * time.Hour)
	c.runExamWindows(ctx, t)
	must(t, c.do(t, http.MethodPost, examSessionsPath+"/"+session+":release-results", qlcmA, idem(), nil), http.StatusOK, "release")
	for _, path := range []string{"/result", "/analysis"} {
		r := must(t, c.do(t, http.MethodGet, "/exams/attempts/"+id+path, hsAn, nil, nil), http.StatusOK, path)
		if bad := latexLeaks(r.raw); len(bad) > 0 {
			t.Fatalf("exam %s %v: %s", path, bad, r.raw)
		}
		placeholdersResolve(t, "exam "+path, r.raw)
	}
}
