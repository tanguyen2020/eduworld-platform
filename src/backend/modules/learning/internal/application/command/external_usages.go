package command

import (
	"context"
	"fmt"
	"time"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/externalusage"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/observability"
)

// ProjectExternalUsagesHandler is the typed interface of the command (ADR-0087).
type ProjectExternalUsagesHandler interface {
	Apply(ctx context.Context, r externalusage.Release, releasedAt time.Time) (bool, error)
}

// ProjectExternalUsages keeps the projection content.external_usages (F108 T034, F078 T040, OQ F054-3): the learning
// content each released version of a game quest, mini-game or challenge, or of a competition config, references.
// The references of a version are stored once (insert-only, ADR-0015); the head of the referrer follows publish and
// rollback and is emptied by unpublish; an older event never moves it back (source_version = release time in
// microseconds). A release the rules refuse returns externalusage.ErrInvalid (the consumer dead-letters it). Platform
// data: called under the PlatformScope of the consumers learning.external_usages_game and
// learning.external_usages_competition.
type ProjectExternalUsages struct {
	Store write.ExternalUsageProjector
}

var _ ProjectExternalUsagesHandler = ProjectExternalUsages{}

// Apply implements ProjectExternalUsagesHandler: applied reports whether the head moved.
func (h ProjectExternalUsages) Apply(ctx context.Context, r externalusage.Release, releasedAt time.Time) (applied bool, err error) {
	ctx, done := observability.UseCase(ctx, "learning.command.ProjectExternalUsages")
	defer func() { done(err) }()
	if releasedAt.IsZero() {
		return false, fmt.Errorf("%w: the release time is required", externalusage.ErrInvalid)
	}
	r, err = externalusage.Normalize(r)
	if err != nil {
		return false, err
	}
	at := releasedAt.UTC()
	if r.VersionID != nil && r.HasRefs {
		if err := h.Store.InsertExternalUsages(ctx, r.RefType, r.RefID, *r.VersionID, r.Refs, at); err != nil {
			return false, err
		}
	}
	return h.Store.SetExternalUsageHead(ctx, write.ExternalUsageHead{RefType: r.RefType, RefID: r.RefID, VersionID: r.VersionID,
		Version: r.Version, Title: r.Title, SourceVersion: at.UnixMicro(), At: at})
}
