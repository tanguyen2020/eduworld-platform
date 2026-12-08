package platformadmin_test

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/platformadmin"
)

// Routing table: every type has one owner; identity types are not assignable; the clone allowlist never holds
// student data (F045-AC-15, R22).
func TestRouting(t *testing.T) {
	cases := map[string]string{"question": "learning", "question_set": "learning", "quest": "game", "tournament_template": "competition", "challenge_template": "competition",
		"tenant_settings": "identity", "user": "identity", "student": "identity"}
	for rt, want := range cases {
		if m, err := platformadmin.Owner(rt); err != nil || m != want {
			t.Fatalf("%s: %s %v", rt, m, err)
		}
	}
	if _, err := platformadmin.Owner("attempt"); !errors.Is(err, platformadmin.ErrUnknownResourceType) {
		t.Fatal("unknown type")
	}
	if !platformadmin.Assignable("question_set") || platformadmin.Assignable("user") || platformadmin.Assignable("tenant_settings") {
		t.Fatal("assignable")
	}
	for _, rt := range []string{"student", "user", "challenge", "quest", "item", "attempt", "enrollment"} {
		if platformadmin.Clonable(rt) {
			t.Fatalf("%s must not be clonable", rt)
		}
	}
	if platformadmin.RestorableThroughTrash("user") || !platformadmin.RestorableThroughTrash("student") {
		t.Fatal("restorable")
	}
	if platformadmin.DeleteReasonOf("student") != "inactive_cleanup" || platformadmin.DeleteReasonOf("user") != "merged" {
		t.Fatal("delete reason")
	}
}

// learning_material (F024) is learning content like lesson: owned by learning, assignable, clonable and
// restorable from the trash (OQ F057 follow-up).
func TestRoutingLearningMaterial(t *testing.T) {
	if m, err := platformadmin.Owner("learning_material"); err != nil || m != platformadmin.ModuleLearning {
		t.Fatalf("owner = %q %v", m, err)
	}
	for _, rt := range []string{"learning_material", "lesson"} {
		if !platformadmin.Assignable(rt) || !platformadmin.Clonable(rt) || !platformadmin.RestorableThroughTrash(rt) {
			t.Fatalf("%s: assignable/clonable/restorable", rt)
		}
	}
	steps, err := platformadmin.PlanClone(uuid.New(), uuid.New(), "learning_material", []uuid.UUID{uuid.New()})
	if err != nil || len(steps) != 1 || steps[0].Module != platformadmin.ModuleLearning {
		t.Fatalf("plan: %+v %v", steps, err)
	}
}

// activity (F030, OQ F030) is learning content: routed to learning for the trash, assignments and clone (F030
// Clarifications: "gán/clone/Thùng rác như question_set"; F045 T067 [Confirmed — owner "chốt hết", 2026-12-08]).
func TestRoutingActivity(t *testing.T) {
	if m, err := platformadmin.Owner("activity"); err != nil || m != platformadmin.ModuleLearning {
		t.Fatalf("owner = %q %v", m, err)
	}
	if !platformadmin.Assignable("activity") || !platformadmin.RestorableThroughTrash("activity") || !platformadmin.Clonable("activity") {
		t.Fatal("activity: assignable/restorable/clonable")
	}
	steps, err := platformadmin.PlanClone(uuid.New(), uuid.New(), "activity", []uuid.UUID{uuid.New()})
	if err != nil || len(steps) != 1 || steps[0].Module != platformadmin.ModuleLearning || steps[0].ResourceType != "activity" || !steps[0].Root {
		t.Fatalf("plan: %+v %v", steps, err)
	}
}

