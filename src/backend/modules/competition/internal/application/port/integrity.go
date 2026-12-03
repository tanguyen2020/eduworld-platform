package port

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// IntegrityMetrics are the F142 metrics (MONITORING §3): eduworld_matches_voided_total{mode} (after the commit of an
// approval only), eduworld_integrity_reviews_open (gauge by mode, set from the database by the job rating-recompute-retry
// every minute so every replica agrees), eduworld_rating_recompute_duration_seconds and
// eduworld_rating_recompute_failed_total.
type IntegrityMetrics interface {
	MatchVoided(mode string)
	ReviewsOpen(byMode map[string]int)
	RecomputeDuration(d time.Duration)
	RecomputeFailed()
}

// MatchVoidCompensation is what module game reports of the compensation of a void (facade getMatchVoidCompensation):
// Status pending | done | unavailable (game did not answer).
type MatchVoidCompensation struct {
	Status             string
	StudentsProcessed  int
	XPEntries          int
	SeasonPointEntries int
	EventPointEntries  int
	ProcessedAt        *time.Time
}

// GameCompensation reads the compensation of a void in module game (R29, adapter over pkg/modcall: timeout, no retry).
type GameCompensation interface {
	Compensation(ctx context.Context, void uuid.UUID) (MatchVoidCompensation, error)
}
