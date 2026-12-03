package command

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/application/port/write"
	ldb "github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/domain/leaderboard"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/domain/ranking"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/audit"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/observability"
)

// F142 — recompute of the rating chains after an approved void (ADR-0109 §5, COMPETITION_SYSTEM §7.5): the chain of each
// rating key is replayed by ranking.Replay from the state recorded before the earliest voided match, with the opponents
// and the rules recorded at each match (no propagation); the rating row is locked like ApplyMatchRating (a match ending
// meanwhile waits and applies on the new value). rating_changes rows are never changed: the replay is written to
// rating_recompute_steps.

// Events and limits of the recompute.
const (
	EventRatingRecomputed = "rating.recomputed"
	AuditRatingRecomputed = "rating.recomputed"
	JobRatingRecompute    = "rating-recompute-retry"
	recomputeDone         = "done"
	recomputeFailed       = "failed"
	// RecomputeMaxAttempts is the retry bound of the job (then the row stays failed and the alert fires).
	RecomputeMaxAttempts = 10
)

// Recompute holds RecomputeRatingChain (consumer competition.match_void_effects and job rating-recompute-retry).
type Recompute struct {
	UoW         write.UnitOfWork
	Repo        write.RecomputeRepository
	Ranking     write.RankingRepository
	Boards      Boards
	Events      write.EventPublisher
	Audit       write.Auditor
	Push        port.TierPush // nil: no realtime
	Metrics     port.IntegrityMetrics
	AfterCommit func(ctx context.Context, fn func(ctx context.Context)) error
	Now         func() time.Time
}

func (h Recompute) now() time.Time {
	if h.Now != nil {
		return h.Now().UTC()
	}
	return time.Now().UTC()
}

func (h Recompute) after(ctx context.Context, fn func(ctx context.Context)) error {
	if h.AfterCommit == nil {
		fn(ctx)
		return nil
	}
	return h.AfterCommit(ctx, fn)
}

