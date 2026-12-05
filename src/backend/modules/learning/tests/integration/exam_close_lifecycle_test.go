//go:build integration

package integration

import (
	"context"
	"net/http"
	"strconv"
	"testing"
	"time"
)

// Window close against the student's last answer save (owner 2026-12-05 "chốt hết"): a third transaction holds the
// attempt row, the save (answered before deadline_at, inside exam_offline_sync_grace) queues first, the close job second.
// The save commits a new row version and the close submit's conditional UPDATE matches no row: the close retries in place
// (a savepoint of its transaction) and submits the attempt with window_closed at close time — before, it skipped it and
// the attempt waited for the deadline path. One audit exam_attempt.submitted and one exam.submitted.
func TestExamCloseRetriesContendedSubmit(t *testing.T) {
	ctx := context.Background()
	c := newCurEnv(ctx, t)
	k := c.examSetup(ctx, t, 5, map[string]any{"strategy": "independent_draw", "count": 3})
	right, _ := correctOption()
	session := c.createSession(t, k, map[string]any{"window_end": c.clk.Now().Add(10 * time.Minute).Format(time.RFC3339)})
	a := must(t, c.startExam(t, hsAn, session, devA, nil), http.StatusCreated, "start")
	id := a.str("attempt_id")
	deadline, _ := time.Parse(time.RFC3339Nano, a.str("deadline_at"))
	must(t, c.saveExam(t, hsAn, id, 1, devA, map[string]any{"response": map[string]any{"option_id": right}}), http.StatusNoContent, "save 1")
	c.clk.Advance(deadline.Add(5 * time.Second).Sub(c.clk.Now())) // past the window end, inside exam_offline_sync_grace

	hold, err := c.platform.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = hold.Rollback() }()
	// tenancyguard:ok TEST lock under learning_platform on the attempt of this test only
	if _, err := hold.ExecContext(ctx, `SELECT 1 FROM assessment.attempts WHERE attempt_id = $1 FOR UPDATE`, id); err != nil {
		t.Fatal(err)
	}
	savec := c.sendAsync(http.MethodPut, "/exams/attempts/"+id+"/answers/"+strconv.Itoa(2), hsAn, hdr{"X-Exam-Device-Token": devA},
		map[string]any{"response": map[string]any{"option_id": right}, "answered_at_client": deadline.Add(-time.Second).Format(time.RFC3339Nano)})
	c.waitLockWaiters(ctx, t, 1)
	closed := make(chan error, 1)
	go func() {
		_, err := c.exams.RunWindows(ctx, 100)
		closed <- err
	}()
	c.waitLockWaiters(ctx, t, 2)
	if err := hold.Commit(); err != nil {
		t.Fatal(err)
	}
	if save := <-savec; save.status != http.StatusNoContent {
		t.Fatalf("save in the grace: %d %s", save.status, save.raw)
	}
	if err := <-closed; err != nil {
		t.Fatalf("exam-window: %v", err)
	}
	if n := count(ctx, t, c.platform, `SELECT count(*) FROM assessment.attempts WHERE attempt_id = $1 AND status = 'submitted'
		AND submit_reason = 'window_closed'`, id); n != 1 {
		t.Fatalf("the contended attempt was not submitted at close time: %d", n)
	}
	if n := count(ctx, t, c.platform, `SELECT count(*) FROM assessment.attempt_answers WHERE attempt_id = $1`, id); n != 2 {
		t.Fatalf("answers: %d", n)
	}
	if n := count(ctx, t, c.relay, `SELECT count(*) FROM infra.outbox_events WHERE event_type = 'audit.recorded'
		AND envelope->'payload'->>'action' = 'exam_attempt.submitted' AND envelope->'payload'->>'target_id' = $1`, id); n != 1 {
		t.Fatalf("audit exam_attempt.submitted: %d", n)
	}
	if n := count(ctx, t, c.relay, `SELECT count(*) FROM infra.outbox_events WHERE event_type = 'exam.submitted'
		AND envelope->'payload'->>'attempt_id' = $1`, id); n != 1 {
		t.Fatalf("outbox exam.submitted: %d", n)
	}
	if ev := c.outboxPayloads(ctx, t, "exam.closed", "exam_session_id", session); len(ev) != 1 || ev[0]["auto_submitted_count"] != float64(1) {
		t.Fatalf("exam.closed: %v", ev)
	}
}

// The activity job attempt-lifecycle leaves exam attempts to the exam engine: an idle exam attempt is not paused, and
// 5 s after deadline_at (past deadline_grace = 2 s, inside exam_offline_sync_grace = 30 s) it is not expired — the
// offline answer made before the deadline is still taken; exam.autosubmit then submits it with auto_timeout.
func TestLifecycleLeavesExamAttempts(t *testing.T) {
	ctx := context.Background()
	c := newCurEnv(ctx, t)
	k := c.examSetup(ctx, t, 5, map[string]any{"strategy": "independent_draw", "count": 3})
	right, _ := correctOption()
	session := c.createSession(t, k, nil)
	a := must(t, c.startExam(t, hsAn, session, devA, nil), http.StatusCreated, "start")
	id := a.str("attempt_id")
	deadline, _ := time.Parse(time.RFC3339Nano, a.str("deadline_at"))
	must(t, c.saveExam(t, hsAn, id, 1, devA, map[string]any{"response": map[string]any{"option_id": right}}), http.StatusNoContent, "save 1")
	version := func() int {
		return count(ctx, t, c.platform, `SELECT version FROM assessment.attempts WHERE attempt_id = $1`, id)
	}
	v0 := version()

	c.clk.Advance(6 * time.Minute) // past attempt_idle_timeout
	if _, err := c.att.RunLifecycle(ctx, 100); err != nil {
		t.Fatal(err)
	}
	if n := count(ctx, t, c.platform, `SELECT count(*) FROM assessment.attempts WHERE attempt_id = $1 AND paused_at IS NULL
		AND status = 'in_progress'`, id); n != 1 || version() != v0 {
		t.Fatalf("the activity lifecycle paused an exam attempt (%d, version %d → %d)", n, v0, version())
	}

	c.clk.Advance(deadline.Add(5 * time.Second).Sub(c.clk.Now()))
	if _, err := c.att.RunLifecycle(ctx, 100); err != nil {
		t.Fatal(err)
	}
	if n := count(ctx, t, c.platform, `SELECT count(*) FROM assessment.attempts WHERE attempt_id = $1 AND status = 'in_progress'`, id); n != 1 {
		t.Fatal("the activity lifecycle expired an exam attempt inside exam_offline_sync_grace")
	}
	must(t, c.saveExam(t, hsAn, id, 2, devA, map[string]any{"response": map[string]any{"option_id": right},
		"answered_at_client": deadline.Add(-time.Second).Format(time.RFC3339Nano)}), http.StatusNoContent, "offline answer in the grace")

	c.clk.Advance(deadline.Add(31 * time.Second).Sub(c.clk.Now()))
	if _, err := c.exams.AutoSubmitExpired(ctx, 10); err != nil {
		t.Fatal(err)
	}
	if n := count(ctx, t, c.platform, `SELECT count(*) FROM assessment.attempts WHERE attempt_id = $1 AND status = 'submitted'
		AND submit_reason = 'auto_timeout'`, id); n != 1 {
		t.Fatalf("exam.autosubmit: %d", n)
	}
}