// F045 T065 [Confirmed — owner "chốt hết", 2026-12-08]: module competition has no clone step and every challenge
// template is platform configuration, so challenge_template is refused at plan time (ErrCloneNotImplemented, also
// ErrCloneNotAllowed → 422) instead of a job whose competition step fails with 503; it stays routed and assignable.
func TestRoutingChallengeTemplateCloneDeferred(t *testing.T) {
	if m, err := platformadmin.Owner("challenge_template"); err != nil || m != platformadmin.ModuleCompetition {
		t.Fatalf("owner = %q %v", m, err)
	}
	if !platformadmin.Assignable("challenge_template") || platformadmin.Clonable("challenge_template") ||
		!platformadmin.CloneDeferred("challenge_template") {
		t.Fatal("challenge_template: assignable, not clonable, clone deferred")
	}
	_, err := platformadmin.PlanClone(uuid.New(), uuid.New(), "challenge_template", []uuid.UUID{uuid.New()})
	if !errors.Is(err, platformadmin.ErrCloneNotImplemented) || !errors.Is(err, platformadmin.ErrCloneNotAllowed) {
		t.Fatalf("challenge_template must not be planned for a clone: %v", err)
	}
	// Plain non-clonable types are not "deferred", and no deferred type is clonable.
	if _, err := platformadmin.PlanClone(uuid.New(), uuid.New(), "quest", []uuid.UUID{uuid.New()}); errors.Is(err, platformadmin.ErrCloneNotImplemented) {
		t.Fatalf("quest is not clonable at all, not deferred: %v", err)
	}
	for _, rt := range resourceTypeEnum(t) {
		if platformadmin.CloneDeferred(rt) && platformadmin.Clonable(rt) {
			t.Errorf("%s is both clonable and clone-deferred", rt)
		}
	}
}

// F145-AC-01, F145-AC-10: boss (F103) is game content assigned through the game facade like quest; never clonable (R22).
func TestRoutingBoss(t *testing.T) {
	if m, err := platformadmin.Owner("boss"); err != nil || m != platformadmin.ModuleGame {
		t.Fatalf("owner = %q %v", m, err)
	}
	if !platformadmin.Assignable("boss") || platformadmin.Clonable("boss") {
		t.Fatal("boss: assignable, not clonable")
	}
	if _, err := platformadmin.PlanClone(uuid.New(), uuid.New(), "boss", []uuid.UUID{uuid.New()}); !errors.Is(err, platformadmin.ErrCloneNotAllowed) {
		t.Fatalf("boss must not be planned for a clone: %v", err)
	}
}

// F146-AC-08 (regression): the five platform data types the "Dữ liệu tenant" picker gains in F146 are routed to their
// owner module and assignable; F146 left the clone allowlist unchanged (learning_material only, AGENTS R22) — F045 T067
// later added activity (OQ F030), the other three stay out of it.
func TestRoutingTenantDataTypes(t *testing.T) {
	cases := []struct {
		rt, owner string
		clonable  bool
	}{
		{"learning_material", platformadmin.ModuleLearning, true},
		{"activity", platformadmin.ModuleLearning, true}, // F045 T067 (after F146): clonable like question_set
		{"shop_item", platformadmin.ModuleGame, false},
		{"event_template", platformadmin.ModuleGame, false},
		{"sticker_pack", platformadmin.ModuleChat, false},
	}
	for _, c := range cases {
		t.Run(c.rt, func(t *testing.T) {
			if m, err := platformadmin.Owner(c.rt); err != nil || m != c.owner {
				t.Fatalf("owner = %q %v, want %q", m, err, c.owner)
			}
			if !platformadmin.Assignable(c.rt) {
				t.Fatal("must be assignable")
			}
			if platformadmin.Clonable(c.rt) != c.clonable {
				t.Fatalf("clonable = %v, want %v", platformadmin.Clonable(c.rt), c.clonable)
			}
		})
	}
}

// resourceTypeEnum reads the ResourceType enum of the merged public spec (source of truth).
func resourceTypeEnum(t *testing.T) []string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "..", "..", "..", "specs", "openapi", "eduworld-api.v1.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^    ResourceType:\r?\n(?:      .*\r?\n)*?      enum: \[([^\]]+)\]`).FindSubmatch(raw)
	if m == nil {
		t.Fatal("ResourceType enum not found in the merged spec")
	}
	var out []string
	for _, rt := range strings.Split(string(m[1]), ",") {
		out = append(out, strings.TrimSpace(rt))
	}
	return out
}

