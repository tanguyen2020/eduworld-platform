//go:build integration

package outbox_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/ids"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/outbox"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/testkit/sample"
)

const replayConsumer = "learning.replay_probe"

func deadLetterEnvelope(t *testing.T, tenant *uuid.UUID, subject string, at time.Time) (outbox.Envelope, []byte) {
	t.Helper()
	e := outbox.Envelope{EventID: ids.New(), EventType: "widget.checked", SchemaVersion: 1, OccurredAt: at, RecordedAt: at,
		Producer: "learning/sample", TenantID: tenant, Actor: outbox.Actor{Type: "system"}, Subject: outbox.Subject{Type: "widget", ID: subject},
		IdempotencyKey: subject, Payload: json.RawMessage(`{}`)}
	raw, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	return e, raw
}

func insertDeadLetter(t *testing.T, db *sql.DB, consumer string, eventID uuid.UUID, payload []byte, reason string, at time.Time) uuid.UUID {
	t.Helper()
	id := ids.New()
	if _, err := db.Exec(`INSERT INTO infra.dead_letters (dead_letter_id, stream, consumer, event_id, event_type, payload, error, delivery_count, created_at)
		VALUES ($1, 'EVT_LEARNING', $2, $3, 'widget.checked', $4, $5, 5, $6)`, id, consumer, eventID, payload, reason, at); err != nil {
		t.Fatal(err)
	}
	return id
}

type probe struct {
	mu    sync.Mutex
	calls map[uuid.UUID]int
}

func (p *probe) handle(_ context.Context, e outbox.Envelope) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.calls[e.EventID]++
	if e.Subject.ID == "boom" {
		return errors.New("still permission denied for table widgets")
	}
	return nil
}

func (p *probe) count(id uuid.UUID) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.calls[id]
}

