package query

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/application/port/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/domain/integrity"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/domain/ranking"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/observability"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
)

// Integrity are the F142 read use cases of the Game Operations Console (System Admin, competition.integrity.read):
// listIntegrityReviews / listMatchVoids across tenants (CrossTenantScope of tenant_ids, or every tenant under the audited
// bypass system_admin_cross_tenant — F142-AC-03), getIntegrityReview / getMatchVoid in the TenantScope of X-Tenant-Id
// (another tenant is 404, F142-AC-12). Never a raw answer, an answer key, chat or a real name (F142-AC-04, R6, R14, R16).
type Integrity struct {
	Read   read.ReadSession
	Reader read.IntegrityReader
	Rules  RulesReader           // integrity.* of the Ranking Rules in effect
	Game   port.GameCompensation // nil: game_compensation unavailable
	Now    func() time.Time
}

// RulesReader reads the Ranking Rules in effect (integrity.*) in the read session of ctx.
type RulesReader interface {
	Rules(ctx context.Context, at time.Time) (ranking.Rules, error)
}

func (q Integrity) now() time.Time {
	if q.Now != nil {
		return q.Now().UTC()
	}
	return time.Now().UTC()
}

// integrityReader authorizes a read of F142: competition.integrity.read and a platform role.
func integrityReader(ctx context.Context) (authz.Principal, error) {
	p, ok := authz.PrincipalFrom(ctx)
	if !ok || !p.Valid() {
		return p, problem.New(problem.Unauthenticated, "")
	}
	if err := authz.Require(ctx, p, authz.PermCompetitionIntegrityRead, authz.Resource{TenantID: p.TenantID}); err != nil {
		return p, err
	}
	if !p.HasPlatformRole() {
		authz.RecordDenied(ctx, string(problem.PermissionDenied), map[string]any{"why": "platform_role_required"})
		return p, problem.New(problem.PermissionDenied, "")
	}
	return p, nil
}

// crossTenant resolves the tenants of a list: the CrossTenantScope (tenant_ids) or every tenant under the audited bypass.
func crossTenant(ctx context.Context, p authz.Principal) (context.Context, []uuid.UUID, bool, error) {
	sc, ok := tenancy.ScopeFrom(ctx)
	if !ok {
		return ctx, nil, false, problem.New(problem.PermissionDenied, "")
	}
	switch s := sc.(type) {
	case tenancy.CrossTenantScope:
		return ctx, s.TenantIDs(), false, nil
	case tenancy.TenantScope:
		return ctx, s.TenantIDs(), false, nil
	case tenancy.PlatformScope:
		if !p.Has(authz.PermPlatformCrossTenantRead) {
			return ctx, nil, false, problem.New(problem.PermissionDenied, "")
		}
		bctx, err := tenancy.Bypass(tenancy.WithModule(ctx, "competition"), tenancy.ReasonSystemAdminCrossTenant, tenancy.WithMode(tenancy.ModeRead))
		return bctx, nil, true, err
	}
	return ctx, nil, false, problem.New(problem.PermissionDenied, "")
}

func listLimit(limit int) (int, error) {
	switch {
	case limit == 0:
		return 20, nil
	case limit < 1 || limit > 100:
		return 0, problem.Invalid("/limit", problem.SubInvalid, "1-100")
	}
	return limit, nil
}

func keyset(cursor string) (*read.IntegrityKeyset, error) {
	if cursor == "" {
		return nil, nil
	}
	t, id, ok := decodeCursor(cursor)
	if !ok {
		return nil, problem.Invalid("/cursor", problem.SubInvalid, "is not a cursor of this list")
	}
	return &read.IntegrityKeyset{At: t, ID: id}, nil
}

// IntegrityPage is a page of a list.
type IntegrityPage[T any] struct {
	Data []T     `json:"data"`
	Page PageOut `json:"page"`
}

// PageOut is PageInfo of the contract.
type PageOut struct {
	Limit      int     `json:"limit"`
	HasMore    bool    `json:"has_more"`
	NextCursor *string `json:"next_cursor"`
}

