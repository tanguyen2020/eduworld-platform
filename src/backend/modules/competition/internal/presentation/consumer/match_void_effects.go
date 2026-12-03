package consumer

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go/jetstream"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/infrastructure/messaging"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/entx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/outbox"
)

// ChainRecomputer is command.Recompute.Void.
type ChainRecomputer func(ctx context.Context, tenant, void uuid.UUID) (int, error)

// MatchVoidEffects is the consumer competition.match_void_effects (worker events, F142 T027): match.voided → the recompute
// of every pending rating key of the void (rating_recomputes written by ApproveMatchVoid). A redelivered event finds the
// rows done and writes nothing (F142-AC-17); a failure is redelivered, and the job rating-recompute-retry takes over the
// rows still pending.
type MatchVoidEffects struct{ H ChainRecomputer }

// MatchVoidEffectsOptions returns its options.
func MatchVoidEffectsOptions(h MatchVoidEffects, uow *entx.UnitOfWork, dlq *sql.DB, js jetstream.JetStream) outbox.ConsumerOptions {
	return outbox.ConsumerOptions{Module: "competition", Name: messaging.MatchVoidEffectsName, Stream: messaging.CompetitionStream,
		Subjects: messaging.Subjects("competition", messaging.MatchVoidedEvents), UoW: uow, DLQDB: dlq, JS: js, Handler: h.Handle}
}

// Handle implements outbox.Handler.
func (c MatchVoidEffects) Handle(ctx context.Context, e outbox.Envelope) error {
	if e.EventType != "match.voided" {
		return nil
	}
	var p struct {
		VoidID uuid.UUID `json:"void_id"`
		Rated  bool      `json:"rated"`
	}
	if err := decode(e, &p); err != nil {
		return outbox.Permanent(err)
	}
	if p.VoidID == uuid.Nil {
		return outbox.Permanent(invalid(e.EventType, "void_id"))
	}
	if !p.Rated {
		return nil // no rating changed with the match: nothing to recompute
	}
	tenant, err := envTenant(e)
	if err != nil {
		return outbox.Permanent(err)
	}
	_, err = c.H(ctx, tenant, p.VoidID)
	return err
}
