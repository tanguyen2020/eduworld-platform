package write

import (
	"context"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/gamecatalog"
)

// GameCatalogProjector writes the school catalog of the quests and mini-games of module game (F041 T049): only the
// command ProjectGameCatalog, called by the consumers learning.game_activity_catalog and
// learning.game_activity_assignments, uses it.
type GameCatalogProjector interface {
	// SetGameCatalogEntry stores the released state of an item (ref.game_activity_catalog, platform scope) unless a newer
	// event already did (applied = false).
	SetGameCatalogEntry(ctx context.Context, e gamecatalog.Entry, sourceVersion int64) (bool, error)
	// SetGameActivityAssignment stores the assignment of an item to the tenant of the scope (ref.game_activities, RLS)
	// unless a newer event already did (applied = false).
	SetGameActivityAssignment(ctx context.Context, a gamecatalog.Assignment, sourceVersion int64) (bool, error)
}
