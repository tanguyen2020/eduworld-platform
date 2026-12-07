//go:build integration

package integration

import (
	"context"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/presentation/devseed"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/testkit"
)

// checkPlayerSeed (F063 quickstart scenarios 2–5, 9, 10; LOCAL_DEVELOPMENT §5): the player content of `make seed-content`
// (seed/content/player_g3.dev.json) goes through the same public CMS workflow — the formulas are accepted, sanitized
// and stored (math/<sha256>.svg) —; a second run publishes nothing; tenant B sees none of it. hs.an.3a then plays it as
// the game client does: the quiz items carry formula blocks with math_ref and no LaTeX nor answer data, the 2 hint
// levels open in order then HINTS_EXHAUSTED, a wrong option returns its feedback, and the interactive exercise has
// the 6 other auto-graded types and a balance_scale interactive question.
func checkPlayerSeed(ctx context.Context, t *testing.T, c *curEnv, cl devseed.Client, as *testAssigner) {
	t.Helper()
	var f devseed.LessonFile
	if err := devseed.LoadJSON(filepath.Join(testkit.RepoRoot(t), "src", "backend", "modules", "learning", "seed", "content", "player_g3.dev.json"), &f); err != nil {
		t.Fatal(err)
	}
	first, err := devseed.RunLessons(ctx, cl, nil, as, f)
	if err != nil {
		t.Fatal(err)
	}
	if want := len(f.Lessons) + len(f.Questions) + len(f.Activities); first.Published != want || len(first.Activities) != len(f.Activities) {
		t.Fatalf("player seed: published %d (want %d), activities %v", first.Published, want, first.Activities)
	}
	second, err := devseed.RunLessons(ctx, cl, nil, as, f)
	if err != nil {
		t.Fatal(err)
	}
	for k, id := range first.Activities {
		if second.Activities[k] != id {
			t.Fatalf("player seed second run: activity %s %s ≠ %s", k, second.Activities[k], id)
		}
	}
	for k, id := range first.Lessons {
		if second.Lessons[k] != id {
			t.Fatalf("player seed second run: lesson %s %s ≠ %s", k, second.Lessons[k], id)
		}
	}
	if second.Published != 0 {
		t.Fatalf("player seed second run published %d", second.Published)
	}
	quizTitle := f.Activities[0].Title
	if r := must(t, c.do(t, http.MethodGet, "/cms/learning/activities?limit=100", qlcmB, nil, nil), http.StatusOK, "tenant B"); strings.Contains(r.raw, quizTitle) {
		t.Fatalf("tenant B sees %q", quizTitle)
	}

	c.enroll(ctx, t, hsAn, 3)
	quiz := must(t, c.start(t, hsAn, first.Activities["formula-quiz"].String(), nil, nil), http.StatusCreated, "start formula quiz")
	items := quiz.items("items")
	if len(items) != 5 || quiz.str("feedback_timing") != "immediate" || len(answerKeysIn(quiz.raw)) > 0 ||
		strings.Contains(quiz.raw, `"latex"`) || strings.Contains(quiz.raw, "Em nhớ 7 × 7") || strings.Count(quiz.raw, `"math_ref":"math/`) < 9 {
		t.Fatalf("formula quiz render (5 items, math_ref without LaTeX, no hint nor answer data): %s", quiz.raw)
	}
	if bad, seen := formulasWithoutSVGURL(quiz.raw); seen < 9 || len(bad) > 0 {
		t.Fatalf("formula quiz items: %d math blocks, without their CDN svg_url: %v", seen, bad)
	}
	id := quiz.str("attempt_id")
	// F063-AC-15, AC-16: 2 levels in order, then HINTS_EXHAUSTED.
	for level := 1; level <= 2; level++ {
		h := must(t, c.do(t, http.MethodPost, hintPath(id, 1), hsAn, idem(), nil), http.StatusOK, "hint")
		if h.str("level") != itoaTest(level) || h.str("total_levels") != "2" || h.str("hint", "text") == "" {
			t.Fatalf("hint %d: %s", level, h.raw)
		}
	}
	if h := c.do(t, http.MethodPost, hintPath(id, 1), hsAn, idem(), nil); h.status != http.StatusConflict || h.str("code") != "HINTS_EXHAUSTED" {
		t.Fatalf("third hint: %d %s", h.status, h.raw)
	}
	// F063-AC-14, AC-17: the wrong option 54 of 7 × 8 returns its own feedback and the lesson of the worked example of the
	// question, which the student reads with getLesson (the "Xem ví dụ mẫu" overlay).
	lesson := first.Lessons["worked-mul7"].String()
	if r := must(t, c.answer(t, hsAn, id, 1, map[string]any{"option_id": "o_f1a"}, nil), http.StatusOK, "wrong answer"); r.str("is_correct") != "false" ||
		r.str("feedback", "option_id") != "o_f1a" || !strings.HasPrefix(r.str("feedback", "text"), "Chưa đúng: 54 là 6 × 9") ||
		r.str("feedback", "worked_example_ref") != lesson || r.str("feedback", "worked_example_block_id") != "we_mul7_add" {
		t.Fatalf("option feedback with the worked example %s: %s", lesson, r.raw)
	}
	if l := must(t, c.do(t, http.MethodGet, "/learning/lessons/"+lesson, hsAn, nil, nil), http.StatusOK, "student lesson"); (l.str("title", "vi") != f.Lessons[0].Title && l.str("title") != f.Lessons[0].Title) ||
		l.str("summary", "vi") != f.Lessons[0].Summary {
		t.Fatalf("student lesson: %s", l.raw)
	} else if wes := l.items("worked_examples"); len(wes) != 1 || wes[0]["id"] != "we_mul7_add" || len(wes[0]["steps"].([]any)) != 3 ||
		wes[0]["self_explain_prompt"] == nil || strings.Count(l.raw, `"math_ref":"math/`) != 1 || strings.Contains(l.raw, `"latex"`) ||
		strings.Count(l.raw, "objective_ids") != 1 || len(answerKeysIn(l.raw)) > 0 {
		// F149-AC-01, AC-02, AC-04, AC-14: the 3 steps of the seeded worked example, the formula of step 1 as math_ref.
		t.Fatalf("student lesson worked examples: %s", l.raw)
	} else if bad, seen := formulasWithoutSVGURL(l.raw); seen != 1 || len(bad) > 0 {
		t.Fatalf("worked example formula without its CDN svg_url: %v", bad)
	}
	ex := must(t, c.start(t, hsAn, first.Activities["all-types"].String(), nil, nil), http.StatusCreated, "start all types")
	types := map[string]bool{}
	for _, it := range ex.items("items") {
		types[it["type"].(string)] = true
	}
	for _, typ := range []string{"fill_in_blank", "short_answer", "numeric", "matching", "ordering", "drag_drop", "interactive"} {
		if !types[typ] {
			t.Fatalf("interactive exercise misses %s: %s", typ, ex.raw)
		}
	}
	if ex.str("render", "activity_type") != "interactive_exercise" || len(answerKeysIn(ex.raw)) > 0 {
		t.Fatalf("interactive exercise render: %s", ex.raw)
	}
	// ADR-0111 (LOCAL_DEVELOPMENT §5.2 step inline_math): the formulas the quiz inline-math writes inside its texts reach
	// hs.an.3a as placeholders whose MathAssetRef comes in the same response, never as LaTeX — the item (stem, tiles),
	// a hint, and a wrong answer (option feedback + explanation with its formula on its own line).
	in := must(t, c.start(t, hsAn, first.Activities["inline-math"].String(), nil, nil), http.StatusCreated, "start inline-math quiz")
	inID := in.str("attempt_id")
	hint := must(t, c.do(t, http.MethodPost, hintPath(inID, 1), hsAn, idem(), nil), http.StatusOK, "inline-math hint")
	wrong := must(t, c.answer(t, hsAn, inID, 1, map[string]any{"option_id": "o_i1b"}, nil), http.StatusOK, "inline-math wrong answer")
	for _, s := range []struct {
		name string
		r    resp
		min  int
	}{{"start", in, 3}, {"hint", hint, 1}, {"wrong answer", wrong, 3}} {
		if bad := latexLeaks(s.r.raw); len(bad) > 0 {
			t.Fatalf("inline-math %s: LaTeX reached the student %v: %s", s.name, bad, s.r.raw)
		}
		if n := placeholdersResolve(t, "inline-math "+s.name, s.r.raw); n < s.min {
			t.Fatalf("inline-math %s: %d placeholders, want ≥ %d: %s", s.name, n, s.min, s.r.raw)
		}
	}
	if !strings.HasPrefix(wrong.str("feedback", "text"), "Chưa đúng: 6 quả là [[math:") || !strings.Contains(wrong.str("explanation"), "[[math-block:") {
		t.Fatalf("inline-math wrong answer (feedback and explanation with placeholders at their place): %s", wrong.raw)
	}
}
