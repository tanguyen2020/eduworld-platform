package command

import (
	"context"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/domain/hub"
)

// ErrWorldArea is a world area block the projection refuses (schema of game/content.published.v1 world_area): retrying
// cannot fix it (DLQ at once).
var ErrWorldArea = errors.New("world area: invalid runtime data")

// areaIDRe is the area_id of module game (F071, specs/events/payloads/game/content.published.v1).
var areaIDRe = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)?$`)

// Limits of the world_area block (payload schema, ref.world_areas checks).
const (
	maxAreaCapacity = 40
	maxAreaSpeed    = 50
	maxSpawnPoints  = 50
	maxGradeBands   = 4
	maxIDLen        = 64
)

var gradeBands = []string{"g1_3", "g4_5", "g6_7", "g8_9"}

// ValidAreaID reports an area_id of module game.
func ValidAreaID(id string) bool { return len(id) <= maxIDLen && areaIDRe.MatchString(id) }

// WorldProjection applies the world events of module game to ref.world_areas and ref.area_unlocks (F091 T035, owner
// of the payloads F071), inside the transaction the consumer opened (platform scope for the content events, event
// TenantScope for world.area_unlocked).
type WorldProjection struct {
	Refs port.WorldProjectionWriter
}

// Area applies content.published / content.rolled_back (item_type = world_area): the runtime block of the released
// version, ordered by released_at (version).
func (p WorldProjection) Area(ctx context.Context, a hub.Area, version int64) (bool, error) {
	if err := checkArea(a); err != nil {
		return false, err
	}
	return p.Refs.WorldArea(ctx, a, version)
}

// Withdrawn applies content.unpublished (item_type = world_area): the area is closed to new joins (NOT_FOUND).
func (p WorldProjection) Withdrawn(ctx context.Context, area string, version int64) (bool, error) {
	if !ValidAreaID(area) {
		return false, fmt.Errorf("%w: area_id", ErrWorldArea)
	}
	return p.Refs.WorldAreaInactive(ctx, area, version)
}

// Unlocked applies world.area_unlocked of a student of tenant.
func (p WorldProjection) Unlocked(ctx context.Context, tenant, student uuid.UUID, area string, at time.Time) (bool, error) {
	if tenant == uuid.Nil || student == uuid.Nil || !ValidAreaID(area) || at.IsZero() {
		return false, fmt.Errorf("%w: student_id, area_id, unlocked_at", ErrWorldArea)
	}
	return p.Refs.AreaUnlocked(ctx, tenant, student, area, at.UTC())
}

func finite(v hub.Vec3) bool {
	for _, c := range v {
		if math.IsNaN(c) || math.IsInf(c, 0) {
			return false
		}
	}
	return true
}

func checkArea(a hub.Area) error {
	switch {
	case !ValidAreaID(a.ID):
		return fmt.Errorf("%w: area_id", ErrWorldArea)
	case a.Capacity < 1 || a.Capacity > maxAreaCapacity:
		return fmt.Errorf("%w: capacity", ErrWorldArea)
	case !(a.MaxSpeedMPS > 0) || a.MaxSpeedMPS > maxAreaSpeed:
		return fmt.Errorf("%w: max_speed_mps", ErrWorldArea)
	case !finite(a.Min) || !finite(a.Max) || a.Min[0] > a.Max[0] || a.Min[1] > a.Max[1] || a.Min[2] > a.Max[2]:
		return fmt.Errorf("%w: bounds", ErrWorldArea)
	case len(a.Spawns) > maxSpawnPoints:
		return fmt.Errorf("%w: spawn_points", ErrWorldArea)
	case len(a.Bands) < 1 || len(a.Bands) > maxGradeBands:
		return fmt.Errorf("%w: allowed_grade_bands", ErrWorldArea)
	}
	for name, at := range a.Spawns {
		if name == "" || len(name) > maxIDLen || !finite(at) {
			return fmt.Errorf("%w: spawn_points", ErrWorldArea)
		}
	}
	seen := map[string]bool{}
	for _, b := range a.Bands {
		if !slices.Contains(gradeBands, b) || seen[b] {
			return fmt.Errorf("%w: allowed_grade_bands", ErrWorldArea)
		}
		seen[b] = true
	}
	return nil
}
