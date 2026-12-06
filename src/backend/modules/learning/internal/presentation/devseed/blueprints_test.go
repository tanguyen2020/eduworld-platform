package devseed

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// F064 T011/T032 (LOCAL_DEVELOPMENT §5): the content seed carries the DEV assessment blueprints of Toán khối 3 — unique
// keys, [DEV] titles, a rule drawing from the seeded questions of the topic (never more than the topic holds), and the
// request body is the AssessmentBlueprintAuthoringInput of a platform blueprint over the seeded curriculum.
func TestSeedBlueprintsValid(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "seed", "content", "math_g3.dev.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f File
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.AssessmentBlueprints) < 2 {
		t.Fatalf("blueprints %d", len(f.AssessmentBlueprints))
	}
	topic := len(f.Questions) + len(f.PoolQuestions)
	for _, bp := range f.AssessmentBlueprints {
		if !strings.HasPrefix(bp.Title, "[DEV]") || bp.Count < 1 || bp.Count > topic || bp.DurationSec < 60 || bp.MaxAttempts < 1 {
			t.Fatalf("blueprint %+v (topic pool %d)", bp, topic)
		}
	}
	refs := curriculumRefs{version: "cv", subject: "subj", topic: "top", objectives: []string{"lo"}}
	body := f.AssessmentBlueprints[0].body(f.GradeLevel, refs)
	def, _ := body["definition"].(map[string]any)
	secs, _ := def["sections"].([]any)
	rules, _ := secs[0].(map[string]any)["rules"].([]any)
	rule, _ := rules[0].(map[string]any)
	if body["owner_scope"] != "platform" || body["subject_id"] != "subj" || body["curriculum_version_id"] != "cv" ||
		!slices.Equal(body["grade_levels"].([]int), []int{3}) || !slices.Equal(rule["topic_ids"].([]string), []string{"top"}) ||
		def["total_points"] != float64(f.AssessmentBlueprints[0].Count)*f.AssessmentBlueprints[0].PointsEach ||
		def["duration_sec"] != f.AssessmentBlueprints[0].DurationSec {
		t.Fatalf("blueprint body %v", body)
	}
	dup := f
	dup.AssessmentBlueprints = append(slices.Clone(f.AssessmentBlueprints), f.AssessmentBlueprints[0])
	if dup.Validate() == nil {
		t.Fatal("duplicate blueprint key accepted")
	}
	bad := f
	bad.AssessmentBlueprints = []BlueprintSeed{{Key: "Bad Key", Title: "[DEV] x", ExamType: "chapter", DurationSec: 900, Count: 1, PointsEach: 1, MaxAttempts: 1}}
	if bad.Validate() == nil {
		t.Fatal("invalid blueprint key accepted")
	}
	bad.AssessmentBlueprints[0].Key, bad.AssessmentBlueprints[0].DurationSec = "ok", 30
	if bad.Validate() == nil {
		t.Fatal("duration below 60 s accepted")
	}
}
