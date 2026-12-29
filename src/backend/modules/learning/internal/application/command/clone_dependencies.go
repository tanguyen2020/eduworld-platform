package command

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/blueprint"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/contentmodel"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/lesson"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/questionset"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
)

// Dependencies of a clone for the preview of F045 T058 (previewTenantDataClone, ADMIN_PORTAL §3.7 step 3): each lister
// mirrors what Clone does with the latest version, read-only. Curriculum references (F045 T066) are listed as one
// dependency per referenced curriculum (resource_type curriculum, the unit of tenant assignment): Clone copies them as
// they are, never follows nor remaps them, so a platform curriculum must be assigned to the target tenant and a tenant
// curriculum is a reference the target cannot read.

var (
	_ port.CloneDependencyLister = QuestionResource{}
	_ port.CloneDependencyLister = DocResource{}
)

// errCurriculaNotWired: a lister without its curriculum store cannot tell the curriculum references (never a guessed
// graph).
var errCurriculaNotWired = errors.New("command: the clone preview needs the curriculum store to list curriculum references")

// errDocsNotWired: a question lister without its doc store cannot tell the type of a worked_example_ref (never a guessed
// graph).
var errDocsNotWired = errors.New("command: the clone preview needs the doc store to list worked example references")

func mediaDeps(refs []uuid.UUID) []port.CloneDependency {
	out := make([]port.CloneDependency, 0, len(refs))
	for _, id := range refs {
		out = append(out, port.CloneDependency{ResourceType: contentmodel.ResourceMedia, ID: id})
	}
	return out
}

// curriculumRefs are the curriculum ids a version references, by kind.
type curriculumRefs struct {
	versions, topics, objectives []uuid.UUID
}

func (c *curriculumRefs) add(versions, topics, objectives []uuid.UUID) {
	c.versions = append(c.versions, versions...)
	c.topics = append(c.topics, topics...)
	c.objectives = append(c.objectives, objectives...)
}

// curriculumDeps resolves each referenced curriculum version, topic and objective to its curriculum and returns one
// kept dependency per curriculum, in first-reference order (versions, topics, objectives). A reference that no longer
// resolves keeps its own id so the preview reports it as not found.
func curriculumDeps(ctx context.Context, store write.CurriculumStore, refs curriculumRefs) ([]port.CloneDependency, error) {
	seenRef := map[uuid.UUID]bool{}
	seen := map[uuid.UUID]bool{}
	var out []port.CloneDependency
	resolve := func(ids []uuid.UUID, of func(uuid.UUID) (uuid.UUID, error)) error {
		for _, id := range ids {
			if id == uuid.Nil || seenRef[id] {
				continue
			}
			seenRef[id] = true
			if store == nil {
				return errCurriculaNotWired
			}
			c, err := of(id)
			if err != nil {
				pe, ok := problemOf(err)
				if !ok || pe.Code != problem.NotFound {
					return err
				}
				c = id
			}
			if !seen[c] {
				seen[c] = true
				out = append(out, port.CloneDependency{ResourceType: contentmodel.ResourceCurriculum, ID: c})
			}
		}
		return nil
	}
	if err := resolve(refs.versions, func(id uuid.UUID) (uuid.UUID, error) {
		v, err := store.VersionByID(ctx, id)
		return v.CurriculumID, err
	}); err != nil {
		return nil, err
	}
	if err := resolve(refs.topics, func(id uuid.UUID) (uuid.UUID, error) {
		t, err := store.Topic(ctx, id)
		return t.CurriculumID, err
	}); err != nil {
		return nil, err
	}
	if err := resolve(refs.objectives, func(id uuid.UUID) (uuid.UUID, error) {
		o, err := store.Objective(ctx, id)
		return o.CurriculumID, err
	}); err != nil {
		return nil, err
	}
	return out, nil
}

