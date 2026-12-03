package consumer

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go/jetstream"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/infrastructure/messaging"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/entx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/outbox"
)

// MatchVoidCompensator is the compensation use case (command.MatchVoidCompensation).
type MatchVoidCompensator interface {
	Compensate(ctx context.Context, tenant uuid.UUID, in command.MatchVoided) error
}

// MatchVoidCompensation is the consumer game.match_void_compensation (F142-AC-21, T034): match.voided of module
// competition (envelope tenant = tenant of the match) becomes the compensating entries of each participant of that tenant;
// a participant of another tenant is never touched here (R8). Idempotent per (void, student) in the use case.
type MatchVoidCompensation struct {
	Compensator MatchVoidCompensator
}

// MatchVoidCompensationOptions returns the outbox consumer options (competition stream, DLQ of module game).
func MatchVoidCompensationOptions(h MatchVoidCompensation, uow *entx.UnitOfWork, dlq *sql.DB, js jetstream.JetStream) outbox.ConsumerOptions {
	return outbox.ConsumerOptions{Module: "game", Name: messaging.MatchVoidCompensationName, Stream: messaging.CompetitionStream,
		Subjects: messaging.CompetitionSubjects(messaging.MatchVoidCompensationEvents), UoW: uow, DLQDB: dlq, JS: js, Handler: h.Handle}
}

type matchVoidedPayload struct {
	VoidID           uuid.UUID  `json:"void_id"`
	MatchID          uuid.UUID  `json:"match_id"`
	CompletedEventID *uuid.UUID `json:"completed_event_id"`
	Participants     []struct {
		StudentID uuid.UUID `json:"student_id"`
		TenantID  uuid.UUID `json:"tenant_id"`
	} `json:"participants"`
}

// MatchVoidedOf maps match.voided to the use case input (exported for tests): the participants of tenant only, once each.
func MatchVoidedOf(e outbox.Envelope, tenant uuid.UUID) (command.MatchVoided, error) {
	var p matchVoidedPayload
	if err := decode(e, &p); err != nil {
		return command.MatchVoided{}, err
	}
	if p.VoidID == uuid.Nil || p.MatchID == uuid.Nil || len(p.Participants) == 0 {
		return command.MatchVoided{}, invalid(e.EventType, "void_id, match_id and participants are required")
	}
	in := command.MatchVoided{EventID: e.EventID, VoidID: p.VoidID, MatchID: p.MatchID}
	if p.CompletedEventID != nil && *p.CompletedEventID != uuid.Nil {
		in.CompletedEventID = p.CompletedEventID
	}
	seen := map[uuid.UUID]bool{}
	for _, pt := range p.Participants {
		if pt.StudentID == uuid.Nil || pt.TenantID != tenant || seen[pt.StudentID] {
			continue
		}
		seen[pt.StudentID] = true
		in.Students = append(in.Students, pt.StudentID)
	}
	return in, nil
}

// Handle implements outbox.Handler.
func (c MatchVoidCompensation) Handle(ctx context.Context, e outbox.Envelope) error {
	if e.TenantID == nil {
		return reject(messaging.MatchVoidCompensationName, invalid(e.EventType, "tenant event expected"))
	}
	in, err := MatchVoidedOf(e, *e.TenantID)
	if err != nil {
		return reject(messaging.MatchVoidCompensationName, err)
	}
	if len(in.Students) == 0 {
		return nil // no participant of this tenant
	}
	return c.Compensator.Compensate(ctx, *e.TenantID, in)
}
