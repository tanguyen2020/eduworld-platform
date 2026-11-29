package outbox

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/entx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/observability"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
)

// Outcome of one dead-lettered event in a replay (`worker replay`, EVENT_DESIGN §7, F003-AC-40).
type Outcome string

// Outcomes, per distinct event of the consumer (several dead-letter rows of one event share one outcome).
const (
	// OutcomeReplay (dry run only): the handler would run (no processed_events row of the consumer).
	OutcomeReplay Outcome = "replay"
	// OutcomeReplayed: the handler ran and committed with the processed_events row; the dead letters are resolved.
	OutcomeReplayed Outcome = "replayed"
	// OutcomeAlreadyProcessed: processed_events already holds the event (redelivered and handled since): the handler is
	// not called again; the dead letters are resolved.
	OutcomeAlreadyProcessed Outcome = "already_processed"
	// OutcomeFailed: the handler failed again (rolled back); the dead letters stay unresolved.
	OutcomeFailed Outcome = "failed"
	// OutcomeInvalid: the stored payload is not an envelope the consumer accepts (placeholder of an invalid or too large
	// message, unsupported schema_version, platform event for a tenant consumer); the dead letters stay unresolved.
	OutcomeInvalid Outcome = "invalid"
	// OutcomeExpired: the event occurred before ProcessedRetention (outbox_retention): its processed_events partition
	// may be gone, so a replay could apply it twice; left unresolved for a decision by hand.
	OutcomeExpired Outcome = "expired"
)

// Outcomes lists every outcome in report order.
var Outcomes = []Outcome{OutcomeReplay, OutcomeReplayed, OutcomeAlreadyProcessed, OutcomeFailed, OutcomeInvalid, OutcomeExpired}

var replayedDeadLetters = prometheus.NewCounterVec(prometheus.CounterOpts{
	Name: "eduworld_dead_letters_replayed_total",
	Help: "Dead-lettered events handled by worker replay, by outcome (replayed, already_processed, failed, invalid, expired).",
}, []string{"module", "consumer", "result"})

// ReplayedDeadLettersCounter exposes eduworld_dead_letters_replayed_total.
func ReplayedDeadLettersCounter() *prometheus.CounterVec { return replayedDeadLetters }

// DeadLetterFilter selects the unresolved dead letters (resolved_at IS NULL) of one consumer whose created_at is in
// [From, To), optionally of some event types and whose error contains ErrorContains (case-sensitive substring, e.g.
// "permission denied").
type DeadLetterFilter struct {
	Consumer      string
	EventTypes    []string
	ErrorContains string
	From, To      time.Time
}

// DeadLetterReplayOptions configure ReplayDeadLetters.
type DeadLetterReplayOptions struct {
	// Consumer are the options of the declared consumer (module.Registry.ConsumerOptions): module, name, handler, unit of
	// work, Platform/PlatformTx and MaxSchema. JetStream and the DLQ pool are not used.
	Consumer ConsumerOptions
	// DB is the <module>_platform pool of the receiving module: SELECT infra.dead_letters and infra.processed_events,
	// UPDATE (resolved_at, resolved_by) of infra.dead_letters — the only write of the replay outside the consumer
	// transaction; no row is ever deleted (R21, ADR-0089 §4).
	DB     *sql.DB
	Filter DeadLetterFilter
	// DryRun only reads: no handler, no processed_events, no resolution.
	DryRun bool
	// RunID identifies the run: resolved_by of the dead letters it resolves and target of its audit.
	RunID uuid.UUID
	Batch int // rows per page (default 200)
	// ProcessedRetention is outbox_retention (retention of infra.processed_events): an event that occurred before
	// Now - ProcessedRetention is OutcomeExpired. Zero disables the check (tests only).
	ProcessedRetention time.Duration
	Now                func() time.Time // nil: wall clock
	Logger             *slog.Logger
	Registerer         prometheus.Registerer
}

// DeadLetterReport is the outcome of a replay (JSON report of `worker replay`). It never holds a payload, an envelope
// or a dead-letter error text beyond the redacted, bounded failures (AGENTS R14).
type DeadLetterReport struct {
	RunID        uuid.UUID       `json:"run_id"`
	Module       string          `json:"module"`
	Consumer     string          `json:"consumer"`
	DryRun       bool            `json:"dry_run"`
	From         time.Time       `json:"from"`
	To           time.Time       `json:"to"`
	EventTypes   []string        `json:"event_types,omitempty"`
	ErrorFilter  string          `json:"error_contains,omitempty"`
	Rows         int             `json:"dead_letters"`          // matched rows
	Events       int             `json:"events"`                // distinct events of the matched rows
	Resolved     int             `json:"dead_letters_resolved"` // rows marked resolved_at/resolved_by by this run
	Outcomes     map[Outcome]int `json:"outcomes"`              // per distinct event
	ByEventType  map[string]int  `json:"by_event_type"`         // distinct events per event type
	Failures     []string        `json:"failures,omitempty"`    // distinct redacted errors of failed events (≤ 10)
	StoppedEarly bool            `json:"stopped_early,omitempty"`
}

