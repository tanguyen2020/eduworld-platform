package query

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/settings"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
)

// TEST DOUBLE (R17): effective feature flag values per scope ("platform" or the tenant id).
type featuresFake struct {
	byScope map[string]map[string]bool
	err     error
}

func (f featuresFake) Features(_ context.Context, tenant *uuid.UUID) (map[string]bool, error) {
	if f.err != nil {
		return nil, f.err
	}
	key := "platform"
	if tenant != nil {
		key = tenant.String()
	}
	out := map[string]bool{}
	for k, v := range f.byScope[key] {
		out[k] = v
	}
	return out, nil
}

// F141-AC-15: getMyPermissions carries feature_flags of the session scope, always with the defaulted keys.
func TestGetMyPermissionsFeatureFlags(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	q := Me{Model: meModelFake{}, Workspaces: workspacesFake{}, Features: featuresFake{byScope: map[string]map[string]bool{
		a.String(): {settings.FeatureSchoolAssignmentsInGame: true, "preview_game_frame": true},
		b.String(): {},
		"platform": {settings.FeatureFriendsEnabled: false},
	}}}
	out, err := q.GetMyPermissions(authztest.Ctx(context.Background(), authztest.Staff(a, "school_admin")))
	if err != nil {
		t.Fatal(err)
	}
	if out.FeatureFlags[settings.FeatureSchoolAssignmentsInGame] != true || out.FeatureFlags["preview_game_frame"] != true ||
		out.FeatureFlags[settings.FeatureFriendsEnabled] != true {
		t.Fatalf("tenant A = %v", out.FeatureFlags)
	}
	out, err = q.GetMyPermissions(authztest.Ctx(context.Background(), authztest.Staff(b, "school_admin")))
	if err != nil || out.FeatureFlags[settings.FeatureSchoolAssignmentsInGame] != false || len(out.FeatureFlags) != 2 {
		t.Fatalf("tenant B = %v %v", out.FeatureFlags, err)
	}
	// System Admin without header: the platform scope.
	out, err = q.GetMyPermissions(authztest.Ctx(context.Background(), authztest.Platform("system_admin")))
	if err != nil || out.FeatureFlags[settings.FeatureFriendsEnabled] != false || out.FeatureFlags[settings.FeatureSchoolAssignmentsInGame] != false {
		t.Fatalf("platform = %v %v", out.FeatureFlags, err)
	}
	// No source wired: the code defaults only (never a missing key).
	q.Features = nil
	if out, err = q.GetMyPermissions(authztest.Ctx(context.Background(), authztest.Staff(a, "school_admin"))); err != nil ||
		out.FeatureFlags[settings.FeatureSchoolAssignmentsInGame] != false || out.FeatureFlags[settings.FeatureFriendsEnabled] != true {
		t.Fatalf("no source = %v %v", out.FeatureFlags, err)
	}
	// The source unavailable: 503 (no silent default that could hide or show the work wrongly).
	q.Features = featuresFake{err: errors.New("down")}
	var pe *problem.Error
	if _, err := q.GetMyPermissions(authztest.Ctx(context.Background(), authztest.Staff(a, "school_admin"))); !errors.As(err, &pe) || pe.Code != problem.Unavailable {
		t.Fatalf("source down = %v", err)
	}
}
