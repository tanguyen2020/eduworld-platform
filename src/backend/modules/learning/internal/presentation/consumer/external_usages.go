package consumer

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go/jetstream"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/externalusage"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/infrastructure/messaging"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/infrastructure/observability"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/entx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/outbox"
)

// contentRefPayload is one content_refs[] item of game content.published and competition competition_config.published.
type contentRefPayload struct {
	ContentType string    `json:"content_type"`
	ContentID   uuid.UUID `json:"content_id"`
	Version     *int      `json:"version"`
}

func toContentRefs(in []contentRefPayload) []externalusage.ContentRef {
	out := make([]externalusage.ContentRef, len(in))
	for i, r := range in {
		out[i] = externalusage.ContentRef{ContentType: r.ContentType, ContentID: r.ContentID, Version: r.Version}
	}
	return out
}

// applyExternalUsage runs the command and maps a refused release to a permanent failure (DLQ_LEARNING at once).
func applyExternalUsage(ctx context.Context, h command.ProjectExternalUsagesHandler, name, eventType string, r externalusage.Release, at time.Time) error {
	_, err := h.Apply(ctx, r, at)
	if errors.Is(err, externalusage.ErrInvalid) {
		observability.ConsumerRejected().WithLabelValues(name, "invalid_payload").Inc()
		return outbox.Permanent(invalid(eventType, err.Error()))
	}
	return err
}

// ExternalUsagesGame is the consumer learning.external_usages_game (F078 T040 learning side, OQ F054-3): the platform
// release events of module game (content.published, content.rolled_back, content.unpublished) of a quest, mini-game
// config or challenge move the head of the referrer in content.external_usages; content.published also stores the
// content_refs[] of its version. Other item types are ignored. A replayed event applies nothing (pkg/outbox.Consumer
// per event_id, insert-only rows and source_version per head, TC-SVC-003).
type ExternalUsagesGame struct {
	Project command.ProjectExternalUsagesHandler
}

// ExternalUsagesGameOptions returns the outbox consumer options (platform events of the game stream only).
func ExternalUsagesGameOptions(h ExternalUsagesGame, uow *entx.UnitOfWork, dlq *sql.DB, js jetstream.JetStream) outbox.ConsumerOptions {
	return outbox.ConsumerOptions{Module: "learning", Name: messaging.ExternalUsagesGameName, Stream: messaging.GameStream,
		Subjects: messaging.ExternalUsagesGameSubjects(), Platform: true, UoW: uow, DLQDB: dlq, JS: js, Handler: h.Handle}
}

// Handle implements outbox.Handler.
func (c ExternalUsagesGame) Handle(ctx context.Context, e outbox.Envelope) error {
	var p struct {
		ItemType    string     `json:"item_type"`
		ItemID      string     `json:"item_id"`
		ConfigID    *uuid.UUID `json:"config_id"`
		ToVersionID *uuid.UUID `json:"to_version_id"`
		ToVersion   *int       `json:"to_version"`
		ReleasedAt  time.Time  `json:"released_at"`
		Catalog     *struct {
			Title struct {
				Vi string `json:"vi"`
			} `json:"title"`
		} `json:"catalog"`
		ContentRefs []contentRefPayload `json:"content_refs"`
	}
	if err := json.Unmarshal(e.Payload, &p); err != nil || p.ItemType == "" {
		observability.ConsumerRejected().WithLabelValues(messaging.ExternalUsagesGameName, "invalid_payload").Inc()
		return outbox.Permanent(invalid(e.EventType, "item_type is required"))
	}
	refType, ok := externalusage.RefTypeOfGameItem(p.ItemType)
	if !ok {
		return nil // areas, rewards, shop items…: not listed as usages (spec F078)
	}
	refID, err := uuid.Parse(p.ItemID)
	if err != nil && p.ConfigID != nil {
		refID, err = *p.ConfigID, nil
	}
	if err != nil || e.TenantID != nil {
		observability.ConsumerRejected().WithLabelValues(messaging.ExternalUsagesGameName, "invalid_payload").Inc()
		return outbox.Permanent(invalid(e.EventType, "a platform item with a UUID item_id is required"))
	}
	r := externalusage.Release{RefType: refType, RefID: refID}
	if p.Catalog != nil {
		r.Title = p.Catalog.Title.Vi
	}
	switch e.EventType {
	case "content.unpublished": // the head is emptied; the stored versions stay (pinned plays keep their version)
	case "content.published":
		r.VersionID, r.Version, r.HasRefs, r.Refs = p.ToVersionID, p.ToVersion, true, toContentRefs(p.ContentRefs)
		if r.VersionID == nil {
			return c.reject(e.EventType, "to_version_id is required")
		}
	case "content.rolled_back": // the target version was projected when it was published
		r.VersionID, r.Version = p.ToVersionID, p.ToVersion
		if r.VersionID == nil {
			return c.reject(e.EventType, "to_version_id is required")
		}
	default:
		return nil
	}
	return applyExternalUsage(ctx, c.Project, messaging.ExternalUsagesGameName, e.EventType, r, p.ReleasedAt)
}