// Unresolved reports events left for a later run or a manual decision (failed or invalid).
func (r DeadLetterReport) Unresolved() int {
	return r.Outcomes[OutcomeFailed] + r.Outcomes[OutcomeInvalid] + r.Outcomes[OutcomeExpired]
}

const maxReportedFailures = 10

// ReplayDeadLetters hands the unresolved dead letters of one consumer back to the handler of that consumer, in process
// (EVENT_DESIGN §7, F003-AC-40): only the consumer that failed sees the event again (no republish to the stream, so the
// other consumers are not involved). Each event runs like a delivery of the durable consumer — one transaction of its
// UnitOfWork under the scope of the envelope (EventScope; platform scope for platform events or PlatformTx), with the
// INSERT into infra.processed_events — so the replay is idempotent: an event processed since (redelivery, earlier
// replay) is only resolved. Events are taken oldest first (created_at, dead_letter_id). A replayed or already processed
// event resolves every unresolved dead-letter row of (consumer, event_id) with resolved_at = now() and resolved_by =
// RunID; a failed or invalid one stays unresolved and nothing new is dead-lettered. Nothing is deleted.
func ReplayDeadLetters(ctx context.Context, o DeadLetterReplayOptions) (DeadLetterReport, error) {
	c := o.Consumer
	f := o.Filter
	rep := DeadLetterReport{RunID: o.RunID, Module: c.Module, Consumer: c.Name, DryRun: o.DryRun, From: f.From.UTC(), To: f.To.UTC(),
		EventTypes: f.EventTypes, ErrorFilter: f.ErrorContains, Outcomes: map[Outcome]int{}, ByEventType: map[string]int{}}
	switch {
	case o.DB == nil || c.Module == "" || !strings.HasPrefix(c.Name, c.Module+".") || (!o.DryRun && (c.UoW == nil || c.Handler == nil)):
		return rep, errors.New("outbox: dead-letter replay needs the platform pool and the module, name, unit of work and handler of a consumer")
	case f.Consumer != c.Name:
		return rep, fmt.Errorf("outbox: dead-letter replay of %s with the options of %s", f.Consumer, c.Name)
	case !f.From.Before(f.To):
		return rep, errors.New("outbox: dead-letter replay needs from < to")
	case o.RunID == uuid.Nil:
		return rep, errors.New("outbox: dead-letter replay needs a run id")
	}
	if c.MaxSchema == 0 {
		c.MaxSchema = 1
	}
	if o.Batch <= 0 {
		o.Batch = 200
	}
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Registerer != nil {
		_ = o.Registerer.Register(replayedDeadLetters)
	}
	var expiredBefore time.Time
	if o.ProcessedRetention > 0 {
		expiredBefore = o.Now().UTC().Add(-o.ProcessedRetention)
	}
	ctx = tenancy.WithModule(ctx, c.Module)
	r := deadLetterRun{o: o, c: c, rep: &rep, seen: map[uuid.UUID]Outcome{}, failures: map[string]bool{}, expiredBefore: expiredBefore}
	var after deadLetterKey
	for {
		page, err := r.page(ctx, after)
		if err != nil {
			return rep, err
		}
		for _, row := range page {
			if err := r.handle(ctx, row); err != nil {
				return rep, err
			}
		}
		if len(page) < o.Batch {
			break
		}
		after = page[len(page)-1].key
	}
	sort.Strings(rep.Failures)
	return rep, nil
}

type deadLetterKey struct {
	createdAt time.Time
	id        uuid.UUID
}

type deadLetterRow struct {
	key       deadLetterKey
	eventID   uuid.UUID
	eventType string
	payload   []byte
}

type deadLetterRun struct {
	o             DeadLetterReplayOptions
	c             ConsumerOptions
	rep           *DeadLetterReport
	seen          map[uuid.UUID]Outcome
	failures      map[string]bool
	expiredBefore time.Time
}

// page reads the next unresolved rows of the filter after the key. infra.dead_letters has no tenant column filter nor
// soft delete (infrastructure table, ADR-0089 §4); resolved rows are not read again.
func (r *deadLetterRun) page(ctx context.Context, after deadLetterKey) ([]deadLetterRow, error) {
	f := r.o.Filter
	var types any
	if len(f.EventTypes) > 0 {
		types = f.EventTypes
	}
	afterAt := after.createdAt
	if afterAt.IsZero() {
		afterAt = f.From.Add(-time.Microsecond)
	}
	rows, err := r.o.DB.QueryContext(ctx, `SELECT dead_letter_id, created_at, event_id, event_type, payload
		FROM infra.dead_letters
		WHERE consumer = $1 AND resolved_at IS NULL AND created_at >= $2 AND created_at < $3
		  AND ($4::text[] IS NULL OR event_type = ANY($4::text[]))
		  AND ($5 = '' OR strpos(error, $5) > 0)
		  AND (created_at, dead_letter_id) > ($6, $7)
		ORDER BY created_at, dead_letter_id LIMIT $8`,
		f.Consumer, f.From.UTC(), f.To.UTC(), pgTextArray(types), f.ErrorContains, afterAt.UTC(), after.id, r.o.Batch)
	if err != nil {
		return nil, fmt.Errorf("outbox: dead letters of %s: %w", f.Consumer, err)
	}
	defer func() { _ = rows.Close() }()
	var out []deadLetterRow
	for rows.Next() {
		var x deadLetterRow
		if err := rows.Scan(&x.key.id, &x.key.createdAt, &x.eventID, &x.eventType, &x.payload); err != nil {
			return nil, fmt.Errorf("outbox: dead letters scan: %w", err)
		}
		out = append(out, x)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("outbox: dead letters rows: %w", err)
	}
	return out, nil
}

