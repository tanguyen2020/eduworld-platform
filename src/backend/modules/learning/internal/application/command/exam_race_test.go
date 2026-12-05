package command

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/attempt"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/exam"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/audit"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
)

// examTx is a TEST DOUBLE (R17) of write.UnitOfWork, write.EventPublisher and write.Auditor: events, audits and answers
// written in a Do are kept only when fn returns nil (a failed run rolls back), so the counts are what a database commits.
type examTx struct {
	runs                    int
	pending                 []string
	events, audits, answers []string
}

func (u *examTx) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	u.runs++
	u.pending = nil
	if err := fn(ctx); err != nil {
		u.pending = nil
		return err
	}
	for _, p := range u.pending {
		switch p[0] {
		case 'e':
			u.events = append(u.events, p[2:])
		case 'a':
			u.audits = append(u.audits, p[2:])
		case 'n':
			u.answers = append(u.answers, p[2:])
		}
	}
	u.pending = nil
	return nil
}

func (u *examTx) Savepoint(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

func (u *examTx) Publish(_ context.Context, e write.Event) error {
	u.pending = append(u.pending, "e:"+e.Type)
	return nil
}

func (u *examTx) Record(_ context.Context, e audit.Event) error {
	u.pending = append(u.pending, "a:"+e.Action)
	return nil
}

// examRaceStore is a TEST DOUBLE (R17) of write.AttemptStore and write.ExamStore for exam attempts: UpdateAttempt loses
// the row version while lose[id] > 0 (another request of the student — an answer save, the submit — committed between
// the load and the save); onLose runs at each lost save.
type examRaceStore struct {
	write.AttemptStore
	write.ExamStore
	tx      *examTx
	rows    map[uuid.UUID]attempt.Attempt
	lose    map[uuid.UUID]int
	onLose  func(s *examRaceStore, id uuid.UUID)
	session write.ExamSessionRow
	parts   map[uuid.UUID]write.ExamParticipationRow // by student
	due     []write.ExamAttemptRef
}

func (s *examRaceStore) Attempt(_ context.Context, id uuid.UUID) (attempt.Attempt, error) {
	a, ok := s.rows[id]
	if !ok {
		return attempt.Attempt{}, problem.New(problem.AttemptNotFound, "")
	}
	a.Items = append([]attempt.Item(nil), a.Items...)
	return a, nil
}

func (s *examRaceStore) UpdateAttempt(_ context.Context, a attempt.Attempt, ifRow int64) error {
	cur := s.rows[a.ID]
	if s.lose[a.ID] > 0 {
		s.lose[a.ID]--
		cur.RowVersion++
		s.rows[a.ID] = cur
		if s.onLose != nil {
			s.onLose(s, a.ID)
		}
		return problem.New(problem.VersionMismatch, "the attempt changed meanwhile")
	}
	if ifRow != cur.RowVersion {
		return problem.New(problem.VersionMismatch, "the attempt changed meanwhile")
	}
	a.RowVersion = ifRow + 1
	a.Items = cur.Items
	s.rows[a.ID] = a
	return nil
}

func (s *examRaceStore) UpdateItem(context.Context, attempt.Item) error { return nil }

func (s *examRaceStore) InsertAnswer(_ context.Context, r write.AnswerRow) error {
	s.tx.pending = append(s.tx.pending, "n:"+r.AttemptID.String())
	return nil
}

func (s *examRaceStore) AttemptExam(context.Context, uuid.UUID) (write.ExamAttemptInfo, error) {
	return write.ExamAttemptInfo{}, nil
}

func (s *examRaceStore) Participation(_ context.Context, _, studentID uuid.UUID, _ bool) (*write.ExamParticipationRow, error) {
	p, ok := s.parts[studentID]
	if !ok {
		return nil, nil
	}
	return &p, nil
}

func (s *examRaceStore) UpdateParticipation(_ context.Context, p write.ExamParticipationRow) error {
	s.parts[p.StudentID] = p
	return nil
}

func (s *examRaceStore) Session(context.Context, uuid.UUID, bool) (*write.ExamSessionRow, error) {
	row := s.session
	return &row, nil
}

func (s *examRaceStore) LatestAnswers(context.Context, uuid.UUID) (map[int]json.RawMessage, error) {
	return map[int]json.RawMessage{}, nil
}

func (s *examRaceStore) ExpiredAttempts(context.Context, time.Time, int) ([]write.ExamAttemptRef, error) {
	return s.due, nil
}

var examRaceNow = time.Date(2026, 12, 5, 9, 0, 0, 0, time.UTC)

func examRaceFixture(lose int) (context.Context, Exams, *examRaceStore, *examTx, uuid.UUID) {
	tenant, student, school := uuid.New(), uuid.New(), uuid.New()
	tx := &examTx{}
	sess := write.ExamSessionRow{ID: uuid.New(), TenantID: tenant, SchoolID: school, Type: "practice_test", WindowStart: examRaceNow.Add(-time.Hour),
		WindowEnd: examRaceNow.Add(time.Hour)}
	deadline := examRaceNow.Add(30 * time.Minute)
	a := attempt.Attempt{ID: uuid.New(), TenantID: tenant, SchoolID: school, StudentID: student, Mode: attempt.ModeExam, ContextType: examContextType,
		ContextID: sess.ID, ActivityType: examActivityType, Status: attempt.StatusInProgress, StartedAt: examRaceNow.Add(-10 * time.Minute),
		LastActivityAt: examRaceNow.Add(-time.Second), DeadlineAt: &deadline, RowVersion: 7,
		Items: []attempt.Item{{ID: uuid.New(), Position: 1, QuestionVersionID: uuid.New(), MaxScore: 1}}}
	st := &examRaceStore{tx: tx, rows: map[uuid.UUID]attempt.Attempt{a.ID: a}, lose: map[uuid.UUID]int{a.ID: lose}, session: sess,
		parts: map[uuid.UUID]write.ExamParticipationRow{student: {SessionID: sess.ID, StudentID: student, TenantID: tenant, SchoolID: school,
			Status: exam.ParticipationInProgress, AttemptsUsed: 1, LastAttemptID: &a.ID}}}
	clock := func() time.Time { return examRaceNow }
	h := Exams{UoW: tx, Store: st, Events: tx, Audit: tx, Clock: clock, Asg: Assignments{UoW: tx},
		Att: Attempts{UoW: tx, Store: st, Clock: clock}}
	p := authz.NewPrincipal(authz.PrincipalData{UserID: student, TenantID: &tenant, UserType: authz.UserTypeStudent})
	return authz.WithPrincipal(context.Background(), p), h, st, tx, a.ID
}

func countOf(xs []string, v string) int {
	n := 0
	for _, x := range xs {
		if x == v {
			n++
		}
	}
	return n
}

// The exam twin of the live heartbeat/submit race: an answer save of the student commits a new row version between the
// load and the save of :submit. The attempt is still in_progress, so the submit must not answer 409
// EXAM_ALREADY_SUBMITTED: it reloads and submits — with exactly one audit exam_attempt.submitted and one exam.submitted
// (R10), nothing from the losing run.
func TestSubmitExamVersionMismatchWhileInProgressRetries(t *testing.T) {
	ctx, h, st, tx, id := examRaceFixture(1)
	out, err := h.SubmitExamAttempt(ctx, SubmitExamInput{AttemptID: id})
	if err != nil {
		t.Fatalf("exam submit lost one race with an answer save on an in_progress attempt: %v (code %s)", err, problemCode(t, err).Code)
	}
	if out.Status != string(attempt.StatusSubmitted) || st.rows[id].Status != attempt.StatusSubmitted {
		t.Fatalf("attempt not submitted: view %q row %q", out.Status, st.rows[id].Status)
	}
	if tx.runs != 2 {
		t.Fatalf("want one retry in a new transaction, runs %d", tx.runs)
	}
	if countOf(tx.audits, "exam_attempt.submitted") != 1 || countOf(tx.events, EventExamSubmitted) != 1 {
		t.Fatalf("want exactly one audit and one exam.submitted: audits %v events %v", tx.audits, tx.events)
	}
}

// The reloaded attempt really is submitted (the auto-submit or another key won): 409 EXAM_ALREADY_SUBMITTED, no audit,
// no event.
func TestSubmitExamVersionMismatchAfterConcurrentSubmitIsAlreadySubmitted(t *testing.T) {
	ctx, h, st, tx, id := examRaceFixture(1)
	st.onLose = func(s *examRaceStore, id uuid.UUID) {
		a := s.rows[id]
		a.Status = attempt.StatusSubmitted
		s.rows[id] = a
	}
	_, err := h.SubmitExamAttempt(ctx, SubmitExamInput{AttemptID: id})
	if pe := problemCode(t, err); pe.Code != problem.ExamAlreadySubmitted {
		t.Fatalf("want EXAM_ALREADY_SUBMITTED after the reload, got %s", pe.Code)
	}
	if len(tx.audits) != 0 || len(tx.events) != 0 {
		t.Fatalf("the losing submit wrote: audits %v events %v", tx.audits, tx.events)
	}
}

// Every bounded run loses while the attempt stays in_progress: 409 CONFLICT retryable, never EXAM_ALREADY_SUBMITTED.
func TestSubmitExamPersistentVersionMismatchIsRetryableConflict(t *testing.T) {
	ctx, h, st, tx, id := examRaceFixture(1000)
	_, err := h.SubmitExamAttempt(ctx, SubmitExamInput{AttemptID: id})
	pe := problemCode(t, err)
	if pe.Code != problem.Conflict || !pe.Retryable {
		t.Fatalf("want retryable CONFLICT, got %s (retryable %v)", pe.Code, pe.Retryable)
	}
	if tx.runs < 2 || tx.runs > 5 || st.rows[id].Status != attempt.StatusInProgress || len(tx.audits) != 0 || len(tx.events) != 0 {
		t.Fatalf("want a small bounded number of runs and nothing written: runs %d status %s audits %v events %v", tx.runs, st.rows[id].Status,
			tx.audits, tx.events)
	}
}

// saveExamAnswer loses the row version to another request of the student (a second answer, the submit of another
// tab): reload and save again — one answer, not 412 VERSION_MISMATCH.
func TestSaveExamAnswerVersionMismatchRetries(t *testing.T) {
	ctx, h, _, tx, id := examRaceFixture(1)
	err := h.SaveExamAnswer(ctx, SaveExamInput{AttemptID: id, Position: 1, Response: json.RawMessage(`{"option_id":"o_a"}`)})
	if err != nil {
		t.Fatalf("answer save lost one race: %v", err)
	}
	if tx.runs != 2 || len(tx.answers) != 1 {
		t.Fatalf("want one retry and one stored answer: runs %d answers %d", tx.runs, len(tx.answers))
	}
}

// The auto-submit job meets an attempt whose save loses the row version (the student is still saving): it skips that
// attempt — no error for the run, nothing written for it — submits the others, and the next run picks it up.
func TestAutoSubmitSkipsConflictingAttempt(t *testing.T) {
	tenancy.Configure(tenancy.Hooks{Recorder: audit.Discard}) // the platform_job bypass of the listing is audited
	t.Cleanup(func() { tenancy.Configure(tenancy.Hooks{}) })
	_, h, st, tx, busy := examRaceFixture(1000)
	past := examRaceNow.Add(-time.Hour)
	b := st.rows[busy]
	b.DeadlineAt = &past
	st.rows[busy] = b
	idle := b
	idle.ID, idle.StudentID = uuid.New(), uuid.New()
	st.rows[idle.ID] = idle
	st.parts[idle.StudentID] = write.ExamParticipationRow{SessionID: b.ContextID, StudentID: idle.StudentID, TenantID: b.TenantID,
		Status: exam.ParticipationInProgress, AttemptsUsed: 1, LastAttemptID: &idle.ID}
	st.due = []write.ExamAttemptRef{{AttemptID: busy, TenantID: b.TenantID}, {AttemptID: idle.ID, TenantID: b.TenantID}}
	rep, err := h.AutoSubmitExpired(context.Background(), 10)
	if err != nil {
		t.Fatalf("one conflicting attempt failed the auto-submit run: %v", err)
	}
	if rep.Submitted != 1 || st.rows[idle.ID].Status != attempt.StatusSubmitted || st.rows[busy].Status != attempt.StatusInProgress {
		t.Fatalf("want the idle attempt submitted and the busy one left for the next run: %+v idle %s busy %s", rep, st.rows[idle.ID].Status,
			st.rows[busy].Status)
	}
	if countOf(tx.audits, "exam_attempt.submitted") != 1 || countOf(tx.events, EventExamSubmitted) != 1 {
		t.Fatalf("want one audit and one exam.submitted (the idle attempt): audits %v events %v", tx.audits, tx.events)
	}
	// Next run: the student stopped saving.
	st.lose[busy] = 0
	st.due = st.due[:1]
	if rep, err := h.AutoSubmitExpired(context.Background(), 10); err != nil || rep.Submitted != 1 || st.rows[busy].Status != attempt.StatusSubmitted {
		t.Fatalf("next run: %+v %v status %s", rep, err, st.rows[busy].Status)
	}
}
