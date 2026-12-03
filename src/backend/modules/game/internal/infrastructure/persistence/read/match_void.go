package read

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/application/port/read"
)

// MatchVoids implements read.MatchVoidReadModel on game.match_void_compensations (T, F142).
type MatchVoids struct{}

var _ read.MatchVoidReadModel = MatchVoids{}

// Compensation implements read.MatchVoidReadModel.
func (MatchVoids) Compensation(ctx context.Context, tenant, void uuid.UUID) (read.MatchVoidSummary, error) {
	var out read.MatchVoidSummary
	t, err := tx(ctx)
	if err != nil {
		return out, err
	}
	var at sql.NullTime
	// tenancyguard:ok tenant table game.match_void_compensations: explicit tenant_id + deleted_at IS NULL (RLS as well)
	err = t.QueryRowContext(ctx, `SELECT count(*), coalesce(sum(xp_entries), 0), coalesce(sum(season_point_entries), 0),
			coalesce(sum(event_point_entries), 0), max(processed_at)
		FROM game.match_void_compensations WHERE tenant_id = $1 AND void_id = $2 AND deleted_at IS NULL`, tenant, void).
		Scan(&out.Students, &out.XPEntries, &out.SeasonPointEntries, &out.EventPointEntries, &at)
	if err != nil {
		return out, fmt.Errorf("match void: compensation summary: %w", err)
	}
	if at.Valid {
		ts := at.Time.UTC()
		out.ProcessedAt = &ts
	}
	return out, nil
}
