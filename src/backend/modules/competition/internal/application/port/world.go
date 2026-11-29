package port

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/domain/hub"
)

// WorldProjectionWriter writes the projections of the world areas of module game (F071 → F091 T035): ref.world_areas
// (global platform content, competition_platform) and ref.area_unlocks (tenant rows). Consumers only
// (DATABASE_DESIGN §2.17); each write applies a newer source_version only and never deletes a row.
type WorldProjectionWriter interface {
	// WorldArea upserts the runtime data of an area (content.published / content.rolled_back).
	WorldArea(ctx context.Context, a hub.Area, version int64) (bool, error)
	// WorldAreaInactive marks an area withdrawn (content.unpublished): status inactive, the row is kept.
	WorldAreaInactive(ctx context.Context, area string, version int64) (bool, error)
	// AreaUnlocked records world.area_unlocked of a student of tenant (one row per student and area).
	AreaUnlocked(ctx context.Context, tenant, student uuid.UUID, area string, at time.Time) (bool, error)
}
