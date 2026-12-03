package query

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/application/port/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/observability"
)

// MatchVoidCompensation is the query behind facade getMatchVoidCompensation (F142-AC-23, x-allowed-callers: competition):
// the compensation rows of one void in the tenant of the call (TenantScope of pkg/modcall, never a request field), summed.
// Read only: no row yet is "pending" to the caller.
type MatchVoidCompensation struct {
	Read  read.Session
	Model read.MatchVoidReadModel
}

// Get runs the query.
func (q MatchVoidCompensation) Get(ctx context.Context, tenant, void uuid.UUID) (out read.MatchVoidSummary, err error) {
	ctx, done := observability.UseCase(ctx, "game.query.GetMatchVoidCompensation")
	defer func() { done(err) }()
	if q.Read == nil || q.Model == nil {
		return out, errors.New("match void compensation query: not wired")
	}
	err = q.Read.Read(ctx, func(ctx context.Context) error {
		var e error
		out, e = q.Model.Compensation(ctx, tenant, void)
		return e
	})
	return out, err
}
