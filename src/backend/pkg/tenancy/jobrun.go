package tenancy

import (
	"context"
	"errors"
	"sync"

	"github.com/google/uuid"
)

// JobRun is one run of a scheduled job (pkg/module.Registry.Job). Within it, Bypass(ctx, ReasonPlatformJob) checks
// the reason and that an audit recorder exists, counts eduworld_tenant_filter_bypass_total and lifts the filter, but
// the audit cross_tenant.accessed is deferred to End: one record per run, only when the run handled at least one
// row (ADR-0089 §3, clarification 2026-11-20, OQ F010-3). Other reasons are audited on every use, as outside a run.
type JobRun struct {
	mu       sync.Mutex
	bypassed bool
	rows     int // reported with AddJobRows
	mode     Mode
	tenants  map[uuid.UUID]struct{}
	order    []uuid.UUID
}

type jobRunKey struct{}

// StartJob returns ctx carrying a new JobRun; the caller ends it with End once the run reports its row count.
func StartJob(ctx context.Context) (context.Context, *JobRun) {
	j := &JobRun{mode: ModeRead, tenants: map[uuid.UUID]struct{}{}}
	return context.WithValue(ctx, jobRunKey{}, j), j
}

func jobRunFrom(ctx context.Context) *JobRun {
	j, _ := ctx.Value(jobRunKey{}).(*JobRun)
	return j
}

// deferBypass records a platform_job bypass of the run (tenants touched, write wins over read).
func (j *JobRun) deferBypass(ids []uuid.UUID, m Mode) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.bypassed = true
	if m == ModeWrite {
		j.mode = ModeWrite
	}
	for _, id := range ids {
		if _, ok := j.tenants[id]; !ok {
			j.tenants[id] = struct{}{}
			j.order = append(j.order, id)
		}
	}
}

// Bypassed reports whether a platform_job bypass happened in the run.
func (j *JobRun) Bypassed() bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.bypassed
}

// AddJobRows reports n business rows read or written under the bypass of the job run of ctx when the count the job
// returns is smaller (e.g. a watcher that reads pending rows but acts on none); End uses the larger of the two.
// Outside a job run it does nothing.
func AddJobRows(ctx context.Context, n int) {
	if j := jobRunFrom(ctx); j != nil && n > 0 {
		j.mu.Lock()
		j.rows += n
		j.mu.Unlock()
	}
}

// End records the deferred audit of the run: one cross_tenant.accessed (reason platform_job, metadata rows) when a
// platform_job bypass happened and the run handled rows ≥ 1 (the larger of rows, the count the job returned, and the
// rows reported with AddJobRows). A failed run (runErr != nil) is audited whenever it bypassed, since its row count is
// unknown. Nothing is recorded for an empty run. End is idempotent.
func (j *JobRun) End(ctx context.Context, rows int, runErr error) error {
	j.mu.Lock()
	rows = max(rows, j.rows)
	bypassed, ids, mode := j.bypassed, append([]uuid.UUID(nil), j.order...), j.mode
	j.bypassed, j.rows = false, 0
	j.mu.Unlock()
	if !bypassed || (rows < 1 && runErr == nil) {
		return nil
	}
	rec := currentHooks().Recorder
	if rec == nil {
		return errors.New("tenancy: no audit recorder configured; job bypass not audited")
	}
	return recordAudit(ctx, rec, ReasonPlatformJob, ids, mode, map[string]any{"rows": rows, "run_failed": runErr != nil})
}
