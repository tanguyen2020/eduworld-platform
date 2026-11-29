//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/auditmaint"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/persistence/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/presentation/consumer"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/outbox"
)

func auditEnvelope(t *testing.T, producer string, tenant *uuid.UUID, payload map[string]any) outbox.Envelope {
	t.Helper()
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	trace := "4bf92f3577b34da6a1c5c6a3e5a2f3e1"
	return outbox.Envelope{EventID: uuid.Must(uuid.NewV7()), EventType: "audit.recorded", SchemaVersion: 1, OccurredAt: time.Now().UTC(),
		RecordedAt: time.Now().UTC(), Producer: producer, TenantID: tenant, Actor: outbox.Actor{Type: "staff"},
		Subject: outbox.Subject{Type: "audit", ID: "x"}, IdempotencyKey: uuid.NewString(), TraceID: &trace, Payload: raw}
}

// F015 US1: F015-AC-01 (one row per event, from identity and game, redelivery), AC-04 (forbidden keys,
// metric), AC-05 (school of another tenant → permanent/DLQ), AC-03 and AC-06 through the jobs.
func TestAuditSink(t *testing.T) {
	ctx := context.Background()
	e := setup(ctx, t)
	a := seedTenant(ctx, t, e.platform, "pgd-audit-a")
	b := seedTenant(ctx, t, e.platform, "pgd-audit-b")
	ta := uuid.MustParse(a.tenant)
	m, _ := auditmaint.NewMetrics(nil)
	sink := consumer.AuditSink{Sink: command.AuditSink{UoW: e.uow, Repo: write.AuditRepo{}, Metrics: m}}
	actor := uuid.New()
	school := uuid.MustParse(a.school)
	payload := map[string]any{"actor_id": actor, "actor_type": "user", "action": "user_role.granted", "target_type": "user",
		"target_id": uuid.NewString(), "result": "success", "reason": nil, "school_id": school,
		"metadata": map[string]any{"role_code": "school_admin", "password": "secret-1", "email": "x@y.vn"}}

	// AC-01: identity and game events, each delivered twice → one row each.
	idEv := auditEnvelope(t, "identity/core", &ta, payload)
	gameEv := auditEnvelope(t, "game/session", &ta, map[string]any{"actor_id": nil, "actor_type": "system", "action": "game_session.replaced",
		"target_type": "game_session", "target_id": uuid.NewString(), "result": "success", "metadata": map[string]any{}})
	for _, ev := range []outbox.Envelope{idEv, idEv, gameEv, gameEv} {
		if err := sink.Handle(ctx, ev); err != nil {
			t.Fatal(err)
		}
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM audit.audit_logs WHERE audit_id IN ($1, $2)`, idEv.EventID, gameEv.EventID); n != 2 {
		t.Fatalf("rows = %d", n)
	}
	var meta, producer, trace string
	var actorCol uuid.UUID
	if err := e.platform.QueryRowContext(ctx, `SELECT metadata::text, producer, trace_id, actor_id FROM audit.audit_logs WHERE audit_id = $1`, idEv.EventID).
		Scan(&meta, &producer, &trace, &actorCol); err != nil || meta != `{"role_code": "school_admin"}` || producer != "identity/core" ||
		trace == "" || actorCol != actor {
		t.Fatalf("row = %s %s %s %v %v", meta, producer, trace, actorCol, err)
	}
	// AC-04: the forbidden keys were dropped (twice: one per delivery reaching the sink) and counted.
	if got := testutil.ToFloat64(m.SanitizedCount()); got != 4 {
		t.Fatalf("sanitized fields = %v", got)
	}
	if testutil.ToFloat64(m.RecordedCount("identity", command.AuditRecorded)) != 1 || testutil.ToFloat64(m.RecordedCount("identity", command.AuditDuplicate)) != 1 ||
		testutil.ToFloat64(m.RecordedCount("game", command.AuditRecorded)) != 1 {
		t.Fatal("records metric")
	}

	// AC-05: a school of tenant A in an envelope of tenant B → permanent (dead letters), nothing stored.
	tb := uuid.MustParse(b.tenant)
	bad := auditEnvelope(t, "game/session", &tb, payload)
	if err := sink.Handle(ctx, bad); !errors.Is(err, outbox.ErrPermanent) {
		t.Fatalf("tenant mismatch: %v", err)
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM audit.audit_logs WHERE audit_id = $1`, bad.EventID); n != 0 {
		t.Fatal("mismatched entry stored")
	}
	// Invalid payload (unknown result) → permanent.
	invalid := auditEnvelope(t, "identity/core", &ta, map[string]any{"actor_type": "user", "action": "x.y", "target_type": "t", "target_id": "1", "result": "maybe"})
	if err := sink.Handle(ctx, invalid); !errors.Is(err, outbox.ErrPermanent) {
		t.Fatalf("invalid: %v", err)
	}

	// AC-03, AC-06: the jobs with the partition admin pool; the clock runs 3 years ahead for the retention.
	maint := command.AuditMaintenance{Maint: auditmaint.Maint{DB: open(t, e.cl.ModuleDSN("identity", "partition_admin"))}, Metrics: m}
	if _, err := maint.EnsurePartitions(ctx); err != nil {
		t.Fatal(err)
	}
	if testutil.ToFloat64(m.MissingCount("audit.audit_logs")) != 0 {
		t.Fatal("partitions reported missing right after the job")
	}
	far := command.AuditMaintenance{Maint: maint.Maint, Metrics: m, Clock: func() time.Time { return time.Now().AddDate(3, 0, 0) }}
	if _, err := far.EnsurePartitions(ctx); err != nil {
		t.Fatal(err)
	}
	n, err := far.Retain(ctx)
	if err != nil || n != 1 { // the game entry has no actor nor identifier to remove
		t.Fatalf("anonymized = %d %v", n, err)
	}
	if c := count(ctx, t, e.platform, `SELECT count(*) FROM audit.audit_logs WHERE audit_id IN ($1, $2) AND actor_id IS NULL`, idEv.EventID, gameEv.EventID); c != 2 { // anonymized, never deleted
		t.Fatal("rows not anonymized (or deleted)")
	}
	if n, _ := far.Retain(ctx); n != 0 {
		t.Fatalf("second retention run = %d", n)
	}
}

