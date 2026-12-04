package read

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// F142 — read model of the integrity review queue and the voids (System Admin, Game Operations Console).

// IntegrityKeyset is the position after the last row of a page (created_at / requested_at, id), newest first.
type IntegrityKeyset struct {
	At time.Time
	ID uuid.UUID
}

// ReviewFilter filters listIntegrityReviews: TenantIDs (CrossTenantScope) or AllTenants (audited bypass).
type ReviewFilter struct {
	TenantIDs  []uuid.UUID
	AllTenants bool
	Status     string
	Mode       string
	After      *IntegrityKeyset
	Limit      int
}

// VoidFilter filters listMatchVoids.
type VoidFilter struct {
	TenantIDs  []uuid.UUID
	AllTenants bool
	Status     string
	MatchID    *uuid.UUID
	After      *IntegrityKeyset
	Limit      int
}

// ReviewRecord is one review row of the queue.
type ReviewRecord struct {
	ID             uuid.UUID
	TenantID       uuid.UUID
	MatchID        uuid.UUID
	Mode           string
	Ranked         bool
	TournamentID   *uuid.UUID
	SubjectID      uuid.UUID
	SeasonID       uuid.UUID
	Grade          int
	EndedAt        time.Time
	Status         string
	Source         string
	ScoreTotal     float64
	VoidID         *uuid.UUID
	ResolutionNote *string
	ResolvedBy     *uuid.UUID
	ResolvedAt     *time.Time
	SeasonEndsAt   *time.Time
	SeasonActive   bool
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// SignalCount is the number of signals of one type of a match.
type SignalCount struct {
	Type  string
	Count int
}

// ParticipantRecord is a participant of a match as the review screen shows it: ids, nickname, school (R16).
type ParticipantRecord struct {
	StudentID uuid.UUID
	TenantID  uuid.UUID
	SchoolID  uuid.UUID
	Team      int
	Nickname  string
}

// SignalRecord is one integrity signal with its evidence (summarized by the query, never returned raw).
type SignalRecord struct {
	ID        uuid.UUID
	StudentID uuid.UUID
	Type      string
	Score     float64
	Evidence  map[string]any
	CreatedAt time.Time
}

// TimelineRecord is one answer of a closed question of a match (match_results.summary.questions[]: server clock, correct
// or not — never the response itself). Questions recorded before F142 have no shown_at and are not part of the timeline.
type TimelineRecord struct {
	Index     int
	ShownAt   time.Time
	StudentID uuid.UUID
	Answered  time.Time
	Correct   bool
	LatencyMS int
}

// VoidRecord is one void row.
type VoidRecord struct {
	ID               uuid.UUID
	TenantID         uuid.UUID
	MatchID          uuid.UUID
	ReviewID         *uuid.UUID
	Mode             string
	Rated            bool
	SeasonID         uuid.UUID
	TournamentID     *uuid.UUID
	TournamentNodeID *uuid.UUID
	EndedAt          time.Time
	ReasonCode       string
	ReasonNote       string
	Status           string
	RequestedBy      uuid.UUID
	RequestedAt      time.Time
	DecidedBy        *uuid.UUID
	DecidedAt        *time.Time
	DecisionNote     *string
	PointsEntries    int
	BracketAnnotated bool
}

// RecomputeRecord is the recompute of one rating key of a void; Nickname is the in-game nickname of the student (empty
// when the student has no player profile yet), never a real name (R16).
type RecomputeRecord struct {
	StudentID   uuid.UUID
	Nickname    string
	Mode        string
	SubjectID   uuid.UUID
	Status      string
	Replayed    int
	LastError   *string
	CompletedAt *time.Time
}

// IntegrityReader reads the F142 read model in the read session of ctx.
type IntegrityReader interface {
	Reviews(ctx context.Context, f ReviewFilter) ([]ReviewRecord, error)
	Review(ctx context.Context, id uuid.UUID) (*ReviewRecord, error)
	SignalCounts(ctx context.Context, tenant uuid.UUID, matches []uuid.UUID) (map[uuid.UUID][]SignalCount, error)
	Participants(ctx context.Context, tenant uuid.UUID, matches []uuid.UUID) (map[uuid.UUID][]ParticipantRecord, error)
	Signals(ctx context.Context, match uuid.UUID) ([]SignalRecord, error)
	Timeline(ctx context.Context, match uuid.UUID) ([]TimelineRecord, error)
	Voids(ctx context.Context, f VoidFilter) ([]VoidRecord, error)
	Void(ctx context.Context, id uuid.UUID) (*VoidRecord, error)
	Recomputes(ctx context.Context, void uuid.UUID) ([]RecomputeRecord, error)
}

// AnnotationRecord is one note of a bracket node (bracket_node_annotations, F142).
type AnnotationRecord struct {
	NodeID     uuid.UUID
	VoidID     uuid.UUID
	ReasonCode string
	CreatedAt  time.Time
}

// AnnotationReader reads the notes of the bracket nodes of a tournament of the tenant (organizer/System Admin view only).
type AnnotationReader interface {
	Annotations(ctx context.Context, tenant, tournament uuid.UUID) ([]AnnotationRecord, error)
}
