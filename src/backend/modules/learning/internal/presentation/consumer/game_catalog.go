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
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/gamecatalog"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/infrastructure/messaging"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/infrastructure/observability"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/entx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/outbox"
)

// GameActivityCatalog is the consumer learning.game_activity_catalog (F041 T049, OQ F041-2): the platform release
// events of module game for a quest or mini-game config — content.published / content.rolled_back with their catalog
// block (F078-AC-22), content.unpublished — keep ref.game_activity_catalog; other item types are ignored. A replayed
// event applies nothing (pkg/outbox.Consumer per event_id, source_version per item).
type GameActivityCatalog struct {
	Project command.ProjectGameCatalogHandler
}

// GameActivityCatalogOptions returns the outbox consumer options (platform events of the game stream only).
func GameActivityCatalogOptions(h GameActivityCatalog, uow *entx.UnitOfWork, dlq *sql.DB, js jetstream.JetStream) outbox.ConsumerOptions {
	return outbox.ConsumerOptions{Module: "learning", Name: messaging.GameActivityCatalogName, Stream: messaging.GameStream,
		Subjects: messaging.GameActivityCatalogSubjects(), Platform: true, UoW: uow, DLQDB: dlq, JS: js, Handler: h.Handle}
}

// Handle implements outbox.Handler.
func (c GameActivityCatalog) Handle(ctx context.Context, e outbox.Envelope) error {
	reject := func(why string) error {
		observability.ConsumerRejected().WithLabelValues(messaging.GameActivityCatalogName, "invalid_payload").Inc()
		return outbox.Permanent(invalid(e.EventType, why))
	}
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
				En string `json:"en"`
			} `json:"title"`
			GradeLevels  []int       `json:"grade_levels"`
			SubjectID    *uuid.UUID  `json:"subject_id"`
			ObjectiveIDs []uuid.UUID `json:"objective_ids"`
			Minutes      *int        `json:"estimated_minutes"`
			ThumbnailURL *string     `json:"thumbnail_url"`
		} `json:"catalog"`
	}
	if err := json.Unmarshal(e.Payload, &p); err != nil || p.ItemType == "" {
		return reject("item_type is required")
	}
	if !gamecatalog.IsItemType(p.ItemType) {
		return nil // areas, rewards, challenges…: not in the school catalog
	}
	id, err := uuid.Parse(p.ItemID)
	if err != nil && p.ConfigID != nil {
		id, err = *p.ConfigID, nil
	}
	if err != nil || e.TenantID != nil {
		return reject("a platform item with a UUID item_id is required")
	}
	entry := gamecatalog.Entry{ItemType: p.ItemType, ItemID: id}
	switch e.EventType {
	case "content.unpublished":
	case "content.published", "content.rolled_back":
		if p.Catalog == nil || p.ToVersionID == nil {
			return reject("a released quest or mini-game config needs to_version_id and its catalog block")
		}
		entry.Published, entry.VersionID, entry.Version = true, p.ToVersionID, p.ToVersion
		entry.TitleVi, entry.TitleEn = p.Catalog.Title.Vi, p.Catalog.Title.En
		entry.GradeLevels, entry.ObjectiveIDs, entry.SubjectID, entry.Minutes = p.Catalog.GradeLevels, p.Catalog.ObjectiveIDs,
			p.Catalog.SubjectID, p.Catalog.Minutes
		if p.Catalog.ThumbnailURL != nil {
			entry.ThumbnailURL = *p.Catalog.ThumbnailURL
		}
	default:
		return nil
	}
	_, err = c.Project.Release(ctx, entry, p.ReleasedAt)
	if errors.Is(err, gamecatalog.ErrInvalid) {
		return reject(err.Error())
	}
	return err
}

// GameActivityAssignments is the consumer learning.game_activity_assignments (F041 T049, OQ F041-2): tenant_data.assigned
// and tenant_data.unassigned of module identity for a quest or mini-game config of module game (owner_module game) keep
// the assignment row of the tenant of the event in ref.game_activities (TenantScope, RLS); other resources are
// ignored. A replayed event applies nothing (per event_id, source_version per row).
type GameActivityAssignments struct {
	Project command.ProjectGameCatalogHandler
}

// GameActivityAssignmentsOptions returns the outbox consumer options (tenant events of the identity stream).
func GameActivityAssignmentsOptions(h GameActivityAssignments, uow *entx.UnitOfWork, dlq *sql.DB, js jetstream.JetStream) outbox.ConsumerOptions {
	return outbox.ConsumerOptions{Module: "learning", Name: messaging.GameActivityAssignmentsName, Stream: messaging.ProjectionIdentityStream,
		Subjects: messaging.GameActivityAssignmentsSubjects(), UoW: uow, DLQDB: dlq, JS: js, Handler: h.Handle}
}

// Handle implements outbox.Handler.
func (c GameActivityAssignments) Handle(ctx context.Context, e outbox.Envelope) error {
	reject := func(why string) error {
		observability.ConsumerRejected().WithLabelValues(messaging.GameActivityAssignmentsName, "invalid_payload").Inc()
		return outbox.Permanent(invalid(e.EventType, why))
	}
	var p struct {
		ResourceType string    `json:"resource_type"`
		ResourceID   uuid.UUID `json:"resource_id"`
		TenantID     uuid.UUID `json:"tenant_id"`
		OwnerModule  string    `json:"owner_module"`
	}
	if err := json.Unmarshal(e.Payload, &p); err != nil {
		return reject("a tenant_data payload is required")
	}
	assigned := e.EventType == "tenant_data.assigned"
	if !assigned && e.EventType != "tenant_data.unassigned" {
		return nil
	}
	a, ok, err := gamecatalog.AssignmentOf(p.OwnerModule, p.ResourceType, p.ResourceID, assigned)
	if err != nil {
		return reject(err.Error())
	}
	if !ok {
		return nil // learning, competition, chat resources and other game resources
	}
	// The envelope tenant is the scope of the transaction; a payload naming another tenant is refused (F003-AC-20).
	if e.TenantID == nil || *e.TenantID != p.TenantID {
		return reject("the payload tenant_id differs from the envelope tenant")
	}
	_, err = c.Project.Assign(ctx, a, e.OccurredAt)
	if errors.Is(err, gamecatalog.ErrInvalid) {
		return reject(err.Error())
	}
	return err
}
