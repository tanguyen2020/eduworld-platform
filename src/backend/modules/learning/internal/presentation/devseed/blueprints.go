package devseed

import (
	"fmt"
)

// BlueprintSeed is a DEV assessment blueprint of the content seed (F024 AssessmentBlueprintAuthoringInput, EXAM_ENGINE
// §3): one section drawing Count questions of the seeded topic at PointsEach points, DurationSec long, found again by its
// title. Key names it in an assignment seed (AssignmentSeed.Content "assessment_blueprint:<key>"); the school assignment
// on it is delivered as an exam session (F042-AC-31). Feedback after_close and results manual by default (the assignment
// sets the release of its exam session).
type BlueprintSeed struct {
	Key           string  `json:"key"`
	Title         string  `json:"title"`
	ExamType      string  `json:"exam_type"`
	DurationSec   int     `json:"duration_sec"`
	Count         int     `json:"count"`
	PointsEach    float64 `json:"points_each"`
	MaxAttempts   int     `json:"max_attempts"`
	ResultRelease string  `json:"result_release,omitempty"`
	SectionTitle  string  `json:"section_title,omitempty"`
}

// blueprintAssignmentPrefix names a blueprint of the content seed in AssignmentSeed.Content.
const blueprintAssignmentPrefix = "assessment_blueprint:"

// validate checks one blueprint of the seed (assessment-blueprint.schema.json bounds).
func (b BlueprintSeed) validate() error {
	switch {
	case !seedKey.MatchString(b.Key):
		return fmt.Errorf("devseed: blueprint %q: key must match %s", b.Key, seedKey)
	case b.Title == "" || len([]rune(b.Title)) > 255:
		return fmt.Errorf("devseed: blueprint %q: title of 1..255 characters required", b.Key)
	case b.ExamType == "":
		return fmt.Errorf("devseed: blueprint %q: exam_type required", b.Key)
	case b.DurationSec < 60 || b.DurationSec > 14400:
		return fmt.Errorf("devseed: blueprint %q: duration_sec must be 60..14400", b.Key)
	case b.Count < 1 || b.Count > 100 || b.PointsEach <= 0:
		return fmt.Errorf("devseed: blueprint %q: count 1..100 and points_each > 0 required", b.Key)
	case b.MaxAttempts < 1 || b.MaxAttempts > 20:
		return fmt.Errorf("devseed: blueprint %q: max_attempts must be 1..20", b.Key)
	}
	return nil
}

// body is the createCmsAssessmentBlueprint request of a platform blueprint over the seeded curriculum and topic.
func (b BlueprintSeed) body(grade int, r curriculumRefs) map[string]any {
	release := b.ResultRelease
	if release == "" {
		release = "manual"
	}
	section := b.SectionTitle
	if section == "" {
		section = "Trắc nghiệm"
	}
	rule := map[string]any{"topic_ids": []string{r.topic}, "count": b.Count, "points_each": b.PointsEach}
	def := map[string]any{"duration_sec": b.DurationSec, "total_points": float64(b.Count) * b.PointsEach,
		"attempt_policy": map[string]any{"max_attempts": b.MaxAttempts, "score_policy": "best"},
		"sections":       []any{map[string]any{"id": "sec_tn", "title": map[string]any{"vi": section}, "rules": []any{rule}}}}
	return map[string]any{"title": map[string]any{"vi": b.Title}, "exam_type": b.ExamType, "subject_id": r.subject,
		"grade_levels": []int{grade}, "curriculum_version_id": r.version, "topic_ids": []string{r.topic}, "objective_ids": r.objectives,
		"owner_scope": "platform", "content_language": "vi", "feedback_timing": "after_close", "result_release": release, "definition": def}
}
