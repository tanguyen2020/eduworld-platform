package consumer

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go/jetstream"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/domain/hub"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/infrastructure/messaging"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/entx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/outbox"
)

// worldAreaItem is content.published.item_type of a world area (F071).
const worldAreaItem = "world_area"

// WorldProjection is the consumer competition.projection_world (F091 T035, payloads owned by F071): the world_area
// block of content.published / content.rolled_back of module game (platform events) keeps ref.world_areas, a
// content.unpublished of a world area marks it inactive, world.area_unlocked (tenant event) keeps ref.area_unlocks.
// Other game content is ignored. The areas, spawn points and grade bands of the hub come from here only (no
// synchronous call on the join path, F091 research R2).
type WorldProjection struct{ P command.WorldProjection }

// WorldProjectionOptions returns its options: platform events of the game stream (content.*) and tenant events
// (world.area_unlocked). A new durable starts at the first event the stream still keeps (DeliverAll).
func WorldProjectionOptions(h WorldProjection, uow *entx.UnitOfWork, dlq *sql.DB, js jetstream.JetStream) outbox.ConsumerOptions {
	return outbox.ConsumerOptions{Module: "competition", Name: messaging.ProjectionWorldName, Stream: messaging.GameStream,
		Subjects: messaging.Subjects("game", messaging.ProjectionWorldEvents), Platform: true, UoW: uow, DLQDB: dlq, JS: js,
		Handler: h.Handle}
}

// worldAreaBlock is the world_area block of the payload (specs/events/payloads/game/content.published.v1).
type worldAreaBlock struct {
	AreaID      string  `json:"area_id"`
	Capacity    int     `json:"capacity"`
	MaxSpeedMPS float64 `json:"max_speed_mps"`
	Bounds      *struct {
		Min []float64 `json:"min"`
		Max []float64 `json:"max"`
	} `json:"bounds"`
	SpawnPoints    map[string][]float64 `json:"spawn_points"`
	Bands          []string             `json:"allowed_grade_bands"`
	RequiresUnlock bool                 `json:"requires_unlock"`
	Status         string               `json:"status"`
}

func vec(v []float64) (hub.Vec3, bool) {
	if len(v) != 3 {
		return hub.Vec3{}, false
	}
	return hub.Vec3{v[0], v[1], v[2]}, true
}

func (b worldAreaBlock) area() (hub.Area, bool) {
	if b.Bounds == nil || (b.Status != "active" && b.Status != "inactive") {
		return hub.Area{}, false
	}
	lo, ok1 := vec(b.Bounds.Min)
	hi, ok2 := vec(b.Bounds.Max)
	if !ok1 || !ok2 {
		return hub.Area{}, false
	}
	a := hub.Area{ID: b.AreaID, Capacity: b.Capacity, MaxSpeedMPS: b.MaxSpeedMPS, Min: lo, Max: hi, Spawns: map[string]hub.Vec3{},
		Bands: b.Bands, RequiresUnlock: b.RequiresUnlock, Active: b.Status == "active"}
	for name, p := range b.SpawnPoints {
		v, ok := vec(p)
		if !ok {
			return hub.Area{}, false
		}
		a.Spawns[name] = v
	}
	return a, true
}

// Handle implements outbox.Handler.
func (c WorldProjection) Handle(ctx context.Context, e outbox.Envelope) error {
	if e.EventType == "world.area_unlocked" {
		return c.unlocked(ctx, e)
	}
	var p struct {
		ItemType   string          `json:"item_type"`
		ItemID     string          `json:"item_id"`
		ReleasedAt time.Time       `json:"released_at"`
		WorldArea  *worldAreaBlock `json:"world_area"`
	}
	if err := decode(e, &p); err != nil {
		return outbox.Permanent(err)
	}
	if p.ItemType != worldAreaItem {
		return nil // quests, mini-games, items…: not a world area
	}
	switch {
	case e.TenantID != nil:
		return outbox.Permanent(invalid(e.EventType, "game content is platform content (tenant_id null)"))
	case p.ReleasedAt.IsZero() || !command.ValidAreaID(p.ItemID):
		return outbox.Permanent(invalid(e.EventType, "item_id and released_at"))
	}
	version := p.ReleasedAt.UTC().UnixMicro()
	if e.EventType == "content.unpublished" {
		ok, err := c.P.Withdrawn(ctx, p.ItemID, version)
		return c.result(e, ok, err)
	}
	if p.WorldArea == nil || p.WorldArea.AreaID != p.ItemID {
		return outbox.Permanent(invalid(e.EventType, "a world_area block of item_id"))
	}
	a, ok := p.WorldArea.area()
	if !ok {
		return outbox.Permanent(invalid(e.EventType, "world_area bounds/spawn_points/status"))
	}
	applied, err := c.P.Area(ctx, a, version)
	return c.result(e, applied, err)
}

func (c WorldProjection) unlocked(ctx context.Context, e outbox.Envelope) error {
	var p struct {
		StudentID  uuid.UUID `json:"student_id"`
		AreaID     string    `json:"area_id"`
		UnlockedAt time.Time `json:"unlocked_at"`
	}
	if err := decode(e, &p); err != nil {
		return outbox.Permanent(err)
	}
	tenant, err := envTenant(e)
	if err != nil {
		return outbox.Permanent(err)
	}
	ok, err := c.P.Unlocked(ctx, tenant, p.StudentID, p.AreaID, p.UnlockedAt)
	if err == nil {
		return classify("area_unlocks", e, ok, nil)
	}
	return c.result(e, ok, err)
}

func (WorldProjection) result(e outbox.Envelope, applied bool, err error) error {
	if errors.Is(err, command.ErrWorldArea) {
		return outbox.Permanent(err)
	}
	return classify("world_areas", e, applied, err)
}
