package facade

import (
	"context"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/api"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/application/port/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
)

// MatchVoidCompensations is the query of getMatchVoidCompensation (query.MatchVoidCompensation).
type MatchVoidCompensations interface {
	Get(ctx context.Context, tenant, void uuid.UUID) (read.MatchVoidSummary, error)
}

// MatchVoid serves getMatchVoidCompensation of the game facade (x-allowed-callers: competition, x-context-required:
// tenant_scope; F142-AC-23): the compensation module game wrote for one void in the tenant of the call — pending until
// consumer game.match_void_compensation processed it, then done with the entries written.
type MatchVoid struct {
	Compensations MatchVoidCompensations
}

// GetMatchVoidCompensation implements api.StrictServerInterface (x-allowed-callers: competition).
func (f MatchVoid) GetMatchVoidCompensation(ctx context.Context, req api.GetMatchVoidCompensationRequestObject) (api.GetMatchVoidCompensationResponseObject, error) {
	if f.Compensations == nil {
		return nil, problem.New(problem.Unavailable, "match void compensation is not wired").Retry()
	}
	tenant, err := scopeTenant(ctx)
	if err != nil {
		return nil, err
	}
	s, err := f.Compensations.Get(ctx, tenant, req.VoidId)
	if err != nil {
		return nil, err
	}
	out := api.GetMatchVoidCompensation200JSONResponse{VoidId: req.VoidId, Status: api.MatchVoidCompensationStatusPending}
	if s.Students > 0 {
		out.Status = api.MatchVoidCompensationStatusDone
		out.StudentsProcessed, out.XpEntries, out.SeasonPointEntries, out.EventPointEntries = s.Students, s.XPEntries, s.SeasonPointEntries,
			s.EventPointEntries
		out.ProcessedAt = s.ProcessedAt
	}
	return out, nil
}
