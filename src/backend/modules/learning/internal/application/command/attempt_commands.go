package command

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/attemptview"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/dto"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/activity"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/activity/videolesson"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/attempt"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/i18ntext"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/question"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/idempotency"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/ids"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/observability"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
)

// StartActivityInput is ActivityAttemptStart of startActivityAttempt.
type StartActivityInput struct {
	ActivityID       uuid.UUID
	Mode             string
	ContextType      string
	ContextID        *uuid.UUID
	RecommendationID *uuid.UUID
	AcceptLanguage   string
}

// publicStartModes are the modes a student starts from an activity in F030 (assignment F041, retry_wrong and
// diagnostic F032; quest and challenge through the facade of module game).
var publicStartModes = []attempt.Mode{attempt.ModePractice, attempt.ModeMinigame, attempt.ModeAssignment}

var practiceContexts = []string{"free_play", "lesson", "recommendation"}

func (h Attempts) studentSchool(ctx context.Context, p authz.Principal) (uuid.UUID, *int, error) {
	school, grade, err := h.Students.StudentSchool(ctx, p.UserID)
	if err != nil {
		return uuid.Nil, nil, err
	}
	if school == nil {
		// Not in the projection of the tenant (ref.students, F020): no learning data can be attributed [Proposed].
		return uuid.Nil, nil, problem.New(problem.PermissionDenied, "the student is not enrolled in this tenant")
	}
	return *school, grade, nil
}

func (h Attempts) checkStartRate(ctx context.Context, studentID uuid.UUID) error {
	rate := h.StartRate
	if rate <= 0 {
		rate = AttemptStartRate
	}
	n, err := h.Store.StartedSince(ctx, studentID, h.now().Add(-time.Hour))
	if err != nil {
		return err
	}
	if n >= rate {
		return problem.New(problem.RateLimited, "attempt_start_rate reached").Retry()
	}
	return nil
}

// replayed returns the attempt a student already started with this Idempotency-Key, or the open practice attempt
// on the same version (F030-AC-04, AC-05), as the response of the start.
func (h Attempts) resumeView(ctx context.Context, a attempt.Attempt) (dto.AttemptView, error) {
	_, _, src, err := h.versionOf(ctx, a)
	if err != nil {
		return dto.AttemptView{}, err
	}
	return h.openView(ctx, a, src)
}

// openView is the view of an open attempt a start resumes, with its saved responses (F066-AC-07).
func (h Attempts) openView(ctx context.Context, a attempt.Attempt, src *ActivitySource) (dto.AttemptView, error) {
	saved, err := h.savedResponses(ctx, a)
	if err != nil {
		return dto.AttemptView{}, err
	}
	return h.view(ctx, a, nil, src, saved, nil)
}

// savedResponses are the saved_responses of a resumed attempt (F066-AC-07): the latest response of every answered item
// in item order, with the hints already revealed (the game client renders the start response as is).
func (h Attempts) savedResponses(ctx context.Context, a attempt.Attempt) ([]dto.SavedResponseView, error) {
	if len(a.Items) == 0 {
		return []dto.SavedResponseView{}, nil
	}
	latest, err := h.Store.LatestResponses(ctx, a.ID)
	if err != nil {
		return nil, err
	}
	saved := make([]dto.SavedResponseView, 0, len(latest))
	for _, it := range a.Items {
		if r, ok := latest[it.Position]; ok {
			saved = append(saved, dto.SavedResponseView{Position: it.Position, Response: r, HintsRevealed: it.HintsRevealed})
		}
	}
	return saved, nil
}