// Fix 2026-11-29 (found by F135 T038 on the stack: 938 dead letters "permission denied for table audit_logs"): the sink
// runs inside the transaction of its durable consumer, and a tenant event (tenant_id set) used EventScope → the
// <module>_app pool, which has no INSERT on audit.audit_logs (F015-AC-02: only identity_platform inserts). Every
// tenant-scoped audit entry went to the dead letters. Through the consumer options of the wiring (outbox.Replay runs the
// handler in the same transaction and scope as the durable consumer), a tenant entry and a platform entry are stored.
func TestAuditSinkTenantEventInConsumerTx(t *testing.T) {
	ctx := context.Background()
	e := setup(ctx, t)
	a := seedTenant(ctx, t, e.platform, "pgd-audit-tx")
	ta := uuid.MustParse(a.tenant)
	m, _ := auditmaint.NewMetrics(nil)
	sink := consumer.AuditSink{Sink: command.AuditSink{UoW: e.uow, Repo: write.AuditRepo{}, Metrics: m}}
	opts := consumer.AuditSinkOptions(sink, e.uow, e.app, nil, "identity")
	entry := func() map[string]any {
		return map[string]any{"actor_id": uuid.New(), "actor_type": "user", "action": "self_registration.evidence_viewed",
			"target_type": "user", "target_id": uuid.NewString(), "result": "success", "metadata": map[string]any{}}
	}
	tenantEv := auditEnvelope(t, "identity/core", &ta, entry())
	if err := outbox.Replay(ctx, opts, &ta, []outbox.Envelope{tenantEv}); err != nil {
		t.Fatalf("tenant audit entry through the consumer transaction: %v", err)
	}
	platformEv := auditEnvelope(t, "identity/core", nil, entry())
	if err := outbox.Replay(ctx, opts, nil, []outbox.Envelope{platformEv}); err != nil {
		t.Fatalf("platform audit entry through the consumer transaction: %v", err)
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM audit.audit_logs WHERE (audit_id = $1 AND tenant_id = $2)
		OR (audit_id = $3 AND tenant_id IS NULL)`, tenantEv.EventID, ta, platformEv.EventID); n != 2 {
		t.Fatalf("audit rows = %d, want 2", n)
	}
}

// F003-AC-40 on the stack scenario of 2026-11-29: tenant audit entries dead-lettered by identity.audit_sink with
// "permission denied for table audit_logs" (before the PlatformTx fix) are handed back to the sink by the dead-letter
// replay with the options of the wiring: a dry run changes nothing; the real run stores each entry once in
// audit.audit_logs, resolves every row of the event (resolved_by = run id) and leaves the dead letters of another error;
// a second run replays nothing.
func TestAuditSinkDeadLetterReplay(t *testing.T) {
	ctx := context.Background()
	e := setup(ctx, t)
	a := seedTenant(ctx, t, e.platform, "pgd-audit-replay")
	ta := uuid.MustParse(a.tenant)
	m, _ := auditmaint.NewMetrics(nil)
	sink := consumer.AuditSink{Sink: command.AuditSink{UoW: e.uow, Repo: write.AuditRepo{}, Metrics: m}}
	opts := consumer.AuditSinkOptions(sink, e.uow, e.app, nil, "learning")
	denied := "ERROR: permission denied for table audit_logs (SQLSTATE 42501)"
	insert := func(ev outbox.Envelope, reason string, at time.Time) {
		t.Helper()
		raw, err := json.Marshal(ev)
		if err != nil {
			t.Fatal(err)
		}
		// identity_app is the role of the durable consumer that writes dead letters (INSERT only).
		if _, err := e.app.ExecContext(ctx, `INSERT INTO infra.dead_letters (dead_letter_id, stream, consumer, event_id, event_type, payload,
			error, delivery_count, created_at) VALUES ($1, 'EVT_LEARNING', $2, $3, $4, $5, $6, 5, $7)`,
			uuid.Must(uuid.NewV7()), consumer.AuditSinkName, ev.EventID, ev.EventType, raw, reason, at); err != nil {
			t.Fatal(err)
		}
	}
	entry := func(action string) map[string]any {
		return map[string]any{"actor_id": uuid.New(), "actor_type": "user", "action": action, "target_type": "user",
			"target_id": uuid.NewString(), "result": "success", "metadata": map[string]any{}}
	}
	now := time.Now().UTC()
	var tenantEvents []outbox.Envelope
	for i := 0; i < 3; i++ {
		ev := auditEnvelope(t, "learning/core", &ta, entry("activity.graded_reviewed"))
		tenantEvents = append(tenantEvents, ev)
		insert(ev, denied, now.Add(-time.Duration(3-i)*time.Hour))
	}
	insert(tenantEvents[0], denied, now.Add(-30*time.Minute)) // redelivered and dead-lettered twice
	mismatch := auditEnvelope(t, "learning/core", &ta, entry("activity.graded_reviewed"))
	insert(mismatch, "outbox: permanent failure: audit: school of another tenant", now.Add(-time.Hour))

	auditRows := func() int {
		ids := uuidArray(tenantEvents[0].EventID, tenantEvents[1].EventID, tenantEvents[2].EventID, mismatch.EventID)
		return count(ctx, t, e.platform, `SELECT count(*) FROM audit.audit_logs WHERE audit_id = ANY($1::uuid[])`, ids)
	}
	unresolved := func() int {
		return count(ctx, t, e.platform, `SELECT count(*) FROM infra.dead_letters WHERE consumer = $1 AND resolved_at IS NULL`, consumer.AuditSinkName)
	}
	filter := outbox.DeadLetterFilter{Consumer: consumer.AuditSinkName, ErrorContains: "permission denied", From: now.Add(-24 * time.Hour), To: now.Add(time.Minute)}

	dry, err := outbox.ReplayDeadLetters(ctx, outbox.DeadLetterReplayOptions{Consumer: opts, DB: e.platform, Filter: filter, DryRun: true, RunID: uuid.Must(uuid.NewV7())})
	if err != nil || dry.Rows != 4 || dry.Events != 3 || dry.Outcomes[outbox.OutcomeReplay] != 3 {
		t.Fatalf("dry run = %+v %v", dry, err)
	}
	if auditRows() != 0 || unresolved() != 5 {
		t.Fatalf("dry run wrote: audit rows %d, unresolved %d", auditRows(), unresolved())
	}

	run := uuid.Must(uuid.NewV7())
	rep, err := outbox.ReplayDeadLetters(ctx, outbox.DeadLetterReplayOptions{Consumer: opts, DB: e.platform, Filter: filter, RunID: run})
	if err != nil || rep.Outcomes[outbox.OutcomeReplayed] != 3 || rep.Resolved != 4 || rep.Unresolved() != 0 {
		t.Fatalf("replay = %+v %v", rep, err)
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM audit.audit_logs WHERE audit_id = ANY($1::uuid[]) AND tenant_id = $2`,
		uuidArray(tenantEvents[0].EventID, tenantEvents[1].EventID, tenantEvents[2].EventID), ta); n != 3 || auditRows() != 3 {
		t.Fatalf("tenant audit rows = %d (all %d), want 3", n, auditRows())
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM infra.dead_letters WHERE consumer = $1 AND resolved_by = $2`, consumer.AuditSinkName, run); n != 4 ||
		unresolved() != 1 {
		t.Fatalf("resolved by the run = %d, unresolved = %d", n, unresolved())
	}
	again, err := outbox.ReplayDeadLetters(ctx, outbox.DeadLetterReplayOptions{Consumer: opts, DB: e.platform, Filter: filter, RunID: uuid.Must(uuid.NewV7())})
	if err != nil || again.Rows != 0 || auditRows() != 3 {
		t.Fatalf("second run = %+v %v (audit rows %d)", again, err, auditRows())
	}
}

// uuidArray renders ids as a PostgreSQL uuid[] literal.
func uuidArray(ids ...uuid.UUID) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = id.String()
	}
	return "{" + strings.Join(parts, ",") + "}"
}