// CloneDependencies implements port.CloneDependencyLister: Clone copies the latest version as it is, so the lesson or
// learning material of its worked_example_ref, every curriculum it references (curriculum_version_id, topic_id,
// objective_ids) and every media asset are kept.
func (r QuestionResource) CloneDependencies(ctx context.Context, id uuid.UUID) ([]port.CloneDependency, error) {
	vs, err := r.Store.QuestionVersions(ctx, id)
	if err != nil || len(vs) == 0 {
		return nil, err
	}
	v := vs[0]
	out, err := r.workedExampleDeps(ctx, v.WorkedExampleRef)
	if err != nil {
		return nil, err
	}
	cur, err := curriculumDeps(ctx, r.Curricula, curriculumRefs{versions: []uuid.UUID{v.CurriculumVersionID}, topics: []uuid.UUID{v.TopicID},
		objectives: v.ObjectiveIDs})
	if err != nil {
		return nil, err
	}
	out = append(out, cur...)
	docs := append([]json.RawMessage{v.Stem, v.RenderPayload, v.OptionFeedback, v.Explanation}, hintsOf(v.Hints)...)
	return append(out, mediaDeps(MediaRefs(v.MediaRefs, docs...))...), nil
}

// workedExampleDeps is the lesson or learning material of worked_example_ref (QUESTION_BANK §2, CONTENT_MODEL §9.2),
// kept as it is by Clone (never followed nor remapped): one dependency of the type the content item has (looked up as a
// lesson, then as a learning material, like checkWorkedExample); an item found as neither keeps resource_type lesson so
// the preview reports it not found. No reference (or a malformed one, refused at authoring) → no dependency.
func (r QuestionResource) workedExampleDeps(ctx context.Context, raw json.RawMessage) ([]port.CloneDependency, error) {
	if isNull(raw) {
		return nil, nil
	}
	var ref WorkedExampleRef
	if json.Unmarshal(raw, &ref) != nil || ref.ContentItemID == uuid.Nil {
		return nil, nil //nolint:nilerr // a malformed reference is no dependency (refused at authoring)
	}
	if r.Docs == nil {
		return nil, errDocsNotWired
	}
	for _, t := range []contentmodel.ContentType{contentmodel.TypeLesson, contentmodel.TypeLearningMaterial} {
		_, err := r.Docs.Doc(ctx, t, ref.ContentItemID)
		if err == nil {
			rt, _ := contentmodel.ResourceOf(t)
			return []port.CloneDependency{{ResourceType: rt, ID: ref.ContentItemID}}, nil
		}
		if pe, ok := problemOf(err); !ok || pe.Code != problem.NotFound {
			return nil, err
		}
	}
	return []port.CloneDependency{{ResourceType: contentmodel.ResourceLesson, ID: ref.ContentItemID}}, nil
}

