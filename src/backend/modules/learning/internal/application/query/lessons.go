package query

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/attemptview"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/dto"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/lesson"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/mathx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/media"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/observability"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
)

// Lessons reads a lesson for its student (getLesson, F031-AC-25, AC-29): the version pinned by the student's session, or
// the released version before any session; activities[].completed comes from the session; worked_examples are the
// worked example blocks of that same version, safe to show (F149). Never an answer.
type Lessons struct {
	Session read.Session
	Model   read.LessonReadModel
	// Media and Signer sign the media of the worked examples (F149-AC-03); nil = examples without media.
	Media  read.MediaReadModel
	Signer port.URLSigner
	Clock  func() time.Time
}

// Get is getLesson.
func (q Lessons) Get(ctx context.Context, lessonID uuid.UUID) (out dto.LessonView, err error) {
	ctx, done := observability.UseCase(ctx, "learning.query.GetLesson")
	defer func() { done(err) }()
	p, err := student(ctx)
	if err != nil {
		return out, err
	}
	err = q.Session.Read(ctx, func(ctx context.Context) error {
		s, err := q.Model.Session(ctx, p.UserID, lessonID)
		if err != nil {
			return err
		}
		var pinned *uuid.UUID
		if s != nil {
			pinned = &s.LessonVersionID
		}
		v, err := q.Model.Version(ctx, lessonID, pinned)
		if err != nil {
			return err
		}
		if v == nil || (pinned == nil && v.Status != "published") {
			return problem.New(problem.NotFound, "")
		}
		body, err := lesson.ParseBody(v.Body)
		if err != nil {
			return problem.New(problem.Internal, "the lesson body cannot be read")
		}
		acts := lesson.Activities(v.Body)
		ids := make([]uuid.UUID, len(acts))
		for i, a := range acts {
			ids[i] = a.ActivityID
		}
		info, err := q.Model.Activities(ctx, ids)
		if err != nil {
			return err
		}
		out = dto.LessonView{LessonID: lessonID, Version: v.VersionNo, Title: v.Title, SubjectID: v.SubjectID, ObjectiveIDs: v.ObjectiveIDs,
			EstimatedMinutes: body.EstimatedMinutes, CompletionRule: body.CompletionRule, Activities: []dto.LessonActivityView{}}
		if len(v.Summary) > 0 && string(v.Summary) != "null" {
			out.Summary = v.Summary
		}
		if out.ObjectiveIDs == nil {
			out.ObjectiveIDs = []uuid.UUID{}
		}
		if len(v.GradeLevels) > 0 {
			g := v.GradeLevels[0]
			out.GradeLevel = &g
		}
		for _, a := range acts {
			av := dto.LessonActivityView{ActivityID: a.ActivityID, ActivityType: info[a.ActivityID].ActivityType, Required: a.Required}
			if t := info[a.ActivityID].Title; len(t) > 0 {
				av.Title = t
			}
			if s != nil {
				av.Completed = slices.Contains(s.CompletedActivityIDs, a.ActivityID)
			}
			out.Activities = append(out.Activities, av)
		}
		if s != nil && s.Status == lesson.SessionCompleted {
			out.CompletedAt = s.EndedAt
		}
		if out.WorkedExamples, err = q.workedExamples(ctx, v.Body); err != nil {
			return err
		}
		trace.SpanFromContext(ctx).SetAttributes(attribute.Int("worked_examples.count", len(out.WorkedExamples)))
		return nil
	})
	return out, err
}

// workedExamples are the worked example blocks of the version body for the student (F149-AC-01…AC-04): formulas as
// math_ref + speech_text (lesson.DisplayExamples) and the signed URLs of their ready media; nil when the version has none.
func (q Lessons) workedExamples(ctx context.Context, body json.RawMessage) ([]dto.WorkedExampleView, error) {
	examples, err := lesson.DisplayExamples(body)
	if err != nil {
		return nil, problem.New(problem.Internal, "the lesson body cannot be read")
	}
	if len(examples) == 0 {
		return nil, nil
	}
	now := time.Now()
	if q.Clock != nil {
		now = q.Clock()
	}
	assets := map[uuid.UUID]media.Asset{}
	// Each formula also carries the CDN URL of its SVG in the public bucket (F063-AC-18, ADR-0055 §5), as the attempt items.
	svg := attemptview.MathURL(q.Signer)
	out := make([]dto.WorkedExampleView, 0, len(examples))
	for _, e := range examples {
		v := dto.WorkedExampleView{ID: e.ID, Title: e.Title, Problem: mathx.RawWithSVGURL(e.Problem, svg),
			SelfExplainPrompt: mathx.RawWithSVGURL(e.SelfExplainPrompt, svg), Steps: make([]dto.WorkedExampleStepView, 0, len(e.Steps))}
		for _, s := range e.Steps {
			v.Steps = append(v.Steps, dto.WorkedExampleStepView{Content: mathx.RawWithSVGURL(s.Content, svg), AudioRef: s.AudioRef})
		}
		if q.Media != nil && q.Signer != nil {
			keys := e.MediaKeys()
			for _, id := range keys {
				if _, seen := assets[id]; seen {
					continue
				}
				// An asset of another tenant or soft-deleted is 404 in the read model: no entry (F149-AC-03).
				if a, err := q.Media.Asset(ctx, id); err == nil {
					assets[id] = a
				} else if !isNotFound(err) {
					return nil, err
				}
			}
			v.Media = attemptview.ContentMedia(keys, assets, q.Signer, now)
		}
		out = append(out, v)
	}
	return out, nil
}
