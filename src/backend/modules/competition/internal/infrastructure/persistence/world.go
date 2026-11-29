package persistence

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/domain/hub"
)

// WorldRefs writes ref.world_areas (global platform content: the transaction of the platform scope, role
// competition_platform — competition_app may only read it) and ref.area_unlocks (event TenantScope, RLS) from the
// world events of module game (F091 T035).
type WorldRefs struct{}

var _ port.WorldProjectionWriter = WorldRefs{}

// WorldArea implements port.WorldProjectionWriter: newer source_version only.
func (WorldRefs) WorldArea(ctx context.Context, a hub.Area, version int64) (bool, error) {
	b, err := json.Marshal(bounds{Min: a.Min, Max: a.Max})
	if err != nil {
		return false, err
	}
	spawns := a.Spawns
	if spawns == nil {
		spawns = map[string]hub.Vec3{}
	}
	s, err := json.Marshal(spawns)
	if err != nil {
		return false, err
	}
	bands, err := json.Marshal(a.Bands)
	if err != nil {
		return false, err
	}
	status := "inactive"
	if a.Active {
		status = "active"
	}
	// tenancyguard:ok ref.world_areas is global platform content (G): no tenant_id, no deleted_at (status mirrors the source)
	ok, err := exec(ctx, `INSERT INTO ref.world_areas AS w (area_id, capacity, max_speed_mps, bounds, spawn_points, allowed_grade_bands,
		requires_unlock, status, source_version)
		VALUES ($1, $2, $3, $4::jsonb, $5::jsonb, ARRAY(SELECT jsonb_array_elements_text($6::jsonb))::varchar(64)[], $7, $8, $9)
		ON CONFLICT (area_id) DO UPDATE SET capacity = $2, max_speed_mps = $3, bounds = $4::jsonb, spawn_points = $5::jsonb,
			allowed_grade_bands = ARRAY(SELECT jsonb_array_elements_text($6::jsonb))::varchar(64)[], requires_unlock = $7, status = $8,
			source_version = $9
		WHERE w.source_version < $9`, a.ID, a.Capacity, a.MaxSpeedMPS, string(b), string(s), string(bands), a.RequiresUnlock, status, version)
	if err != nil {
		return false, fmt.Errorf("ref world_areas: upsert: %w", err)
	}
	return ok, nil
}

// WorldAreaInactive implements port.WorldProjectionWriter: an unknown area has nothing to withdraw.
func (WorldRefs) WorldAreaInactive(ctx context.Context, area string, version int64) (bool, error) {
	// tenancyguard:ok ref.world_areas is global platform content (G): no tenant_id, no deleted_at (status mirrors the source)
	ok, err := exec(ctx, `UPDATE ref.world_areas SET status = 'inactive', source_version = $2 WHERE area_id = $1 AND source_version < $2`,
		area, version)
	if err != nil {
		return false, fmt.Errorf("ref world_areas: withdraw: %w", err)
	}
	return ok, nil
}

// AreaUnlocked implements port.WorldProjectionWriter (an unlock is never taken back: first one kept).
func (WorldRefs) AreaUnlocked(ctx context.Context, tenant, student uuid.UUID, area string, at time.Time) (bool, error) {
	// tenancyguard:ok projection insert under the event TenantScope (RLS on tenant_id; ref.* has no deleted_at, rule 2)
	ok, err := exec(ctx, `INSERT INTO ref.area_unlocks (tenant_id, student_id, area_id, unlocked_at, source_version)
		VALUES ($1, $2, $3, $4, $5) ON CONFLICT (student_id, area_id) DO NOTHING`, tenant, student, area, at, at.UnixMicro())
	if err != nil {
		return false, fmt.Errorf("ref area_unlocks: insert: %w", err)
	}
	return ok, nil
}
