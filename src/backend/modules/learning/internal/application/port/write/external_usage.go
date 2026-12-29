package write

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/externalusage"
)

// ExternalUsageHead is the released version of a referrer (content.external_usage_heads): VersionID nil = unpublished.
type ExternalUsageHead struct {
	RefType       string
	RefID         uuid.UUID
	VersionID     *uuid.UUID
	Version       *int
	Title         string
	SourceVersion int64
	At            time.Time
}

// ExternalUsageProjector writes the projection content.external_usages (F108 T034, F078 T040). Only the command
// ProjectExternalUsages, called by the consumers learning.external_usages_game and learning.external_usages_competition,
// uses it.
type ExternalUsageProjector interface {
	// InsertExternalUsages stores the references of one referrer version once (a stored version is never changed).
	InsertExternalUsages(ctx context.Context, refType string, refID, versionID uuid.UUID, refs []externalusage.ContentRef, at time.Time) error
	// SetExternalUsageHead moves the release pointer of a referrer unless a newer event already did (applied = false).
	SetExternalUsageHead(ctx context.Context, h ExternalUsageHead) (bool, error)
}