// StartActivity starts (or resumes) an attempt on the current release of an activity (F030-AC-01…AC-06): the version
// and every item are pinned at start, the client gets render payloads without answers.
func (h Attempts) StartActivity(ctx context.Context, in StartActivityInput) (out dto.AttemptView, err error) {
	ctx, done := observability.UseCase(ctx, "learning.command.StartActivityAttempt")
	defer func() { done(err) }()
	ctx = withRequestedLanguage(ctx, in.AcceptLanguage)
	p, err := student(ctx)
	if err != nil {
		return out, err
	}
	mode := attempt.Mode(in.Mode)
	if mode == "" {
		mode = attempt.ModePractice
	}
	if !contains(publicStartModes, mode) {
		return out, problem.Invalid("/mode", problem.SubInvalid, "this mode is not available from an activity in this release")
	}
	ctxType, ctxID := in.ContextType, in.ActivityID
	if ctxType == "" {
		ctxType = "free_play"
	}
	if mode == attempt.ModeAssignment {
		return h.startAssignment(ctx, p, in)
	}
	if !contains(practiceContexts, ctxType) {
		return out, problem.Invalid("/context_type", problem.SubInvalid, "this context is not available in this release")
	}
	if ctxType != "free_play" {
		if in.ContextID == nil {
			return out, problem.Invalid("/context_id", problem.SubRequired, "is required with context_type "+ctxType)
		}
		ctxID = *in.ContextID
	}
	if mode == attempt.ModeMinigame {
		ctxType = "minigame_session"
	}
	key := idemKey(ctx)
	err = h.UoW.Do(ctx, func(ctx context.Context) error {
		if prev, err := h.Store.AttemptByKey(ctx, p.UserID, key); err != nil || prev != nil {
			if err == nil {
				out, err = h.resumeView(ctx, *prev)
			}
			return err
		}
		school, _, err := h.studentSchool(ctx, p)
		if err != nil {
			return err
		}
		src, err := LoadActivityVersion(ctx, h.Docs, h.Registry, in.ActivityID, nil)
		if err != nil {
			return err
		}
		rec, err := h.followedRecommendation(ctx, p, in.RecommendationID)
		if err != nil {
			return err
		}
		if ctxType == "lesson" && h.Lessons != nil {
			if err := h.Lessons.Pin(ctx, PinInput{StudentID: p.UserID, TenantID: *p.TenantID, SchoolID: school, LessonID: ctxID,
				ActivityID: in.ActivityID, Mode: string(mode), RecommendationID: recommendationID(rec)}); err != nil {
				return err
			}
		}
		now := h.now()
		if mode == attempt.ModePractice {
			open, err := h.Store.OpenPractice(ctx, p.UserID, src.Version.ID)
			if err != nil {
				return err
			}
			if open != nil && open.CheckActive(now, h.policy()) == nil && !open.Abandon(now, h.policy()) {
				out, err = h.openView(ctx, *open, &src)
				if err != nil {
					return err
				}
				return idempotency.SetResult(ctx, out)
			}
			if open != nil {
				return problem.New(problem.Conflict, "the previous attempt is being closed; retry shortly").Retry()
			}
		}
		if err := h.checkStartRate(ctx, p.UserID); err != nil {
			return err
		}
		a, rendered, err := h.newActivityAttempt(ctx, p, school, src, mode, ctxType, ctxID, recommendationID(rec), in.AcceptLanguage, key, now)
		if err != nil {
			return err
		}
		if err := h.startRecommendation(ctx, rec, a.ID); err != nil {
			return err
		}
		if out, err = h.view(ctx, a, rendered, &src, nil, nil); err != nil {
			return err
		}
		return idempotency.SetResult(ctx, out)
	})
	return out, err
}

func contains[T comparable](s []T, v T) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

// displayLanguage is the language of the attempt (ADR-0056): the language asked when the activity has it, otherwise
// its content language; fixed for the whole attempt.
func displayLanguage(acceptLanguage string, title json.RawMessage, contentLanguage string) string {
	want := i18ntext.Locale(acceptLanguage)
	_, served := i18ntext.Resolve(title, want, contentLanguage)
	return served
}

