package write

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/domain/integrity"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/domain/ranking"
)

// F142 — persistence of the integrity review, the void of a match result and the recompute of the rating chains.

// IntegrityParticipant is one participant of a match as the integrity use cases see it.
type IntegrityParticipant struct {
	StudentID uuid.UUID
	TenantID  uuid.UUID
	SchoolID  uuid.UUID
	Team      int
	Outcome   string
}

// IntegrityMatch is a match of the tenant of ctx with its result (G* matches/match_results reached through the
// participant rows of the tenant).
type IntegrityMatch struct {
	ID               uuid.UUID
	Mode             string
	Type             string
	Status           string
	Ranked           bool
	IsBot            bool
	Rated            bool
	HasResult        bool
	SubjectID        uuid.UUID
	Grade            int
	TournamentID     *uuid.UUID
	TournamentNodeID *uuid.UUID
	EndedAt          time.Time
	CompletedEventID *uuid.UUID
	Participants     []IntegrityParticipant
}

// ReviewRow is one row of competition.integrity_reviews.
type ReviewRow struct {
	integrity.Review
	Mode         string
	Ranked       bool
	TournamentID *uuid.UUID
	SubjectID    uuid.UUID
	SeasonID     uuid.UUID
	Grade        int
	EndedAt      time.Time
	SignalCount  int
	ScoreTotal   float64
	SignalTypes  []string
	LastSignalAt *time.Time
	OpenedBy     *uuid.UUID
	CreatedAt    time.Time
}

// VoidRow is one row of competition.match_voids.
type VoidRow struct {
	integrity.MatchVoid
	Mode             string
	Ranked           bool
	Rated            bool
	SeasonID         uuid.UUID
	SubjectID        uuid.UUID
	Grade            int
	TournamentID     *uuid.UUID
	TournamentNodeID *uuid.UUID
	EndedAt          time.Time
	CompletedEventID *uuid.UUID
	ReasonCode       string
	ReasonNote       string
	RequestedAt      time.Time
	PointsEntries    int
	BracketAnnotated bool
}

// SignalTotals sums the integrity signals of a match.
type SignalTotals struct {
	Count int
	Score float64
	Types []string
	Last  *time.Time
}

// MatchPoints is the sum of the Points ledger entries of a match for one student (source match).
type MatchPoints struct {
	StudentID uuid.UUID
	SchoolID  uuid.UUID
	Grade     int
	SeasonID  uuid.UUID
	SubjectID *uuid.UUID
	TopicID   *uuid.UUID
	Mode      *string
	Amount    int
	Day       time.Time
}

// RecomputeRow is one row of competition.rating_recomputes.
type RecomputeRow struct {
	ID            uuid.UUID
	TenantID      uuid.UUID
	SchoolID      uuid.UUID
	VoidID        uuid.UUID
	StudentID     uuid.UUID
	SubjectID     uuid.UUID
	SeasonID      uuid.UUID
	Mode          string
	Status        string
	FromMatchID   *uuid.UUID
	Replayed      int
	Before, After map[string]any
	Attempts      int
	NextAttemptAt *time.Time
	LastError     *string
	CompletedAt   *time.Time
	Version       int64
}

// RecomputeStepRow is one row of competition.rating_recompute_steps.
type RecomputeStepRow struct {
	RecomputeID   uuid.UUID
	TenantID      uuid.UUID
	Seq           int
	StudentID     uuid.UUID
	MatchID       uuid.UUID
	IdleSteps     int
	Opponent      map[string]any
	Outcome       float64
	RuleVersionID uuid.UUID
	Before, After map[string]any
}

// ChainChange is one rating_changes row of a rating chain, with the end of its match and whether an approved void
// covers the match.
type ChainChange struct {
	MatchID     uuid.UUID
	EndedAt     time.Time
	Before      ranking.State
	RuleVersion uuid.UUID
	Voided      bool
}

// ChainOpponent is the recorded rating of another participant of a chain match (rating_changes.before) with its team
// and outcome.
type ChainOpponent struct {
	StudentID uuid.UUID
	Team      int
	Outcome   string
	Rating    ranking.Rating
	Rated     bool // a rating_changes row exists for this participant
}

// Annotation is one row of competition.bracket_node_annotations.
type Annotation struct {
	TenantID     uuid.UUID
	TournamentID uuid.UUID
	NodeID       uuid.UUID
	VoidID       uuid.UUID
	ReasonCode   string
	CreatedBy    uuid.UUID
}