// CloneDependencies implements port.CloneDependencyLister: a question set follows its questions and an activity the
// questions and the question set of its question_source (cloneItems, cloneActivityRefs: tenant ones are copied,
// platform ones kept); every other reference of the latest version is kept as it is — the activity of a lesson block,
// the fixed questions of a blueprint, the curricula of its metadata (curriculum_version_id, topic_ids, objective_ids)
// and of its body (LO/topic filters of the selection rules of a question set, of the selection of an activity and of
// the rules of a blueprint, LOs of the worked example blocks of a lesson or learning material), its media.
func (r DocResource) CloneDependencies(ctx context.Context, id uuid.UUID) ([]port.CloneDependency, error) {
	vs, err := r.Store.DocVersions(ctx, r.Type, id)
	if err != nil || len(vs) == 0 {
		return nil, err
	}
	v := vs[0]
	body := bodyOf(v)
	var out []port.CloneDependency
	var refs curriculumRefs
	if v.CurriculumVersionID != nil {
		refs.versions = []uuid.UUID{*v.CurriculumVersionID}
	}
	refs.add(nil, v.TopicIDs, v.ObjectiveIDs)
	switch r.Type {
	case contentmodel.TypeQuestionSet:
		for _, it := range v.Items {
			q, err := r.questionOf(ctx, it.QuestionID, it.QuestionVersionID)
			if err != nil {
				return nil, err
			}
			out = append(out, port.CloneDependency{ResourceType: contentmodel.ResourceQuestion, ID: q, Follow: true})
		}
		if d, err := questionset.Parse(body["definition"]); err == nil {
			for _, rule := range d.SelectionRules {
				refs.add(nil, rule.Filters.TopicIDs, rule.Filters.ObjectiveIDs)
			}
		}
	case contentmodel.TypeActivity:
		src := activitySource(body["config"])
		for _, qv := range src.questions {
			q, err := r.questionOf(ctx, uuid.Nil, qv)
			if err != nil {
				return nil, err
			}
			out = append(out, port.CloneDependency{ResourceType: contentmodel.ResourceQuestion, ID: q, Follow: true})
		}
		if src.set != uuid.Nil {
			out = append(out, port.CloneDependency{ResourceType: contentmodel.ResourceQuestionSet, ID: src.set, Follow: true})
		}
		refs.add(nil, src.topics, src.objectives)
	case contentmodel.TypeLesson, contentmodel.TypeLearningMaterial:
		activities, objectives := blockRefs(body["blocks"])
		for _, a := range activities {
			out = append(out, port.CloneDependency{ResourceType: contentmodel.ResourceActivity, ID: a})
		}
		refs.add(nil, nil, objectives)
	case contentmodel.TypeAssessmentBlueprint:
		if d, err := blueprint.Parse(body["definition"]); err == nil {
			for _, qv := range d.FixedQuestions() {
				q, err := r.questionOf(ctx, uuid.Nil, qv)
				if err != nil {
					return nil, err
				}
				out = append(out, port.CloneDependency{ResourceType: contentmodel.ResourceQuestion, ID: q})
			}
			objectives, topics := d.References()
			refs.add(nil, topics, objectives)
		}
	}
	cur, err := curriculumDeps(ctx, r.Curricula, refs)
	if err != nil {
		return nil, err
	}
	out = append(out, cur...)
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

// activityRefs is what the clone preview reads of question_source of an activity config.
type activityRefs struct {
	questions          []uuid.UUID // question versions of questions[]
	set                uuid.UUID   // question_set_id (uuid.Nil when absent or not a UUID)
	topics, objectives []uuid.UUID // filters of selection
}

// activitySource reads question_source of an activity config as cloneActivityRefs does (questions[] and
// question_set_id), and the LO/topic filters of its selection, which Clone keeps as they are.
func activitySource(raw json.RawMessage) activityRefs {
	var cfg struct {
		Content struct {
			QuestionSource struct {
				Questions []struct {
					QuestionVersionID string `json:"question_version_id"`
				} `json:"questions"`
				QuestionSetID string `json:"question_set_id"`
				Selection     *struct {
					TopicIDs     []string `json:"topic_ids"`
					ObjectiveIDs []string `json:"objective_ids"`
				} `json:"selection"`
			} `json:"question_source"`
		} `json:"content"`
	}
	var out activityRefs
	if isNull(raw) || json.Unmarshal(raw, &cfg) != nil {
		return out
	}
	src := cfg.Content.QuestionSource
	for _, q := range src.Questions {
		if id, err := uuid.Parse(q.QuestionVersionID); err == nil {
			out.questions = append(out.questions, id)
		}
	}
	if set, err := uuid.Parse(src.QuestionSetID); err == nil {
		out.set = set
	}
	if s := src.Selection; s != nil {
		out.topics, out.objectives = parseIDs(s.TopicIDs), parseIDs(s.ObjectiveIDs)
	}
	return out
}

// parseIDs keeps the valid UUIDs of ids, in order.
func parseIDs(ids []string) []uuid.UUID {
	var out []uuid.UUID
	for _, s := range ids {
		if id, err := uuid.Parse(s); err == nil {
			out = append(out, id)
		}
	}
	return out
}

// blockRefs lists, in block order, the activity_id of the activity blocks of a lesson or learning material and the
// objective_ids of its worked example blocks.
func blockRefs(raw json.RawMessage) (activities, objectives []uuid.UUID) {
	var blocks []struct {
		Kind         string     `json:"kind"`
		ActivityID   *uuid.UUID `json:"activity_id"`
		ObjectiveIDs []string   `json:"objective_ids"`
	}
	if isNull(raw) || json.Unmarshal(raw, &blocks) != nil {
		return nil, nil
	}
	for _, b := range blocks {
		if b.ActivityID != nil {
			activities = append(activities, *b.ActivityID)
		}
		if b.Kind == lesson.KindWorkedExample {
			objectives = append(objectives, parseIDs(b.ObjectiveIDs)...)
		}
	}
	return activities, objectives
}
