package command

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/blueprint"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/contentmodel"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
)

// Dependencies of a clone for the preview of F045 T058 (previewTenantDataClone, ADMIN_PORTAL §3.7 step 3): each lister
// mirrors what Clone does with the latest version, read-only. Curriculum references (curriculum_version_id, topics,
// objectives) are not listed yet (F045 T066).

var (
	_ port.CloneDependencyLister = QuestionResource{}
	_ port.CloneDependencyLister = DocResource{}
)

func mediaDeps(refs []uuid.UUID) []port.CloneDependency {
	out := make([]port.CloneDependency, 0, len(refs))
	for _, id := range refs {
		out = append(out, port.CloneDependency{ResourceType: contentmodel.ResourceMedia, ID: id})
	}
	return out
}

// CloneDependencies implements port.CloneDependencyLister: Clone copies the latest version as it is, so every media
// asset it references is kept.
func (r QuestionResource) CloneDependencies(ctx context.Context, id uuid.UUID) ([]port.CloneDependency, error) {
	vs, err := r.Store.QuestionVersions(ctx, id)
	if err != nil || len(vs) == 0 {
		return nil, err
	}
	v := vs[0]
	docs := append([]json.RawMessage{v.Stem, v.RenderPayload, v.OptionFeedback, v.Explanation}, hintsOf(v.Hints)...)
	return mediaDeps(MediaRefs(v.MediaRefs, docs...)), nil
}

// CloneDependencies implements port.CloneDependencyLister: a question set follows its questions and an activity the
// questions and the question set of its question_source (cloneItems, cloneActivityRefs: tenant ones are copied,
// platform ones kept); every other reference of the latest version is kept as it is — its media, the activity of a
// lesson block, the fixed questions of a blueprint.
func (r DocResource) CloneDependencies(ctx context.Context, id uuid.UUID) ([]port.CloneDependency, error) {
	vs, err := r.Store.DocVersions(ctx, r.Type, id)
	if err != nil || len(vs) == 0 {
		return nil, err
	}
	v := vs[0]
	body := bodyOf(v)
	var out []port.CloneDependency
	switch r.Type {
	case contentmodel.TypeQuestionSet:
		for _, it := range v.Items {
			q, err := r.questionOf(ctx, it.QuestionID, it.QuestionVersionID)
			if err != nil {
				return nil, err
			}
			out = append(out, port.CloneDependency{ResourceType: contentmodel.ResourceQuestion, ID: q, Follow: true})
		}
	case contentmodel.TypeActivity:
		qvs, set := activitySource(body["config"])
		for _, qv := range qvs {
			q, err := r.questionOf(ctx, uuid.Nil, qv)
			if err != nil {
				return nil, err
			}
			out = append(out, port.CloneDependency{ResourceType: contentmodel.ResourceQuestion, ID: q, Follow: true})
		}
		if set != uuid.Nil {
			out = append(out, port.CloneDependency{ResourceType: contentmodel.ResourceQuestionSet, ID: set, Follow: true})
		}
	case contentmodel.TypeLesson, contentmodel.TypeLearningMaterial:
		for _, a := range blockActivities(body["blocks"]) {
			out = append(out, port.CloneDependency{ResourceType: contentmodel.ResourceActivity, ID: a})
		}
	case contentmodel.TypeAssessmentBlueprint:
		if d, err := blueprint.Parse(body["definition"]); err == nil {
			for _, qv := range d.FixedQuestions() {
				q, err := r.questionOf(ctx, uuid.Nil, qv)
				if err != nil {
					return nil, err
				}
				out = append(out, port.CloneDependency{ResourceType: contentmodel.ResourceQuestion, ID: q})
			}
		}
	}
	return append(out, mediaDeps(MediaRefs(v.MediaRefs, v.Body))...), nil
}

// questionOf returns the question of a referenced version (q when already known); a version that no longer
// resolves keeps its own id so the preview reports it as not found.
func (r DocResource) questionOf(ctx context.Context, q, qv uuid.UUID) (uuid.UUID, error) {
	if q != uuid.Nil {
		return q, nil
	}
	v, err := r.Questions.Store.QuestionVersionByID(ctx, qv)
	if err != nil {
		if pe, ok := problemOf(err); ok && pe.Code == problem.NotFound {
			return qv, nil
		}
		return uuid.Nil, err
	}
	return v.QuestionID, nil
}

// activitySource reads question_source of an activity config as cloneActivityRefs does: the question versions of
// questions[] and question_set_id (uuid.Nil when absent or not a UUID).
func activitySource(raw json.RawMessage) ([]uuid.UUID, uuid.UUID) {
	var cfg struct {
		Content struct {
			QuestionSource struct {
				Questions []struct {
					QuestionVersionID string `json:"question_version_id"`
				} `json:"questions"`
				QuestionSetID string `json:"question_set_id"`
			} `json:"question_source"`
		} `json:"content"`
	}
	if isNull(raw) || json.Unmarshal(raw, &cfg) != nil {
		return nil, uuid.Nil
	}
	src := cfg.Content.QuestionSource
	var qvs []uuid.UUID
	for _, q := range src.Questions {
		if id, err := uuid.Parse(q.QuestionVersionID); err == nil {
			qvs = append(qvs, id)
		}
	}
	set, err := uuid.Parse(src.QuestionSetID)
	if err != nil {
		set = uuid.Nil
	}
	return qvs, set
}

// blockActivities lists the activity_id of the activity blocks of a lesson or learning material, in order.
func blockActivities(raw json.RawMessage) []uuid.UUID {
	var blocks []struct {
		ActivityID *uuid.UUID `json:"activity_id"`
	}
	if isNull(raw) || json.Unmarshal(raw, &blocks) != nil {
		return nil
	}
	var out []uuid.UUID
	for _, b := range blocks {
		if b.ActivityID != nil {
			out = append(out, *b.ActivityID)
		}
	}
	return out
}