// IntegrityRepository persists the reviews, the voids and the recomputes in the transaction of ctx (TenantScope of the
// match; matches and match_results are G* tables reached through the participant rows of the tenant, R27).
type IntegrityRepository interface {
	// Match returns a match of the tenant of ctx with its result and participants (nil when the tenant has none).
	Match(ctx context.Context, id uuid.UUID) (*IntegrityMatch, error)
	// Signals sums the integrity signals of the match in the tenant of ctx.
	Signals(ctx context.Context, match uuid.UUID) (SignalTotals, error)
	// OpenReview returns the open (open, void_requested) review of the match, locked (nil when none).
	OpenReview(ctx context.Context, match uuid.UUID) (*ReviewRow, error)
	// Review returns a review of the tenant of ctx, locked (nil when none).
	Review(ctx context.Context, id uuid.UUID) (*ReviewRow, error)
	// InsertReview inserts a review; false when the match has an open review already (unique partial index).
	InsertReview(ctx context.Context, r ReviewRow) (bool, error)
	// RefreshSignals updates the signal counters of a review.
	RefreshSignals(ctx context.Context, id uuid.UUID, s SignalTotals) error
	// SaveReview writes the status, void and resolution of a review (optimistic version).
	SaveReview(ctx context.Context, r ReviewRow) error
	// LiveVoid returns the pending or approved void of the match (nil when none).
	LiveVoid(ctx context.Context, match uuid.UUID) (*VoidRow, error)
	// Void returns a void of the tenant of ctx, locked (nil when none).
	Void(ctx context.Context, id uuid.UUID) (*VoidRow, error)
	// InsertVoid inserts a pending void; false when the match has a pending or approved void (unique partial index).
	InsertVoid(ctx context.Context, v VoidRow) (bool, error)
	// SaveVoid writes the decision of a void (optimistic version, the row is locked by Void).
	SaveVoid(ctx context.Context, v VoidRow) error
	// MatchPoints returns, per student of the tenant, the sum of the Points entries of the match (source match).
	MatchPoints(ctx context.Context, match uuid.UUID) ([]MatchPoints, error)
	// RatedStudents returns the students of the match with a rating_changes row (the rating keys to recompute).
	RatedStudents(ctx context.Context, match uuid.UUID) (map[uuid.UUID]bool, error)
	// InsertRecompute inserts a recompute (no-op when the key exists).
	InsertRecompute(ctx context.Context, r RecomputeRow) error
	// InsertAnnotation appends the note of a bracket node (no-op when it exists).
	InsertAnnotation(ctx context.Context, a Annotation) (bool, error)
}

// RecomputeRepository persists the recompute of a rating chain (consumer and retry job, TenantScope of the student).
type RecomputeRepository interface {
	// Recomputes returns the recomputes of a void with status in statuses, locked.
	Recomputes(ctx context.Context, void uuid.UUID, statuses []string) ([]RecomputeRow, error)
	// Recompute returns one recompute, locked (nil when none).
	Recompute(ctx context.Context, id uuid.UUID) (*RecomputeRow, error)
	// Chain returns the rating_changes of the student for (mode, subject, season) in chain order (ended_at, match id),
	// each marked when an approved void covers its match.
	Chain(ctx context.Context, student uuid.UUID, mode string, subject, season uuid.UUID) ([]ChainChange, error)
	// Opponents returns the other participants of a match with their recorded rating (rating_changes.before).
	Opponents(ctx context.Context, match, student uuid.UUID) (team int, score string, others []ChainOpponent, err error)
	// RulesVersion returns the Ranking Rules of a configuration version.
	RulesVersion(ctx context.Context, id uuid.UUID) (ranking.Rules, error)
	// InsertStep appends a replayed step.
	InsertStep(ctx context.Context, s RecomputeStepRow) error
	// SaveRecompute writes status, counters, before/after and the retry fields (optimistic version).
	SaveRecompute(ctx context.Context, r RecomputeRow) error
	// Due returns the tenants and ids of the recomputes to retry (pending or failed, next_attempt_at ≤ at, attempts < max).
	Due(ctx context.Context, at time.Time, maxAttempts, limit int) ([]RecomputeRef, error)
	// OpenReviews counts the open (open, void_requested) reviews of every tenant by mode (platform job, gauge).
	OpenReviews(ctx context.Context) (map[string]int, error)
}

// RecomputeRef is a recompute to retry.
type RecomputeRef struct {
	ID       uuid.UUID
	TenantID uuid.UUID
	VoidID   uuid.UUID
}
