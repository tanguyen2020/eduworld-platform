package settings

import "github.com/google/uuid"

// Feature flag keys with a code default: the clients always receive them (bootstrap feature_flags and
// getMyPermissions.feature_flags), with the value of the flag row when one exists.
const (
	// FeatureFriendsEnabled is social.friends_enabled (F095-AC-23, ADR-0104 mục 10): friends are on by default in
	// every tenant, a common tenant included; a System Admin flag row decides when present.
	FeatureFriendsEnabled = "social.friends_enabled"
	// FeatureSchoolAssignmentsInGame is learning.school_assignments_in_game (F141, SCHOOL_LMS §4.6, CONFIG_DEFAULTS):
	// the game shows the school-assigned work only when on; off in every tenant until a System Admin turns it on for a
	// tenant integrated through SIS. A migration seeds its row with default_enabled = false.
	FeatureSchoolAssignmentsInGame = "learning.school_assignments_in_game"
)

// featureDefaults is the single table of the code defaults (R33): the value when no flag row exists.
var featureDefaults = map[string]bool{
	FeatureFriendsEnabled:          true,
	FeatureSchoolAssignmentsInGame: false,
}

// FeatureDefaults returns a copy of the code defaults of the feature flags.
func FeatureDefaults() map[string]bool {
	out := make(map[string]bool, len(featureDefaults))
	for k, v := range featureDefaults {
		out[k] = v
	}
	return out
}

// ApplyFeatureDefaults adds the code default of every defaulted key missing from values (the values read from the
// flag rows win) and returns the map (a new one when values is nil).
func ApplyFeatureDefaults(values map[string]bool) map[string]bool {
	if values == nil {
		values = make(map[string]bool, len(featureDefaults))
	}
	for k, v := range featureDefaults {
		if _, set := values[k]; !set {
			values[k] = v
		}
	}
	return values
}

// EffectiveFeatures returns the effective value of every feature flag (kind feature only; menu and action flags
// concern the portal catalog) for a tenant — its override, else the platform default — plus the code defaults of
// the keys without a row. A nil tenant is the platform scope.
func EffectiveFeatures(flags []Flag, tenant *uuid.UUID) map[string]bool {
	out := map[string]bool{}
	for _, f := range flags {
		if f.Kind == "feature" {
			out[f.Key] = f.ValueFor(tenant)
		}
	}
	return ApplyFeatureDefaults(out)
}
