package consumer

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go/jetstream"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/audit"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/entx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/natsx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/outbox"
)

// AuditSinkName is the durable consumer of the central audit log (F015 T012); one consumer per stream EVT_*.
const AuditSinkName = "identity.audit_sink"

// AuditSinkSubject is the subject of audit.recorded of a module (ew.evt.<module>.audit.recorded).
func AuditSinkSubject(module string) string { return "ew.evt." + module + ".audit.recorded" }

// AuditSinkModules are the producing modules (one stream EVT_<MODULE> each, ADR-0042).
var AuditSinkModules = []string{"identity", "learning", "game", "competition", "chat", "realtime"}

// AuditSink maps audit.recorded envelopes to RecordAuditEntry. Idempotency per event id is handled by
// pkg/outbox.Consumer (processed_events) and by the key of audit.audit_logs.
type AuditSink struct {
	Sink command.AuditSink
}

type auditPayload struct {
	ActorID    *uuid.UUID     `json:"actor_id"`
	ActorType  string         `json:"actor_type"`
	Action     string         `json:"action"`
	TargetType string         `json:"target_type"`
	TargetID   string         `json:"target_id"`
	Result     string         `json:"result"`
	Reason     *string        `json:"reason"`
	SchoolID   *uuid.UUID     `json:"school_id"`
	Metadata   map[string]any `json:"metadata"`
}

// Handle implements outbox.Handler.
func (c AuditSink) Handle(ctx context.Context, e outbox.Envelope) error {
	if e.EventType != "audit.recorded" {
		return outbox.Permanent(fmt.Errorf("unexpected event %s", e.EventType))
	}
	var p auditPayload
	if err := json.Unmarshal(e.Payload, &p); err != nil {
		return outbox.Permanent(errors.New("audit.recorded: invalid payload"))
	}
	entry := audit.Entry{ID: e.EventID, OccurredAt: e.OccurredAt, ActorID: p.ActorID, ActorType: p.ActorType, TenantID: e.TenantID,
		SchoolID: p.SchoolID, Action: p.Action, TargetType: p.TargetType, TargetID: p.TargetID, Result: p.Result,
		Metadata: p.Metadata, Producer: e.Producer}
	if p.Reason != nil {
		entry.Reason = *p.Reason
	}
	if e.TraceID != nil {
		entry.TraceID = *e.TraceID
	}
	err := c.Sink.Record(ctx, entry)
	if errors.Is(err, audit.ErrInvalid) || errors.Is(err, command.ErrAuditTenantMismatch) {
		return outbox.Permanent(err) // dead letters (DLQ_IDENTITY); the tenant mismatch is also logged as a security warning
	}
	return err
}

// AuditSinkOptions are the options of the durable consumer identity.audit_sink on the stream EVT_<PRODUCER> of producer
// (one per producing module): its audit.recorded subject, platform events accepted, the unit of work and DLQ pool of
// module identity. PlatformTx: tenant events are stored through identity_platform too — the only role with INSERT on
// audit.audit_logs (F015-AC-02); under EventScope (identity_app) every tenant entry was dead-lettered.
func AuditSinkOptions(sink AuditSink, uow *entx.UnitOfWork, dlq *sql.DB, js jetstream.JetStream, producer string) outbox.ConsumerOptions {
	return outbox.ConsumerOptions{Module: "identity", Name: AuditSinkName, Stream: natsx.EventStream(producer), Subjects: []string{AuditSinkSubject(producer)},
		Platform: true, PlatformTx: true, UoW: uow, DLQDB: dlq, JS: js, Handler: sink.Handle}
}
