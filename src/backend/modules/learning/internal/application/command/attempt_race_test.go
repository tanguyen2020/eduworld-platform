package command

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/activity/plugins"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/attempt"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
)

// raceUoW is a TEST DOUBLE (R17) of write.UnitOfWork: every Do is one "transaction" run inline.
type raceUoW struct{ runs int }

func (u *raceUoW) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	u.runs++
	return fn(ctx)
}

func (u *raceUoW) Savepoint(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

// raceStore is a TEST DOUBLE (R17) of write.AttemptStore: Attempt returns the stored row (status and row version as a
// concurrent writer left them), UpdateAttempt fails with VERSION_MISMATCH while lose > 0 — a heartbeat (or another
// request) committed a new row version between the load and the save. onLose runs at each lost save, before the error.
type raceStore struct {
	write.AttemptStore
	row     attempt.Attempt
	lose    int
	onLose  func(s *raceStore)
	loads   int
	updates int
	evals   int
}

func (s *raceStore) Attempt(_ context.Context, id uuid.UUID) (attempt.Attempt, error) {
	s.loads++
	if id != s.row.ID {
		return attempt.Attempt{}, problem.New(problem.AttemptNotFound, "")
	}
	return s.row, nil
}

func (s *raceStore) UpdateAttempt(_ context.Context, a attempt.Attempt, ifRow int64) error {
	s.updates++
	if s.lose > 0 {
		s.lose--
		s.row.RowVersion++ // the concurrent writer's commit
		if s.onLose != nil {
			s.onLose(s)
		}
		return problem.New(problem.VersionMismatch, "the attempt changed meanwhile")
	}
	if ifRow != s.row.RowVersion {
		return problem.New(problem.VersionMismatch, "the attempt changed meanwhile")
	}
	a.RowVersion = ifRow + 1
	s.row = a
	return nil
}

func (s *raceStore) InsertEvaluation(context.Context, write.EvaluationRow) error {
	s.evals++
	return nil
}

func (s *raceStore) ScoredAnswerCounts(context.Context, uuid.UUID) (int, int, error) {
	return 0, 0, nil
}

// raceLearning is a TEST DOUBLE (R17) of write.LearningEventWriter.
type raceLearning struct{ n int }

func (l *raceLearning) Write(context.Context, write.LearningEvent) error {
	l.n++
	return nil
}

func raceFixture(lose int) (context.Context, Attempts, *raceStore, *raceUoW) {
	tenant, student := uuid.New(), uuid.New()
	now := time.Date(2026, 12, 5, 9, 0, 0, 0, time.UTC)
	st := &raceStore{lose: lose, row: attempt.Attempt{ID: uuid.New(), TenantID: tenant, SchoolID: uuid.New(), StudentID: student,
		Mode: attempt.ModePractice, ContextType: "practice", ContextID: uuid.New(), ActivityType: "quiz", SourceVersionID: uuid.New(),
		Status: attempt.StatusInProgress, StartedAt: now.Add(-5 * time.Minute), LastActivityAt: now.Add(-time.Second), RowVersion: 4}}
	u := &raceUoW{}
	h := Attempts{UoW: u, Store: st, Learning: &raceLearning{}, Registry: plugins.Registry(), Clock: func() time.Time { return now }}
	p := authz.NewPrincipal(authz.PrincipalData{UserID: student, TenantID: &tenant, UserType: authz.UserTypeStudent})
	return authz.WithPrincipal(context.Background(), p), h, st, u
}

func problemCode(t *testing.T, err error) *problem.Error {
	t.Helper()
	var pe *problem.Error
	if !errors.As(err, &pe) {
		t.Fatalf("want a problem error, got %v", err)
	}
	return pe
}

// Live Godot run (trace c9708d672d87c4bc874fe2eaed4ad201): the final heartbeat of the student commits a new row version
// between the load and the save of :submit. The attempt is still in_progress, so the submit must not answer
// 409 ATTEMPT_ALREADY_SUBMITTED: it reloads the attempt and submits it on the new row version.
func TestSubmitVersionMismatchWhileInProgressRetries(t *testing.T) {
	ctx, h, st, u := raceFixture(1)
	out, err := h.Submit(ctx, st.row.ID, "")
	if err != nil {
		t.Fatalf("submit lost one race with a heartbeat on an in_progress attempt: %v (code %s)", err, problemCode(t, err).Code)
	}
	if out.Status != string(attempt.StatusGraded) || st.row.Status != attempt.StatusGraded {
		t.Fatalf("attempt not graded: view %q, row %q", out.Status, st.row.Status)
	}
	if u.runs != 2 || st.loads != 2 || st.updates != 2 || st.evals != 1 {
		t.Fatalf("want one retry in a new transaction with one evaluation: runs %d loads %d updates %d evals %d", u.runs, st.loads, st.updates, st.evals)
	}
}

// The reloaded attempt really is submitted (a concurrent submit with another key won): 409 ATTEMPT_ALREADY_SUBMITTED.
func TestSubmitVersionMismatchAfterConcurrentSubmitIsAlreadySubmitted(t *testing.T) {
	ctx, h, st, _ := raceFixture(1)
	st.onLose = func(s *raceStore) { s.row.Status = attempt.StatusGraded }
	_, err := h.Submit(ctx, st.row.ID, "")
	if pe := problemCode(t, err); pe.Code != problem.AttemptAlreadySubmitted {
		t.Fatalf("want ATTEMPT_ALREADY_SUBMITTED after the reload, got %s", pe.Code)
	}
	if st.evals != 0 {
		t.Fatalf("no evaluation may be written by the losing submit: %d", st.evals)
	}
}

// Every bounded retry loses the race while the attempt stays in_progress: 409 CONFLICT, retryable — never
// ATTEMPT_ALREADY_SUBMITTED for an attempt that is not submitted, and never an unbounded loop.
func TestSubmitPersistentVersionMismatchIsRetryableConflict(t *testing.T) {
	ctx, h, st, u := raceFixture(1000)
	_, err := h.Submit(ctx, st.row.ID, "")
	pe := problemCode(t, err)
	if pe.Code != problem.Conflict || !pe.Retryable {
		t.Fatalf("want retryable CONFLICT, got %s (retryable %v)", pe.Code, pe.Retryable)
	}
	if u.runs < 2 || u.runs > 5 || st.row.Status != attempt.StatusInProgress {
		t.Fatalf("want a small bounded number of runs on an in_progress attempt: runs %d status %s", u.runs, st.row.Status)
	}
}

// The same race on pause (and on every attempt command that saves the row version): reload and apply again.
func TestPauseVersionMismatchRetries(t *testing.T) {
	ctx, h, st, u := raceFixture(1)
	if _, err := h.Pause(ctx, st.row.ID, ""); err != nil {
		t.Fatalf("pause lost one race with a heartbeat: %v", err)
	}
	if u.runs != 2 || st.row.PausedAt == nil {
		t.Fatalf("want one retry and a paused attempt: runs %d paused_at %v", u.runs, st.row.PausedAt)
	}
}
