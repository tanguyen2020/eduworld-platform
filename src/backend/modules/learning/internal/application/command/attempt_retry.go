package command

import (
	"context"
	"errors"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
)

// attemptWriteRuns bounds the runs of one student attempt command whose save lost the optimistic lock (ACTIVITY_ENGINE
// §9): the first run and two retries, each in a new transaction.
const attemptWriteRuns = 3

// errAttemptContended is in the chain of the error of retryAttemptWrite when every run lost the row version.
var errAttemptContended = errors.New("attempt write contended")

// retryAttemptWrite runs fn in a write transaction of uow and runs it again in a new transaction when its save hit
// VERSION_MISMATCH on the row version of the attempt or of an item: another request of the same student (a heartbeat,
// an answer, a pause) committed between the load and the save. The next run reloads the aggregate and decides on its
// state: a submit of an attempt still in_progress succeeds, of an attempt really submitted it answers 409
// ATTEMPT_ALREADY_SUBMITTED. The losing transaction rolled back, so nothing (answer, evaluation, events, idempotency
// record) is written twice. When every run loses, the answer is 409 CONFLICT with retryable = true (the client sends
// the same request again with the same Idempotency-Key); never ATTEMPT_ALREADY_SUBMITTED for an attempt that is not
// submitted.
//
// Only for a use case that opens the transaction itself: nested in an outer transaction, the writes of a losing run
// would not be rolled back.
func retryAttemptWrite(ctx context.Context, uow write.UnitOfWork, fn func(ctx context.Context) error) error {
	var err error
	for range attemptWriteRuns {
		if err = uow.Do(ctx, fn); !isVersionMismatch(err) || ctx.Err() != nil {
			return err
		}
	}
	return problem.New(problem.Conflict, "the attempt changed concurrently; send the request again").Retry().Wrap(errors.Join(errAttemptContended, err))
}

// savepointRuns runs each run of retryAttemptWrite in a savepoint of the current transaction (a job that writes many
// attempts in one transaction, like the window close): a losing run is rolled back alone and the next run reads the row
// version committed meanwhile (READ COMMITTED).
type savepointRuns struct{ uow write.UnitOfWork }

func (s savepointRuns) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	return s.uow.Savepoint(ctx, fn)
}

func (s savepointRuns) Savepoint(ctx context.Context, fn func(ctx context.Context) error) error {
	return s.uow.Savepoint(ctx, fn)
}

func isVersionMismatch(err error) bool {
	pe, ok := problemOf(err)
	return ok && pe.Code == problem.VersionMismatch
}
