//go:build integration

package integration

import (
	"context"
	"net/http"
	"strconv"
	"testing"
	"time"
)

// The exam twin of the live heartbeat/submit race (trace c9708d672d87c4bc874fe2eaed4ad201): an answer save and :submit of
// one student race on the row version of the exam attempt. A third transaction holds the attempt row so both requests
// are in flight and queue on it in a fixed order:
//
//   - save first: the save commits a new row version, the submit's conditional UPDATE matches no row while the attempt
//     is still in_progress — the submit must reload and submit (was 409 EXAM_ALREADY_SUBMITTED, the answer then counted
//     for nothing);
//   - submit first: the save reloads the submitted attempt and answers 409 EXAM_ALREADY_SUBMITTED (was 412
//     VERSION_MISMATCH).
//
// Every time the attempt is submitted once: one audit exam_attempt.submitted and one exam.submitted (R10).
func TestExamWriteRaceSaveSubmit(t *testing.T) {
	ctx := context.Background()
	c := newCurEnv(ctx, t)
	k := c.examSetup(ctx, t, 5, map[string]any{"strategy": "independent_draw", "count": 3})
	right, _ := correctOption()

	race := func(t *testing.T, saveFirst bool) (save, sub resp, id string) {
		t.Helper()
		session := c.createSession(t, k, nil)
		id = must(t, c.startExam(t, hsAn, session, devA, nil), http.StatusCreated, "start").str("attempt_id")
		c.clk.Advance(30 * time.Second)
		must(t, c.saveExam(t, hsAn, id, 1, devA, map[string]any{"response": map[string]any{"option_id": right}}), http.StatusNoContent, "save 1")
		c.clk.Advance(10 * time.Second)
		hold, err := c.platform.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = hold.Rollback() }()
		// tenancyguard:ok TEST lock under learning_platform on the attempt of this test only
		if _, err := hold.ExecContext(ctx, `SELECT 1 FROM assessment.attempts WHERE attempt_id = $1 FOR UPDATE`, id); err != nil {
			t.Fatal(err)
		}
		dev := hdr{"X-Exam-Device-Token": devA}
		saveReq := func() <-chan resp {
			return c.sendAsync(http.MethodPut, "/exams/attempts/"+id+"/answers/"+strconv.Itoa(2), hsAn, dev,
				map[string]any{"response": map[string]any{"option_id": right}})
		}
		submitReq := func() <-chan resp {
			return c.sendAsync(http.MethodPost, "/exams/attempts/"+id+":submit", hsAn, merge(idem(), dev), nil)
		}
		var savec, subc <-chan resp
		if saveFirst {
			savec = saveReq()
			c.waitLockWaiters(ctx, t, 1)
			subc = submitReq()
		} else {
			subc = submitReq()
			c.waitLockWaiters(ctx, t, 1)
			savec = saveReq()
		}
		c.waitLockWaiters(ctx, t, 2)
		if err := hold.Commit(); err != nil {
			t.Fatal(err)
		}
		return <-savec, <-subc, id
	}
	once := func(t *testing.T, id string) {
		t.Helper()
		if n := count(ctx, t, c.platform, `SELECT count(*) FROM assessment.attempts WHERE attempt_id = $1 AND status = 'submitted'`, id); n != 1 {
			t.Fatalf("attempt not submitted: %d", n)
		}
		if n := count(ctx, t, c.relay, `SELECT count(*) FROM infra.outbox_events WHERE event_type = 'audit.recorded'
			AND envelope->'payload'->>'action' = 'exam_attempt.submitted' AND envelope->'payload'->>'target_id' = $1`, id); n != 1 {
			t.Fatalf("audit exam_attempt.submitted: %d", n)
		}
		if n := count(ctx, t, c.relay, `SELECT count(*) FROM infra.outbox_events WHERE event_type = 'exam.submitted'
			AND envelope->'payload'->>'attempt_id' = $1`, id); n != 1 {
			t.Fatalf("outbox exam.submitted: %d", n)
		}
	}

	t.Run("save commits first", func(t *testing.T) {
		save, sub, id := race(t, true)
		if save.status != http.StatusNoContent {
			t.Fatalf("save: %d %s", save.status, save.raw)
		}
		if sub.status != http.StatusOK || sub.str("status") != "submitted" {
			t.Fatalf("submit of an in_progress attempt: %d %s", sub.status, sub.raw)
		}
		once(t, id)
		if n := count(ctx, t, c.platform, `SELECT count(*) FROM assessment.attempt_answers WHERE attempt_id = $1`, id); n != 2 {
			t.Fatalf("answers saved before the submit: %d", n)
		}
	})
	t.Run("submit commits first", func(t *testing.T) {
		save, sub, id := race(t, false)
		if sub.status != http.StatusOK || sub.str("status") != "submitted" {
			t.Fatalf("submit: %d %s", sub.status, sub.raw)
		}
		if save.status != http.StatusConflict || save.str("code") != "EXAM_ALREADY_SUBMITTED" {
			t.Fatalf("save after the submit: %d %s", save.status, save.raw)
		}
		once(t, id)
		if n := count(ctx, t, c.platform, `SELECT count(*) FROM assessment.attempt_answers WHERE attempt_id = $1`, id); n != 1 {
			t.Fatalf("an answer was stored after the submit: %d", n)
		}
	})
}
