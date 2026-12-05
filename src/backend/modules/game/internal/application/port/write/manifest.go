package write

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// ManifestRow is one version of a tenant content manifest (game.content_manifests, immutable rows).
type ManifestRow struct {
	TenantID       uuid.UUID
	Version        int64
	ETag           string
	Entries        json.RawMessage
	GeneratedAt    time.Time
	CauseReleaseID *uuid.UUID
}

// ManifestStore writes tenant manifests in the tenant transaction of ctx (F026 US6).
type ManifestStore interface {
	// LockSeries serializes the writers of tenant's manifest series until the transaction ends (pg_advisory_xact_lock):
	// a builder calls it before Latest, so two rebuilds of one tenant (a publish, an ADR-0029 assignment, the event
	// scheduler) take versions one after another instead of failing on the key. Readers never take it.
	LockSeries(ctx context.Context, tenant uuid.UUID) error
	// Latest returns the newest manifest version and entries of tenant (0, nil when none).
	Latest(ctx context.Context, tenant uuid.UUID) (int64, json.RawMessage, error)
	// Insert adds the next manifest version (after LockSeries): the key (tenant_id, manifest_version) still refuses a
	// second row of one version (rows are immutable: no UPDATE privilege, so no row lock).
	Insert(ctx context.Context, m ManifestRow) error
}

// TenantLister lists the active tenants (ref.tenants) under the platform scope of a platform event: platform game
// content applies to every tenant (F071-AC-05).
type TenantLister interface {
	ActiveTenants(ctx context.Context) ([]uuid.UUID, error)
}
