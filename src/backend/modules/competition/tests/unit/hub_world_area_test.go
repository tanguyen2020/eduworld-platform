package unit

import (
	"testing"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/domain/hub"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/observability"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
)

// F091 T035 (Clarifications 2026-11-29): the areas of module game (F071) name their spawn points "<area_id>.<name>"
// ("main_hub.default"); a join without spawn_point starts at that default point, not at the centre of the bounds on
// the lowest floor (y = bounds.min, under the ground of main_hub).
func TestHubSpawnDefaultOfF071Area(t *testing.T) {
	a := hub.Area{ID: "main_hub", Min: hub.Vec3{-30, -5, -30}, Max: hub.Vec3{30, 25, 30},
		Spawns: map[string]hub.Vec3{"main_hub.default": {0, 0.1, 9}, "main_hub.from_math": {-20, 0.1, -12}}}
	for name, want := range map[string]hub.Vec3{"": {0, 0.1, 9}, "nowhere": {0, 0.1, 9}, "main_hub.from_math": {-20, 0.1, -12}} {
		if got := a.Spawn(name); got != want {
			t.Errorf("Spawn(%q) = %v, want %v", name, got, want)
		}
	}
	// A plain "default" (F091 test areas) still wins over the area-qualified name; no spawn point at all → centre.
	a.Spawns["default"] = hub.Vec3{1, 0, 1}
	if got := a.Spawn(""); got != (hub.Vec3{1, 0, 1}) {
		t.Errorf("Spawn(\"\") = %v, want the plain default", got)
	}
	if got := (hub.Area{ID: "x", Min: hub.Vec3{-2, 0, -4}, Max: hub.Vec3{2, 9, 4}}).Spawn(""); got != (hub.Vec3{0, 0, 0}) {
		t.Errorf("no spawn point: %v", got)
	}
}

// F091 Clarifications 2026-11-29: a refusal of the hub (unknown area, denied, room full…) is a client error of the use
// case — log level INFO, result client_error, error.code = its own code — never server_error/INTERNAL as reported on the
// local stack; UNAVAILABLE (retry later) and an unknown failure stay server errors.
func TestHubRefusalsAreClientErrors(t *testing.T) {
	for code, want := range map[string]problem.Code{
		command.CodeValidation: problem.ValidationFailed, command.CodeNotFound: problem.NotFound, command.CodeDenied: problem.PermissionDenied,
		command.CodeConflict: problem.Conflict, command.CodeRoomFull: problem.Conflict, command.CodeRoomNotMember: problem.RoomNotMember,
		command.CodeRateLimited: problem.RateLimited, "UNAUTHENTICATED": problem.Unauthenticated,
	} {
		err := &command.Error{Code: code, Detail: "x"}
		if r := observability.Result(err); r != "client_error" {
			t.Errorf("%s: result %s, want client_error", code, r)
		}
		if got := problem.From(err, "").Code; got != want {
			t.Errorf("%s: error.code %s, want %s", code, got, want)
		}
	}
	if r := observability.Result(&command.Error{Code: command.CodeUnavailable, Retryable: true}); r != "server_error" {
		t.Errorf("UNAVAILABLE: %s, want server_error", r)
	}
	if got := problem.From(&command.Error{Code: command.CodeUnavailable}, "").Code; got != problem.Unavailable {
		t.Errorf("UNAVAILABLE: error.code %s", got)
	}
}
