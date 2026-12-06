//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/presentation/devseed"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/presentation/job"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/testkit"
)

// writeCounter records the writes the seed sends to the CMS API (TEST helper).
type writeCounter struct {
	base   http.RoundTripper
	mu     sync.Mutex
	writes []string
}

func (w *writeCounter) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Method != http.MethodGet {
		w.mu.Lock()
		w.writes = append(w.writes, r.Method+" "+strings.TrimPrefix(r.URL.Path, "/api/v1"))
		w.mu.Unlock()
	}
	return w.base.RoundTrip(r)
}

func (w *writeCounter) take() []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	out := w.writes
	w.writes = nil
	return out
}

// LOCAL_DEVELOPMENT §5, seed/README.md (re-run semantics) — the stack of 2026-12-06: the player content was seeded while
// question devseed-pl-f1 had no worked_example_ref and the lesson worked-mul7 no summary, and the quiz pins version 1 of
// the question. Running the seed again with the file of today converges through the content workflow: exactly one new
// published version of the question (from version 1, marked with the hash of the seed body), one of the quiz that pins
// it and one of the lesson (the release pointer moves, version 1 stays published — R11, ADR-0043); nothing else is
// written. The student getLesson of the worked example then has the summary that states the steps (F063-AC-17). An attempt started before keeps version 1 (no worked example
// after a wrong answer, CONTENT_MODEL §5.2), an attempt started after gets the lesson of the worked example (F063-AC-17).
// A third run writes nothing.
func TestDevSeedConverges(t *testing.T) {
	ctx := context.Background()
	c := newCurEnv(ctx, t, withMedia)
	if _, err := job.Seed(ctx, c.cmd, seedDir(t)); err != nil {
		t.Fatal(err)
	}
	var f devseed.LessonFile
	if err := devseed.LoadJSON(filepath.Join(testkit.RepoRoot(t), "src", "backend", "modules", "learning", "seed", "content", "player_g3.dev.json"), &f); err != nil {
		t.Fatal(err)
	}
	const changed = "devseed-pl-f1"
	var old devseed.LessonFile
	raw, _ := json.Marshal(f)
	if err := json.Unmarshal(raw, &old); err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(old.Questions, func(q devseed.LessonQuestion) bool { return q.Key == changed })
	if i < 0 || old.Questions[i].Body["worked_example_ref"] == nil {
		t.Fatalf("%s has no worked_example_ref in the seed file", changed)
	}
	delete(old.Questions[i].Body, "worked_example_ref")
	if len(old.Lessons) != 1 || old.Lessons[0].Summary == "" {
		t.Fatalf("lesson worked-mul7 has no summary in the seed file: %+v", old.Lessons)
	}
	old.Lessons[0].Summary = ""

	wc := &writeCounter{base: c.srv.Client().Transport}
	cl := devseed.Client{BaseURL: c.srv.URL + "/api/v1", HTTP: &http.Client{Transport: wc}, Author: c.tokens[cmNoidung], Reviewer: c.tokens[cmDuyet],
		ActivityReviewer: c.tokens[saAdmin]}
	as := &testAssigner{c: c, t: t, tenant: c.tenantA, seen: map[string]bool{}}
	first, err := devseed.RunLessons(ctx, cl, nil, as, old)
	if err != nil {
		t.Fatal(err)
	}
	if want := len(f.Lessons) + len(f.Questions) + len(f.Activities); first.Published != want {
		t.Fatalf("first run published %d, want %d", first.Published, want)
	}
	quiz, lesson := first.Activities["formula-quiz"].String(), first.Lessons["worked-mul7"].String()
	question := first.Questions[changed].String()
	c.enroll(ctx, t, hsAn, 3)
	before := must(t, c.start(t, hsAn, quiz, nil, nil), http.StatusCreated, "start before the change")
	wc.take()

	second, err := devseed.RunLessons(ctx, cl, nil, as, f)
	if err != nil {
		t.Fatal(err)
	}
	writes := wc.take()
	if second.Published != 3 || len(writes) != 15 || !slices.Contains(writes, "POST /cms/learning/questions/"+question+"/versions") ||
		!slices.Contains(writes, "POST /cms/learning/activities/"+quiz+"/versions") || !slices.Contains(writes, "POST /cms/learning/lessons/"+lesson+"/versions") {
		t.Fatalf("second run: published %d (want 3: the question, the quiz and the lesson), writes %v", second.Published, writes)
	}
	if second.Lessons["worked-mul7"].String() != lesson {
		t.Fatalf("lesson worked-mul7: %s ≠ %s", second.Lessons["worked-mul7"], lesson)
	}
	for k, id := range first.Activities {
		if second.Activities[k] != id {
			t.Fatalf("activity %s: %s ≠ %s", k, second.Activities[k], id)
		}
	}
	for k, vs := range first.Versions {
		if moved := second.Versions[k][0] != vs[0]; moved != (k == changed) {
			t.Fatalf("question %s: version %s → %s", k, vs[0], second.Versions[k][0])
		}
	}
	for _, it := range []struct{ typ, id string }{{"question", question}, {"activity", quiz}, {"lesson", lesson}} {
		h := must(t, c.do(t, http.MethodGet, "/cms/learning/content/"+it.typ+"/"+it.id+"/versions", cmNoidung, nil, nil), http.StatusOK, it.typ+" versions")
		vs := h.items("data")
		if h.str("current_version") != "2" || len(vs) != 2 {
			t.Fatalf("%s history: %s", it.typ, h.raw)
		}
		for _, v := range vs {
			note, _ := v["change_note"].(string)
			if v["status"] != "published" || (v["version"] == 2.0) != strings.HasPrefix(note, "dev seed sha256:") {
				t.Fatalf("%s history (v1 kept published, v2 marked): %s", it.typ, h.raw)
			}
		}
	}

	// The attempt started before keeps version 1: a wrong answer has no worked example.
	id := before.str("attempt_id")
	if r := must(t, c.answer(t, hsAn, id, 1, map[string]any{"option_id": "o_f1a"}, nil), http.StatusOK, "wrong answer, pinned v1"); r.str("is_correct") != "false" ||
		strings.Contains(r.raw, "worked_example_ref") {
		t.Fatalf("attempt pinned before the change: %s", r.raw)
	}
	must(t, c.do(t, http.MethodPost, "/learning/activity-attempts/"+id+":submit", hsAn, idem(), nil), http.StatusOK, "submit the pinned attempt")
	after := must(t, c.start(t, hsAn, quiz, nil, nil), http.StatusCreated, "start after the change").str("attempt_id")
	if r := must(t, c.answer(t, hsAn, after, 1, map[string]any{"option_id": "o_f1a"}, nil), http.StatusOK, "wrong answer, v2"); r.str("feedback", "worked_example_ref") != lesson {
		t.Fatalf("attempt started after the change: want worked_example_ref %s: %s", lesson, r.raw)
	}
	if l := must(t, c.do(t, http.MethodGet, "/learning/lessons/"+lesson, hsAn, nil, nil), http.StatusOK, "student lesson v2"); l.str("version") != "2" ||
		l.str("summary", "vi") != f.Lessons[0].Summary {
		t.Fatalf("student lesson after the change: want version 2 with the summary: %s", l.raw)
	}

	third, err := devseed.RunLessons(ctx, cl, nil, as, f)
	if err != nil {
		t.Fatal(err)
	}
	if w := wc.take(); third.Published != 0 || len(w) != 0 || third.Versions[changed][0] != second.Versions[changed][0] {
		t.Fatalf("third run: published %d, writes %v", third.Published, w)
	}
}
