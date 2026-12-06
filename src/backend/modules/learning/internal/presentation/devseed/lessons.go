package devseed

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
)

// LessonFile is a DEV-ONLY seed of extra platform content (seed/content/*.dev.json with "activities", LOCAL_DEVELOPMENT
// §5): media that goes through the real media pipeline (F027: presign → PUT → complete-upload → worker transcode),
// questions (optionally with corrected later versions, R11: a published version is never edited, a correction is a new
// version), and activities of any registered type whose config references the media and questions of the file through
// placeholders — "{{media:<key>}}" (asset id), "{{question:<key>}}" (the current version id; version 1 for a question
// with corrections), "{{question:<key>@<n>}}" (version n id of a question with corrections). Everything goes through the public CMS API with the same workflow as seed/content/math_g3.dev.json (author ≠
// reviewer) and is either platform content assigned to TenantCodes (ADR-0029) or, with OwnerTenantCode, tenant content
// of that tenant (the media lessons are tenant content; since 2026-11-28 platform media is assigned like the rest —
// resource_type media — so such a file may also be platform content with TenantCodes). Running it again creates
// nothing new: media is found by file name, questions by tag, lessons and activities by type and title; a lesson,
// question (without corrections) or activity that differs from the file gets a new published version (converge.go) and
// an unchanged one no write.
type LessonFile struct {
	Comment           json.RawMessage  `json:"$comment,omitempty"`
	CurriculumCode    string           `json:"curriculum_code"`
	SubjectCode       string           `json:"subject_code"`
	GradeLevel        int              `json:"grade_level"`
	AudioExemptReason string           `json:"audio_exempt_reason"`
	TenantCodes       []string         `json:"tenant_codes,omitempty"`
	OwnerTenantCode   string           `json:"owner_tenant_code,omitempty"`
	Media             []MediaSeed      `json:"media"`
	Lessons           []LessonDoc      `json:"lessons,omitempty"`
	Questions         []LessonQuestion `json:"questions"`
	Activities        []LessonActivity `json:"activities"`
}

// LessonDoc is a lesson of the file, published before the questions so that a question may point to one of its
// worked examples: "worked_example_ref": {"content_item_id": "{{lesson:<key>}}", "block_id": "<block id>"} (QUESTION_BANK
// §2, F063-AC-17). A worked_example block without objective_ids gets the objectives of the lesson (F024-AC-08 asks for
// one shared with the question). Found again by its title. Summary (optional, [DEV], LessonAuthoringInput.summary) is
// what the worked example overlay of a client without Lesson.worked_examples shows besides the title (F063-AC-17).
// MathAssets (optional, LessonAuthoringInput.math_assets) are the formulas of the blocks with their MathJax 4 SVG, like
// the math_assets of a question: getLesson gives them to the student as math_ref + speech_text (F149-AC-14).
type LessonDoc struct {
	Key            string   `json:"key"`
	Title          string   `json:"title"`
	Summary        string   `json:"summary,omitempty"`
	TopicCode      string   `json:"topic_code"`
	ObjectiveCodes []string `json:"objective_codes"`
	CompletionRule string   `json:"completion_rule"`
	Blocks         []any    `json:"blocks"`
	MathAssets     []any    `json:"math_assets,omitempty"`
}

// LessonQuestion is a question of a topic; Versions are merge patches (QuestionAuthoringInput) of versions 2, 3, …
// created from the previous version and published after the activities (a corrected answer key, F058 US4).
type LessonQuestion struct {
	Key            string           `json:"key"`
	TopicCode      string           `json:"topic_code"`
	ObjectiveCodes []string         `json:"objective_codes"`
	Body           map[string]any   `json:"body"`
	Versions       []map[string]any `json:"versions,omitempty"`
}

// LessonActivity is an activity of a topic; Config is the activity config with placeholders.
type LessonActivity struct {
	Key            string         `json:"key"`
	ActivityType   string         `json:"activity_type"`
	TopicCode      string         `json:"topic_code"`
	ObjectiveCodes []string       `json:"objective_codes"`
	Title          string         `json:"title"`
	Description    string         `json:"description"`
	Instructions   string         `json:"instructions"`
	Difficulty     int            `json:"difficulty"`
	Config         map[string]any `json:"config"`
}

// maxLearningText is the maxLength of a LearningText (learning.v1.yaml, ADR-0041).
const maxLearningText = 20000

