package contract

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/infrastructure/modules"
	gameapi "github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/api"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/modcall"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/testkit/contract"
)

// F142 T032 (F142-AC-23) — caller-side facade test of module competition → game getMatchVoidCompensation (x-allowed-callers
// competition) against the generated fake (TEST DOUBLE gameapi.Fake, R17): the void id and the TenantScope of the caller
// go to game, the answer (valid against game.internal.v1.yaml) maps to port.MatchVoidCompensation; an error, a non-200
// answer, the deadline or no facade is port.ErrGameUnavailable (getMatchVoid then shows game_compensation unavailable).
func TestGameCompensationFacade(t *testing.T) {
	spec, err := contract.LoadFacade("game")
	if err != nil {
		t.Fatal(err)
	}
	tenant, void := uuid.New(), uuid.New()
	sc, err := authz.EventScope(tenant)
	if err != nil {
		t.Fatal(err)
	}
	ctx := tenancy.WithScope(context.Background(), sc)
	at := time.Date(2026, 12, 4, 3, 0, 0, 0, time.UTC)
	done := gameapi.GetMatchVoidCompensation200JSONResponse{VoidId: void, Status: "done", StudentsProcessed: 2, XpEntries: 2,
		SeasonPointEntries: 1, EventPointEntries: 0, ProcessedAt: &at}
	if err := spec.CheckResponse("getMatchVoidCompensation", 200, done); err != nil {
		t.Fatalf("fake response outside the spec: %v", err)
	}
	fake := &gameapi.Fake{GetMatchVoidCompensationFunc: func(ctx context.Context, r gameapi.GetMatchVoidCompensationRequestObject) (gameapi.GetMatchVoidCompensationResponseObject, error) {
		if modcall.CallerFrom(ctx) != "competition" || r.VoidId != void {
			t.Fatalf("request: caller %q, void %s", modcall.CallerFrom(ctx), r.VoidId)
		}
		s, ok := tenancy.ScopeFrom(ctx)
		if !ok || len(s.TenantIDs()) != 1 || s.TenantIDs()[0] != tenant {
			t.Fatalf("TenantScope of the call: %v %v", s, ok)
		}
		return done, nil
	}}
	got, err := modules.GameCompensation{F: fake}.Compensation(ctx, void)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "done" || got.StudentsProcessed != 2 || got.XPEntries != 2 || got.SeasonPointEntries != 1 || got.ProcessedAt == nil {
		t.Fatalf("mapped: %+v", got)
	}

	unavailable := map[string]modules.GameCompensations{
		"no facade": nil,
		"error": &gameapi.Fake{GetMatchVoidCompensationFunc: func(context.Context, gameapi.GetMatchVoidCompensationRequestObject) (gameapi.GetMatchVoidCompensationResponseObject, error) {
			return nil, errors.New("game down")
		}},
		"refused": &gameapi.Fake{GetMatchVoidCompensationFunc: func(context.Context, gameapi.GetMatchVoidCompensationRequestObject) (gameapi.GetMatchVoidCompensationResponseObject, error) {
			return gameapi.GetMatchVoidCompensation403ApplicationProblemPlusJSONResponse{}, nil
		}},
		"deadline": &gameapi.Fake{GetMatchVoidCompensationFunc: func(ctx context.Context, _ gameapi.GetMatchVoidCompensationRequestObject) (gameapi.GetMatchVoidCompensationResponseObject, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}},
	}
	for name, f := range unavailable {
		start := time.Now()
		_, err := modules.GameCompensation{F: f}.Compensation(ctx, void)
		if !errors.Is(err, port.ErrGameUnavailable) {
			t.Fatalf("%s: %v", name, err)
		}
		if time.Since(start) > 5*time.Second {
			t.Fatalf("%s: the deadline is not bounded", name)
		}
	}
	// The late-wired adapter of the module (game wired after Register) behaves the same.
	late := &modules.LateGameCompensation{}
	if _, err := late.Compensation(ctx, void); !errors.Is(err, port.ErrGameUnavailable) {
		t.Fatalf("late, not wired: %v", err)
	}
	late.Set(fake)
	if got, err := late.Compensation(ctx, void); err != nil || got.Status != "done" {
		t.Fatalf("late, wired: %+v %v", got, err)
	}
}
