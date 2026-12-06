//go:build integration

package integration

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

// F063-AC-17, server side (F030-AC-08, AC-15; QUESTION_BANK §2; ACTIVITY_ENGINE §8.1, §8.2): after a wrong answer the
// AnswerFeedback carries worked_example_ref = the lesson of the worked example of the pinned question version, only
// where the feedback timing lets the item feedback show (immediate: in the response; after_submit: in the review, never
// in the response); a correct answer or a question without a worked example has none. A version 2 pointing to another
// worked example published after the start does not change the pinned version (R11, R31). F149-AC-06: the feedback
// also names the block (worked_example_block_id) of the pinned version.
func TestAttemptWorkedExampleRef(t *testing.T) {
	ctx := context.Background()
	c := newCurEnv(ctx, t)
	c.enroll(ctx, t, hsAn, 3)
	qc := c.qbSetup(ctx, t)
	lesson := must(t, c.do(t, http.MethodPost, lessonsPath, qlcmA, idem(), lessonBody(qc, workedExample("we_mul7", 3, qc.lo))),
		http.StatusCreated, "lesson").str("content_id")
	qid, _ := c.question(t, qlcmA, qc, map[string]any{"worked_example_ref": map[string]any{"content_item_id": lesson, "block_id": "we_mul7"}})
	withRef := c.publishQuestion(ctx, t, qid, 1)
	plain := c.published(ctx, t, qlcmA, qc, nil)
	right, wrong := correctOption()

	// FeedbackTiming immediate: the response of a wrong answer has the ref, a correct one has not.
	immediate := c.createActivity(t, qlcmA, activityBody(qc, "quiz", quizConfig(withRef, plain)))
	c.publishActivity(ctx, t, immediate, 1)
	id := must(t, c.start(t, hsAn, immediate, nil, nil), http.StatusCreated, "start immediate").str("attempt_id")
	nv := must(t, c.do(t, http.MethodPost, "/cms/learning/questions/"+qid+"/versions", qlcmA, idem(), map[string]any{"from_version": 1}),
		http.StatusCreated, "question v2")
	other := must(t, c.do(t, http.MethodPost, lessonsPath, qlcmA, idem(), lessonBody(qc, workedExample("we_other", 2, qc.lo))),
		http.StatusCreated, "other lesson").str("content_id")
	must(t, c.do(t, http.MethodPatch, "/cms/learning/questions/"+qid+"/versions/2", qlcmA, ifm(nv.header.Get("ETag")),
		map[string]any{"worked_example_ref": map[string]any{"content_item_id": other, "block_id": "we_other"}}), http.StatusOK, "v2 with another worked example")
	c.publishQuestion(ctx, t, qid, 2)
	r := must(t, c.answer(t, hsAn, id, 1, map[string]any{"option_id": wrong}, nil), http.StatusOK, "wrong answer")
	if r.str("is_correct") != "false" || r.str("feedback", "option_id") != wrong || r.str("feedback", "text") == "" ||
		r.str("feedback", "worked_example_ref") != lesson {
		t.Fatalf("wrong answer: want worked_example_ref %s of the pinned version 1: %s", lesson, r.raw)
	}
	// F149-AC-06: the block of the pinned version 1 comes with it (worked_example_block_id), never the one of version 2.
	if r.str("feedback", "worked_example_block_id") != "we_mul7" || strings.Contains(r.raw, other) || strings.Contains(r.raw, "we_other") {
		t.Fatalf("wrong answer: want worked_example_block_id we_mul7 of the pinned version 1: %s", r.raw)
	}
	r = must(t, c.answer(t, hsAn, id, 1, map[string]any{"option_id": right}, nil), http.StatusOK, "retry right")
	if r.str("is_correct") != "true" || r.str("feedback", "text") == "" || strings.Contains(r.raw, "worked_example_") {
		t.Fatalf("correct answer: no worked example: %s", r.raw)
	}
	r = must(t, c.answer(t, hsAn, id, 2, map[string]any{"option_id": wrong}, nil), http.StatusOK, "wrong answer without worked example")
	if r.str("feedback", "option_id") != wrong || strings.Contains(r.raw, "worked_example_ref") {
		t.Fatalf("question without worked example: %s", r.raw)
	}

	// FeedbackTiming after_submit: nothing in the response; the review after grading has it for the wrong item.
	cfg := quizConfig(withRef, plain)
	cfg["feedback"] = map[string]any{"timing": "after_submit"}
	later := c.createActivity(t, qlcmA, activityBody(qc, "quiz", cfg))
	c.publishActivity(ctx, t, later, 1)
	id = must(t, c.start(t, hsAn, later, nil, nil), http.StatusCreated, "start after_submit").str("attempt_id")
	r = must(t, c.answer(t, hsAn, id, 1, map[string]any{"option_id": wrong}, nil), http.StatusOK, "wrong answer after_submit")
	if r.body["feedback"] != nil || r.body["is_correct"] != nil || strings.Contains(r.raw, "worked_example_ref") || strings.Contains(r.raw, lesson) {
		t.Fatalf("after_submit: no feedback before the submit: %s", r.raw)
	}
	must(t, c.answer(t, hsAn, id, 2, map[string]any{"option_id": right}, nil), http.StatusOK, "right answer after_submit")
	must(t, c.do(t, http.MethodPost, "/learning/activity-attempts/"+id+":submit", hsAn, idem(), nil), http.StatusOK, "submit")
	rv := must(t, c.do(t, http.MethodGet, "/learning/activity-attempts/"+id+"/review", hsAn, nil, nil), http.StatusOK, "review")
	ri := rv.items("items")
	if len(ri) != 2 {
		t.Fatalf("review: %s", rv.raw)
	}
	if fb, _ := ri[0]["feedback"].(map[string]any); fb == nil || fb["option_id"] != wrong || fb["worked_example_ref"] != lesson ||
		fb["worked_example_block_id"] != "we_mul7" {
		t.Fatalf("review of the wrong item: want worked_example_ref %s: %v", lesson, ri[0])
	}
	if fb, _ := ri[1]["feedback"].(map[string]any); fb == nil || fb["worked_example_ref"] != nil {
		t.Fatalf("review of the correct item: no worked example: %v", ri[1])
	}
}
