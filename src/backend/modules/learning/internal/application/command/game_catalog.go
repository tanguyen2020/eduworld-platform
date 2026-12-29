package command

import (
	"context"
	"fmt"
	"time"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/gamecatalog"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/observability"
)

// ProjectGameCatalogHandler is the typed interface of the command (ADR-0087).
type ProjectGameCatalogHandler interface {
	Release(ctx context.Context, e gamecatalog.Entry, at time.Time) (bool, error)
	Assign(ctx context.Context, a gamecatalog.Assignment, at time.Time) (bool, error)
}

// ProjectGameCatalog keeps the school catalog of the quests and mini-games of module game (F041 T049, F041-AC-30,
// OQ F041-2): Release follows the release pointer of an item (content.published / content.rolled_back with its catalog
// block, content.unpublished) in ref.game_activity_catalog under the PlatformScope of learning.game_activity_catalog;
// Assign follows tenant_data.assigned / tenant_data.unassigned in ref.game_activities under the TenantScope of the
// event (learning.game_activity_assignments). An older event never overwrites a newer one (source_version = event time
// in microseconds); an entry the rules refuse returns gamecatalog.ErrInvalid (dead-lettered).
type ProjectGameCatalog struct {
	Store write.GameCatalogProjector
}

var _ ProjectGameCatalogHandler = ProjectGameCatalog{}

// Release implements ProjectGameCatalogHandler.
func (h ProjectGameCatalog) Release(ctx context.Context, e gamecatalog.Entry, at time.Time) (applied bool, err error) {
	ctx, done := observability.UseCase(ctx, "learning.command.ProjectGameCatalogRelease")
	defer func() { done(err) }()
	if at.IsZero() {
		return false, fmt.Errorf("%w: the release time is required", gamecatalog.ErrInvalid)
	}
	if e, err = gamecatalog.Normalize(e); err != nil {
		return false, err
	}
	return h.Store.SetGameCatalogEntry(ctx, e, at.UTC().UnixMicro())
}

// Assign implements ProjectGameCatalogHandler.
func (h ProjectGameCatalog) Assign(ctx context.Context, a gamecatalog.Assignment, at time.Time) (applied bool, err error) {
	ctx, done := observability.UseCase(ctx, "learning.command.ProjectGameActivityAssignment")
	defer func() { done(err) }()
	if at.IsZero() {
		return false, fmt.Errorf("%w: the event time is required", gamecatalog.ErrInvalid)
	}
	if !gamecatalog.IsItemType(a.ItemType) {
		return false, fmt.Errorf("%w: item_type %q is not a catalog type", gamecatalog.ErrInvalid, a.ItemType)
	}
	return h.Store.SetGameActivityAssignment(ctx, a, at.UTC().UnixMicro())
}