// handle decides one row: the first row of an event decides the outcome of the event; a later row of an event already
// resolved in this run was resolved with it (dry run: counted only).
func (r *deadLetterRun) handle(ctx context.Context, row deadLetterRow) error {
	r.rep.Rows++
	if _, ok := r.seen[row.eventID]; ok {
		return nil
	}
	r.rep.Events++
	r.rep.ByEventType[row.eventType]++
	outcome, err := r.outcome(ctx, row)
	if err != nil {
		return err
	}
	r.seen[row.eventID] = outcome
	r.rep.Outcomes[outcome]++
	if r.o.DryRun {
		return nil
	}
	replayedDeadLetters.WithLabelValues(r.c.Module, r.c.Name, string(outcome)).Inc()
	if outcome != OutcomeReplayed && outcome != OutcomeAlreadyProcessed {
		return nil
	}
	// Every unresolved row of the event (any created_at): the event is handled now. Only the processing columns are
	// written (GRANT UPDATE (resolved_at, resolved_by) to <module>_platform).
	res, err := r.o.DB.ExecContext(ctx, `UPDATE infra.dead_letters SET resolved_at = now(), resolved_by = $3
		WHERE consumer = $1 AND event_id = $2 AND resolved_at IS NULL`, r.c.Name, row.eventID, r.o.RunID)
	if err != nil {
		return fmt.Errorf("outbox: resolve dead letters of %s: %w", row.eventID, err)
	}
	n, _ := res.RowsAffected()
	r.rep.Resolved += int(n)
	return nil
}

func (r *deadLetterRun) outcome(ctx context.Context, row deadLetterRow) (Outcome, error) {
	// An envelope the consumer does not accept is an outcome of the event, not an error of the run.
	var e Envelope
	valid := json.Unmarshal(row.payload, &e) == nil && e.EventID == row.eventID && e.EventType != "" && !e.OccurredAt.IsZero() &&
		e.SchemaVersion <= r.c.MaxSchema
	var scope tenancy.Scope
	if valid {
		var serr error
		scope, serr = eventScope(r.c, e.TenantID)
		valid = serr == nil
	}
	if !valid {
		return OutcomeInvalid, nil
	}
	var err error
	if !r.expiredBefore.IsZero() && e.OccurredAt.Before(r.expiredBefore) {
		return OutcomeExpired, nil
	}
	if r.o.DryRun {
		var done bool
		if err := r.o.DB.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM infra.processed_events
			WHERE consumer = $1 AND event_id = $2 AND event_occurred_at = $3)`, r.c.Name, e.EventID, e.OccurredAt.UTC()).Scan(&done); err != nil {
			return "", fmt.Errorf("outbox: processed events of %s: %w", e.EventID, err)
		}
		if done {
			return OutcomeAlreadyProcessed, nil
		}
		return OutcomeReplay, nil
	}
	duplicate := false
	cons := &Consumer{o: r.c}
	hctx, done := observability.UseCase(ctx, r.c.Module+".replay_dead_letter."+r.c.Name[len(r.c.Module)+1:])
	err = cons.inTx(hctx, scope, func(ctx context.Context) error {
		tx, _ := entx.Tx(ctx)
		res, err := tx.ExecContext(ctx, `INSERT INTO infra.processed_events (consumer, event_id, event_occurred_at)
			VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, r.c.Name, e.EventID, e.OccurredAt.UTC())
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			duplicate = true
			return nil
		}
		return r.c.Handler(ctx, e)
	})
	done(err)
	switch {
	case err == nil && duplicate:
		return OutcomeAlreadyProcessed, nil
	case err == nil:
		return OutcomeReplayed, nil
	}
	reason := bound(observability.RedactString(err.Error()), 255)
	r.o.Logger.WarnContext(ctx, "dead letter replay failed", "consumer", r.c.Name, "event_type", e.EventType, "event_id", e.EventID, "reason", reason)
	if !r.failures[reason] && len(r.rep.Failures) < maxReportedFailures {
		r.failures[reason] = true
		r.rep.Failures = append(r.rep.Failures, reason)
	}
	return OutcomeFailed, nil
}
