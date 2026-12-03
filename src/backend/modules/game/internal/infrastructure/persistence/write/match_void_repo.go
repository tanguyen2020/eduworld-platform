package write

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/application/port/write"
)

// MatchVoidRepo implements write.MatchVoidStore on gamification.xp_ledger, game.season_point_ledger,
// game.event_point_ledger (append-only, read only here) and game.match_void_compensations (F142). Explicit SQL: tenant_id
// in every condition (RLS as well) and deleted_at IS NULL on the T table (AGENTS R27).
type MatchVoidRepo struct{}

var _ write.MatchVoidStore = MatchVoidRepo{}

// Compensated implements write.MatchVoidStore.
func (MatchVoidRepo) Compensated(ctx context.Context, tenant, void, student uuid.UUID) (bool, error) {
	t, err := tx(ctx)
	if err != nil {
		return false, err
	}
	var ok bool
	// tenancyguard:ok tenant table game.match_void_compensations: explicit tenant_id + deleted_at IS NULL (RLS as well)
	err = t.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM game.match_void_compensations WHERE tenant_id = $1 AND void_id = $2
		AND student_id = $3 AND deleted_at IS NULL)`, tenant, void, student).Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("match void: compensated: %w", err)
	}
	return ok, nil
}

// MatchXPEntries implements write.MatchVoidStore.
func (MatchVoidRepo) MatchXPEntries(ctx context.Context, tenant, student, match uuid.UUID) ([]write.XpEntry, error) {
	t, err := tx(ctx)
	if err != nil {
		return nil, err
	}
	// tenancyguard:ok append-only tenant table gamification.xp_ledger (no deleted_at): explicit tenant_id (RLS as well)
	rows, err := t.QueryContext(ctx, `SELECT xp_entry_id, school_id, amount, source_type, source_code, created_at FROM gamification.xp_ledger
		WHERE tenant_id = $1 AND student_id = $2 AND source_id = $3 AND reason_code = 'reward' AND amount > 0
		ORDER BY created_at, xp_entry_id`, tenant, student, match)
	if err != nil {
		return nil, fmt.Errorf("match void: xp entries: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []write.XpEntry
	for rows.Next() {
		e := write.XpEntry{TenantID: tenant, StudentID: student, SourceID: match, ReasonCode: write.ReasonReward}
		var school uuid.NullUUID
		if err := rows.Scan(&e.ID, &school, &e.Amount, &e.SourceType, &e.SourceCode, &e.At); err != nil {
			return nil, fmt.Errorf("match void: xp entry: %w", err)
		}
		if school.Valid {
			e.SchoolID = &school.UUID
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func matchPoints(ctx context.Context, table, refCol string, tenant, student, completed uuid.UUID) ([]write.PointEntry, error) {
	t, err := tx(ctx)
	if err != nil {
		return nil, err
	}
	// tenancyguard:ok append-only ledger of the tenant (TA, no deleted_at): explicit tenant_id; table name from a closed set
	rows, err := t.QueryContext(ctx, fmt.Sprintf(`SELECT entry_id, %s, delta, earned_on FROM game.%s
		WHERE tenant_id = $1 AND student_id = $2 AND source_code = $3 AND source_event_id = $4 AND delta > 0 ORDER BY entry_id`, refCol, table),
		tenant, student, write.PointSourceMatchCompleted, completed)
	if err != nil {
		return nil, fmt.Errorf("match void: %s: %w", table, err)
	}
	defer func() { _ = rows.Close() }()
	var out []write.PointEntry
	for rows.Next() {
		e := write.PointEntry{TenantID: tenant, StudentID: student, SourceCode: write.PointSourceMatchCompleted, SourceEventID: completed}
		var day time.Time
		if err := rows.Scan(&e.ID, &e.Ref, &e.Delta, &day); err != nil {
			return nil, fmt.Errorf("match void: %s row: %w", table, err)
		}
		e.Day = day
		out = append(out, e)
	}
	return out, rows.Err()
}

// MatchSeasonPoints implements write.MatchVoidStore.
func (MatchVoidRepo) MatchSeasonPoints(ctx context.Context, tenant, student, completed uuid.UUID) ([]write.PointEntry, error) {
	return matchPoints(ctx, "season_point_ledger", "season_id", tenant, student, completed)
}

// MatchEventPoints implements write.MatchVoidStore.
func (MatchVoidRepo) MatchEventPoints(ctx context.Context, tenant, student, completed uuid.UUID) ([]write.PointEntry, error) {
	return matchPoints(ctx, "event_point_ledger", "event_run_id", tenant, student, completed)
}

// InsertCompensation implements write.MatchVoidStore.
func (MatchVoidRepo) InsertCompensation(ctx context.Context, r write.MatchVoidCompensationRow) (bool, error) {
	// tenancyguard:ok insert under the TenantScope (RLS WITH CHECK) with explicit tenant_id; the conflict target is the live-row index
	ok, err := exec(ctx, `INSERT INTO game.match_void_compensations (compensation_id, tenant_id, created_at, created_by, updated_at, updated_by,
			void_id, match_id, student_id, xp_entries, season_point_entries, event_point_entries, processed_at)
		VALUES ($1, $2, $3, $4, $3, $4, $5, $6, $7, $8, $9, $10, $3)
		ON CONFLICT (void_id, student_id) WHERE deleted_at IS NULL DO NOTHING`,
		r.ID, r.TenantID, r.At, actor(ctx), r.VoidID, r.MatchID, r.StudentID, r.XPEntries, r.SeasonPointEntries, r.EventPointEntries)
	if err != nil {
		return false, fmt.Errorf("match void: compensation: %w", err)
	}
	return ok, nil
}
