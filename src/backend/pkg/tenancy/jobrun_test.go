package tenancy_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
)

// F003 T077 (OQ F010-3, ADR-0089 §3): inside a job run, platform_job bypasses are counted every time but audited once
// per run and only when the run reports rows ≥ 1.
func TestJobRunDefersPlatformJobAudit(t *testing.T) {
	rec := &recorded{}
	tenancy.Configure(tenancy.Hooks{Recorder: rec})
	t.Cleanup(func() { tenancy.Configure(tenancy.Hooks{}) })
	metric := tenancy.BypassCounter().WithLabelValues("jobrun_test", "platform_job")
	before := testutil.ToFloat64(metric)

	// Empty run: two bypasses, no row → metric +2, no audit.
	ctx, run := tenancy.StartJob(tenancy.WithModule(context.Background(), "jobrun_test"))
	for range 2 {
		bctx, err := tenancy.Bypass(ctx, tenancy.ReasonPlatformJob)
		if err != nil {
			t.Fatal(err)
		}
		if r, ok := tenancy.Bypassed(bctx); !ok || r != tenancy.ReasonPlatformJob {
			t.Fatal("filter not lifted inside the run")
		}
	}
	if err := run.End(ctx, 0, nil); err != nil {
		t.Fatal(err)
	}
	if len(rec.events) != 0 {
		t.Fatalf("empty run audited: %+v", rec.events)
	}
	if got := testutil.ToFloat64(metric) - before; got != 2 {
		t.Fatalf("metric = %v, want 2", got)
	}

	// Run with rows: one audit with the row count, the touched tenants and write mode.
	a, b := uuid.New(), uuid.New()
	ctx, run = tenancy.StartJob(tenancy.WithModule(context.Background(), "jobrun_test"))
	if _, err := tenancy.Bypass(ctx, tenancy.ReasonPlatformJob, tenancy.WithTenantIDs(a)); err != nil {
		t.Fatal(err)
	}
	if _, err := tenancy.Bypass(ctx, tenancy.ReasonPlatformJob, tenancy.WithTenantIDs(a, b), tenancy.WithMode(tenancy.ModeWrite)); err != nil {
		t.Fatal(err)
	}
	if len(rec.events) != 0 {
		t.Fatal("audit must wait for the end of the run")
	}
	if err := run.End(ctx, 3, nil); err != nil {
		t.Fatal(err)
	}
	if err := run.End(ctx, 3, nil); err != nil { // idempotent
		t.Fatal(err)
	}
	if len(rec.events) != 1 {
		t.Fatalf("events = %d, want 1", len(rec.events))
	}
	e := rec.events[0]
	ids, _ := e.Metadata["tenant_ids"].([]string)
	if e.Metadata["reason"] != "platform_job" || e.Metadata["rows"] != 3 || e.Metadata["mode"] != "write" ||
		len(ids) != 2 || ids[0] != a.String() || ids[1] != b.String() {
		t.Fatalf("audit = %+v", e)
	}
}

// A failed run is audited whenever it bypassed (its row count is unknown); other reasons stay audited on every use.
func TestJobRunFailedRunAndOtherReasons(t *testing.T) {
	rec := &recorded{}
	tenancy.Configure(tenancy.Hooks{Recorder: rec})
	t.Cleanup(func() { tenancy.Configure(tenancy.Hooks{}) })
	ctx, run := tenancy.StartJob(context.Background())
	if _, err := tenancy.Bypass(ctx, tenancy.ReasonTrash); err != nil {
		t.Fatal(err)
	}
	if len(rec.events) != 1 {
		t.Fatalf("trash inside a run must be audited at once, events = %d", len(rec.events))
	}
	if err := run.End(ctx, 0, nil); err != nil || len(rec.events) != 1 {
		t.Fatalf("a run without platform_job bypass records nothing: %v, %d", err, len(rec.events))
	}

	ctx, run = tenancy.StartJob(context.Background())
	if _, err := tenancy.Bypass(ctx, tenancy.ReasonPlatformJob); err != nil {
		t.Fatal(err)
	}
	if err := run.End(ctx, 0, errors.New("db down")); err != nil {
		t.Fatal(err)
	}
	if len(rec.events) != 2 || rec.events[1].Metadata["run_failed"] != true {
		t.Fatalf("failed run not audited: %+v", rec.events)
	}
}

// Outside a job run platform_job is audited on every use; inside one it is still denied without an audit recorder.
func TestJobRunFailsClosedWithoutRecorder(t *testing.T) {
	rec := &recorded{}
	tenancy.Configure(tenancy.Hooks{Recorder: rec})
	if _, err := tenancy.Bypass(context.Background(), tenancy.ReasonPlatformJob); err != nil {
		t.Fatal(err)
	}
	if len(rec.events) != 1 {
		t.Fatalf("platform_job outside a run must be audited at once, events = %d", len(rec.events))
	}
	tenancy.Configure(tenancy.Hooks{})
	ctx, _ := tenancy.StartJob(context.Background())
	if _, err := tenancy.Bypass(ctx, tenancy.ReasonPlatformJob); err == nil {
		t.Fatal("bypass allowed without an audit recorder")
	}
}

// A job that reads rows without acting on them reports them with AddJobRows: the run is audited with the larger count.
func TestJobRunAddJobRows(t *testing.T) {
	rec := &recorded{}
	tenancy.Configure(tenancy.Hooks{Recorder: rec})
	t.Cleanup(func() { tenancy.Configure(tenancy.Hooks{}) })
	tenancy.AddJobRows(context.Background(), 5) // outside a run: no effect, no panic
	ctx, run := tenancy.StartJob(context.Background())
	bctx, err := tenancy.Bypass(ctx, tenancy.ReasonPlatformJob)
	if err != nil {
		t.Fatal(err)
	}
	tenancy.AddJobRows(bctx, 2)
	if err := run.End(ctx, 0, nil); err != nil {
		t.Fatal(err)
	}
	if len(rec.events) != 1 || rec.events[0].Metadata["rows"] != 2 {
		t.Fatalf("events = %+v", rec.events)
	}
}