// newActivityAttempt pins the items of an activity version and inserts the attempt with its activity.started events.
// A challenge draw (F076, at most one) replaces the activity items by questions of the grade and difficulty band.
func (h Attempts) newActivityAttempt(ctx context.Context, p authz.Principal, school uuid.UUID, src ActivitySource, mode attempt.Mode, ctxType string,
	ctxID uuid.UUID, recommendation *uuid.UUID, acceptLanguage, key string, now time.Time, draw ...*challengeDraw) (attempt.Attempt, []question.Rendered, error) {
	// Mini-game activities (F073-AC-14): the configuration version is pinned and the items come from its question source.
	if _, ok := src.Plugin.(activity.GameScored); ok {
		if len(draw) > 0 && draw[0] != nil {
			return attempt.Attempt{}, nil, problem.New(problem.ActivityConfigInvalid, "a challenge activity draws questions (no mini-game)")
		}
		return h.startMinigameActivity(ctx, p, school, src, minigameStart{mode: mode, ctxType: ctxType, ctxID: ctxID,
			recommendation: recommendation, acceptLanguage: acceptLanguage, key: key, now: now})
	}
	seed := randomSeed()
	allowed := src.Plugin.AllowedQuestionTypes(src.Config)
	// Media activities (F065): the items are the embedded questions by at_ms, never shuffled; the video must be ready.
	qids, media, err := h.timelineStart(ctx, src)
	if err != nil {
		return attempt.Attempt{}, nil, err
	}
	// Simulations (F066-AC-10): the items are the conclusion questions in order; the seed follows seed_policy.
	if sp, ok := src.Plugin.(activity.Simulated); ok {
		if qids, err = sp.SimulationQuestions(src.DomainVersion()); err != nil {
			return attempt.Attempt{}, nil, err
		}
		seed = sp.Seed(src.DomainVersion(), seed)
		media = true
	}
	if !media {
		if qids, err = h.sourceQuestions(ctx, src.Config.Content.QuestionSource, src.Version.SubjectID, src.Version.GradeLevels, allowed, seed); err != nil {
			return attempt.Attempt{}, nil, err
		}
	}
	timeLimit := src.TimeLimit()
	if len(draw) > 0 && draw[0] != nil {
		if media {
			return attempt.Attempt{}, nil, problem.New(problem.ActivityConfigInvalid, "a challenge activity draws questions (no media or simulation)")
		}
		if qids, err = h.challengeQuestions(ctx, *draw[0], src, allowed, len(qids), seed); err != nil {
			return attempt.Attempt{}, nil, err
		}
		if draw[0].timeLimit != nil {
			timeLimit = draw[0].timeLimit
		}
	}
	var items []attempt.Item
	var rendered []question.Rendered
	if !media || len(qids) > 0 {
		if items, rendered, err = h.pinItems(ctx, qids, seed, !media && activity.Bool(src.Config.Interaction.ShuffleItems, true), allowed); err != nil {
			return attempt.Attempt{}, nil, err
		}
	}
	activityID := src.Doc.ID
	a := attempt.New(attempt.Start{ID: ids.New(), TenantID: *p.TenantID, SchoolID: school, StudentID: p.UserID, Mode: mode, ContextType: ctxType,
		ContextID: ctxID, ActivityID: &activityID, ActivityType: src.Body.ActivityType, SourceKind: "activity", SourceVersionID: src.Version.ID,
		Seed: seed, Now: now, TimeLimitSeconds: timeLimit, ActivityFeedback: src.Config.Feedback.Timing,
		DisplayLanguage: displayLanguage(acceptLanguage, src.Version.Title, src.Version.ContentLanguage), RecommendationID: recommendation,
		IdempotencyKey: key, Items: items})
	if err := h.Store.InsertAttempt(ctx, a); err != nil {
		return a, nil, err
	}
	if _, tl := src.Plugin.(activity.Timeline); tl && h.Progress != nil {
		if err := h.Progress.SaveProgress(ctx, videolesson.NewProgress(a.ID, a.TenantID, a.SchoolID, now)); err != nil {
			return a, nil, err
		}
	}
	return a, rendered, h.started(ctx, a)
}

// RespondInput is ActivityResponseSubmission (kind question, or cue_answer of a media activity with CueID).
type RespondInput struct {
	AttemptID       uuid.UUID
	Kind            string
	Position        int
	CueID           string
	Response        json.RawMessage
	ClientElapsedMS *int64
}