var (
	seedKey     = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,62}$`)
	placeholder = regexp.MustCompile(`^\{\{(media|question|lesson):([a-z0-9][a-z0-9_-]{0,62})(?:@([1-9][0-9]?))?\}\}$`)
	// activityTypes are the registered activity types a lesson file may create (listActivityTypes, F030).
	activityTypes = []string{"quiz", "interactive_exercise", "video_lesson", "audio_lesson", "simulation"}
)

// Validate checks the file before any call: unique keys, known activity types, [DEV] titles, placeholders that name a
// media, lesson or question of the file (and an existing version); a question may only name a lesson or a media.
func (f LessonFile) Validate() error {
	switch {
	case f.CurriculumCode == "" || f.SubjectCode == "":
		return errors.New("devseed: curriculum_code and subject_code are required")
	case f.GradeLevel < 1 || f.GradeLevel > 12:
		return errors.New("devseed: grade_level must be 1..12")
	case len(f.Activities) == 0:
		return errors.New("devseed: at least one activity is required")
	case (len(f.TenantCodes) == 0) == (f.OwnerTenantCode == ""):
		return errors.New("devseed: exactly one of tenant_codes (platform content) and owner_tenant_code (tenant content)")
	}
	media := map[string]bool{}
	for _, m := range f.Media {
		if !seedKey.MatchString(m.Key) || media[m.Key] {
			return fmt.Errorf("devseed: media %q: unique key [a-z0-9_-] required", m.Key)
		}
		if err := m.Validate(); err != nil {
			return err
		}
		media[m.Key] = true
	}
	lessons := map[string]bool{}
	for _, l := range f.Lessons {
		if !seedKey.MatchString(l.Key) || lessons[l.Key] || !strings.HasPrefix(l.Title, "[DEV] ") || l.TopicCode == "" || len(l.ObjectiveCodes) == 0 ||
			l.CompletionRule == "" || len(l.Blocks) == 0 {
			return fmt.Errorf("devseed: lesson %q: unique key, [DEV] title, topic_code, objective_codes, completion_rule and blocks required", l.Key)
		}
		if l.Summary != "" && (!strings.HasPrefix(l.Summary, "[DEV] ") || utf8.RuneCountInString(l.Summary) > maxLearningText) {
			return fmt.Errorf("devseed: lesson %q: summary must start with [DEV] and have at most %d characters", l.Key, maxLearningText)
		}
		lessons[l.Key] = true
	}
	versions := map[string]int{}
	for _, q := range f.Questions {
		if !seedKey.MatchString(q.Key) || versions[q.Key] > 0 || q.Body["type"] == nil || q.TopicCode == "" || len(q.ObjectiveCodes) == 0 {
			return fmt.Errorf("devseed: question %q: unique key, body.type, topic_code and objective_codes required", q.Key)
		}
		versions[q.Key] = 1 + len(q.Versions)
	}
	for _, q := range f.Questions {
		if err := walkPlaceholders(q.Body, func(kind, key string, _ int) error {
			if (kind == "lesson" && !lessons[key]) || (kind == "media" && !media[key]) || kind == "question" {
				return fmt.Errorf("devseed: question %q: placeholder %s:%s names no lesson or media of the file", q.Key, kind, key)
			}
			return nil
		}); err != nil {
			return err
		}
	}
	seen := map[string]bool{}
	for _, a := range f.Activities {
		switch {
		case !seedKey.MatchString(a.Key) || seen[a.Key]:
			return fmt.Errorf("devseed: activity %q: unique key required", a.Key)
		case !slices.Contains(activityTypes, a.ActivityType):
			return fmt.Errorf("devseed: activity %q: activity_type must be one of %v", a.Key, activityTypes)
		case !strings.HasPrefix(a.Title, "[DEV] ") || a.TopicCode == "" || len(a.ObjectiveCodes) == 0 || a.Config == nil:
			return fmt.Errorf("devseed: activity %q: [DEV] title, topic_code, objective_codes and config required", a.Key)
		case a.Difficulty < 0 || a.Difficulty > 5:
			return fmt.Errorf("devseed: activity %q: difficulty must be 0..5", a.Key)
		}
		seen[a.Key] = true
		if err := walkPlaceholders(a.Config, func(kind, key string, n int) error {
			if (kind == "media" && !media[key]) || (kind == "lesson" && !lessons[key]) || (kind == "question" && n > versions[key]) {
				return fmt.Errorf("devseed: activity %q: placeholder %s:%s@%d names nothing of the file", a.Key, kind, key, n)
			}
			return nil
		}); err != nil {
			return err
		}
	}
	return nil
}

// walkPlaceholders calls fn for every placeholder string of v (n = version, 1 when absent; 0 for media and lessons).
func walkPlaceholders(v any, fn func(kind, key string, n int) error) error {
	switch x := v.(type) {
	case map[string]any:
		for _, k := range sortedKeys(x) {
			if err := walkPlaceholders(x[k], fn); err != nil {
				return err
			}
		}
	case []any:
		for _, e := range x {
			if err := walkPlaceholders(e, fn); err != nil {
				return err
			}
		}
	case string:
		if m := placeholder.FindStringSubmatch(x); m != nil {
			n := 1
			if m[1] != "question" {
				n = 0
			} else if m[3] != "" {
				n, _ = strconv.Atoi(m[3])
			}
			return fn(m[1], m[2], n)
		}
	}
	return nil
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// resolve returns a deep copy of v with every placeholder replaced by its id (lessons: the lesson ids by key).
func resolve(v any, media map[string]uuid.UUID, versions map[string][]string, lessons map[string]uuid.UUID) (any, error) {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			r, err := resolve(e, media, versions, lessons)
			if err != nil {
				return nil, err
			}
			out[k] = r
		}
		return out, nil
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			r, err := resolve(e, media, versions, lessons)
			if err != nil {
				return nil, err
			}
			out[i] = r
		}
		return out, nil
	case string:
		m := placeholder.FindStringSubmatch(x)
		if m == nil {
			return x, nil
		}
		if m[1] == "media" {
			id, ok := media[m[2]]
			if !ok {
				return nil, fmt.Errorf("devseed: media %s not seeded", m[2])
			}
			return id.String(), nil
		}
		if m[1] == "lesson" {
			id, ok := lessons[m[2]]
			if !ok {
				return nil, fmt.Errorf("devseed: lesson %s not seeded", m[2])
			}
			return id.String(), nil
		}
		n := 1
		if m[3] != "" {
			n, _ = strconv.Atoi(m[3])
		}
		vs := versions[m[2]]
		if n > len(vs) || vs[n-1] == "" {
			return nil, fmt.Errorf("devseed: question %s has no published version %d yet", m[2], n)
		}
		return vs[n-1], nil
	}
	return v, nil
}

// workedExampleObjectives returns a copy of blocks where a worked_example block without objective_ids has the objectives
// of its lesson.
func workedExampleObjectives(blocks []any, objectives []string) []any {
	out := make([]any, len(blocks))
	for i, b := range blocks {
		out[i] = b
		m, ok := b.(map[string]any)
		if !ok || m["kind"] != "worked_example" {
			continue
		}
		if ids, _ := m["objective_ids"].([]any); len(ids) > 0 {
			continue
		}
		c := make(map[string]any, len(m)+1)
		for k, v := range m {
			c[k] = v
		}
		c["objective_ids"] = slices.Clone(objectives)
		out[i] = c
	}
	return out
}

// lessonBody is the authoring request of a lesson of the file (createLesson / the draft of a new version): the summary
// and the math assets only when the file has them, so its hash (converge) is unchanged for a lesson without them.
func lessonBody(f LessonFile, l LessonDoc, r curriculumRefs, owner string) map[string]any {
	body := map[string]any{"title": map[string]any{"vi": l.Title}, "subject_id": r.subject, "grade_level": f.GradeLevel,
		"curriculum_version_id": r.version, "topic_id": r.topic, "objective_ids": r.objectives, "owner_scope": owner,
		"content_language": "vi", "completion_rule": l.CompletionRule, "blocks": workedExampleObjectives(l.Blocks, r.objectives)}
	if l.Summary != "" {
		body["summary"] = map[string]any{"vi": l.Summary}
	}
	if len(l.MathAssets) > 0 {
		body["math_assets"] = l.MathAssets
	}
	if f.AudioExemptReason != "" {
		body["audio_exempt_reason"] = f.AudioExemptReason
	}
	return body
}

// LessonResult lists what RunLessons found or created.
type LessonResult struct {
	SubjectID string
	Media     map[string]uuid.UUID // media key → asset id
	Questions map[string]uuid.UUID // question key → content id
	// Versions are the published version ids of each question key: index 0 = the current version (version 1 for a
	// question with corrections, whose index n-1 is version n).
	Versions   map[string][]string
	Lessons    map[string]uuid.UUID // lesson key → lesson id
	Activities map[string]uuid.UUID // activity key → activity id
	Published  int                  // workflow publishes done by this run (0 on a second run)
	Uploaded   int                  // media uploaded by this run (0 on a second run)
}

// QuestionKeyOf returns the seed key of a published question version id ("" when it is not of the file).
func (r LessonResult) QuestionKeyOf(versionID string) string {
	for k, vs := range r.Versions {
		if slices.Contains(vs, versionID) {
			return k
		}
	}
	return ""
}

// RunLessons seeds f: media through m (nil when the file has no media), lessons (published), questions version 1,
// activities (published), then the corrected question versions, and assigns everything to the tenants of a (nil = no
// assignment).
func RunLessons(ctx context.Context, c Client, m *MediaClient, a Assigner, f LessonFile) (LessonResult, error) {
	out := LessonResult{Media: map[string]uuid.UUID{}, Questions: map[string]uuid.UUID{}, Versions: map[string][]string{},
		Activities: map[string]uuid.UUID{}, Lessons: map[string]uuid.UUID{}}
	if err := f.Validate(); err != nil {
		return out, err
	}
	if len(f.Media) > 0 && m == nil {
		return out, errors.New("devseed: the lesson file has media but no media client")
	}
	for _, ms := range f.Media {
		id, uploaded, err := m.Ensure(ctx, ms)
		if err != nil {
			return out, fmt.Errorf("media %s: %w", ms.Key, err)
		}
		out.Media[ms.Key] = id
		if uploaded {
			out.Uploaded++
		}
	}
	refs := map[string]curriculumRefs{}
	refsOf := func(topic string, objectives []string) (curriculumRefs, error) {
		k := topic + "|" + strings.Join(objectives, ",")
		if r, ok := refs[k]; ok {
			return r, nil
		}
		r, err := c.curriculum(ctx, File{CurriculumCode: f.CurriculumCode, SubjectCode: f.SubjectCode, TopicCode: topic, ObjectiveCodes: objectives})
		if err == nil {
			refs[k] = r
		}
		return r, err
	}
	for _, l := range f.Lessons {
		r, err := refsOf(l.TopicCode, l.ObjectiveCodes)
		if err != nil {
			return out, err
		}
		id, err := c.doc(ctx, "lesson", "/cms/learning/lessons", l.Title, lessonBody(f, l, r, c.owner()), &out.Published)
		if err != nil {
			return out, fmt.Errorf("lesson %s: %w", l.Key, err)
		}
		out.Lessons[l.Key] = id
	}
	for _, q := range f.Questions {
		r, err := refsOf(q.TopicCode, q.ObjectiveCodes)
		if err != nil {
			return out, err
		}
		out.SubjectID = r.subject
		qb, err := resolve(q.Body, out.Media, nil, out.Lessons)
		if err != nil {
			return out, fmt.Errorf("question %s: %w", q.Key, err)
		}
		// A question with corrections (Versions) keeps its numbered versions: the file pins them ({{question:<key>@<n>}}).
		id, vid, n, err := c.question(ctx, f.GradeLevel, f.AudioExemptReason, r, QuestionSeed{Key: q.Key, Body: qb.(map[string]any)}, len(q.Versions) == 0)
		if err != nil {
			return out, fmt.Errorf("question %s: %w", q.Key, err)
		}
		out.Questions[q.Key] = id
		out.Versions[q.Key] = []string{vid}
		out.Published += n
	}
	// Later versions that already exist (second run) are needed by the activities that pin them.
	for _, q := range f.Questions {
		for i := range q.Versions {
			v, err := c.version(ctx, "question", out.Questions[q.Key].String(), i+2)
			if err != nil {
				return out, fmt.Errorf("question %s v%d: %w", q.Key, i+2, err)
			}
			vid := ""
			if v != nil && str(v, "status") == "published" {
				vid = str(v, "content_version_id")
			}
			out.Versions[q.Key] = append(out.Versions[q.Key], vid)
		}
	}
	for _, act := range f.Activities {
		r, err := refsOf(act.TopicCode, act.ObjectiveCodes)
		if err != nil {
			return out, err
		}
		out.SubjectID = r.subject
		cfg, err := resolve(act.Config, out.Media, out.Versions, out.Lessons)
		if err != nil {
			return out, fmt.Errorf("activity %s: %w", act.Key, err)
		}
		body := map[string]any{"activity_type": act.ActivityType, "title": map[string]any{"vi": act.Title}, "grade_levels": []int{f.GradeLevel},
			"subject_id": r.subject, "topic_id": r.topic, "objective_ids": r.objectives, "difficulty": act.Difficulty, "content_language": "vi",
			"owner_scope": c.owner(), "description": map[string]any{"vi": act.Description},
			"instructions": map[string]any{"vi": act.Instructions}, "config": cfg}
		if f.AudioExemptReason != "" {
			body["audio_exempt_reason"] = f.AudioExemptReason
		}
		id, err := c.doc(ctx, "activity", "/cms/learning/activities", act.Title, body, &out.Published)
		if err != nil {
			return out, fmt.Errorf("activity %s: %w", act.Key, err)
		}
		out.Activities[act.Key] = id
	}
	for _, q := range f.Questions {
		for i, patch := range q.Versions {
			vid, n, err := c.correction(ctx, out.Questions[q.Key].String(), i+2, patch)
			if err != nil {
				return out, fmt.Errorf("question %s v%d: %w", q.Key, i+2, err)
			}
			out.Versions[q.Key][i+1] = vid
			out.Published += n
		}
	}
	if a == nil {
		return out, nil
	}
	type res struct {
		t  string
		id uuid.UUID
	}
	var all []res
	for _, ms := range f.Media {
		all = append(all, res{"media", out.Media[ms.Key]})
	}
	for _, l := range f.Lessons {
		all = append(all, res{"lesson", out.Lessons[l.Key]})
	}
	for _, q := range f.Questions {
		all = append(all, res{"question", out.Questions[q.Key]})
	}
	for _, act := range f.Activities {
		all = append(all, res{"activity", out.Activities[act.Key]})
	}
	for _, x := range all {
		if err := a.Assign(ctx, x.t, x.id); err != nil {
			return out, fmt.Errorf("assign %s %s: %w", x.t, x.id, err)
		}
	}
	return out, nil
}

// version returns version n of an item (nil when it does not exist).
func (c Client) version(ctx context.Context, ctype, id string, n int) (map[string]any, error) {
	var v map[string]any
	err := c.get(ctx, c.Author, fmt.Sprintf("/cms/learning/content/%s/%s/versions/%d", ctype, id, n), &v)
	if IsStatus(err, http.StatusNotFound) {
		return nil, nil
	}
	return v, err
}

// correction makes version n of a question from version n-1 (createQuestionVersion), applies the merge patch while it
// is a draft (updateQuestionDraft) and runs the workflow to published; it returns the version id and 1 when it
// published.
func (c Client) correction(ctx context.Context, id string, n int, patch map[string]any) (string, int, error) {
	v, err := c.version(ctx, "question", id, n)
	if err != nil {
		return "", 0, err
	}
	if v == nil {
		if err := c.send(ctx, c.Author, http.MethodPost, "/cms/learning/questions/"+id+"/versions", nil,
			map[string]any{"from_version": n - 1, "note": "dev seed: corrected answer key"}, nil); err != nil {
			return "", 0, err
		}
		if v, err = c.version(ctx, "question", id, n); err != nil || v == nil {
			return "", 0, fmt.Errorf("version %d not created: %w", n, err)
		}
	}
	if s := str(v, "status"); s == "draft" || s == "rejected" {
		path := fmt.Sprintf("/cms/learning/questions/%s/versions/%d", id, n)
		etag, err := c.getETag(ctx, c.Author, path, nil)
		if err != nil {
			return "", 0, err
		}
		if err := c.send(ctx, c.Author, http.MethodPatch, path, map[string]string{"If-Match": etag, "Content-Type": "application/merge-patch+json"},
			patch, nil); err != nil {
			return "", 0, err
		}
	}
	pv, published, err := c.publish(ctx, "question", id, n)
	if err != nil {
		return "", published, err
	}
	return str(pv, "content_version_id"), published, nil
}
