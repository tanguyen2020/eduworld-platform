//go:build integration

package sample_test

import (
	"context"
	"testing"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/module"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/testkit/sample"
)

// F003 T077 (OQ F010-3, ADR-0089 §3): a scheduled job run whose platform_job bypasses handle no row writes no
// cross_tenant.accessed into the outbox; a run that reports rows writes exactly one, carrying the row count.
func TestPlatformJobAuditOnlyWithRows(t *testing.T) {
	ctx := context.Background()
	e := sample.Setup(ctx, t)
	tenancy.Configure(tenancy.Hooks{Recorder: e.Audit})
	t.Cleanup(func() { tenancy.Configure(tenancy.Hooks{}) })
	const audits = `SELECT count(*) FROM infra.outbox_events
		WHERE event_type = 'audit.recorded' AND envelope->'payload'->>'action' = 'cross_tenant.accessed'`
	countAudit := func() (n int) {
		t.Helper()
		if err := e.Migrator.QueryRow(audits).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	// The job bypasses twice (list, then handle) and reports the rows it handled.
	job := func(rows int) module.JobFunc {
		return func(ctx context.Context) (int, error) {
			for range 2 {
				if _, err := tenancy.Bypass(ctx, tenancy.ReasonPlatformJob, tenancy.WithMode(tenancy.ModeWrite)); err != nil {
					return 0, err
				}
			}
			return rows, nil
		}
	}
	jctx := tenancy.WithModule(ctx, "learning")
	base := countAudit()
	if _, err := module.RunJobOnce(jctx, "learning", "sample-empty", job(0)); err != nil {
		t.Fatal(err)
	}
	if got := countAudit() - base; got != 0 {
		t.Fatalf("empty run wrote %d cross_tenant.accessed", got)
	}
	if _, err := module.RunJobOnce(jctx, "learning", "sample-busy", job(2)); err != nil {
		t.Fatal(err)
	}
	if got := countAudit() - base; got != 1 {
		t.Fatalf("busy run wrote %d cross_tenant.accessed, want 1", got)
	}
	var rows, mode string
	if err := e.Migrator.QueryRow(`SELECT envelope->'payload'->'metadata'->>'rows', envelope->'payload'->'metadata'->>'mode'
		FROM infra.outbox_events WHERE event_type = 'audit.recorded' AND envelope->'payload'->>'action' = 'cross_tenant.accessed'
		ORDER BY created_at DESC LIMIT 1`).
		Scan(&rows, &mode); err != nil {
		t.Fatal(err)
	}
	if rows != "2" || mode != "write" {
		t.Fatalf("audit metadata rows=%q mode=%q", rows, mode)
	}
	// Outside a job run the bypass is audited at once, as before.
	if _, err := tenancy.Bypass(jctx, tenancy.ReasonPlatformJob); err != nil {
		t.Fatal(err)
	}
	if got := countAudit() - base; got != 2 {
		t.Fatalf("bypass outside a run: %d audits, want 2", got)
	}
}
