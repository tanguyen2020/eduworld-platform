package command

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/dto"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/contentmodel"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
)

// depCurricula is a TEST double (R17) of write.CurriculumStore: the curriculum of each version, topic and objective;
// an unknown id is 404 NOT_FOUND, a fail id a database error.
type depCurricula struct {
	write.CurriculumStore
	of    map[uuid.UUID]uuid.UUID // version/topic/objective → curriculum
	fail  uuid.UUID
	calls int
}

func (c *depCurricula) curriculum(id uuid.UUID) (uuid.UUID, error) {
	c.calls++
	if id == c.fail {
		return uuid.Nil, errors.New("database down")
	}
	cur, ok := c.of[id]
	if !ok {
		return uuid.Nil, problem.New(problem.NotFound, "not found")
	}
	return cur, nil
}

func (c *depCurricula) VersionByID(_ context.Context, id uuid.UUID) (dto.CurriculumVersion, error) {
	cur, err := c.curriculum(id)
	return dto.CurriculumVersion{ID: id, CurriculumID: cur}, err
}

func (c *depCurricula) Topic(_ context.Context, id uuid.UUID) (dto.Topic, error) {
	cur, err := c.curriculum(id)
	return dto.Topic{ID: id, CurriculumID: cur}, err
}

func (c *depCurricula) Objective(_ context.Context, id uuid.UUID) (dto.Objective, error) {
	cur, err := c.curriculum(id)
	return dto.Objective{ID: id, CurriculumID: cur}, err
}

// depQuestions is a TEST double of write.QuestionStore: the latest version of each question.
type depQuestions struct {
	write.QuestionStore
	latest map[uuid.UUID]dto.QuestionVersion
}

func (q depQuestions) QuestionVersions(_ context.Context, id uuid.UUID) ([]dto.QuestionVersion, error) {
	if v, ok := q.latest[id]; ok {
		return []dto.QuestionVersion{v}, nil
	}
	return nil, nil
}

func (q depQuestions) QuestionVersionByID(_ context.Context, id uuid.UUID) (dto.QuestionVersion, error) {
	for _, v := range q.latest {
		if v.ID == id {
			return v, nil
		}
	}
	return dto.QuestionVersion{}, problem.New(problem.NotFound, "not found")
}

// depDocs is a TEST double of write.DocStore: the latest version of each item.
type depDocs struct {
	write.DocStore
	latest map[uuid.UUID]dto.DocVersion
}

func (d depDocs) DocVersions(_ context.Context, _ contentmodel.ContentType, id uuid.UUID) ([]dto.DocVersion, error) {
	if v, ok := d.latest[id]; ok {
		return []dto.DocVersion{v}, nil
	}
	return nil, nil
}

func curDep(id uuid.UUID) port.CloneDependency {
	return port.CloneDependency{ResourceType: contentmodel.ResourceCurriculum, ID: id}
}

func sameDeps(t *testing.T, name string, got, want []port.CloneDependency) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: %+v, want %+v", name, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s: dependency %d = %+v, want %+v", name, i, got[i], want[i])
		}
	}
}