// ParticipantView is IntegrityParticipant.
type ParticipantView struct {
	StudentID uuid.UUID `json:"student_id"`
	Nickname  string    `json:"nickname"`
	SchoolID  uuid.UUID `json:"school_id"`
	TenantID  uuid.UUID `json:"tenant_id"`
	TeamNo    *int      `json:"team_no"`
}

// SignalCountView is IntegritySignalCount.
type SignalCountView struct {
	Type  string `json:"signal_type"`
	Count int    `json:"count"`
}

// ReviewSummary is IntegrityReviewSummary.
type ReviewSummary struct {
	ReviewID      uuid.UUID         `json:"review_id"`
	TenantID      uuid.UUID         `json:"tenant_id"`
	MatchID       uuid.UUID         `json:"match_id"`
	Mode          string            `json:"mode"`
	Ranked        bool              `json:"ranked"`
	TournamentID  *uuid.UUID        `json:"tournament_id"`
	SubjectID     uuid.UUID         `json:"subject_id"`
	GradeLevel    int               `json:"grade_level"`
	SeasonID      uuid.UUID         `json:"season_id"`
	MatchEndedAt  time.Time         `json:"match_ended_at"`
	Status        string            `json:"status"`
	Source        string            `json:"source"`
	SignalCounts  []SignalCountView `json:"signal_counts"`
	ScoreTotal    float64           `json:"score_total"`
	VoidableUntil *time.Time        `json:"voidable_until"`
	VoidID        *uuid.UUID        `json:"void_id"`
	Participants  []ParticipantView `json:"participants"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
}

// TimelineAnswer is IntegrityTimelineAnswer.
type TimelineAnswer struct {
	StudentID  uuid.UUID `json:"student_id"`
	AnsweredAt time.Time `json:"answered_at"`
	Correct    bool      `json:"correct"`
	LatencyMS  int       `json:"latency_ms"`
}

// TimelineQuestion is IntegrityTimelineQuestion.
type TimelineQuestion struct {
	QuestionNo int              `json:"question_no"`
	ShownAt    time.Time        `json:"shown_at"`
	Answers    []TimelineAnswer `json:"answers"`
}

// SignalView is IntegritySignalView.
type SignalView struct {
	SignalID        uuid.UUID `json:"signal_id"`
	StudentID       uuid.UUID `json:"student_id"`
	Type            string    `json:"signal_type"`
	Score           float64   `json:"score"`
	EvidenceSummary string    `json:"evidence_summary"`
	CreatedAt       time.Time `json:"created_at"`
}

// Resolution is IntegrityResolution.
type Resolution struct {
	Note       string    `json:"note"`
	ResolvedBy uuid.UUID `json:"resolved_by"`
	ResolvedAt time.Time `json:"resolved_at"`
}

// ReviewDetail is IntegrityReviewDetail.
type ReviewDetail struct {
	ReviewSummary
	Timeline   []TimelineQuestion `json:"timeline"`
	Signals    []SignalView       `json:"signals"`
	Resolution *Resolution        `json:"resolution"`
}

// ReviewsInput filters listIntegrityReviews.
type ReviewsInput struct {
	Status, Mode, Cursor string
	Limit                int
}

func (q Integrity) voidableUntil(r read.ReviewRecord, p integrity.Params, now time.Time) *time.Time {
	if !r.SeasonActive {
		return nil
	}
	until := integrity.VoidableUntil(r.EndedAt, p)
	if r.SeasonEndsAt != nil && r.SeasonEndsAt.Before(until) {
		until = *r.SeasonEndsAt
	}
	if !until.After(now) {
		return nil
	}
	u := until.UTC()
	return &u
}

func (q Integrity) params(ctx context.Context, now time.Time) integrity.Params {
	if q.Rules != nil {
		if r, err := q.Rules.Rules(ctx, now); err == nil {
			return integrity.Params{ReviewMinScore: r.Integrity.ReviewMinScore, VoidWindowDays: r.Integrity.VoidWindowDays}.WithDefaults()
		}
	}
	return integrity.Params{}.WithDefaults()
}

// summaries completes the review rows with their signal counts and participants (per tenant of the rows).
func (q Integrity) summaries(ctx context.Context, rows []read.ReviewRecord, p integrity.Params, now time.Time) ([]ReviewSummary, error) {
	byTenant := map[uuid.UUID][]uuid.UUID{}
	for _, r := range rows {
		byTenant[r.TenantID] = append(byTenant[r.TenantID], r.MatchID)
	}
	counts := map[uuid.UUID][]read.SignalCount{}
	parts := map[uuid.UUID][]read.ParticipantRecord{}
	for t, ms := range byTenant {
		c, err := q.Reader.SignalCounts(ctx, t, ms)
		if err != nil {
			return nil, err
		}
		for k, v := range c {
			counts[k] = v
		}
		pp, err := q.Reader.Participants(ctx, t, ms)
		if err != nil {
			return nil, err
		}
		for k, v := range pp {
			parts[k] = v
		}
	}
	out := make([]ReviewSummary, 0, len(rows))
	for _, r := range rows {
		s := ReviewSummary{ReviewID: r.ID, TenantID: r.TenantID, MatchID: r.MatchID, Mode: r.Mode, Ranked: r.Ranked, TournamentID: r.TournamentID,
			SubjectID: r.SubjectID, GradeLevel: r.Grade, SeasonID: r.SeasonID, MatchEndedAt: r.EndedAt.UTC(), Status: r.Status, Source: r.Source,
			SignalCounts: []SignalCountView{}, ScoreTotal: r.ScoreTotal, VoidID: r.VoidID, Participants: []ParticipantView{},
			CreatedAt: r.CreatedAt.UTC(), UpdatedAt: r.UpdatedAt.UTC()}
		if r.Status == integrity.ReviewOpen || r.Status == integrity.ReviewVoidRequested {
			s.VoidableUntil = q.voidableUntil(r, p, now)
		}
		for _, c := range counts[r.MatchID] {
			if len(s.SignalCounts) < 20 {
				s.SignalCounts = append(s.SignalCounts, SignalCountView{Type: c.Type, Count: c.Count})
			}
		}
		for _, pt := range parts[r.MatchID] {
			team := pt.Team
			s.Participants = append(s.Participants, ParticipantView{StudentID: pt.StudentID, Nickname: pt.Nickname, SchoolID: pt.SchoolID,
				TenantID: pt.TenantID, TeamNo: &team})
		}
		out = append(out, s)
	}
	return out, nil
}

// ListReviews implements listIntegrityReviews (F142-AC-03): newest first, keyset (created_at, review_id).
func (q Integrity) ListReviews(ctx context.Context, in ReviewsInput) (out IntegrityPage[ReviewSummary], err error) {
	ctx, done := observability.UseCase(ctx, "competition.query.ListIntegrityReviews")
	defer func() { done(err) }()
	p, err := integrityReader(ctx)
	if err != nil {
		return out, err
	}
	limit, err := listLimit(in.Limit)
	if err != nil {
		return out, err
	}
	after, err := keyset(in.Cursor)
	if err != nil {
		return out, err
	}
	ctx, tenants, all, err := crossTenant(ctx, p)
	if err != nil {
		return out, err
	}
	now := q.now()
	out = IntegrityPage[ReviewSummary]{Data: []ReviewSummary{}, Page: PageOut{Limit: limit}}
	err = q.Read.Read(ctx, func(ctx context.Context) error {
		rows, err := q.Reader.Reviews(ctx, read.ReviewFilter{TenantIDs: tenants, AllTenants: all, Status: in.Status, Mode: in.Mode, After: after,
			Limit: limit + 1})
		if err != nil {
			return err
		}
		if len(rows) > limit {
			rows, out.Page.HasMore = rows[:limit], true
			c := encodeCursor(rows[len(rows)-1].CreatedAt, rows[len(rows)-1].ID)
			out.Page.NextCursor = &c
		}
		data, err := q.summaries(ctx, rows, q.params(ctx, now), now)
		out.Data = data
		return err
	})
	return out, err
}

// GetReview implements getIntegrityReview (F142-AC-04): the summary, the timeline of the match (server clock, correct or
// not) and the signals with a summary of their evidence — never a raw answer, an answer key, chat or a real name.
func (q Integrity) GetReview(ctx context.Context, id uuid.UUID) (out ReviewDetail, err error) {
	ctx, done := observability.UseCase(ctx, "competition.query.GetIntegrityReview")
	defer func() { done(err) }()
	if _, err := integrityReader(ctx); err != nil {
		return out, err
	}
	err = q.Read.Read(ctx, func(ctx context.Context) error {
		out, err = q.reviewDetail(ctx, id)
		return err
	})
	return out, err
}

// ReviewBody builds the IntegrityReviewDetail of a review in the transaction of ctx (the body of createIntegrityReview and
// dismissIntegrityReview, stored with the Idempotency-Key so a replay returns the same body). The caller authorized.
func (q Integrity) ReviewBody(ctx context.Context, id uuid.UUID) (any, error) {
	return q.reviewDetail(ctx, id)
}

func (q Integrity) reviewDetail(ctx context.Context, id uuid.UUID) (out ReviewDetail, err error) {
	now := q.now()
	r, err := q.Reader.Review(ctx, id)
	if err != nil {
		return out, err
	}
	if r == nil {
		return out, problem.New(problem.NotFound, "")
	}
	ss, err := q.summaries(ctx, []read.ReviewRecord{*r}, q.params(ctx, now), now)
	if err != nil {
		return out, err
	}
	out.ReviewSummary = ss[0]
	if r.ResolutionNote != nil && r.ResolvedBy != nil && r.ResolvedAt != nil {
		out.Resolution = &Resolution{Note: *r.ResolutionNote, ResolvedBy: *r.ResolvedBy, ResolvedAt: r.ResolvedAt.UTC()}
	}
	sigs, err := q.Reader.Signals(ctx, r.MatchID)
	if err != nil {
		return out, err
	}
	out.Signals = make([]SignalView, 0, len(sigs))
	for _, s := range sigs {
		if len(out.Signals) == 200 {
			break
		}
		out.Signals = append(out.Signals, SignalView{SignalID: s.ID, StudentID: s.StudentID, Type: s.Type, Score: s.Score,
			EvidenceSummary: EvidenceSummary(s.Evidence), CreatedAt: s.CreatedAt.UTC()})
	}
	tl, err := q.Reader.Timeline(ctx, r.MatchID)
	if err != nil {
		return out, err
	}
	out.Timeline = timeline(tl)
	return out, nil
}

func timeline(rows []read.TimelineRecord) []TimelineQuestion {
	byIndex := map[int]*TimelineQuestion{}
	var order []int
	for _, r := range rows {
		qn, ok := byIndex[r.Index]
		if !ok {
			qn = &TimelineQuestion{QuestionNo: r.Index + 1, ShownAt: r.ShownAt.UTC(), Answers: []TimelineAnswer{}}
			byIndex[r.Index] = qn
			order = append(order, r.Index)
		}
		if len(qn.Answers) < 40 {
			qn.Answers = append(qn.Answers, TimelineAnswer{StudentID: r.StudentID, AnsweredAt: r.Answered.UTC(), Correct: r.Correct, LatencyMS: r.LatencyMS})
		}
	}
	sort.Ints(order)
	out := make([]TimelineQuestion, 0, len(order))
	for _, i := range order {
		if len(out) == 100 {
			break
		}
		out = append(out, *byIndex[i])
	}
	return out
}

// evidenceKeys are the numeric facts of an evidence a reviewer may see (counts and durations — never a response, an
// answer key or a text).
var evidenceKeys = []string{"index", "question_index", "run", "count", "elapsed_ms", "threshold_ms", "latency_ms", "min_latency_ms",
	"median_latency_ms", "window_s", "questions", "matches", "speed", "distance"}

// EvidenceSummary turns the evidence of a signal into a short text of its numeric facts only (F142-AC-04, R14): strings
// (a response, a device id, a text) are never copied.
func EvidenceSummary(ev map[string]any) string {
	parts := make([]string, 0, len(evidenceKeys))
	for _, k := range evidenceKeys {
		switch v := ev[k].(type) {
		case float64:
			parts = append(parts, fmt.Sprintf("%s=%g", k, v))
		case int:
			parts = append(parts, fmt.Sprintf("%s=%d", k, v))
		case bool:
			parts = append(parts, fmt.Sprintf("%s=%t", k, v))
		}
	}
	s := strings.Join(parts, ", ")
	if len(s) > 500 {
		s = s[:500]
	}
	return s
}

// GameCompensationView is MatchVoidGameCompensation.
type GameCompensationView struct {
	Status             string `json:"status"`
	XPEntries          int    `json:"xp_entries"`
	SeasonPointEntries int    `json:"season_point_entries"`
	EventPointEntries  int    `json:"event_point_entries"`
}

// VoidEffects is MatchVoidEffects.
type VoidEffects struct {
	PointsEntries    int                   `json:"points_entries"`
	RatingRecomputes []RecomputeStatusView `json:"rating_recomputes"`
	BracketAnnotated bool                  `json:"bracket_annotated"`
	EventPublished   bool                  `json:"event_published"`
	GameCompensation *GameCompensationView `json:"game_compensation,omitempty"`
}

// RecomputeStatusView is RatingRecomputeStatus of the contract.
type RecomputeStatusView struct {
	StudentID       uuid.UUID  `json:"student_id"`
	Nickname        string     `json:"nickname,omitempty"`
	Mode            string     `json:"mode"`
	SubjectID       uuid.UUID  `json:"subject_id"`
	Status          string     `json:"status"`
	MatchesReplayed int        `json:"matches_replayed"`
	LastError       *string    `json:"last_error"`
	CompletedAt     *time.Time `json:"completed_at"`
}

// VoidOut is MatchVoid of the contract.
type VoidOut struct {
	VoidID           uuid.UUID    `json:"void_id"`
	TenantID         uuid.UUID    `json:"tenant_id"`
	MatchID          uuid.UUID    `json:"match_id"`
	ReviewID         *uuid.UUID   `json:"review_id"`
	Mode             string       `json:"mode"`
	SeasonID         uuid.UUID    `json:"season_id"`
	TournamentID     *uuid.UUID   `json:"tournament_id"`
	TournamentNodeID *uuid.UUID   `json:"tournament_node_id"`
	ReasonCode       string       `json:"reason_code"`
	ReasonNote       string       `json:"reason_note"`
	Status           string       `json:"status"`
	RequestedBy      uuid.UUID    `json:"requested_by"`
	RequestedAt      time.Time    `json:"requested_at"`
	DecidedBy        *uuid.UUID   `json:"decided_by"`
	DecidedAt        *time.Time   `json:"decided_at"`
	DecisionNote     *string      `json:"decision_note"`
	Effects          *VoidEffects `json:"effects"`
}

func voidOut(v read.VoidRecord) VoidOut {
	return VoidOut{VoidID: v.ID, TenantID: v.TenantID, MatchID: v.MatchID, ReviewID: v.ReviewID, Mode: v.Mode, SeasonID: v.SeasonID,
		TournamentID: v.TournamentID, TournamentNodeID: v.TournamentNodeID, ReasonCode: v.ReasonCode, ReasonNote: v.ReasonNote, Status: v.Status, RequestedBy: v.RequestedBy,
		RequestedAt: v.RequestedAt.UTC(), DecidedBy: v.DecidedBy, DecidedAt: v.DecidedAt, DecisionNote: v.DecisionNote}
}

// VoidsInput filters listMatchVoids.
type VoidsInput struct {
	Status, Cursor string
	MatchID        *uuid.UUID
	Limit          int
}

// ListVoids implements listMatchVoids: newest first, keyset (requested_at, void_id), tenants as listIntegrityReviews.
func (q Integrity) ListVoids(ctx context.Context, in VoidsInput) (out IntegrityPage[VoidOut], err error) {
	ctx, done := observability.UseCase(ctx, "competition.query.ListMatchVoids")
	defer func() { done(err) }()
	p, err := integrityReader(ctx)
	if err != nil {
		return out, err
	}
	limit, err := listLimit(in.Limit)
	if err != nil {
		return out, err
	}
	after, err := keyset(in.Cursor)
	if err != nil {
		return out, err
	}
	ctx, tenants, all, err := crossTenant(ctx, p)
	if err != nil {
		return out, err
	}
	out = IntegrityPage[VoidOut]{Data: []VoidOut{}, Page: PageOut{Limit: limit}}
	err = q.Read.Read(ctx, func(ctx context.Context) error {
		rows, err := q.Reader.Voids(ctx, read.VoidFilter{TenantIDs: tenants, AllTenants: all, Status: in.Status, MatchID: in.MatchID, After: after,
			Limit: limit + 1})
		if err != nil {
			return err
		}
		if len(rows) > limit {
			rows, out.Page.HasMore = rows[:limit], true
			c := encodeCursor(rows[len(rows)-1].RequestedAt, rows[len(rows)-1].ID)
			out.Page.NextCursor = &c
		}
		for _, r := range rows {
			out.Data = append(out.Data, voidOut(r))
		}
		return nil
	})
	return out, err
}

// GetVoid implements getMatchVoid: the void with its effects once approved — Points entries, the recompute of each rating
// key, the bracket note, the event, and the compensation of module game (facade getMatchVoidCompensation over modcall;
// unavailable when game does not answer — the page still renders, F142-AC-23).
func (q Integrity) GetVoid(ctx context.Context, id uuid.UUID) (out VoidOut, err error) {
	ctx, done := observability.UseCase(ctx, "competition.query.GetMatchVoid")
	defer func() { done(err) }()
	if _, err := integrityReader(ctx); err != nil {
		return out, err
	}
	err = q.Read.Read(ctx, func(ctx context.Context) error {
		out, err = q.voidDetail(ctx, id)
		return err
	})
	if err != nil || out.Effects == nil {
		return out, err
	}
	gc := &GameCompensationView{Status: "unavailable"}
	if q.Game != nil {
		if c, err := q.Game.Compensation(ctx, id); err == nil {
			gc = &GameCompensationView{Status: c.Status, XPEntries: c.XPEntries, SeasonPointEntries: c.SeasonPointEntries,
				EventPointEntries: c.EventPointEntries}
		}
	}
	out.Effects.GameCompensation = gc
	return out, nil
}

// VoidBody builds the MatchVoid of a void in the transaction of ctx (the body of createMatchVoid, approveMatchVoid and
// rejectMatchVoid, stored with the Idempotency-Key). The compensation of module game is pending at that point (it runs on
// match.voided after the commit). The caller authorized.
func (q Integrity) VoidBody(ctx context.Context, id uuid.UUID) (any, error) {
	out, err := q.voidDetail(ctx, id)
	if err == nil && out.Effects != nil {
		out.Effects.GameCompensation = &GameCompensationView{Status: "pending"}
	}
	return out, err
}

func (q Integrity) voidDetail(ctx context.Context, id uuid.UUID) (out VoidOut, err error) {
	v, err := q.Reader.Void(ctx, id)
	if err != nil {
		return out, err
	}
	if v == nil {
		return out, problem.New(problem.NotFound, "")
	}
	out = voidOut(*v)
	if v.Status != integrity.VoidApproved {
		return out, nil
	}
	recs, err := q.Reader.Recomputes(ctx, id)
	if err != nil {
		return out, err
	}
	eff := &VoidEffects{PointsEntries: v.PointsEntries, BracketAnnotated: v.BracketAnnotated, EventPublished: true,
		RatingRecomputes: make([]RecomputeStatusView, 0, len(recs))}
	for _, r := range recs {
		eff.RatingRecomputes = append(eff.RatingRecomputes, RecomputeStatusView{StudentID: r.StudentID, Nickname: r.Nickname, Mode: r.Mode, SubjectID: r.SubjectID,
			Status: r.Status, MatchesReplayed: r.Replayed, LastError: r.LastError, CompletedAt: r.CompletedAt})
	}
	out.Effects = eff
	return out, nil
}