// Respond grades one response on the server (F030-AC-08…AC-11): answer key of the pinned version, server times,
// append-only answer and learning event question.answered in one transaction; the result follows FeedbackTiming.
// Score, correctness and durations sent by the client are never read (ADR-0016).
func (h Attempts) Respond(ctx context.Context, in RespondInput) (out dto.ResponseResultView, err error) {
	ctx, done := observability.UseCase(ctx, "learning.command.SubmitActivityResponse")
	defer func() { done(err) }()
	p, err := student(ctx)
	if err != nil {
		return out, err
	}
	if in.Position < 1 && in.CueID == "" {
		return out, problem.Invalid("/position", problem.SubRequired, "is required for a question response")
	}
	if len(in.Response) == 0 || string(in.Response) == "null" {
		return out, problem.New(problem.InvalidResponse, "the response is missing")
	}
	if err := h.checkAnswerRate(ctx, RateAnswer, p.UserID, in.AttemptID); err != nil {
		return out, err
	}
	key := idemKey(ctx)
	err = retryAttemptWrite(ctx, h.UoW, func(ctx context.Context) error {
		a, err := h.loadOwn(ctx, p, in.AttemptID)
		if err != nil {
			return err
		}
		_, grade, err := h.studentSchool(ctx, p)
		if err != nil {
			return err
		}
		plugin, v, _, err := h.versionOf(ctx, a)
		if err != nil {
			return err
		}
		vc, media, err := timeline(plugin, v)
		if err != nil {
			return err
		}
		if in.Kind == KindCueAnswer && !media {
			return problem.Invalid("/kind", problem.SubInvalid, "cue_answer is only for media activities")
		}
		if in.Kind == KindSimulationQuestion && v.Type != activity.Simulation {
			return problem.Invalid("/kind", problem.SubInvalid, "simulation_question is only for simulation activities")
		}
		if in.CueID != "" {
			if in.Position = vc.CuePosition(in.CueID); in.Position == 0 {
				return problem.Invalid("/cue_id", problem.SubInvalid, "is not a cue of the video")
			}
		}
		pol := h.policy()
		now := h.now()
		ans, err := a.Respond(in.Position, now, pol, pol.AnswerLimit(grade), activity.Bool(v.Config.Interaction.AllowUnscoredRetry, true), in.ClientElapsedMS)
		if err != nil {
			// F073-AC-11: a late answer of a timed mini-game (past deadline_at + deadline_grace, or already expired).
			if a.GameScored() && a.DeadlinePassed(now, pol) {
				return problem.New(problem.AttemptDeadlinePassed, "")
			}
			return attemptProblem(err)
		}
		// F073-AC-08: the served moment of the item is the previous answer or the start (read before this answer is stored).
		var last *time.Time
		if a.GameScored() {
			if last, err = h.Store.LastAnsweredAt(ctx, a.ID); err != nil {
				return err
			}
			ans.ServerMS = attempt.ServedInterval(a.StartedAt, last, now)
		}
		it, _ := a.Item(in.Position)
		var pres question.Presentation
		_ = json.Unmarshal(it.Presentation, &pres)
		g, err := h.Delivery.Grade(ctx, it.QuestionVersionID, pres, in.Response)
		if err != nil {
			return err
		}
		score := min(max(g.Score, 0), it.MaxScore)
		// F032: min_response_ms and the review metadata come from the pinned version (rapid_guess, review list).
		var qv dto.QuestionVersion
		if h.Self != nil {
			if qv, err = h.Questions.QuestionVersionByID(ctx, it.QuestionVersionID); err != nil {
				return err
			}
		}
		rapid := h.Self.rapidGuess(ctx, a, *it, qv, ans, grade)
		a.Record(ans, g.IsCorrect, score)
		// F073-AC-08, AC-09: game points from the server interval, the streak and the grade only — never a score,
		// correctness, game score or elapsed time sent by the client.
		var game *activity.GamePoints
		if gs, ok := plugin.(activity.GameScored); ok && a.GameScored() {
			v.StudentGrade = grade
			gp := gs.ScoreAnswer(v, activity.GameAnswer{Correct: g.IsCorrect, Scored: ans.IsScored, ServerMS: ans.ServerMS, Streak: a.GameStreak,
				Score: *a.GameScore})
			a.ApplyGame(gp)
			game = &gp
		}
		it, _ = a.Item(in.Position)
		// Lock order (ACTIVITY_ENGINE §9): the attempt row, then the item row.
		if err := h.Store.UpdateAttempt(ctx, a, a.RowVersion); err != nil {
			return err
		}
		if err := h.Store.UpdateItem(ctx, *it); err != nil {
			return err
		}
		if err := h.Store.InsertAnswer(ctx, write.AnswerRow{ID: ids.New(), TenantID: a.TenantID, SchoolID: a.SchoolID, AttemptID: a.ID,
			Position: in.Position, QuestionVersionID: it.QuestionVersionID, Response: in.Response, IsCorrect: g.IsCorrect, Score: score,
			AnsweredAt: now, ClientElapsedMS: in.ClientElapsedMS, ResponseMS: ans.ResponseMS, AttemptNo: ans.AttemptNo, IsScored: ans.IsScored,
			IdempotencyKey: key, HintsUsed: ans.HintsUsed, RapidGuess: rapid}); err != nil {
			return err
		}
		if err := h.Self.recordAnswer(ctx, a, *it, qv, ans, g.IsCorrect, rapid, now); err != nil {
			return err
		}
		if media {
			if err := h.cueAnswered(ctx, a, vc, *it, ans, g.IsCorrect, rapid, pol.AnswerLimit(grade)); err != nil {
				return err
			}
		}
		if err := h.learningEvent(ctx, a, EventQuestionAnswered, "qa:"+a.ID.String()+":"+itoa(in.Position)+":"+itoa(ans.AttemptNo), now,
			it.ObjectiveIDs, "student", map[string]any{"attempt_id": a.ID, "position": in.Position, "question_version_id": it.QuestionVersionID,
				"question_type": it.QuestionType, "is_correct": g.IsCorrect, "is_scored": ans.IsScored, "score": learningScore(score, it.MaxScore), "response_ms": ans.ResponseMS,
				"attempt_no": ans.AttemptNo, "hints_used": ans.HintsUsed, "rapid_guess": rapid}); err != nil {
			return err
		}
		// rapid_guess is never returned to the student (F032-AC-20, R19).
		out = dto.ResponseResultView{Accepted: true, Position: in.Position, HintsUsed: ans.HintsUsed}
		if a.ShowsItemFeedback() {
			c, s := g.IsCorrect, score
			out.IsCorrect, out.Score = &c, &s
			if activity.Bool(v.Config.Feedback.ShowExplanation, true) {
				exp, err := h.Delivery.Explanation(ctx, it.QuestionVersionID)
				if err != nil {
					return err
				}
				// F063-AC-18, ADR-0111: the formulas of the explanation are placeholders at their place in the text and
				// MathAssetRef (svg_url + speech_text, never the LaTeX) in explanation_math_assets.
				out.Explanation, out.ExplanationMathAssets = attemptview.StudentText(exp, a.DisplayLanguage, 4000, 50)
			}
			fb, err := h.answerFeedback(ctx, it.QuestionVersionID, g.SelectedOptionIDs, a.DisplayLanguage, !g.IsCorrect)
			if err != nil {
				return err
			}
			out.Feedback = fb
			// The game points would reveal the correctness: returned only with the item feedback (F073-AC-08).
			if game != nil {
				pts, streak := game.Points, game.Streak
				out.GamePoints, out.Streak = &pts, &streak
			}
		}
		return idempotency.SetResult(ctx, out)
	})
	return out, err
}