// F003-AC-40 (EVENT_DESIGN §7): `worker replay` hands the unresolved dead letters of one consumer back to its handler in
// process. Dry run reads only; the real run is idempotent through processed_events, resolves the rows of handled events
// (resolved_by = run id) and leaves failed/invalid events, other consumers, other errors and rows outside the window as
// they are; nothing is deleted.
func TestReplayDeadLetters(t *testing.T) {
	ctx := context.Background()
	e := sample.Setup(ctx, t)
	p := &probe{calls: map[uuid.UUID]int{}}
	opts := outbox.ConsumerOptions{Module: "learning", Name: replayConsumer, UoW: e.UoW, Handler: p.handle}
	tenant := authztest.TenantA
	now := time.Now().UTC().Truncate(time.Millisecond)
	denied := "outbox: consumer learning.replay_probe: permission denied for table widgets (SQLSTATE 42501)"

	ok1, ok1Raw := deadLetterEnvelope(t, &tenant, "ok-1", now.Add(-3*time.Hour))
	ok2, ok2Raw := deadLetterEnvelope(t, &tenant, "ok-2", now.Add(-2*time.Hour))
	done, doneRaw := deadLetterEnvelope(t, &tenant, "done", now.Add(-2*time.Hour))
	boom, boomRaw := deadLetterEnvelope(t, &tenant, "boom", now.Add(-time.Hour))
	platform, platformRaw := deadLetterEnvelope(t, nil, "platform", now.Add(-time.Hour))
	other, otherRaw := deadLetterEnvelope(t, &tenant, "other-error", now.Add(-time.Hour))
	old, oldRaw := deadLetterEnvelope(t, &tenant, "too-old", now.Add(-72*time.Hour))
	foreign, foreignRaw := deadLetterEnvelope(t, &tenant, "other-consumer", now.Add(-time.Hour))
	stale, staleRaw := deadLetterEnvelope(t, &tenant, "occurred-long-ago", now.Add(-40*24*time.Hour))

	insertDeadLetter(t, e.Migrator, replayConsumer, ok1.EventID, ok1Raw, denied, now.Add(-3*time.Hour))
	insertDeadLetter(t, e.Migrator, replayConsumer, ok1.EventID, ok1Raw, denied, now.Add(-150*time.Minute)) // same event twice
	insertDeadLetter(t, e.Migrator, replayConsumer, ok2.EventID, ok2Raw, denied, now.Add(-2*time.Hour))
	insertDeadLetter(t, e.Migrator, replayConsumer, done.EventID, doneRaw, denied, now.Add(-2*time.Hour))
	insertDeadLetter(t, e.Migrator, replayConsumer, boom.EventID, boomRaw, denied, now.Add(-time.Hour))
	insertDeadLetter(t, e.Migrator, replayConsumer, platform.EventID, platformRaw, denied, now.Add(-time.Hour))
	invalidID := ids.New()
	insertDeadLetter(t, e.Migrator, replayConsumer, invalidID, []byte(`{"raw":"invalid json"}`), denied, now.Add(-time.Hour))
	insertDeadLetter(t, e.Migrator, replayConsumer, other.EventID, otherRaw, "outbox: permanent failure: unexpected event", now.Add(-time.Hour))
	insertDeadLetter(t, e.Migrator, replayConsumer, old.EventID, oldRaw, denied, now.Add(-72*time.Hour))
	insertDeadLetter(t, e.Migrator, "learning.other_consumer", foreign.EventID, foreignRaw, denied, now.Add(-time.Hour))
	insertDeadLetter(t, e.Migrator, replayConsumer, stale.EventID, staleRaw, denied, now.Add(-time.Hour)) // processed_events may be gone
	// "done" was redelivered and handled after it was dead-lettered.
	if _, err := e.Migrator.Exec(`INSERT INTO infra.processed_events (consumer, event_id, event_occurred_at) VALUES ($1, $2, $3)`,
		replayConsumer, done.EventID, done.OccurredAt); err != nil {
		t.Fatal(err)
	}

	scalar := func(q string, args ...any) int {
		t.Helper()
		var n int
		if err := e.Migrator.QueryRow(q, args...).Scan(&n); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		return n
	}
	processed := func() int {
		return scalar(`SELECT count(*) FROM infra.processed_events WHERE consumer = $1`, replayConsumer)
	}
	unresolved := func(consumer string) int {
		return scalar(`SELECT count(*) FROM infra.dead_letters WHERE consumer = $1 AND resolved_at IS NULL`, consumer)
	}
	totalRows := scalar(`SELECT count(*) FROM infra.dead_letters`)
	retention := 30 * 24 * time.Hour
	filter := outbox.DeadLetterFilter{Consumer: replayConsumer, ErrorContains: "permission denied", From: now.Add(-24 * time.Hour), To: now.Add(time.Minute)}

	// Dry run: counts only, no handler call, no write.
	dry, err := outbox.ReplayDeadLetters(ctx, outbox.DeadLetterReplayOptions{Consumer: opts, DB: e.Platform, Filter: filter, DryRun: true, RunID: ids.New(), Batch: 2, ProcessedRetention: retention})
	if err != nil {
		t.Fatalf("dry run: %v", err)
	}
	if dry.Rows != 8 || dry.Events != 7 || dry.Outcomes[outbox.OutcomeExpired] != 1 || dry.Outcomes[outbox.OutcomeReplay] != 3 || dry.Outcomes[outbox.OutcomeAlreadyProcessed] != 1 ||
		dry.Outcomes[outbox.OutcomeInvalid] != 2 || dry.Resolved != 0 || !dry.DryRun {
		t.Fatalf("dry run report = %+v", dry)
	}
	if processed() != 1 || unresolved(replayConsumer) != 10 || len(p.calls) != 0 {
		t.Fatalf("dry run wrote: processed %d, unresolved %d, calls %d", processed(), unresolved(replayConsumer), len(p.calls))
	}

	// Real run.
	run := ids.New()
	rep, err := outbox.ReplayDeadLetters(ctx, outbox.DeadLetterReplayOptions{Consumer: opts, DB: e.Platform, Filter: filter, RunID: run, Batch: 2, ProcessedRetention: retention})
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if rep.Rows != 8 || rep.Events != 7 || rep.Outcomes[outbox.OutcomeExpired] != 1 || rep.Outcomes[outbox.OutcomeReplayed] != 2 || rep.Outcomes[outbox.OutcomeAlreadyProcessed] != 1 ||
		rep.Outcomes[outbox.OutcomeFailed] != 1 || rep.Outcomes[outbox.OutcomeInvalid] != 2 || rep.Resolved != 4 || rep.Unresolved() != 4 ||
		len(rep.Failures) != 1 || rep.ByEventType["widget.checked"] != 7 {
		t.Fatalf("replay report = %+v", rep)
	}
	if p.count(ok1.EventID) != 1 || p.count(ok2.EventID) != 1 || p.count(boom.EventID) != 1 || p.count(done.EventID) != 0 ||
		p.count(platform.EventID) != 0 || p.count(other.EventID) != 0 || p.count(old.EventID) != 0 {
		t.Fatalf("handler calls = %v", p.calls)
	}
	// processed_events written with the handler (2 new); the failed event rolled back.
	if processed() != 3 || scalar(`SELECT count(*) FROM infra.processed_events WHERE consumer = $1 AND event_id = $2`, replayConsumer, boom.EventID) != 0 {
		t.Fatalf("processed_events = %d", processed())
	}
	if n := scalar(`SELECT count(*) FROM infra.dead_letters WHERE consumer = $1 AND resolved_by = $2 AND resolved_at IS NOT NULL
		AND event_id IN ($3, $4, $5)`, replayConsumer, run, ok1.EventID, ok2.EventID, done.EventID); n != 4 {
		t.Fatalf("resolved rows of the run = %d, want 4", n)
	}
	// Left alone: failed, invalid, platform event, other error, outside the window, other consumer.
	if unresolved(replayConsumer) != 6 || unresolved("learning.other_consumer") != 1 {
		t.Fatalf("unresolved = %d / %d", unresolved(replayConsumer), unresolved("learning.other_consumer"))
	}
	if scalar(`SELECT count(*) FROM infra.dead_letters`) != totalRows {
		t.Fatal("a dead letter row was deleted")
	}

	// Second run: idempotent — only the failed event is tried again; nothing replayed twice.
	again, err := outbox.ReplayDeadLetters(ctx, outbox.DeadLetterReplayOptions{Consumer: opts, DB: e.Platform, Filter: filter, RunID: ids.New(), ProcessedRetention: retention})
	if err != nil {
		t.Fatal(err)
	}
	if again.Events != 4 || again.Outcomes[outbox.OutcomeReplayed] != 0 || again.Outcomes[outbox.OutcomeFailed] != 1 || again.Resolved != 0 {
		t.Fatalf("second run = %+v", again)
	}
	if p.count(ok1.EventID) != 1 || p.count(boom.EventID) != 2 {
		t.Fatalf("handler calls after the second run = %v", p.calls)
	}

	// Event type filter: an unknown type matches nothing.
	none, err := outbox.ReplayDeadLetters(ctx, outbox.DeadLetterReplayOptions{Consumer: opts, DB: e.Platform, DryRun: true, RunID: ids.New(),
		Filter: outbox.DeadLetterFilter{Consumer: replayConsumer, EventTypes: []string{"widget.other"}, From: now.Add(-100 * time.Hour), To: now.Add(time.Minute)}})
	if err != nil || none.Rows != 0 {
		t.Fatalf("event type filter = %+v %v", none, err)
	}

	// Bad options are refused before reading.
	if _, err := outbox.ReplayDeadLetters(ctx, outbox.DeadLetterReplayOptions{Consumer: opts, DB: e.Platform, RunID: ids.New(),
		Filter: outbox.DeadLetterFilter{Consumer: "learning.other_consumer", From: now.Add(-time.Hour), To: now}}); err == nil {
		t.Fatal("filter of another consumer than the options accepted")
	}
	if _, err := outbox.ReplayDeadLetters(ctx, outbox.DeadLetterReplayOptions{Consumer: opts, DB: e.Platform, RunID: ids.New(),
		Filter: outbox.DeadLetterFilter{Consumer: replayConsumer, From: now, To: now.Add(-time.Hour)}}); err == nil {
		t.Fatal("empty window accepted")
	}
}
