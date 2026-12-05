package command

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/attempt"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/exam"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/audit"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
)

// closeStore is a TEST DOUBLE (R17) of write.ExamStore for the window close: the session of examRaceStore, open and past
// its window end, with the open attempts of the store.
type closeStore struct {
	*examRaceStore
	closed bool
	absent int
}

func (s *closeStore) OpenAttempts(context.Context, uuid.UUID) ([]uuid.UUID, error) {
	var out []uuid.UUID
	for id, a := range s.rows {
		if a.Status == attempt.StatusInProgress {
			out = append(out, id)
		}
	}
	return out, nil
}

func (s *closeStore) MarkAbsent(context.Context, uuid.UUID) (int, error) { return s.absent, nil }

func (s *closeStore) UpdateSession(_ context.Context, row write.ExamSessionRow, _ int64) (bool, error) {
	s.session, s.closed = row, true
	return true, nil
}

// closeMetrics is a TEST DOUBLE (R17) of ExamMetrics counting the close submits left to the auto-submit job.
type closeMetrics struct{ contended, autoSubmitted int }

func (m *closeMetrics) Started()             {}
func (m *closeMetrics) AutoSubmitted(string) {}
func (m *closeMetrics) Submitted(_, result string) {
	if result == ExamAutoSubmitted {
		m.autoSubmitted++
	}
}
func (m *closeMetrics) SubmitDuration(string, time.Duration) {}
func (m *closeMetrics) AnswerRejected(string)                {}
func (m *closeMetrics) Regraded(string)                      {}
func (m *closeMetrics) CloseSubmitContended()                { m.contended++ }

func closeFixture(lose int) (context.Context, Exams, *closeStore, *examTx, *closeMetrics, uuid.UUID) {
	ctx, h, st, tx, id := examRaceFixture(lose)
	st.session.Status, st.session.WindowEnd, st.session.ResultRelease = string(exam.StatusOpen), examRaceNow.Add(-time.Second), exam.ReleaseManual
	cs := &closeStore{examRaceStore: st}
	m := &closeMetrics{}
	h.Store, h.Metrics = cs, m
	return ctx, h, cs, tx, m, id
}

// Window close (owner 2026-12-05 "chốt hết"): the student's last answer save commits a new row version between the load
// and the save of the close submit. The close retries in place (retryAttemptWrite, one savepoint per run) so the attempt
// is submitted at close time with window_closed — not left to the deadline path — with one audit and one exam.submitted.
func TestExamCloseRetriesContendedSubmitInPlace(t *testing.T) {
	ctx, h, st, tx, m, id := closeFixture(1)
	var rep ExamWindowReport
	if err := h.close(ctx, st.session.ID, examRaceNow, &rep); err != nil {
		t.Fatalf("close: %v", err)
	}
	a := st.rows[id]
	if a.Status != attempt.StatusSubmitted || a.SubmitReason == nil || *a.SubmitReason != exam.ReasonWindowClosed {
		t.Fatalf("the contended attempt was not submitted at close time: status %s reason %v", a.Status, a.SubmitReason)
	}
	if !st.closed || rep.AutoSubmitted != 1 || m.contended != 0 {
		t.Fatalf("close report: closed %v %+v contended %d", st.closed, rep, m.contended)
	}
	if countOf(tx.pending, "a:exam_attempt.submitted") != 1 || countOf(tx.pending, "e:"+EventExamSubmitted) != 1 {
		t.Fatalf("want one audit and one exam.submitted in the close transaction: %v", tx.pending)
	}
}

// Every in-place run loses: the session still closes; the attempt stays in_progress for the auto-submit job, counted by
// eduworld_exam_close_submit_contended_total (and a warn log with its id); nothing written for it.
func TestExamCloseLeavesPersistentlyContendedAttemptToAutoSubmit(t *testing.T) {
	ctx, h, st, tx, m, id := closeFixture(1000)
	var rep ExamWindowReport
	if err := h.close(ctx, st.session.ID, examRaceNow, &rep); err != nil {
		t.Fatalf("one contended attempt failed the close: %v", err)
	}
	if !st.closed || st.rows[id].Status != attempt.StatusInProgress || rep.AutoSubmitted != 0 || m.contended != 1 {
		t.Fatalf("want the session closed, the attempt left in_progress and counted: closed %v status %s %+v contended %d", st.closed,
			st.rows[id].Status, rep, m.contended)
	}
	if countOf(tx.pending, "a:exam_attempt.submitted") != 0 || countOf(tx.pending, "e:"+EventExamSubmitted) != 0 {
		t.Fatalf("nothing may be written for the contended attempt: %v", tx.pending)
	}
}

// lifecycleStore is a TEST DOUBLE (R17) of write.AttemptStore listing due attempts for the job attempt-lifecycle.
type lifecycleStore struct {
	*raceStore
	due []write.DueAttempt
}

func (s lifecycleStore) Due(context.Context, time.Time, time.Time, time.Time, int) ([]write.DueAttempt, error) {
	return s.due, nil
}

// Exam attempts are owned by the exam engine (deadline + exam_offline_sync_grace, exam.autosubmit, window close): the
// activity job attempt-lifecycle must not pause, expire or grade them. Before, an idle exam attempt got paused_at, and
// 2 s (deadline_grace) after deadline_at it was expired — the answers still allowed for 30 s
// (exam_offline_sync_grace) were then refused.
func TestLifecycleLeavesExamAttemptsToTheExamEngine(t *testing.T) {
	tenancy.Configure(tenancy.Hooks{Recorder: audit.Discard}) // the platform_job bypass of the listing is audited
	t.Cleanup(func() { tenancy.Configure(tenancy.Hooks{}) })
	_, h, st, _ := raceFixture(0)
	now := h.now()
	deadline := now.Add(-5 * time.Second)
	st.row.Mode, st.row.ContextType, st.row.ActivityType = attempt.ModeExam, examContextType, examActivityType
	st.row.DeadlineAt, st.row.LastActivityAt = &deadline, now.Add(-10*time.Minute)
	h.Store = lifecycleStore{raceStore: st, due: []write.DueAttempt{{ID: st.row.ID, TenantID: st.row.TenantID}}}
	rep, err := h.RunLifecycle(context.Background(), 10)
	if err != nil {
		t.Fatalf("lifecycle: %v", err)
	}
	if st.updates != 0 || st.evals != 0 || rep != (LifecycleReport{}) || st.row.Status != attempt.StatusInProgress || st.row.PausedAt != nil {
		t.Fatalf("the activity lifecycle changed an exam attempt: updates %d evals %d %+v status %s paused_at %v", st.updates, st.evals, rep,
			st.row.Status, st.row.PausedAt)
	}
}
