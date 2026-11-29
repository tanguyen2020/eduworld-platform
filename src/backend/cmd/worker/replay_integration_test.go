//go:build integration

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/cmd/internal/wiring/wiringtest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/ids"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/outbox"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/testkit"
)

// F003-AC-40 (EVENT_DESIGN §7) through the composition of the binary: `worker replay` finds the declared consumer
// identity.audit_sink, dry-runs (nothing written, no audit), then with --execute stores the dead-lettered audit entries
// (a tenant one and a platform one) in audit.audit_logs, resolves their dead letters with resolved_by = run id and records
// one audit ops.dead_letters.replayed in the outbox of identity.
func TestReplayCommandOnModuleDatabases(t *testing.T) {
	ctx := context.Background()
	cluster := testkit.StartCluster(ctx, t, true)
	_, vkAddr := testkit.StartValkey(ctx, t)
	env := wiringtest.Env(wiringtest.Options{RepoRoot: testkit.RepoRoot(t), DSN: cluster.ModuleDSN, Issuer: "http://127.0.0.1:1/realms/eduworld",
		ValkeyAddr: vkAddr, NATSURL: "nats://127.0.0.1:1", SecretsDir: t.TempDir()})
	env["EW_ACTOR"] = "ops-test"
	getenv := func(k string) string { return env[k] }
	identityDB := open(t, cluster.DSN("postgres", "eduworld_identity"))

	now := time.Now().UTC()
	tenant := ids.New()
	trace := "4bf92f3577b34da6a1c5c6a3e5a2f3e1"
	envelope := func(tenantID *uuid.UUID) outbox.Envelope {
		payload, _ := json.Marshal(map[string]any{"actor_id": nil, "actor_type": "system", "action": "game_session.replaced",
			"target_type": "game_session", "target_id": ids.New().String(), "result": "success", "metadata": map[string]any{}})
		at := now.Add(-2 * time.Hour)
		return outbox.Envelope{EventID: ids.New(), EventType: "audit.recorded", SchemaVersion: 1, OccurredAt: at, RecordedAt: at,
			Producer: "game/session", TenantID: tenantID, Actor: outbox.Actor{Type: "system"}, Subject: outbox.Subject{Type: "audit", ID: "x"},
			IdempotencyKey: ids.New().String(), TraceID: &trace, Payload: payload}
	}
	events := []outbox.Envelope{envelope(&tenant), envelope(nil)}
	for _, ev := range events {
		raw, _ := json.Marshal(ev)
		exec(t, identityDB, `INSERT INTO infra.dead_letters (dead_letter_id, stream, consumer, event_id, event_type, payload, error, delivery_count, created_at)
			VALUES ($1, 'EVT_GAME', 'identity.audit_sink', $2, 'audit.recorded', $3, 'ERROR: permission denied for table audit_logs (SQLSTATE 42501)', 5, $4)`,
			ids.New(), ev.EventID, raw, now.Add(-time.Hour))
	}
	scalar := func(q string, args ...any) int {
		t.Helper()
		var n int
		if err := identityDB.QueryRow(q, args...).Scan(&n); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		return n
	}
	stored := func() int {
		return scalar(`SELECT count(*) FROM audit.audit_logs WHERE audit_id IN ($1, $2)`, events[0].EventID, events[1].EventID)
	}
	replayAudits := func() int {
		return scalar(`SELECT count(*) FROM infra.outbox_events WHERE event_type = 'audit.recorded'
			AND envelope->'payload'->>'action' = 'ops.dead_letters.replayed'`)
	}
	d := replayDeps{Getenv: getenv, Compose: composeReplay(getenv)}
	args := []string{"--module=identity", "--consumer=identity.audit_sink", "--from=" + now.Add(-24*time.Hour).Format(time.RFC3339),
		"--error=permission denied"}

	var out, errb bytes.Buffer
	if code := runReplay(ctx, args, d, &out, &errb); code != replayExitOK {
		t.Fatalf("dry run exit %d: %s", code, errb.String())
	}
	var dry outbox.DeadLetterReport
	if err := json.Unmarshal(out.Bytes(), &dry); err != nil || !dry.DryRun || dry.Events != 2 || dry.Outcomes[outbox.OutcomeReplay] != 2 {
		t.Fatalf("dry run report %s (%v)", out.String(), err)
	}
	if stored() != 0 || replayAudits() != 0 || scalar(`SELECT count(*) FROM infra.dead_letters WHERE resolved_at IS NOT NULL`) != 0 {
		t.Fatal("the dry run wrote")
	}

	out.Reset()
	if code := runReplay(ctx, append(args, "--execute"), d, &out, &errb); code != replayExitOK {
		t.Fatalf("execute exit %d: %s", code, errb.String())
	}
	var rep outbox.DeadLetterReport
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil || rep.DryRun || rep.Outcomes[outbox.OutcomeReplayed] != 2 || rep.Resolved != 2 {
		t.Fatalf("execute report %s (%v)", out.String(), err)
	}
	if stored() != 2 || scalar(`SELECT count(*) FROM audit.audit_logs WHERE audit_id = $1 AND tenant_id = $2`, events[0].EventID, tenant) != 1 {
		t.Fatalf("audit rows stored = %d", stored())
	}
	if n := scalar(`SELECT count(*) FROM infra.dead_letters WHERE consumer = 'identity.audit_sink' AND resolved_by = $1`, rep.RunID); n != 2 {
		t.Fatalf("dead letters resolved by the run = %d", n)
	}
	if replayAudits() != 1 {
		t.Fatalf("ops.dead_letters.replayed audits = %d, want 1", replayAudits())
	}
	// An undeclared consumer is refused (exit 1) after composing, before reading.
	if code := runReplay(ctx, []string{"--module=identity", "--consumer=identity.no_such_consumer", "--from=" + now.Add(-time.Hour).Format(time.RFC3339)},
		d, &out, &errb); code != replayExitBadArgs {
		t.Fatalf("undeclared consumer exit %d", code)
	}
}