func (c ExternalUsagesGame) reject(eventType, why string) error {
	observability.ConsumerRejected().WithLabelValues(messaging.ExternalUsagesGameName, "invalid_payload").Inc()
	return outbox.Permanent(invalid(eventType, why))
}

// ExternalUsagesCompetition is the consumer learning.external_usages_competition (F108 T034, OQ F054-3): the platform
// event competition_config.published moves the head of the competition config (publish, rollback: its version and
// content_refs[]; unpublish: empty) in content.external_usages with ref_type competition. The configs of this release
// reference no learning content, so content_refs[] is empty until a config type does (the head still follows).
type ExternalUsagesCompetition struct {
	Project command.ProjectExternalUsagesHandler
}

// ExternalUsagesCompetitionOptions returns the outbox consumer options (platform events of the competition stream only).
func ExternalUsagesCompetitionOptions(h ExternalUsagesCompetition, uow *entx.UnitOfWork, dlq *sql.DB, js jetstream.JetStream) outbox.ConsumerOptions {
	return outbox.ConsumerOptions{Module: "learning", Name: messaging.ExternalUsagesCompetitionName, Stream: messaging.CompetitionStream,
		Subjects: messaging.ExternalUsagesCompetitionSubjects(), Platform: true, UoW: uow, DLQDB: dlq, JS: js, Handler: h.Handle}
}

// Handle implements outbox.Handler.
func (c ExternalUsagesCompetition) Handle(ctx context.Context, e outbox.Envelope) error {
	var p struct {
		ConfigID        uuid.UUID           `json:"config_id"`
		Code            string              `json:"code"`
		ConfigVersionID *uuid.UUID          `json:"config_version_id"`
		Version         *int                `json:"version"`
		Action          string              `json:"action"`
		ContentRefs     []contentRefPayload `json:"content_refs"`
	}
	reject := func(why string) error {
		observability.ConsumerRejected().WithLabelValues(messaging.ExternalUsagesCompetitionName, "invalid_payload").Inc()
		return outbox.Permanent(invalid(e.EventType, why))
	}
	if err := json.Unmarshal(e.Payload, &p); err != nil || e.TenantID != nil {
		return reject("a platform competition_config.published payload is required")
	}
	r := externalusage.Release{RefType: externalusage.RefCompetition, RefID: p.ConfigID, Title: p.Code}
	switch p.Action {
	case "publish", "rollback":
		if p.ConfigVersionID == nil {
			return reject("config_version_id is required for " + p.Action)
		}
		r.VersionID, r.Version, r.HasRefs, r.Refs = p.ConfigVersionID, p.Version, true, toContentRefs(p.ContentRefs)
	case "unpublish":
	default:
		return reject("unknown action " + p.Action)
	}
	// The release time orders the events of one config (the payload has effective_from, which may lie in the future).
	return applyExternalUsage(ctx, c.Project, messaging.ExternalUsagesCompetitionName, e.EventType, r, e.OccurredAt)
}