// Every value of the ResourceType enum of the merged public spec (source of truth) has an owner, so filtering or
// restoring the trash by any type is routed.
func TestRoutingCoversResourceTypeEnum(t *testing.T) {
	for _, rt := range resourceTypeEnum(t) {
		if _, err := platformadmin.Owner(rt); err != nil {
			t.Errorf("ResourceType %q has no owner module: %v", rt, err)
		}
	}
}

// F147-AC-01: a school assignment (lms.assignments, tenant_id NOT NULL — ADR-0029 §1, DATABASE_DESIGN §2.14) is tenant
// data, never platform data: it stays routed to learning, clonable ("giao bài mẫu") and restorable from the trash, but
// it is not assignable to tenants.
func TestRoutingAssignment(t *testing.T) {
	if m, err := platformadmin.Owner("assignment"); err != nil || m != platformadmin.ModuleLearning {
		t.Fatalf("owner = %q %v, want learning", m, err)
	}
	if platformadmin.Assignable("assignment") {
		t.Fatal("assignment must not be assignable to tenants (F147)")
	}
	if !platformadmin.Clonable("assignment") || !platformadmin.RestorableThroughTrash("assignment") {
		t.Fatal("assignment stays clonable and restorable from the trash")
	}
}

// F147-AC-01 (AGENTS R33, SC-003): over the whole ResourceType enum of the contract, Assignable is true exactly for the
// types outside the four identity types and assignment — the set the portal's ASSIGNABLE_TYPES mirrors (limits.test.ts).
func TestAssignableMatchesResourceTypeEnum(t *testing.T) {
	notAssignable := map[string]bool{"school_settings": true, "tenant_settings": true, "user": true, "student": true, "assignment": true}
	for _, rt := range resourceTypeEnum(t) {
		if got, want := platformadmin.Assignable(rt), !notAssignable[rt]; got != want {
			t.Errorf("Assignable(%q) = %v, want %v", rt, got, want)
		}
	}
}

// F045-AC-15, AC-16: same tenant, type outside the allowlist, empty/too many/duplicate ids are refused.
func TestPlanClone(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	ids := []uuid.UUID{uuid.New(), uuid.New()}
	steps, err := platformadmin.PlanClone(a, b, "question_set", ids)
	if err != nil || len(steps) != 1 || steps[0].Module != "learning" || !steps[0].Root {
		t.Fatalf("plan: %+v %v", steps, err)
	}
	if _, err := platformadmin.PlanClone(a, a, "question", ids); !errors.Is(err, platformadmin.ErrCloneSameTenant) {
		t.Fatal("same tenant")
	}
	if _, err := platformadmin.PlanClone(a, b, "quest", ids); !errors.Is(err, platformadmin.ErrCloneNotAllowed) {
		t.Fatal("allowlist")
	}
	if _, err := platformadmin.PlanClone(a, b, "question", nil); !errors.Is(err, platformadmin.ErrCloneNoResources) {
		t.Fatal("empty")
	}
	many := make([]uuid.UUID, 501)
	for i := range many {
		many[i] = uuid.New()
	}
	if _, err := platformadmin.PlanClone(a, b, "question", many); !errors.Is(err, platformadmin.ErrCloneTooManyIDs) {
		t.Fatal("too many")
	}
	if _, err := platformadmin.PlanClone(a, b, "question", []uuid.UUID{ids[0], ids[0]}); !errors.Is(err, platformadmin.ErrCloneDuplicateIDs) {
		t.Fatal("duplicates")
	}
}

// F045-AC-17: the job status folds the step outcomes.
func TestSummarizeClone(t *testing.T) {
	ok := platformadmin.CloneStepOutcome{Module: "learning", ResourceType: "question", Status: "succeeded", Cloned: 3}
	if r := platformadmin.SummarizeClone([]platformadmin.CloneStepOutcome{ok}, false, ""); r.Status != "succeeded" || r.Count != 3 || len(r.Errors) != 0 {
		t.Fatalf("%+v", r)
	}
	part := ok
	part.Status, part.Skipped = "partially_failed", 1
	if r := platformadmin.SummarizeClone([]platformadmin.CloneStepOutcome{part}, false, ""); r.Status != "partially_failed" || r.Stats["question_skipped"] != 1 {
		t.Fatalf("%+v", r)
	}
	failed := platformadmin.CloneStepOutcome{StepNo: 0, Module: "learning", ResourceType: "question", Status: "failed", Error: strings.Repeat("x", 400)}
	r := platformadmin.SummarizeClone([]platformadmin.CloneStepOutcome{failed}, true, "boom")
	if r.Status != "failed" || len(r.Errors) != 1 || len(r.Errors[0]) > 255 || !strings.HasPrefix(r.Errors[0], "learning step 0: ") {
		t.Fatalf("%+v", r)
	}
}