// answerFeedback is the feedback of the (first) option chosen, when the question has one, and after a wrong answer the
// worked example of the pinned version (ACTIVITY_ENGINE §8.2, F063-AC-17).
func (h Attempts) answerFeedback(ctx context.Context, versionID uuid.UUID, selected []string, lang string, wrong bool) (*dto.AnswerFeedbackView, error) {
	fb, err := h.Delivery.Feedback(ctx, versionID)
	if err != nil {
		return nil, err
	}
	var option string
	if len(selected) > 0 {
		option = selected[0]
	}
	return attemptview.AnswerFeedback(fb, option, lang, wrong), nil
}

// Pause sets paused_at of an in-progress attempt (F030-AC-17). The texts stay in the language the attempt displays;
// translation_missing compares with acceptLanguage, as on start and get (F063-AC-13).
func (h Attempts) Pause(ctx context.Context, id uuid.UUID, acceptLanguage string) (out dto.AttemptView, err error) {
	ctx, done := observability.UseCase(ctx, "learning.command.PauseActivityAttempt")
	defer func() { done(err) }()
	ctx = withRequestedLanguage(ctx, acceptLanguage)
	p, err := student(ctx)
	if err != nil {
		return out, err
	}
	err = retryAttemptWrite(ctx, h.UoW, func(ctx context.Context) error {
		a, err := h.loadOwn(ctx, p, id)
		if err != nil {
			return err
		}
		row := a.RowVersion
		if err := a.Pause(h.now(), h.policy()); err != nil {
			return attemptProblem(err)
		}
		if err := h.Store.UpdateAttempt(ctx, a, row); err != nil {
			return err
		}
		_, _, src, err := h.versionOf(ctx, a)
		if err != nil {
			return err
		}
		if out, err = h.view(ctx, a, nil, src, nil, nil); err != nil {
			return err
		}
		return idempotency.SetResult(ctx, out)
	})
	return out, err
}

