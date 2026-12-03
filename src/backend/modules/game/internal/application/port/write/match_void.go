package write

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Point source codes of the compensation of a voided match (F142, ADR-0109 §8): the originals were credited from
// match.completed (source_event_id = its event id); the compensating entries carry match.voided (source_event_id = the
// event id of match.voided).
const (
	PointSourceMatchCompleted = "match.completed"
	PointSourceMatchVoided    = "match.voided"
	// XPSourceMatchVoid is xp_ledger.source_type of an XP compensation (source_id = void_id).
	XPSourceMatchVoid = "match_void"
)

// MatchVoidCompensationRow is one row of game.match_void_compensations: the compensating entries written for one student
// of one void (the mark of idempotency of consumer game.match_void_compensation).
type MatchVoidCompensationRow struct {
	ID                 uuid.UUID
	TenantID           uuid.UUID
	VoidID             uuid.UUID
	MatchID            uuid.UUID
	StudentID          uuid.UUID
	XPEntries          int
	SeasonPointEntries int
	EventPointEntries  int
	At                 time.Time
}

// MatchVoidStore reads the ledger entries a voided match credited and records the compensation of a student, in the
// transaction of ctx (TenantScope of the envelope; explicit tenant_id as well, RLS).
type MatchVoidStore interface {
	// Compensated reports whether the compensation of student for void is recorded already.
	Compensated(ctx context.Context, tenant, void, student uuid.UUID) (bool, error)
	// MatchXPEntries lists the XP reward entries of student whose source is match (source_id = match_id), oldest first.
	MatchXPEntries(ctx context.Context, tenant, student, match uuid.UUID) ([]XpEntry, error)
	// MatchSeasonPoints lists the season point credits of student from match.completed event completed (one per season).
	MatchSeasonPoints(ctx context.Context, tenant, student, completed uuid.UUID) ([]PointEntry, error)
	// MatchEventPoints lists the event point credits of student from match.completed event completed (one per run).
	MatchEventPoints(ctx context.Context, tenant, student, completed uuid.UUID) ([]PointEntry, error)
	// InsertCompensation records the compensation of a student (false when a live row of (void, student) exists).
	InsertCompensation(ctx context.Context, r MatchVoidCompensationRow) (bool, error)
}