// F045-AC-31: merge invariants.
func TestCheckMerge(t *testing.T) {
	from := platformadmin.MergeAccount{UserID: uuid.New(), UserType: "student", Status: "active"}
	into := platformadmin.MergeAccount{UserID: uuid.New(), UserType: "student", Status: "active"}
	issue := platformadmin.MergeIssue{Type: "duplicate_identifier", Status: "open", Resolution: "merge_requested"}
	if err := platformadmin.CheckMerge(from, into, issue); err != nil {
		t.Fatal(err)
	}
	staff := into
	staff.UserType = "staff"
	merged := from
	merged.MergedAway = true
	anon := into
	anon.Status = "anonymized"
	closed := issue
	closed.Resolution = "same_person"
	for name, c := range map[string]struct {
		f, i platformadmin.MergeAccount
		is   platformadmin.MergeIssue
		want error
	}{
		"same":   {from, from, issue, platformadmin.ErrMergeSameUser},
		"type":   {from, staff, issue, platformadmin.ErrMergeUserType},
		"merged": {merged, into, issue, platformadmin.ErrMergeAlreadyMerged},
		"anon":   {from, anon, issue, platformadmin.ErrMergeAnonymized},
		"issue":  {from, into, closed, platformadmin.ErrMergeIssueNotPending},
	} {
		if err := platformadmin.CheckMerge(c.f, c.i, c.is); !errors.Is(err, c.want) {
			t.Fatalf("%s: %v", name, err)
		}
	}
	if !platformadmin.ValidReason("abc") || platformadmin.ValidReason("ab") || platformadmin.ValidReason(strings.Repeat("a", 1001)) {
		t.Fatal("reason")
	}
	if platformadmin.MergeStatus("blocked") != "failed" || platformadmin.MergeStatus("compensating") != "running" ||
		platformadmin.MergeStepStatus("pending") != "pending" {
		t.Fatal("status mapping")
	}
}

// ADR-0095: class_template is gone (unknown resource type, never clonable — R22); tenant_settings clones the
// source tenant itself; school_settings clones one source school.
func TestPlanCloneSettings(t *testing.T) {
	src, dst, school := uuid.New(), uuid.New(), uuid.New()
	if _, err := platformadmin.PlanClone(src, dst, "class_template", []uuid.UUID{uuid.New()}); !errors.Is(err, platformadmin.ErrCloneNotAllowed) {
		t.Fatalf("class_template: %v", err)
	}
	if _, err := platformadmin.Owner("class_template"); !errors.Is(err, platformadmin.ErrUnknownResourceType) {
		t.Fatalf("class_template owner: %v", err)
	}
	if steps, err := platformadmin.PlanClone(src, dst, "tenant_settings", []uuid.UUID{src}); err != nil || len(steps) != 1 ||
		steps[0].Module != platformadmin.ModuleIdentity {
		t.Fatalf("tenant_settings: %+v %v", steps, err)
	}
	for _, ids := range [][]uuid.UUID{{dst}, {src, uuid.New()}} {
		if _, err := platformadmin.PlanClone(src, dst, "tenant_settings", ids); !errors.Is(err, platformadmin.ErrCloneSettingsIDs) {
			t.Fatalf("tenant_settings %v: %v", ids, err)
		}
	}
	if _, err := platformadmin.PlanClone(src, dst, "school_settings", []uuid.UUID{school}); err != nil {
		t.Fatal(err)
	}
	if _, err := platformadmin.PlanClone(src, dst, "school_settings", []uuid.UUID{school, uuid.New()}); !errors.Is(err, platformadmin.ErrCloneSettingsIDs) {
		t.Fatalf("two schools: %v", err)
	}
}
