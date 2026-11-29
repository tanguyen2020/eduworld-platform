package consumer

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go/jetstream"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/entx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/natsx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/outbox"
)

// DefaultAssignmentsOptions are the options of the durable consumer identity.tenant_default_assignments on EVT_IDENTITY.
// PlatformTx: tenant.created carries the new tenant, so under EventScope the consumer transaction used identity_app, which
// has no privilege on platform.tenant_default_assignments (only identity_platform, F045); ApplyDefaultAssignments is a
// platform command (SystemPlatformScope, on behalf of the System Admin of each default) and its unit of work joins the
// consumer transaction. Fix 2026-11-29: 3 dead letters "permission denied for table tenant_default_assignments".
func DefaultAssignmentsOptions(c DefaultAssignments, uow *entx.UnitOfWork, dlq *sql.DB, js jetstream.JetStream) outbox.ConsumerOptions {
	return outbox.ConsumerOptions{Module: "identity", Name: DefaultAssignmentsName, Stream: natsx.EventStream("identity"),
		Subjects: DefaultAssignmentsSubjects, Platform: true, PlatformTx: true, UoW: uow, DLQDB: dlq, JS: js, Handler: c.Handle}
}

// DefaultAssignmentsName is the durable consumer assigning the default platform resources to a new tenant
// (F045-AC-11).
const DefaultAssignmentsName = "identity.tenant_default_assignments"

// DefaultAssignmentsSubjects are the events it handles.
var DefaultAssignmentsSubjects = []string{"ew.evt.identity.tenant.created"}

// DefaultAssignments dispatches tenant.created to ApplyDefaultAssignments.
type DefaultAssignments struct {
	Apply command.ApplyDefaultAssignments
}

type tenantCreated struct {
	TenantID uuid.UUID `json:"tenant_id"`
}

// Handle implements outbox.Handler.
func (c DefaultAssignments) Handle(ctx context.Context, e outbox.Envelope) error {
	if e.EventType != "tenant.created" {
		return outbox.Permanent(fmt.Errorf("unexpected event %s", e.EventType))
	}
	var p tenantCreated
	if err := json.Unmarshal(e.Payload, &p); err != nil || p.TenantID == uuid.Nil {
		return outbox.Permanent(fmt.Errorf("%s: invalid payload", e.EventType))
	}
	_, err := c.Apply.Handle(ctx, p.TenantID, e.EventID, e.OccurredAt)
	return err
}
