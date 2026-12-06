package main

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/tanguyen2020/eduworld-platform/src/backend/cmd/internal/wiring"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/buildinfo"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/health"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/module"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
)

// Exit codes of `worker --job=<name> --once`.
const (
	jobOnceExitOK      = 0
	jobOnceExitBadArgs = 1 // missing --once, unknown or ambiguous job, composition failure
	jobOnceExitFailed  = 2 // the job ran and returned an error
	jobOnceProfile     = "jobs"
)

// jobOnceDeps let tests replace the composition (production composes every module as the profile jobs).
type jobOnceDeps struct {
	// Compose returns a registry where the modules declared their jobs; nothing is started.
	Compose func() (*module.Registry, func(), error)
}

// runJobOnce implements `worker --job=<name> --once` (e.g. org-membership-reconcile, F010 T046): the modules are
// composed as the profile jobs, the job declared with Registry.Job runs once in process with the module of the job in
// ctx, its count is printed and the process exits. The schedule, relays and consumers are never started.
func runJobOnce(ctx context.Context, name string, once bool, d jobOnceDeps, stdout, stderr io.Writer) int {
	name = strings.TrimSpace(name)
	if !once {
		fmt.Fprintln(stderr, "worker: --job needs --once (scheduled jobs run with --profile=jobs)")
		return jobOnceExitBadArgs
	}
	if name == "" {
		fmt.Fprintln(stderr, "worker: --job is empty")
		return jobOnceExitBadArgs
	}
	reg, closeFn, err := d.Compose()
	if closeFn != nil {
		defer closeFn()
	}
	if err != nil {
		fmt.Fprintln(stderr, "worker: compose:", err)
		return jobOnceExitBadArgs
	}
	mod, run, ok := reg.JobRun(name)
	if !ok {
		fmt.Fprintf(stderr, "worker: unknown or ambiguous job %q; declared jobs: %s\n", name, strings.Join(reg.JobNames(), ", "))
		return jobOnceExitBadArgs
	}
	short := strings.TrimPrefix(name, mod+".")
	// Same run as one scheduled tick (module.RunJobOnce): platform_job bypasses audited once, only when rows were handled.
	n, err := module.RunJobOnce(tenancy.WithModule(ctx, mod), mod, short, run)
	if err != nil {
		fmt.Fprintf(stderr, "worker: job %s.%s failed: %v\n", mod, short, err)
		return jobOnceExitFailed
	}
	fmt.Fprintf(stdout, "job %s.%s done: count=%d\n", mod, short, n)
	return jobOnceExitOK
}

// composeJobOnce composes every module as the profile jobs (same roles and pools as the scheduled jobs) over a lazy
// NATS connection; jobs that publish write the outbox, the relay of the profile events delivers later.
func composeJobOnce(getenv func(string) string) func() (*module.Registry, func(), error) {
	return func() (*module.Registry, func(), error) {
		reg := module.NewRegistry("worker", jobOnceProfile, health.NewRegistry(buildinfo.Get("worker", jobOnceProfile)), getenv)
		nc, err := connectLazyNATS(getenv)
		if err != nil {
			reg.Close()
			return nil, nil, err
		}
		reg.SetNATS(nc)
		closeAll := func() { reg.Close(); nc.Close() }
		if _, err := wiring.Compose(reg); err != nil {
			return nil, closeAll, err
		}
		return reg, closeAll, nil
	}
}
