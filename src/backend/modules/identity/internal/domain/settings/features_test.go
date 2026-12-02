package settings

import (
	"testing"

	"github.com/google/uuid"
)

// F141-AC-01, F141-AC-15: the code defaults of the feature flags the clients read, applied when no row exists.
func TestFeatureDefaults(t *testing.T) {
	if FeatureFriendsEnabled != "social.friends_enabled" || FeatureSchoolAssignmentsInGame != "learning.school_assignments_in_game" {
		t.Fatalf("keys: %q %q", FeatureFriendsEnabled, FeatureSchoolAssignmentsInGame)
	}
	d := FeatureDefaults()
	if len(d) != 2 || d[FeatureFriendsEnabled] != true || d[FeatureSchoolAssignmentsInGame] != false {
		t.Fatalf("defaults: %v", d)
	}
	d[FeatureSchoolAssignmentsInGame] = true // a copy: callers cannot change the table
	if FeatureDefaults()[FeatureSchoolAssignmentsInGame] {
		t.Fatal("FeatureDefaults returned the shared table")
	}

	// A value set by a flag row wins; an absent key gets the code default; unknown keys stay.
	got := ApplyFeatureDefaults(map[string]bool{FeatureFriendsEnabled: false, "preview_game_frame": true})
	if got[FeatureFriendsEnabled] != false || got[FeatureSchoolAssignmentsInGame] != false || got["preview_game_frame"] != true || len(got) != 3 {
		t.Fatalf("apply: %v", got)
	}
	if got := ApplyFeatureDefaults(nil); got[FeatureFriendsEnabled] != true || got[FeatureSchoolAssignmentsInGame] != false {
		t.Fatalf("apply nil: %v", got)
	}
}

// F141-AC-12, F141-AC-15: tenant override > platform default > code default; nil tenant = platform scope; menu and
// action flags are not feature flags.
func TestEffectiveFeatures(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	flags := []Flag{
		{Key: FeatureSchoolAssignmentsInGame, Kind: "feature", Default: false, Overrides: map[string]bool{a.String(): true}},
		{Key: "preview_game_frame", Kind: "feature", Default: true, Overrides: map[string]bool{b.String(): false}},
		{Key: "menu.school_lms.assignments", Kind: "menu", Default: false},
	}
	fa := EffectiveFeatures(flags, &a)
	if fa[FeatureSchoolAssignmentsInGame] != true || fa["preview_game_frame"] != true || fa[FeatureFriendsEnabled] != true {
		t.Fatalf("tenant A: %v", fa)
	}
	if _, menu := fa["menu.school_lms.assignments"]; menu || len(fa) != 3 {
		t.Fatalf("menu flag leaked into features: %v", fa)
	}
	fb := EffectiveFeatures(flags, &b)
	if fb[FeatureSchoolAssignmentsInGame] != false || fb["preview_game_frame"] != false {
		t.Fatalf("tenant B: %v", fb)
	}
	if fp := EffectiveFeatures(flags, nil); fp[FeatureSchoolAssignmentsInGame] != false || fp["preview_game_frame"] != true {
		t.Fatalf("platform: %v", fp)
	}
	if fe := EffectiveFeatures(nil, &a); fe[FeatureSchoolAssignmentsInGame] != false || fe[FeatureFriendsEnabled] != true || len(fe) != 2 {
		t.Fatalf("no rows: %v", fe)
	}
}
