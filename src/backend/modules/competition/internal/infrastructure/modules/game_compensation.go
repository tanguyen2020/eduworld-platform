package modules

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/application/port"
	gameapi "github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/api"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/modcall"
)

// GameCompensations is getMatchVoidCompensation of the game facade (x-allowed-callers: competition, F142).
type GameCompensations interface {
	GetMatchVoidCompensation(ctx context.Context, req gameapi.GetMatchVoidCompensationRequestObject) (gameapi.GetMatchVoidCompensationResponseObject, error)
}

// compensationDeadline bounds the read of getMatchVoid: module game slow or down → game_compensation unavailable, the rest
// of the page still renders (F142-AC-23).
const compensationDeadline = 2 * time.Second

// GameCompensation implements port.GameCompensation on the game facade through pkg/modcall (span, deadline, TenantScope
// and Principal of the caller, no retry). F nil, an error, a non-200 answer or the deadline → an error (the query shows
// unavailable).
type GameCompensation struct{ F GameCompensations }

var _ port.GameCompensation = GameCompensation{}

// Compensation implements port.GameCompensation.
func (g GameCompensation) Compensation(ctx context.Context, void uuid.UUID) (port.MatchVoidCompensation, error) {
	if g.F == nil {
		return port.MatchVoidCompensation{}, port.ErrGameUnavailable
	}
	o := op("getMatchVoidCompensation", modcall.Read)
	o.Deadline = compensationDeadline
	resp, err := modcall.Call(ctx, o, func(ctx context.Context) (gameapi.GetMatchVoidCompensationResponseObject, error) {
		return g.F.GetMatchVoidCompensation(ctx, gameapi.GetMatchVoidCompensationRequestObject{VoidId: void})
	})
	if err != nil {
		return port.MatchVoidCompensation{}, fmt.Errorf("%w: %w", port.ErrGameUnavailable, err)
	}
	v, ok := resp.(gameapi.GetMatchVoidCompensation200JSONResponse)
	if !ok {
		return port.MatchVoidCompensation{}, fmt.Errorf("%w: response %T", port.ErrGameUnavailable, resp)
	}
	return port.MatchVoidCompensation{Status: string(v.Status), StudentsProcessed: v.StudentsProcessed, XPEntries: v.XpEntries,
		SeasonPointEntries: v.SeasonPointEntries, EventPointEntries: v.EventPointEntries, ProcessedAt: v.ProcessedAt}, nil
}

// LateGameCompensation is the GameCompensation of the queries while module game is wired after Register (Module.Wire).
type LateGameCompensation struct {
	mu sync.RWMutex
	f  GameCompensations
}

var _ port.GameCompensation = (*LateGameCompensation)(nil)

// Set wires the game facade (nil: none).
func (l *LateGameCompensation) Set(f GameCompensations) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.f = f
}

// Compensation implements port.GameCompensation.
func (l *LateGameCompensation) Compensation(ctx context.Context, void uuid.UUID) (port.MatchVoidCompensation, error) {
	l.mu.RLock()
	f := l.f
	l.mu.RUnlock()
	return GameCompensation{F: f}.Compensation(ctx, void)
}
