package read

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// MatchVoidSummary sums the compensation rows of one void in one tenant (zero Students: not processed yet).
type MatchVoidSummary struct {
	Students           int
	XPEntries          int
	SeasonPointEntries int
	EventPointEntries  int
	ProcessedAt        *time.Time // the latest processed_at
}

// MatchVoidReadModel reads game.match_void_compensations (F142, facade getMatchVoidCompensation).
type MatchVoidReadModel interface {
	Compensation(ctx context.Context, tenant, void uuid.UUID) (MatchVoidSummary, error)
}