// Submit submits an attempt once (F030-AC-12, AC-13): conditional transition on the row version, score of the plugin
// from the scored answers, duration on the server clock, effective evaluation, learning events and outbox
// activity.submitted + activity.graded in one transaction. Another key after the submit is 409
// ATTEMPT_ALREADY_SUBMITTED; the same key replays the stored answer (pkg/httpx). A save that loses the row version to
// another request of the student (the last heartbeat) reloads and submits again (retryAttemptWrite): 409
// ATTEMPT_ALREADY_SUBMITTED only when the reloaded attempt is submitted, 409 CONFLICT retryable when every run loses.
// translation_missing of the response compares with acceptLanguage (F063-AC-13).
func (h Attempts) Submit(ctx context.Context, id uuid.UUID, acceptLanguage string) (out dto.AttemptView, err error) {
	ctx, done := observability.UseCase(ctx, "learning.command.SubmitActivityAttempt")
	defer func() { done(err) }()
	ctx = withRequestedLanguage(ctx, acceptLanguage)
	// MONITORING §3: every student submit by mode and result; a completion once the transaction committed.
	mode := labelUnknown
	var completion *[4]string
	var tooFast *float64 // ANTI_CHEAT §10: share of the scored answers flagged rapid_guess (nil = not measured)
	defer func() {
		if h.Metrics == nil {
			return
		}
		if r := submitResult(err); r != "" {
			h.Metrics.Submitted(mode, r)
		}
		if err == nil && completion != nil {
			h.Metrics.Completed(completion[0], completion[1], completion[2], completion[3])
		}
		if err == nil && tooFast != nil {
			h.Metrics.TooFastRatio(mode, *tooFast)
		}
	}()
	p, err := student(ctx)
	if err != nil {
		return out, err
	}
	if err := h.checkAnswerRate(ctx, RateSubmit, p.UserID, id); err != nil {
		return out, err
	}
	err = retryAttemptWrite(ctx, h.UoW, func(ctx context.Context) error {
		a, err := h.loadOwn(ctx, p, id)
		if err != nil {
			return err
		}
		mode = string(a.Mode)
		if a.Status == attempt.StatusSubmitted || a.Status == attempt.StatusGraded {
			return problem.New(problem.AttemptAlreadySubmitted, "")
		}
		// Media activities (F065-AC-10): required cues first; completion follows the watched ratio.
		outcome, err := h.timelineOutcome(ctx, a)
		if err != nil {
			return err
		}
		if outcome != nil && len(outcome.MissingRequired) > 0 {
			pe := problem.New(problem.CueAnswerRequired, "a required embedded question is not answered")
			for _, id := range outcome.MissingRequired {
				pe.AddField("/pending_cue_ids", problem.SubRequired, id)
			}
			return pe
		}
		ev, src, err := h.gradeAttempt(ctx, &a, attempt.ReasonManual)
		if err != nil {
			return err
		}
		if err := h.completed(ctx, a, outcome); err != nil {
			return err
		}
		if err := h.simulationCompleted(ctx, a); err != nil {
			return err
		}
		if completion, err = h.completionLabels(ctx, a, src); err != nil {
			return err
		}
		if tooFast, err = h.tooFastRatio(ctx, a); err != nil {
			return err
		}
		if _, visibleAt, err := h.resultRelease(ctx, a, h.now()); err != nil {
			return err
		} else if visibleAt == nil {
			ev = nil // F041-AC-19: no result before the assignment releases it
		}
		if out, err = h.view(ctx, a, nil, src, nil, ev); err != nil {
			return err
		}
		return idempotency.SetResult(ctx, out)
	})
	return out, err
}

