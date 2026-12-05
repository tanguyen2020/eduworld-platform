//go:build integration

package integration

import (
	"context"
	"sync"
	"testing"

	"github.com/google/uuid"
)

// Two manifest rebuilds of one tenant at the same time (a console publish and an ADR-0029 assignment, or the event
// scheduler, seen on the dev stack 2026-12-05: POST /admin/tenant-assignments → 503 from a duplicate manifest_version)
// both succeed: each tenant's manifest versions are taken one after another, never twice.
func TestManifestRebuildsOfOneTenantSerialize(t *testing.T) {
	ctx := context.Background()
	e := setup(ctx, t, envOpts{})
	e.publishWorld(ctx, t)
	m := e.gameManifest()
	before := count(ctx, t, e.platform, `SELECT count(*) FROM game.content_manifests WHERE tenant_id = $1`, e.tenantA)
	const workers, rounds = 4, 3
	var wg sync.WaitGroup
	errs := make(chan error, workers*rounds)
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for r := 0; r < rounds; r++ {
				// both orders of the tenant list: a rebuild of several tenants never deadlocks with another one
				tenants := []uuid.UUID{e.tenantA, e.tenantB}
				if w%2 == 1 {
					tenants = []uuid.UUID{e.tenantB, e.tenantA}
				}
				errs <- m.RebuildTenants(ctx, tenants, uuid.New(), "event")
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent rebuild: %v", err)
		}
	}
	after := count(ctx, t, e.platform, `SELECT count(*) FROM game.content_manifests WHERE tenant_id = $1`, e.tenantA)
	if after-before != workers*rounds {
		t.Fatalf("manifest rows of tenant A: %d new, want %d", after-before, workers*rounds)
	}
	if n := count(ctx, t, e.platform, `SELECT max(manifest_version) - min(manifest_version) + 1 - count(*) FROM game.content_manifests
		WHERE tenant_id = $1`, e.tenantA); n != 0 {
		t.Fatalf("gaps in the manifest versions of tenant A: %d", n)
	}
}