// Void recomputes every pending rating key of a void (consumer of match.voided, in its transaction and TenantScope).
// A redelivered event finds the rows done and writes nothing (F142-AC-17).
func (h Recompute) Void(ctx context.Context, tenant, void uuid.UUID) (n int, err error) {
	ctx, done := observability.UseCase(ctx, "competition.command.RecomputeRatingChain")
	defer func() { done(err) }()
	rows, err := h.Repo.Recomputes(ctx, void, []string{recomputePending, recomputeFailed})
	if err != nil {
		return 0, err
	}
	for _, r := range rows {
		if err := h.chain(ctx, tenant, r); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// Retry is the job rating-recompute-retry (worker jobs): the recomputes still pending or failed whose next attempt is
// due, each in the TenantScope of its tenant and its own transaction; a failure moves the row to failed with a growing
// delay, at most RecomputeMaxAttempts times (then it stays failed: alert CompetitionRatingRecomputeFailed).
func (h Recompute) Retry(ctx context.Context) (n int, err error) {
	now := h.now()
	ps, err := authz.SystemPlatformScope(JobRatingRecompute)
	if err != nil {
		return 0, err
	}
	var due []write.RecomputeRef
	if err := h.UoW.InTenantTx(ctx, ps, func(ctx context.Context) error {
		var err error
		due, err = h.Repo.Due(ctx, now, RecomputeMaxAttempts, 100)
		if err != nil || h.Metrics == nil {
			return err
		}
		open, err := h.Repo.OpenReviews(ctx)
		if err != nil {
			return err
		}
		h.Metrics.ReviewsOpen(open)
		return nil
	}); err != nil {
		return 0, err
	}
	for _, d := range due {
		sc, err := authz.EventScope(d.TenantID)
		if err != nil {
			return n, err
		}
		err = h.UoW.InTenantTx(ctx, sc, func(ctx context.Context) error {
			r, err := h.Repo.Recompute(ctx, d.ID)
			if err != nil || r == nil || (r.Status != recomputePending && r.Status != recomputeFailed) {
				return err
			}
			return h.chain(ctx, d.TenantID, *r)
		})
		if err == nil {
			n++
			continue
		}
		slog.WarnContext(ctx, "rating recompute failed", "recompute_id", d.ID, "void_id", d.VoidID, "error", err)
		if ferr := h.UoW.InTenantTx(ctx, sc, func(ctx context.Context) error { return h.fail(ctx, d.ID, err, now) }); ferr != nil {
			return n, ferr
		}
	}
	return n, nil
}

// fail records a failed attempt: attempts + 1, next attempt after 2^attempts minutes (at most 6 h), the short error code.
func (h Recompute) fail(ctx context.Context, id uuid.UUID, cause error, now time.Time) error {
	r, err := h.Repo.Recompute(ctx, id)
	if err != nil || r == nil {
		return err
	}
	r.Status, r.Attempts = recomputeFailed, r.Attempts+1
	next := now.Add(min(time.Duration(1<<min(r.Attempts, 9))*time.Minute, 6*time.Hour))
	code := "recompute_error"
	if errors.Is(cause, context.DeadlineExceeded) {
		code = "timeout"
	}
	r.NextAttemptAt, r.LastError = &next, &code
	if err := h.Repo.SaveRecompute(ctx, *r); err != nil {
		return err
	}
	if h.Metrics != nil {
		return h.after(ctx, func(context.Context) { h.Metrics.RecomputeFailed() })
	}
	return nil
}

func stateOf(r write.RatingRow) ranking.State {
	return ranking.State{Rating: r.Rating, Games: r.Games, Tier: deref(r.Tier), Peak: deref(r.Peak)}
}

func stateJSON(s ranking.State) map[string]any {
	return map[string]any{"rating": round2(s.Rating.R), "rd": round2(s.Rating.RD), "volatility": s.Rating.Sigma, "games_played": s.Games,
		"tier_code": nilIfEmpty(s.Tier), "peak_tier_code": nilIfEmpty(s.Peak)}
}

func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// chain recomputes one rating key (F142-AC-14…AC-16, AC-18).
func (h Recompute) chain(ctx context.Context, tenant uuid.UUID, row write.RecomputeRow) error {
	start := time.Now()
	now := h.now()
	cur, err := h.Ranking.LockRatings(ctx, tenant, []uuid.UUID{row.StudentID}, row.Mode, row.SubjectID, row.SeasonID)
	if err != nil {
		return err
	}
	rating, ok := cur[row.StudentID]
	chain, err := h.Repo.Chain(ctx, row.StudentID, row.Mode, row.SubjectID, row.SeasonID)
	if err != nil {
		return err
	}
	k := -1
	for i, c := range chain {
		if c.Voided {
			k = i
			break
		}
	}
	if !ok || k < 0 {
		row.Status, row.CompletedAt = recomputeNotApplied, &now
		return h.Repo.SaveRecompute(ctx, row)
	}
	rulesOf := map[uuid.UUID]ranking.Rules{}
	rules := func(id uuid.UUID) (ranking.Rules, error) {
		if r, ok := rulesOf[id]; ok {
			return r, nil
		}
		r, err := h.Repo.RulesVersion(ctx, id)
		if err != nil {
			return r, err
		}
		rulesOf[id] = r
		return r, nil
	}
	first, err := rules(chain[k].RuleVersion)
	if err != nil {
		return err
	}
	in := ranking.Chain{Start: chain[k].Before, Now: now}
	in.Start.Peak = ""
	for _, c := range chain[:k+1] {
		if c.Before.Tier != "" {
			in.Start.Peak = first.Tiers.Peak(in.Start.Peak, c.Before.Tier)
		}
	}
	if k > 0 {
		a := chain[k-1].EndedAt
		in.Anchor, in.Applied = &a, ranking.IdleSteps(a, chain[k].EndedAt, ranking.Week)
	}
	type meta struct {
		match uuid.UUID
		rule  uuid.UUID
	}
	var metas []meta
	lastRule := chain[k].RuleVersion
	for _, c := range chain[k+1:] {
		if c.Voided {
			continue
		}
		team, outcome, others, err := h.Repo.Opponents(ctx, c.MatchID, row.StudentID)
		if err != nil {
			return err
		}
		score, ok := ranking.Score(outcome)
		if !ok {
			continue
		}
		var opp []ranking.Rating
		for _, o := range others {
			if o.Team != team && o.Rated {
				opp = append(opp, o.Rating)
			}
		}
		if len(opp) == 0 {
			continue
		}
		r, err := rules(c.RuleVersion)
		if err != nil {
			return err
		}
		in.Steps = append(in.Steps, ranking.Step{MatchKey: c.MatchID.String(), EndedAt: c.EndedAt, Opponent: ranking.Virtual(opp), Score: score, Rules: r})
		metas = append(metas, meta{match: c.MatchID, rule: c.RuleVersion})
		lastRule = c.RuleVersion
	}
	tail, rv, err := h.Ranking.Rules(ctx, now)
	if err != nil {
		return err
	}
	in.Tail = tail
	final, steps := ranking.Replay(in)
	for i, s := range steps {
		if err := h.Repo.InsertStep(ctx, write.RecomputeStepRow{RecomputeID: row.ID, TenantID: tenant, Seq: i + 1, StudentID: row.StudentID,
			MatchID: metas[i].match, IdleSteps: s.IdleSteps, Opponent: map[string]any{"rating": round2(s.Opponent.R), "rd": round2(s.Opponent.RD)},
			Outcome: s.Score, RuleVersionID: metas[i].rule, Before: stateJSON(s.Before), After: stateJSON(s.After)}); err != nil {
			return fmt.Errorf("recompute step: %w", err)
		}
	}
	before := stateOf(rating)
	oldTier := deref(rating.Tier)
	a := rating
	a.Rating, a.Games, a.Tier, a.Peak = final.Rating, final.Games, nilIfEmpty(final.Tier), nilIfEmpty(final.Peak)
	switch {
	case len(steps) > 0:
		at := in.Steps[len(in.Steps)-1].EndedAt
		a.LastPlayed = &at
	case k > 0:
		at := chain[k-1].EndedAt
		a.LastPlayed = &at
	default:
		a.LastPlayed = nil
	}
	a.RuleVersion = lastRule
	if err := h.Ranking.SaveRating(ctx, a); err != nil {
		return err
	}
	provisional := tail.IsProvisional(a.Games, a.Rating.RD)
	from := chain[k].MatchID
	row.Status, row.FromMatchID, row.Replayed, row.Before, row.After, row.CompletedAt = recomputeDone, &from, len(steps), stateJSON(before),
		stateJSON(final), &now
	row.NextAttemptAt, row.LastError = nil, nil
	if err := h.Repo.SaveRecompute(ctx, row); err != nil {
		return err
	}
	t := tenant
	if err := h.Events.Publish(ctx, write.Event{Type: EventRatingRecomputed, SubjectType: "rating", SubjectID: row.StudentID.String(),
		PartitionKey: row.StudentID.String(), TenantID: &t, OccurredAt: now, Payload: map[string]any{"recompute_id": row.ID, "void_id": row.VoidID,
			"student_id": row.StudentID, "school_id": rating.School, "mode": row.Mode, "subject_id": row.SubjectID, "season_id": row.SeasonID,
			"rating": round2(a.Rating.R), "rd": round2(a.Rating.RD), "volatility": a.Rating.Sigma, "games_played": a.Games, "provisional": provisional,
			"tier_code": a.Tier, "peak_tier_code": a.Peak, "matches_replayed": len(steps), "rule_version_id": lastRule, "recomputed_at": now}}); err != nil {
		return err
	}
	if err := h.Audit.Record(ctx, audit.Event{Action: AuditRatingRecomputed, TargetType: "rating", TargetID: rating.ID.String(),
		Result: audit.ResultSuccess, Metadata: map[string]any{"recompute_id": row.ID, "void_id": row.VoidID, "student_id": row.StudentID,
			"matches_replayed": len(steps)}}); err != nil {
		return err
	}
	season, err := h.Ranking.SeasonAt(ctx, now)
	if err != nil {
		return err
	}
	mode, subject := row.Mode, row.SubjectID
	plan, err := h.Boards.Plan(ctx, season, []Increment{{Metric: ldb.MetricRating, Tenant: tenant, Member: ldb.Member{Tenant: tenant,
		School: a.School, Grade: a.Grade}, Student: row.StudentID, Subject: &subject, Mode: &mode, Amount: float64(int64(a.Rating.R + 0.5)), At: now,
		Set: true, Remove: provisional, OpenOnly: true}})
	if err != nil {
		return err
	}
	_ = rv
	newTier := deref(a.Tier)
	push := map[string]any{"mode": row.Mode, "subject_id": row.SubjectID, "season_id": row.SeasonID, "tier_code": a.Tier,
		"provisional": provisional, "provisional_games_required": tail.Provisional.MinGames, "games_played": a.Games}
	student := row.StudentID
	elapsed := time.Since(start)
	return h.after(ctx, func(ctx context.Context) {
		h.Boards.Apply(ctx, plan)
		// F142-AC-15: the tier is pushed (competition.tier.updated, as rating.updated does) only when it changed.
		if h.Push != nil && newTier != oldTier {
			if err := h.Push.Send(ctx, []uuid.UUID{student}, RealtimeTierUpdated, push); err != nil {
				slog.WarnContext(ctx, "competition: tier not pushed", "error", err)
			}
		}
		if h.Metrics != nil {
			h.Metrics.RecomputeDuration(elapsed)
		}
	})
}