// gradeAttempt submits and grades an attempt in the transaction of ctx (manual submit or timeout of the worker).
func (h Attempts) gradeAttempt(ctx context.Context, a *attempt.Attempt, reason string) (*dto.EvaluationView, *ActivitySource, error) {
	plugin, v, src, err := h.versionOf(ctx, *a)
	if err != nil {
		return nil, nil, err
	}
	row := a.RowVersion
	res := plugin.Evaluate(v, a.ItemResults())
	// Simulations (F066-AC-15, AC-16): the goals of the last verified run are added to the questions.
	if sp, ok := plugin.(activity.Simulated); ok {
		last, anyRun, err := h.lastRun(ctx, *a)
		if err != nil {
			return nil, nil, err
		}
		var done bool
		res, done = sp.EvaluateRuns(v, a.ItemResults(), last, anyRun)
		if res.MaxScore == 0 { // not verifiable and no question: scored by completion, like a media activity
			res.MaxScore = max(v.Config.Evaluation.MaxScore, 1)
			if done {
				res.Score = res.MaxScore
			}
		}
	}
	// A media activity without embedded question is scored by its completion strategy (F065 [Proposed]): max_score of
	// the version (≥ 1) when the completion rule is met, 0 otherwise — a score always has max > 0 (learning-event).
	if res.MaxScore == 0 {
		o, err := h.timelineOutcome(ctx, *a)
		if err != nil {
			return nil, nil, err
		}
		if o != nil {
			res.MaxScore = max(v.Config.Evaluation.MaxScore, 1)
			if o.Completed {
				res.Score = res.MaxScore
			}
		}
	}
	// F073-AC-10: the game score kept by the answers and the completion rule of the pinned configuration, apart from the
	// learning score.
	mg := outcomeOf(plugin, v, *a, a.ItemResults())
	if err := a.Submit(h.now(), h.policy(), reason, res); err != nil {
		return nil, nil, attemptProblem(err)
	}
	if err := h.Store.UpdateAttempt(ctx, *a, row); err != nil {
		// VERSION_MISMATCH stays as it is: another writer (a heartbeat, an answer, a concurrent submit) committed since
		// the load and the attempt may still be in_progress, so it is not ATTEMPT_ALREADY_SUBMITTED. The caller decides on
		// the reloaded attempt: Submit runs again (retryAttemptWrite), the lifecycle job skips it until its next run.
		return nil, nil, err
	}
	evID := ids.New()
	d := map[string]any{"items": a.ItemResults(), "strategies": res.Strategies}
	if mg != nil {
		d["minigame"] = mg.details()
	}
	details, _ := json.Marshal(d)
	if err := h.Store.InsertEvaluation(ctx, write.EvaluationRow{ID: evID, AttemptID: a.ID, Source: "system", Status: "final", Score: res.Score,
		MaxScore: res.MaxScore, Passed: res.Passed, Details: details, Effective: true}); err != nil {
		return nil, nil, err
	}
	if err := h.graded(ctx, *a, res, evID, mg); err != nil {
		return nil, nil, err
	}
	ev := &dto.EvaluationView{EvaluationID: evID, AttemptID: a.ID, Source: "system", Status: "final", Score: res.Score, MaxScore: res.MaxScore,
		Passed: res.Passed, Effective: true, CreatedAt: *a.GradedAt}
	mg.view(ev)
	return ev, src, nil
}
