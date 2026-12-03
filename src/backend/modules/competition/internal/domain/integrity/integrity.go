// Package integrity is the pure domain of the match integrity review of module competition (F142, ADR-0109, ANTI_CHEAT
// §9.1): the review queue fed by the integrity signals (never an automatic sanction), the void of a match result by two
// different System Admins (four-eyes) and the conditions of a voidable match. No I/O, standard library and uuid only.
package integrity

import (
	"errors"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

// Review statuses (competition.integrity_reviews.status).
const (
	ReviewOpen          = "open"
	ReviewVoidRequested = "void_requested"
	ReviewVoided        = "voided"
	ReviewDismissed     = "dismissed"
)

// Review sources.
const (
	SourceSignals = "signals"
	SourceManual  = "manual"
)

// Void statuses (competition.match_voids.status).
const (
	VoidPending  = "pending_approval"
	VoidApproved = "approved"
	VoidRejected = "rejected"
)

// ReasonCodes is the closed list of reasons of a void (VoidReasonCode).
var ReasonCodes = []string{"answer_timing", "account_sharing", "win_trading", "tampered_client", "other"}

// Bounds of a note (reason, decision, dismissal): 10–1000 characters (ADR-0041).
const (
	NoteMin = 10
	NoteMax = 1000
)

// Defaults of the Ranking Rules key integrity when a version has none (CONFIG_DEFAULTS integrity_review_min_score,
// match_void_window_days — owner ANTI_CHEAT §9.1).
const (
	DefaultReviewMinScore = 1.0
	DefaultVoidWindowDays = 30
)

// Errors of the domain (the application maps them to Problem codes).
var (
	// ErrTransition: the review or the void is not in a state that allows the action (INVALID_STATE_TRANSITION).
	ErrTransition = errors.New("integrity: invalid state transition")
	// ErrFourEyes: the second admin is the requester (PERMISSION_DENIED).
	ErrFourEyes = errors.New("integrity: the requester cannot decide its own void")
	// ErrNotVoidable: the match is not a voidable result (MATCH_NOT_VOIDABLE).
	ErrNotVoidable = errors.New("integrity: match not voidable")
	// ErrWindowClosed: the void window or the season of the match is over (MATCH_VOID_WINDOW_CLOSED).
	ErrWindowClosed = errors.New("integrity: void window closed")
	// ErrNote: a note is outside 10–1000 characters; ErrReason: a reason outside the closed list (VALIDATION_FAILED).
	ErrNote   = errors.New("integrity: note must be 10-1000 characters")
	ErrReason = errors.New("integrity: unknown reason code")
)

// Params are the integrity parameters of the Ranking Rules version in effect.
type Params struct {
	ReviewMinScore float64
	VoidWindowDays int
}

// WithDefaults fills the absent parameters with the CONFIG_DEFAULTS values.
func (p Params) WithDefaults() Params {
	if p.ReviewMinScore <= 0 {
		p.ReviewMinScore = DefaultReviewMinScore
	}
	if p.VoidWindowDays <= 0 {
		p.VoidWindowDays = DefaultVoidWindowDays
	}
	return p
}

// CheckNote validates a note (trimmed length in characters).
func CheckNote(note string) error {
	n := utf8.RuneCountInString(note)
	if n < NoteMin || n > NoteMax {
		return ErrNote
	}
	return nil
}

// CheckReason validates a reason code.
func CheckReason(code string) error {
	if !slices.Contains(ReasonCodes, code) {
		return ErrReason
	}
	return nil
}

// Match is what the domain needs of a played match to decide whether it can be reviewed or voided.
type Match struct {
	Status          string // competition.matches.status
	HasResult       bool   // competition.match_results exists
	Ranked          bool
	IsBot           bool
	MatchmakingType string
	Tournament      bool
	EndedAt         time.Time
	SeasonActive    bool // the season of the match is still active
}

// Reviewable reports whether signals of the match open a review (F142-AC-01): a recorded result of a ranked or tournament
// match, not a bot match.
func (m Match) Reviewable() bool {
	return m.HasResult && m.Status == "completed" && !m.IsBot && (m.Ranked || m.Tournament)
}

// Voidable checks the conditions of a void (F142-AC-07, ANTI_CHEAT §9.1) at now: a completed ranked or tournament match
// with a result, not a bot match nor a friend duel, ended at most window days ago, its season still active.
func Voidable(m Match, now time.Time, p Params) error {
	if !m.HasResult || m.Status != "completed" || m.IsBot || m.MatchmakingType == "friend" || (!m.Ranked && !m.Tournament) {
		return ErrNotVoidable
	}
	p = p.WithDefaults()
	if now.After(VoidableUntil(m.EndedAt, p)) || !m.SeasonActive {
		return ErrWindowClosed
	}
	return nil
}

// VoidableUntil is the end of the void window of a match.
func VoidableUntil(endedAt time.Time, p Params) time.Time {
	return endedAt.Add(time.Duration(p.WithDefaults().VoidWindowDays) * 24 * time.Hour)
}

// ShouldOpen reports whether the signal score of a match reaches the threshold of a review.
func ShouldOpen(scoreTotal float64, p Params) bool {
	return scoreTotal > 0 && scoreTotal >= p.WithDefaults().ReviewMinScore
}

// Review is the aggregate of competition.integrity_reviews.
type Review struct {
	ID             uuid.UUID
	Tenant         uuid.UUID
	MatchID        uuid.UUID
	Status         string
	Source         string
	VoidID         *uuid.UUID
	ResolutionNote *string
	ResolvedBy     *uuid.UUID
	ResolvedAt     *time.Time
	Version        int64
}

// Dismiss closes an open review without consequence (F142-AC-05).
func (r *Review) Dismiss(by uuid.UUID, note string, at time.Time) error {
	if r.Status != ReviewOpen {
		return ErrTransition
	}
	if err := CheckNote(note); err != nil {
		return err
	}
	r.Status, r.ResolutionNote, r.ResolvedBy, r.ResolvedAt = ReviewDismissed, &note, &by, &at
	return nil
}

// RequestVoid moves an open review to void_requested (F142-AC-06).
func (r *Review) RequestVoid(void uuid.UUID) error {
	if r.Status != ReviewOpen {
		return ErrTransition
	}
	r.Status, r.VoidID = ReviewVoidRequested, &void
	return nil
}

// Reopen returns a void_requested review to open after the void was rejected (F142-AC-09).
func (r *Review) Reopen() error {
	if r.Status != ReviewVoidRequested {
		return ErrTransition
	}
	r.Status, r.VoidID = ReviewOpen, nil
	return nil
}

// Voided closes the review once the void is approved (F142-AC-08); a review still open (void requested from the match
// directly) is closed as well.
func (r *Review) Voided(void uuid.UUID, by uuid.UUID, at time.Time) error {
	if r.Status != ReviewVoidRequested && r.Status != ReviewOpen {
		return ErrTransition
	}
	r.Status, r.VoidID, r.ResolvedBy, r.ResolvedAt = ReviewVoided, &void, &by, &at
	return nil
}

// MatchVoid is the aggregate of competition.match_voids.
type MatchVoid struct {
	ID           uuid.UUID
	Tenant       uuid.UUID
	MatchID      uuid.UUID
	ReviewID     *uuid.UUID
	Status       string
	RequestedBy  uuid.UUID
	DecidedBy    *uuid.UUID
	DecidedAt    *time.Time
	DecisionNote *string
	Version      int64
}

// Approve is the decision of the second System Admin (F142-AC-08): never the requester (four-eyes, ADR-0049), only a
// pending void.
func (v *MatchVoid) Approve(by uuid.UUID, at time.Time) error {
	if v.Status != VoidPending {
		return ErrTransition
	}
	if by == v.RequestedBy {
		return ErrFourEyes
	}
	v.Status, v.DecidedBy, v.DecidedAt = VoidApproved, &by, &at
	return nil
}

// Reject refuses a pending void with a note (F142-AC-09); the requester cannot reject its own void either.
func (v *MatchVoid) Reject(by uuid.UUID, note string, at time.Time) error {
	if v.Status != VoidPending {
		return ErrTransition
	}
	if by == v.RequestedBy {
		return ErrFourEyes
	}
	if err := CheckNote(note); err != nil {
		return err
	}
	v.Status, v.DecidedBy, v.DecidedAt, v.DecisionNote = VoidRejected, &by, &at, &note
	return nil
}
