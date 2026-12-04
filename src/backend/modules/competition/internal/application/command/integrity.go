package command

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/domain/integrity"
	ldb "github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/domain/leaderboard"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/domain/points"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/domain/ranking"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/audit"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/idempotency"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/ids"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/observability"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
)

// F142 — integrity review and void of a match result (ADR-0109, ANTI_CHEAT §9.1). Signals only open a review
// (OpenReviewFromSignals, in the transactions of the battle engine); the consequences of a void are applied by
// ApproveMatchVoid only — the decision of a second System Admin (four-eyes) — in one transaction: compensating Points
// entries, the recompute jobs of the rating keys, the bracket note, the outbox match.voided and the audit (F142-AC-02).

// Audit actions and events of F142.
const (
	AuditReviewOpened    = "integrity_review.opened"
	AuditReviewDismissed = "integrity_review.dismissed"
	AuditVoidRequested   = "match_void.requested"
	AuditVoidApproved    = "match_void.approved"
	AuditVoidRejected    = "match_void.rejected"
	EventMatchVoided     = "match.voided"
	sourceMatchVoid      = "match_void"
	reasonVoid           = "void"
	recomputePending     = "pending"
	recomputeNotApplied  = "not_applicable"
	seasonActive         = "active"
)

// ReviewView is IntegrityReviewSummary of the contract (the detail adds the timeline in the query side).
type ReviewView struct {
	ReviewID       uuid.UUID  `json:"review_id"`
	TenantID       uuid.UUID  `json:"tenant_id"`
	MatchID        uuid.UUID  `json:"match_id"`
	Mode           string     `json:"mode"`
	Ranked         bool       `json:"ranked"`
	TournamentID   *uuid.UUID `json:"tournament_id"`
	SubjectID      uuid.UUID  `json:"subject_id"`
	SeasonID       uuid.UUID  `json:"season_id"`
	GradeLevel     int        `json:"grade_level"`
	MatchEndedAt   time.Time  `json:"match_ended_at"`
	Source         string     `json:"source"`
	Status         string     `json:"status"`
	SignalCount    int        `json:"signal_count"`
	ScoreTotal     float64    `json:"score_total"`
	VoidID         *uuid.UUID `json:"void_id"`
	ResolutionNote *string    `json:"resolution_note,omitempty"`
	ResolvedBy     *uuid.UUID `json:"resolved_by,omitempty"`
	ResolvedAt     *time.Time `json:"resolved_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	// Body is the contract body written by the presentation and stored with the Idempotency-Key (IntegrityReviewDetail).
	Body any `json:"-"`
}

// ReviewViewOf maps a review row to the contract.
func ReviewViewOf(r write.ReviewRow) ReviewView {
	return ReviewView{ReviewID: r.ID, TenantID: r.Tenant, MatchID: r.MatchID, Mode: r.Mode, Ranked: r.Ranked, TournamentID: r.TournamentID,
		SubjectID: r.SubjectID, SeasonID: r.SeasonID, GradeLevel: r.Grade, MatchEndedAt: r.EndedAt.UTC(), Source: r.Source, Status: r.Status,
		SignalCount: r.SignalCount, ScoreTotal: r.ScoreTotal, VoidID: r.VoidID, ResolutionNote: r.ResolutionNote, ResolvedBy: r.ResolvedBy,
		ResolvedAt: r.ResolvedAt, CreatedAt: r.CreatedAt.UTC()}
}

// VoidView is MatchVoid of the contract (effects are added by the query side).
type VoidView struct {
	VoidID           uuid.UUID  `json:"void_id"`
	TenantID         uuid.UUID  `json:"tenant_id"`
	MatchID          uuid.UUID  `json:"match_id"`
	ReviewID         *uuid.UUID `json:"review_id"`
	Mode             string     `json:"mode"`
	Rated            bool       `json:"rated"`
	SeasonID         uuid.UUID  `json:"season_id"`
	TournamentID     *uuid.UUID `json:"tournament_id"`
	MatchEndedAt     time.Time  `json:"match_ended_at"`
	ReasonCode       string     `json:"reason_code"`
	ReasonNote       string     `json:"reason_note"`
	Status           string     `json:"status"`
	RequestedBy      uuid.UUID  `json:"requested_by"`
	RequestedAt      time.Time  `json:"requested_at"`
	DecidedBy        *uuid.UUID `json:"decided_by"`
	DecidedAt        *time.Time `json:"decided_at"`
	DecisionNote     *string    `json:"decision_note,omitempty"`
	PointsEntries    int        `json:"points_entries"`
	BracketAnnotated bool       `json:"bracket_annotated"`
	// Body is the contract body written by the presentation and stored with the Idempotency-Key (MatchVoid).
	Body any `json:"-"`
}

// VoidViewOf maps a void row to the contract.
func VoidViewOf(v write.VoidRow) VoidView {
	return VoidView{VoidID: v.ID, TenantID: v.Tenant, MatchID: v.MatchID, ReviewID: v.ReviewID, Mode: v.Mode, Rated: v.Rated, SeasonID: v.SeasonID,
		TournamentID: v.TournamentID, MatchEndedAt: v.EndedAt.UTC(), ReasonCode: v.ReasonCode, ReasonNote: v.ReasonNote, Status: v.Status,
		RequestedBy: v.RequestedBy, RequestedAt: v.RequestedAt.UTC(), DecidedBy: v.DecidedBy, DecidedAt: v.DecidedAt, DecisionNote: v.DecisionNote,
		PointsEntries: v.PointsEntries, BracketAnnotated: v.BracketAnnotated}
}

// Integrity holds the F142 write use cases.
type Integrity struct {
	UoW         write.UnitOfWork
	Repo        write.IntegrityRepository
	Ranking     write.RankingRepository
	Boards      Boards
	Events      write.EventPublisher
	Audit       write.Auditor
	Metrics     port.IntegrityMetrics // nil: no metrics
	Present     IntegrityPresenter    // nil: the view itself is the body
	AfterCommit func(ctx context.Context, fn func(ctx context.Context)) error
	Now         func() time.Time
}

// IntegrityPresenter builds the contract body of a review or a void in the transaction of ctx (read model of the query
// side on the same transaction), so the body stored with the Idempotency-Key is the body a replay returns.
type IntegrityPresenter interface {
	ReviewBody(ctx context.Context, id uuid.UUID) (any, error)
	VoidBody(ctx context.Context, id uuid.UUID) (any, error)
}

func (h Integrity) reviewResult(ctx context.Context, out *ReviewView) error {
	out.Body = *out
	if h.Present != nil {
		b, err := h.Present.ReviewBody(ctx, out.ReviewID)
		if err != nil {
			return err
		}
		out.Body = b
	}
	return idempotency.SetResult(ctx, out.Body)
}

func (h Integrity) voidResult(ctx context.Context, out *VoidView) error {
	out.Body = *out
	if h.Present != nil {
		b, err := h.Present.VoidBody(ctx, out.VoidID)
		if err != nil {
			return err
		}
		out.Body = b
	}
	return idempotency.SetResult(ctx, out.Body)
}

func (h Integrity) now() time.Time {
	if h.Now != nil {
		return h.Now().UTC()
	}
	return time.Now().UTC()
}

func (h Integrity) after(ctx context.Context, fn func(ctx context.Context)) error {
	if h.AfterCommit == nil {
		fn(ctx)
		return nil
	}
	return h.AfterCommit(ctx, fn)
}

// params reads integrity.* of the Ranking Rules in effect at (CONFIG_DEFAULTS when absent).
func (h Integrity) params(ctx context.Context, at time.Time) (integrity.Params, uuid.UUID, error) {
	rules, rv, err := h.Ranking.Rules(ctx, at)
	if err != nil {
		return integrity.Params{}, uuid.Nil, err
	}
	return integrity.Params{ReviewMinScore: rules.Integrity.ReviewMinScore, VoidWindowDays: rules.Integrity.VoidWindowDays}.WithDefaults(), rv, nil
}

// voider authorizes a write of F142 (F142-AC-11): a principal with competition.match.void and a platform role whose
// session tenant (X-Tenant-Id of System Admin) is the target tenant; the route guards ran before.
func voider(ctx context.Context) (authz.Principal, uuid.UUID, error) {
	p, ok := authz.PrincipalFrom(ctx)
	if !ok || !p.Valid() {
		return p, uuid.Nil, problem.New(problem.Unauthenticated, "")
	}
	if p.TenantID == nil {
		authz.RecordDenied(ctx, string(problem.PermissionDenied), map[string]any{"why": "no_target_tenant"})
		return p, uuid.Nil, problem.New(problem.PermissionDenied, "")
	}
	tenant := *p.TenantID
	if err := authz.Require(ctx, p, authz.PermCompetitionMatchVoid, authz.Resource{TenantID: &tenant}); err != nil {
		return p, uuid.Nil, err
	}
	if !p.HasPlatformRole() {
		authz.RecordDenied(ctx, string(problem.PermissionDenied), map[string]any{"why": "platform_role_required"})
		return p, uuid.Nil, problem.New(problem.PermissionDenied, "")
	}
	return p, tenant, nil
}

// integrityProblem maps the domain errors to the Problem codes of the contract.
func integrityProblem(err error) error {
	switch {
	case errors.Is(err, integrity.ErrTransition):
		return problem.New(problem.InvalidStateTransition, "")
	case errors.Is(err, integrity.ErrFourEyes):
		return fourEyesDenied{problem.New(problem.PermissionDenied, "the requester of a void cannot decide it")}
	case errors.Is(err, integrity.ErrNotVoidable):
		return problem.New(problem.MatchNotVoidable, "")
	case errors.Is(err, integrity.ErrWindowClosed):
		return problem.New(problem.MatchVoidWindowClosed, "")
	case errors.Is(err, integrity.ErrNote):
		return problem.Invalid("note", problem.SubInvalid, "10-1000 characters")
	case errors.Is(err, integrity.ErrReason):
		return problem.Invalid("reason_code", problem.SubInvalid, "unknown reason")
	}
	return err
}

// fourEyesDenied is the requester deciding its own void: 403 PERMISSION_DENIED, audited as authz.denied after the
// transaction rolled back (deniedOutside).
type fourEyesDenied struct{ error }

func (e fourEyesDenied) Unwrap() error { return e.error }

func deniedOutside(ctx context.Context, err error) error {
	var fe fourEyesDenied
	if errors.As(err, &fe) {
		authz.RecordDenied(ctx, string(problem.PermissionDenied), map[string]any{"why": "four_eyes"})
	}
	return err
}

func domainMatch(m *write.IntegrityMatch, season *write.SeasonRow) integrity.Match {
	return integrity.Match{Status: m.Status, HasResult: m.HasResult, Ranked: m.Ranked, IsBot: m.IsBot, MatchmakingType: m.Type,
		Tournament: m.TournamentID != nil, EndedAt: m.EndedAt, SeasonActive: season != nil && season.Status == seasonActive}
}

// OpenReviewFromSignals runs in the transaction that recorded a result (Finish) or a signal of a match with a result
// (Signals): when the signal score of the match reaches integrity_review_min_score it opens one review (source signals)
// or refreshes the open one (F142-AC-01). Nothing else changes: no result, rating, point, XP or bracket.
func (h Integrity) OpenReviewFromSignals(ctx context.Context, tenant, matchID uuid.UUID) error {
	m, err := h.Repo.Match(ctx, matchID)
	if err != nil || m == nil {
		return err
	}
	if !(integrity.Match{Status: m.Status, HasResult: m.HasResult, Ranked: m.Ranked, IsBot: m.IsBot, Tournament: m.TournamentID != nil}).Reviewable() {
		return nil
	}
	tot, err := h.Repo.Signals(ctx, matchID)
	if err != nil {
		return err
	}
	open, err := h.Repo.OpenReview(ctx, matchID)
	if err != nil {
		return err
	}
	if open != nil {
		return h.Repo.RefreshSignals(ctx, open.ID, tot)
	}
	p, _, err := h.params(ctx, h.now())
	if err != nil {
		return err
	}
	if !integrity.ShouldOpen(tot.Score, p) {
		return nil
	}
	season, err := h.Ranking.SeasonAt(ctx, m.EndedAt)
	if err != nil {
		return err
	}
	r := reviewOf(tenant, m, season, integrity.SourceSignals, nil, tot)
	_, err = h.Repo.InsertReview(ctx, r)
	return err
}

func reviewOf(tenant uuid.UUID, m *write.IntegrityMatch, season *write.SeasonRow, source string, by *uuid.UUID, tot write.SignalTotals) write.ReviewRow {
	var seasonID uuid.UUID
	if season != nil {
		seasonID = season.ID
	}
	types := tot.Types
	if len(types) > 20 {
		types = types[:20]
	}
	return write.ReviewRow{Review: integrity.Review{ID: ids.New(), Tenant: tenant, MatchID: m.ID, Status: integrity.ReviewOpen, Source: source},
		Mode: m.Mode, Ranked: m.Ranked, TournamentID: m.TournamentID, SubjectID: m.SubjectID, SeasonID: seasonID, Grade: m.Grade,
		EndedAt: m.EndedAt, SignalCount: tot.Count, ScoreTotal: tot.Score, SignalTypes: types, LastSignalAt: tot.Last, OpenedBy: by}
}

// CreateReview is createIntegrityReview (F142-AC-05): a System Admin opens a review of a played match of the tenant
// (source manual) with a note (audit only); a match with an open review already answers 409 CONFLICT (open review_id in detail),
// a match without a completed result 422 MATCH_NOT_VOIDABLE.
func (h Integrity) CreateReview(ctx context.Context, matchID uuid.UUID, note string) (out ReviewView, err error) {
	ctx, done := observability.UseCase(ctx, "competition.command.CreateIntegrityReview")
	defer func() { done(err) }()
	p, tenant, err := voider(ctx)
	if err != nil {
		return out, err
	}
	if err := integrity.CheckNote(note); err != nil {
		return out, integrityProblem(err)
	}
	err = h.UoW.Do(ctx, func(ctx context.Context) error {
		m, err := h.Repo.Match(ctx, matchID)
		if err != nil {
			return err
		}
		if m == nil {
			return problem.New(problem.NotFound, "")
		}
		if !m.HasResult || m.Status != matchStatusCompleted || m.IsBot {
			return problem.New(problem.MatchNotVoidable, "")
		}
		tot, err := h.Repo.Signals(ctx, matchID)
		if err != nil {
			return err
		}
		season, err := h.Ranking.SeasonAt(ctx, m.EndedAt)
		if err != nil {
			return err
		}
		by := p.UserID
		r := reviewOf(tenant, m, season, integrity.SourceManual, &by, tot)
		created, err := h.Repo.InsertReview(ctx, r)
		if err != nil {
			return err
		}
		if !created {
			cur, err := h.Repo.OpenReview(ctx, matchID)
			if err != nil {
				return err
			}
			if cur == nil {
				return problem.New(problem.Conflict, "the match has an open review")
			}
			return problem.New(problem.Conflict, "the match has an open review: review_id "+cur.ID.String())
		}
		if err := h.Audit.Record(ctx, audit.Event{Action: AuditReviewOpened, TargetType: "integrity_review", TargetID: r.ID.String(),
			Result: audit.ResultSuccess, Reason: note, Metadata: map[string]any{"match_id": matchID, "source": integrity.SourceManual}}); err != nil {
			return err
		}
		r.CreatedAt = h.now()
		out = ReviewViewOf(r)
		return h.reviewResult(ctx, &out)
	})
	return out, err
}

// DismissReview is dismissIntegrityReview (F142-AC-05): an open review is closed without any consequence, with a note
// (audit only, never logged at INFO — R14); a closed review is 422 INVALID_STATE_TRANSITION.
func (h Integrity) DismissReview(ctx context.Context, id uuid.UUID, note string) (out ReviewView, err error) {
	ctx, done := observability.UseCase(ctx, "competition.command.DismissIntegrityReview")
	defer func() { done(err) }()
	p, _, err := voider(ctx)
	if err != nil {
		return out, err
	}
	if err := integrity.CheckNote(note); err != nil {
		return out, integrityProblem(err)
	}
	now := h.now()
	err = h.UoW.Do(ctx, func(ctx context.Context) error {
		r, err := h.Repo.Review(ctx, id)
		if err != nil {
			return err
		}
		if r == nil {
			return problem.New(problem.NotFound, "")
		}
		if err := r.Dismiss(p.UserID, note, now); err != nil {
			return integrityProblem(err)
		}
		if err := h.Repo.SaveReview(ctx, *r); err != nil {
			return err
		}
		if err := h.Audit.Record(ctx, audit.Event{Action: AuditReviewDismissed, TargetType: "integrity_review", TargetID: id.String(),
			Result: audit.ResultSuccess, Reason: note, Metadata: map[string]any{"match_id": r.MatchID}}); err != nil {
			return err
		}
		out = ReviewViewOf(*r)
		return h.reviewResult(ctx, &out)
	})
	return out, err
}

// VoidInput is MatchVoidCreate of the contract.
type VoidInput struct {
	MatchID    uuid.UUID
	ReviewID   *uuid.UUID
	ReasonCode string
	ReasonNote string
}

// CreateVoid is createMatchVoid (F142-AC-06, AC-07): a pending void of a voidable match of the tenant, inside the window
// and an active season; the review (given or the open one of the match) moves to void_requested. A match with a pending
// or approved void is 409 MATCH_VOID_EXISTS. Nothing is applied yet.
func (h Integrity) CreateVoid(ctx context.Context, in VoidInput) (out VoidView, err error) {
	ctx, done := observability.UseCase(ctx, "competition.command.CreateMatchVoid")
	defer func() { done(err) }()
	p, tenant, err := voider(ctx)
	if err != nil {
		return out, err
	}
	if err := integrity.CheckReason(in.ReasonCode); err != nil {
		return out, integrityProblem(err)
	}
	if err := integrity.CheckNote(in.ReasonNote); err != nil {
		return out, problem.Invalid("reason_note", problem.SubInvalid, "10-1000 characters")
	}
	now := h.now()
	err = h.UoW.Do(ctx, func(ctx context.Context) error {
		m, err := h.Repo.Match(ctx, in.MatchID)
		if err != nil {
			return err
		}
		if m == nil {
			return problem.New(problem.NotFound, "")
		}
		params, _, err := h.params(ctx, now)
		if err != nil {
			return err
		}
		season, err := h.Ranking.SeasonAt(ctx, m.EndedAt)
		if err != nil {
			return err
		}
		if err := integrity.Voidable(domainMatch(m, season), now, params); err != nil {
			return integrityProblem(err)
		}
		live, err := h.Repo.LiveVoid(ctx, m.ID)
		if err != nil {
			return err
		}
		if live != nil {
			return problem.New(problem.MatchVoidExists, "")
		}
		var review *write.ReviewRow
		if in.ReviewID != nil {
			if review, err = h.Repo.Review(ctx, *in.ReviewID); err != nil {
				return err
			}
			if review == nil || review.MatchID != m.ID {
				return problem.New(problem.NotFound, "")
			}
		} else if review, err = h.Repo.OpenReview(ctx, m.ID); err != nil {
			return err
		}
		v := write.VoidRow{MatchVoid: integrity.MatchVoid{ID: ids.New(), Tenant: tenant, MatchID: m.ID, Status: integrity.VoidPending, RequestedBy: p.UserID},
			Mode: m.Mode, Ranked: m.Ranked, Rated: m.Rated, SeasonID: season.ID, SubjectID: m.SubjectID, Grade: m.Grade, TournamentID: m.TournamentID,
			TournamentNodeID: m.TournamentNodeID, EndedAt: m.EndedAt, CompletedEventID: m.CompletedEventID, ReasonCode: in.ReasonCode,
			ReasonNote: in.ReasonNote, RequestedAt: now}
		if review != nil {
			if err := review.RequestVoid(v.ID); err != nil {
				return integrityProblem(err)
			}
			rid := review.ID
			v.ReviewID = &rid
		}
		created, err := h.Repo.InsertVoid(ctx, v)
		if err != nil {
			return err
		}
		if !created {
			return problem.New(problem.MatchVoidExists, "")
		}
		if review != nil {
			if err := h.Repo.SaveReview(ctx, *review); err != nil {
				return err
			}
		}
		if err := h.Audit.Record(ctx, audit.Event{Action: AuditVoidRequested, TargetType: "match_void", TargetID: v.ID.String(),
			Result: audit.ResultSuccess, Reason: in.ReasonNote, Metadata: map[string]any{"match_id": m.ID, "reason_code": in.ReasonCode,
				"review_id": v.ReviewID}}); err != nil {
			return err
		}
		out = VoidViewOf(v)
		return h.voidResult(ctx, &out)
	})
	return out, err
}

// ApproveVoid is approveMatchVoid (F142-AC-08, AC-13): the second System Admin (never the requester) applies the void in
// one transaction — the void approved, the review voided, the compensating Points entries (the sum of the match entries
// of each student, never taking the season below 0, day_key of the match, the daily cap untouched), one recompute per
// rating key of the rated participants (pending; not_applicable otherwise), the note of the bracket node, the outbox
// match.voided and competition_points.awarded, the audit. The window and the season are checked again. The open
// boards and the metric follow after the commit.
func (h Integrity) ApproveVoid(ctx context.Context, id uuid.UUID) (out VoidView, err error) {
	ctx, done := observability.UseCase(ctx, "competition.command.ApproveMatchVoid")
	defer func() { done(err) }()
	p, tenant, err := voider(ctx)
	if err != nil {
		return out, err
	}
	now := h.now()
	var mode string
	err = h.UoW.Do(ctx, func(ctx context.Context) error {
		v, err := h.Repo.Void(ctx, id)
		if err != nil {
			return err
		}
		if v == nil {
			return problem.New(problem.NotFound, "")
		}
		if err := v.Approve(p.UserID, now); err != nil {
			return integrityProblem(err)
		}
		m, err := h.Repo.Match(ctx, v.MatchID)
		if err != nil {
			return err
		}
		if m == nil {
			return problem.New(problem.NotFound, "")
		}
		params, rv, err := h.params(ctx, now)
		if err != nil {
			return err
		}
		season, err := h.Ranking.SeasonAt(ctx, m.EndedAt)
		if err != nil {
			return err
		}
		if err := integrity.Voidable(domainMatch(m, season), now, params); err != nil {
			return integrityProblem(err)
		}
		incs, n, err := h.compensatePoints(ctx, tenant, v, season, rv, now)
		if err != nil {
			return err
		}
		v.PointsEntries = n
		if err := h.recomputes(ctx, tenant, m, v); err != nil {
			return err
		}
		if m.TournamentID != nil && m.TournamentNodeID != nil {
			if _, err := h.Repo.InsertAnnotation(ctx, write.Annotation{TenantID: tenant, TournamentID: *m.TournamentID, NodeID: *m.TournamentNodeID,
				VoidID: v.ID, ReasonCode: v.ReasonCode, CreatedBy: p.UserID}); err != nil {
				return err
			}
			v.BracketAnnotated = true
		}
		if err := h.closeReview(ctx, v, p.UserID, now); err != nil {
			return err
		}
		if err := h.Repo.SaveVoid(ctx, *v); err != nil {
			return err
		}
		parts := make([]map[string]any, 0, len(m.Participants))
		for _, pt := range m.Participants {
			if pt.TenantID == tenant {
				parts = append(parts, map[string]any{"student_id": pt.StudentID, "tenant_id": pt.TenantID, "school_id": pt.SchoolID})
			}
		}
		t := tenant
		if err := h.Events.Publish(ctx, write.Event{Type: EventMatchVoided, SubjectType: "match", SubjectID: m.ID.String(), PartitionKey: m.ID.String(),
			TenantID: &t, OccurredAt: now, Payload: map[string]any{"void_id": v.ID, "match_id": m.ID, "completed_event_id": v.CompletedEventID,
				"mode": m.Mode, "ranked": m.Ranked, "rated": m.Rated, "subject_id": m.SubjectID, "season_id": v.SeasonID, "grade_level": m.Grade,
				"tournament_id": m.TournamentID, "tournament_node_id": m.TournamentNodeID, "match_ended_at": m.EndedAt.UTC(),
				"reason_code": v.ReasonCode, "participants": parts, "requested_by": v.RequestedBy, "approved_by": p.UserID, "voided_at": now}}); err != nil {
			return err
		}
		if err := h.Audit.Record(ctx, audit.Event{Action: AuditVoidApproved, TargetType: "match_void", TargetID: v.ID.String(),
			Result: audit.ResultSuccess, Metadata: map[string]any{"match_id": m.ID, "reason_code": v.ReasonCode, "points_entries": n,
				"participants": len(parts), "bracket_annotated": v.BracketAnnotated}}); err != nil {
			return err
		}
		mode = m.Mode
		plan, err := h.Boards.Plan(ctx, season, incs)
		if err != nil {
			return err
		}
		out = VoidViewOf(*v)
		if err := h.after(ctx, func(ctx context.Context) {
			h.Boards.Apply(ctx, plan)
			if h.Metrics != nil {
				h.Metrics.MatchVoided(mode)
			}
		}); err != nil {
			return err
		}
		return h.voidResult(ctx, &out)
	})
	if err == nil {
		slog.InfoContext(ctx, "match voided", "void_id", id, "mode", mode)
	}
	return out, deniedOutside(ctx, err)
}

// compensatePoints appends, per student of the tenant, the compensating entry of the Points the match gave (F142-AC-19):
// −Σ amount of the match entries, clamped so the season total never goes below 0, day_key of the match (its periods),
// source match_void (source_id = void_id, unique per student: idempotent). A match that gave nothing gets no entry.
func (h Integrity) compensatePoints(ctx context.Context, tenant uuid.UUID, v *write.VoidRow, season *write.SeasonRow, rv uuid.UUID,
	now time.Time) ([]Increment, int, error) {
	rows, err := h.Repo.MatchPoints(ctx, v.MatchID)
	if err != nil {
		return nil, 0, err
	}
	var incs []Increment
	n := 0
	for _, r := range rows {
		if r.Amount <= 0 {
			continue
		}
		balance, err := h.Ranking.SeasonPoints(ctx, tenant, r.StudentID, r.SeasonID)
		if err != nil {
			return nil, n, err
		}
		take := min(r.Amount, balance)
		if take <= 0 {
			continue
		}
		e := write.PointEntry{Tenant: tenant, School: r.SchoolID, Student: r.StudentID, Grade: r.Grade, Season: r.SeasonID, Subject: r.SubjectID,
			Topic: r.TopicID, Mode: r.Mode, Award: points.Award{Amount: -take, Reason: reasonVoid, Breakdown: map[string]int{"match": -r.Amount,
				"clamped": r.Amount - take}}, SourceType: sourceMatchVoid, SourceID: v.ID, RuleVersion: rv, Day: r.Day, At: now}
		ok, err := h.Ranking.InsertPoints(ctx, e)
		if err != nil {
			return nil, n, err
		}
		if !ok {
			continue
		}
		n++
		t := tenant
		if err := h.Events.Publish(ctx, write.Event{Type: EventPointsAwarded, SubjectType: "student", SubjectID: r.StudentID.String(),
			PartitionKey: r.StudentID.String(), TenantID: &t, OccurredAt: now, Payload: map[string]any{"student_id": r.StudentID,
				"school_id": r.SchoolID, "season_id": r.SeasonID, "source_type": sourceMatchVoid, "source_id": v.ID, "mode": v.Mode,
				"subject_id": v.SubjectID, "points": -take, "balance_after": balance - take, "capped": false,
				"day_key": r.Day.Format("2006-01-02"), "rule_version_id": rv}}); err != nil {
			return nil, n, err
		}
		incs = append(incs, Increment{Metric: ldb.MetricCompetitionPoints, Tenant: tenant, Member: ldb.Member{Tenant: tenant, School: r.SchoolID,
			Grade: r.Grade}, Student: r.StudentID, Subject: r.SubjectID, Topic: r.TopicID, Mode: r.Mode, Amount: float64(-take), At: v.EndedAt,
			OpenOnly: true})
	}
	_ = season
	return incs, n, nil
}

// recomputes creates one recompute per participant of the tenant: pending for a rated rating key (a rating_changes row
// of the match), not_applicable otherwise (tournament, unrated, abandoned without a rating change).
func (h Integrity) recomputes(ctx context.Context, tenant uuid.UUID, m *write.IntegrityMatch, v *write.VoidRow) error {
	rated, err := h.Repo.RatedStudents(ctx, m.ID)
	if err != nil {
		return err
	}
	now := h.now()
	for _, pt := range m.Participants {
		if pt.TenantID != tenant {
			continue
		}
		mode := m.Mode
		if !ranking.Rated(mode) {
			mode = ranking.ModeBattle1v1 // the key column needs a rated mode; a not_applicable row is never replayed
		}
		r := write.RecomputeRow{ID: ids.New(), TenantID: tenant, SchoolID: pt.SchoolID, VoidID: v.ID, StudentID: pt.StudentID, SubjectID: m.SubjectID,
			SeasonID: v.SeasonID, Mode: mode, Status: recomputePending}
		if !rated[pt.StudentID] || !ranking.Rated(m.Mode) {
			r.Status, r.CompletedAt = recomputeNotApplied, &now
		}
		if err := h.Repo.InsertRecompute(ctx, r); err != nil {
			return err
		}
	}
	return nil
}

// closeReview moves the review of the void (or the open review of the match) to voided.
func (h Integrity) closeReview(ctx context.Context, v *write.VoidRow, by uuid.UUID, at time.Time) error {
	var r *write.ReviewRow
	var err error
	if v.ReviewID != nil {
		r, err = h.Repo.Review(ctx, *v.ReviewID)
	} else {
		r, err = h.Repo.OpenReview(ctx, v.MatchID)
	}
	if err != nil || r == nil {
		return err
	}
	if errors.Is(r.Voided(v.ID, by, at), integrity.ErrTransition) {
		return nil // a dismissed review stays dismissed
	}
	rid := r.ID
	v.ReviewID = &rid
	return h.Repo.SaveReview(ctx, *r)
}

// RejectVoid is rejectMatchVoid (F142-AC-09): the second System Admin refuses a pending void with a note; the review
// returns to open; nothing is applied, no event.
func (h Integrity) RejectVoid(ctx context.Context, id uuid.UUID, note string) (out VoidView, err error) {
	ctx, done := observability.UseCase(ctx, "competition.command.RejectMatchVoid")
	defer func() { done(err) }()
	p, _, err := voider(ctx)
	if err != nil {
		return out, err
	}
	if err := integrity.CheckNote(note); err != nil {
		return out, integrityProblem(err)
	}
	now := h.now()
	err = h.UoW.Do(ctx, func(ctx context.Context) error {
		v, err := h.Repo.Void(ctx, id)
		if err != nil {
			return err
		}
		if v == nil {
			return problem.New(problem.NotFound, "")
		}
		if err := v.Reject(p.UserID, note, now); err != nil {
			return integrityProblem(err)
		}
		if v.ReviewID != nil {
			r, err := h.Repo.Review(ctx, *v.ReviewID)
			if err != nil {
				return err
			}
			if r != nil && r.Reopen() == nil {
				if err := h.Repo.SaveReview(ctx, *r); err != nil {
					return err
				}
			}
		}
		if err := h.Repo.SaveVoid(ctx, *v); err != nil {
			return err
		}
		if err := h.Audit.Record(ctx, audit.Event{Action: AuditVoidRejected, TargetType: "match_void", TargetID: id.String(),
			Result: audit.ResultSuccess, Reason: note, Metadata: map[string]any{"match_id": v.MatchID}}); err != nil {
			return err
		}
		out = VoidViewOf(*v)
		return h.voidResult(ctx, &out)
	})
	return out, deniedOutside(ctx, err)
}