func mustJSON(t *testing.T, v any) json.RawMessage {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// F045 T066 (OQ F057-1): the curriculum references of the latest version — curriculum_version_id, topics and objectives
// of the metadata, the LO/topic filters of the selection rules of a question set, of the selection of an activity and of
// the rules of a blueprint, the LOs of the worked example blocks of a lesson — are listed once per curriculum, kept (Clone
// copies them as they are, never follows them), after the content dependencies and before the media; a reference that no
// longer resolves keeps its own id (the preview reports it not found).
func TestCloneDependenciesCurriculumRefs(t *testing.T) {
	curA, curB, curC := uuid.New(), uuid.New(), uuid.New()
	verA, topicA, loA, loA2 := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	verB, topicB, loB := uuid.New(), uuid.New(), uuid.New()
	topicC, loC, loGone := uuid.New(), uuid.New(), uuid.New()
	cur := &depCurricula{of: map[uuid.UUID]uuid.UUID{verA: curA, topicA: curA, loA: curA, loA2: curA, verB: curB, topicB: curB, loB: curB,
		topicC: curC, loC: curC}}
	media := uuid.New()

	// Question: version, topic and objectives of one curriculum → one dependency, then its media.
	q, qv := uuid.New(), uuid.New()
	questions := depQuestions{latest: map[uuid.UUID]dto.QuestionVersion{q: {ID: qv, QuestionID: q, CurriculumVersionID: verA, TopicID: topicA,
		ObjectiveIDs: []uuid.UUID{loA, loA2}, MediaRefs: []uuid.UUID{media}}}}
	qr := QuestionResource{Store: questions, Curricula: cur}
	got, err := qr.CloneDependencies(context.Background(), q)
	if err != nil {
		t.Fatal(err)
	}
	sameDeps(t, "question", got, []port.CloneDependency{curDep(curA), {ResourceType: contentmodel.ResourceMedia, ID: media}})

	docs := depDocs{latest: map[uuid.UUID]dto.DocVersion{}}
	doc := func(typ contentmodel.ContentType, v dto.DocVersion) []port.CloneDependency {
		t.Helper()
		id := uuid.New()
		docs.latest[id] = v
		r := DocResource{Type: typ, Store: docs, Questions: qr, Curricula: cur}
		got, err := r.CloneDependencies(context.Background(), id)
		if err != nil {
			t.Fatalf("%s: %v", typ, err)
		}
		return got
	}

	// Question set: the tenant question is followed; metadata curriculum A, a selection rule on curriculum B.
	got = doc(contentmodel.TypeQuestionSet, dto.DocVersion{CurriculumVersionID: &verA, TopicIDs: []uuid.UUID{topicA}, ObjectiveIDs: []uuid.UUID{loA},
		Items: []dto.SetItem{{QuestionID: q, QuestionVersionID: qv}},
		Body: mustJSON(t, map[string]any{"definition": map[string]any{"kind": "mixed", "selection_rules": []any{
			map[string]any{"count": 2, "filters": map[string]any{"topic_ids": []uuid.UUID{topicB}, "objective_ids": []uuid.UUID{loB}}}}}})})
	sameDeps(t, "question_set", got, []port.CloneDependency{{ResourceType: contentmodel.ResourceQuestion, ID: q, Follow: true}, curDep(curA), curDep(curB)})

	// Activity: a selection on curriculum C (no metadata curriculum).
	got = doc(contentmodel.TypeActivity, dto.DocVersion{Body: mustJSON(t, map[string]any{"config": map[string]any{"content": map[string]any{
		"question_source": map[string]any{"kind": "selection", "selection": map[string]any{"count": 3, "topic_ids": []uuid.UUID{topicC},
			"objective_ids": []string{loC.String(), "not-a-uuid"}}}}}})})
	sameDeps(t, "activity", got, []port.CloneDependency{curDep(curC)})

	// Lesson: the activity block is kept, the LOs of the worked example (curriculum B) and a deleted LO.
	act := uuid.New()
	got = doc(contentmodel.TypeLesson, dto.DocVersion{CurriculumVersionID: &verA, Body: mustJSON(t, map[string]any{"blocks": []any{
		map[string]any{"kind": "activity", "activity_id": act},
		map[string]any{"kind": "worked_example", "id": "we_1", "objective_ids": []uuid.UUID{loB, loGone}},
		map[string]any{"kind": "rich_text", "objective_ids": []uuid.UUID{loC}}, // not a worked example: not read
	}})})
	sameDeps(t, "lesson", got, []port.CloneDependency{{ResourceType: contentmodel.ResourceActivity, ID: act}, curDep(curA), curDep(curB), curDep(loGone)})

	// Blueprint: the fixed question is kept (not followed), the LO/topic rules of curricula B and C.
	got = doc(contentmodel.TypeAssessmentBlueprint, dto.DocVersion{CurriculumVersionID: &verB, Body: mustJSON(t, map[string]any{"definition": map[string]any{
		"sections": []any{map[string]any{"id": "s1", "rules": []any{
			map[string]any{"count": 1, "points_each": 1, "fixed_question_version_ids": []uuid.UUID{qv}},
			map[string]any{"count": 2, "points_each": 1, "objective_ids": []uuid.UUID{loC}, "topic_ids": []uuid.UUID{topicB}},
		}}}}})})
	sameDeps(t, "blueprint", got, []port.CloneDependency{{ResourceType: contentmodel.ResourceQuestion, ID: q}, curDep(curB), curDep(curC)})

	// No curriculum reference at all → no curriculum dependency (and no lookup).
	calls := cur.calls
	if got = doc(contentmodel.TypeLearningMaterial, dto.DocVersion{Body: mustJSON(t, map[string]any{"blocks": []any{}})}); len(got) != 0 || cur.calls != calls {
		t.Fatalf("no reference: %+v, %d lookups", got, cur.calls-calls)
	}
}

// F045 T066: a lister without its curriculum store, or a curriculum store that fails, is an error — never a graph that
// silently misses a reference.
func TestCloneDependenciesCurriculumErrors(t *testing.T) {
	q, ver := uuid.New(), uuid.New()
	questions := depQuestions{latest: map[uuid.UUID]dto.QuestionVersion{q: {ID: uuid.New(), QuestionID: q, CurriculumVersionID: ver}}}
	if _, err := (QuestionResource{Store: questions}).CloneDependencies(context.Background(), q); !errors.Is(err, errCurriculaNotWired) {
		t.Fatalf("not wired: %v", err)
	}
	if _, err := (QuestionResource{Store: questions, Curricula: &depCurricula{fail: ver}}).CloneDependencies(context.Background(), q); err == nil ||
		errors.Is(err, errCurriculaNotWired) {
		t.Fatalf("store error: %v", err)
	}
	// Nothing referenced → no store needed.
	bare := uuid.New()
	questions.latest[bare] = dto.QuestionVersion{ID: uuid.New(), QuestionID: bare}
	if deps, err := (QuestionResource{Store: questions}).CloneDependencies(context.Background(), bare); err != nil || len(deps) != 0 {
		t.Fatalf("no reference: %+v %v", deps, err)
	}
}

// weDocs is a TEST double (R17) of write.DocStore for worked_example_ref: the type of each content item; an unknown id
// is 404 NOT_FOUND, the fail id a database error.
type weDocs struct {
	write.DocStore
	items map[uuid.UUID]contentmodel.ContentType
	fail  uuid.UUID
	calls int
}

func (d *weDocs) Doc(_ context.Context, t contentmodel.ContentType, id uuid.UUID) (dto.Doc, error) {
	d.calls++
	if id == d.fail {
		return dto.Doc{}, errors.New("database down")
	}
	if typ, ok := d.items[id]; ok && typ == t {
		return dto.Doc{Type: t, ID: id}, nil
	}
	return dto.Doc{}, problem.New(problem.NotFound, "not found")
}

// F045 worked_example_ref [Confirmed — owner "chốt hết", 2026-12-08]: Clone keeps the worked_example_ref of a question as
// it is, so the lister names its content item, typed as the item is (lesson or learning material), never followed, before
// the curricula and the media; an item that is neither keeps resource_type lesson (the preview reports it not found); no
// reference or a malformed one lists nothing; a lister without its doc store, or a store that fails, is an error — never
// a graph that silently misses the reference.
func TestCloneDependenciesWorkedExampleRef(t *testing.T) {
	lessonID, materialID, goneID, failID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	docs := &weDocs{items: map[uuid.UUID]contentmodel.ContentType{lessonID: contentmodel.TypeLesson, materialID: contentmodel.TypeLearningMaterial},
		fail: failID}
	media := uuid.New()
	questions := depQuestions{latest: map[uuid.UUID]dto.QuestionVersion{}}
	question := func(ref any) uuid.UUID {
		q := uuid.New()
		v := dto.QuestionVersion{ID: uuid.New(), QuestionID: q, MediaRefs: []uuid.UUID{media}}
		if ref != nil {
			v.WorkedExampleRef = mustJSON(t, ref)
		}
		questions.latest[q] = v
		return q
	}
	ref := func(id uuid.UUID) map[string]any { return map[string]any{"content_item_id": id, "block_id": "we_1"} }
	qr := QuestionResource{Store: questions, Curricula: &depCurricula{}, Docs: docs}
	mediaDep := port.CloneDependency{ResourceType: contentmodel.ResourceMedia, ID: media}
	for name, c := range map[string]struct {
		q    uuid.UUID
		want []port.CloneDependency
	}{
		"lesson":            {question(ref(lessonID)), []port.CloneDependency{{ResourceType: contentmodel.ResourceLesson, ID: lessonID}, mediaDep}},
		"learning material": {question(ref(materialID)), []port.CloneDependency{{ResourceType: contentmodel.ResourceLearningMaterial, ID: materialID}, mediaDep}},
		"gone":              {question(ref(goneID)), []port.CloneDependency{{ResourceType: contentmodel.ResourceLesson, ID: goneID}, mediaDep}},
		"no reference":      {question(nil), []port.CloneDependency{mediaDep}},
		"null":              {question(json.RawMessage("null")), []port.CloneDependency{mediaDep}},
		"malformed":         {question(map[string]any{"block_id": "we_1"}), []port.CloneDependency{mediaDep}},
	} {
		got, err := qr.CloneDependencies(context.Background(), c.q)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		sameDeps(t, name, got, c.want)
	}

	// Errors: no doc store with a reference, a failing store.
	withRef := question(ref(lessonID))
	if _, err := (QuestionResource{Store: questions, Curricula: &depCurricula{}}).CloneDependencies(context.Background(), withRef); !errors.Is(err, errDocsNotWired) {
		t.Fatalf("not wired: %v", err)
	}
	if _, err := qr.CloneDependencies(context.Background(), question(ref(failID))); err == nil || errors.Is(err, errDocsNotWired) {
		t.Fatalf("store error: %v", err)
	}
	// No reference → no doc store needed.
	calls := docs.calls
	if _, err := (QuestionResource{Store: questions, Curricula: &depCurricula{}}).CloneDependencies(context.Background(), question(nil)); err != nil ||
		docs.calls != calls {
		t.Fatalf("no reference: %v", err)
	}
}
