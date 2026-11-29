package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/tanguyen2020/eduworld-platform/src/backend/cmd/internal/wiring"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/audit"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/buildinfo"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/health"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/ids"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/module"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/outbox"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/reconcile"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
)

// replayJob is the worker profile and job name of `worker replay` (one-off composition, module.Registry.Reconciles).
const replayJob = "replay"

// defaultReplayBatch is dead_letter_replay_batch (CONFIG_DEFAULTS, type code): dead letters read per page.
const defaultReplayBatch = 200

// Exit codes of `worker replay` (EVENT_DESIGN §7).
const (
	replayExitOK         = 0 // every matched event replayed or already processed (or, dry run, nothing invalid)
	replayExitBadArgs    = 1 // nothing read
	replayExitUnresolved = 2 // some events failed again, are invalid or expired: they stay unresolved
	replayExitIncomplete = 3 // composition, database or audit error
)

var (
	consumerNameRe = regexp.MustCompile(`^[a-z]+\.[a-z0-9_]{1,100}$`)
	eventTypeRe    = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$`)
)

// replayTarget is what the command needs from the composed modules: the options of the declared consumer, the
// <module>_platform pool of the receiving module and its audit recorder.
type replayTarget struct {
	Consumer outbox.ConsumerOptions
	DB       *sql.DB
	Audit    audit.Recorder
}

// replayDeps let tests replace the composition (the production path composes the five modules from env).
type replayDeps struct {
	Getenv  func(string) string
	Now     func() time.Time
	Compose func(module, consumer string) (target replayTarget, closeFn func(), err error)
}

// runReplay implements `worker replay --module=<receiving module> --consumer=<module>.<handler> --from=<RFC 3339>
// [--to=<RFC 3339>] [--event-type=<a,b>] [--error=<text>] [--execute]` (EVENT_DESIGN §7, F003-AC-40). Without --execute it
// is a dry run (reads only). It prints the JSON report on stdout and a summary on stderr and returns the exit code.
func runReplay(ctx context.Context, args []string, d replayDeps, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("replay", flag.ContinueOnError)
	fs.SetOutput(stderr)
	mod := fs.String("module", "", "receiving module (identity|learning|game|competition|chat): owner of infra.dead_letters")
	cons := fs.String("consumer", "", "consumer <module>.<handler> (column consumer of infra.dead_letters)")
	from := fs.String("from", "", "dead letters created at or after (RFC 3339, within outbox_retention)")
	to := fs.String("to", "", "dead letters created before (RFC 3339, default now)")
	types := fs.String("event-type", "", "only these event types (comma separated)")
	errText := fs.String("error", "", "only dead letters whose error contains this text (case-sensitive), e.g. \"permission denied\"")
	execute := fs.Bool("execute", false, "apply: hand the events to the handler and resolve the dead letters (default: dry run)")
	batch := fs.Int("batch", defaultReplayBatch, "dead letters per page (dead_letter_replay_batch)")
	if err := fs.Parse(args); err != nil {
		return replayExitBadArgs
	}
	if d.Now == nil {
		d.Now = time.Now
	}
	now := d.Now().UTC()
	filter, err := replayFilter(*mod, *cons, *from, *to, *types, *errText, now)
	if err == nil && (*batch < 1 || *batch > 1000) {
		err = errors.New("--batch must be 1..1000")
	}
	if err != nil {
		fmt.Fprintln(stderr, "worker replay:", err)
		return replayExitBadArgs
	}
	target, closeFn, err := d.Compose(*mod, *cons)
	if closeFn != nil {
		defer closeFn()
	}
	if err != nil {
		fmt.Fprintln(stderr, "worker replay:", err)
		if errors.Is(err, errUnknownConsumer) {
			return replayExitBadArgs
		}
		return replayExitIncomplete
	}
	run := ids.New()
	rep, err := outbox.ReplayDeadLetters(ctx, outbox.DeadLetterReplayOptions{Consumer: target.Consumer, DB: target.DB, Filter: filter,
		DryRun: !*execute, RunID: run, Batch: *batch, Now: d.Now, ProcessedRetention: outboxRetention})
	code := replayExitOK
	switch {
	case err != nil:
		fmt.Fprintln(stderr, "worker replay:", err)
		code = replayExitIncomplete
	case rep.Unresolved() > 0:
		code = replayExitUnresolved
	}
	if b, jerr := json.Marshal(rep); jerr == nil {
		_, _ = stdout.Write(append(b, '\n'))
	}
	summarizeReplay(rep, stderr)
	if *execute && target.Audit != nil { // one audit per real run, in the outbox of the receiving module
		if aerr := auditReplay(ctx, target.Audit, *mod, rep, err, code, d.Getenv); aerr != nil {
			fmt.Fprintln(stderr, "worker replay: audit ops.dead_letters.replayed:", aerr)
			return replayExitIncomplete
		}
	}
	return code
}

func replayFilter(mod, cons, from, to, types, errText string, now time.Time) (outbox.DeadLetterFilter, error) {
	var f outbox.DeadLetterFilter
	if !slices.Contains(reconcile.Modules, mod) {
		return f, fmt.Errorf("--module must be one of %s", strings.Join(reconcile.Modules, ", "))
	}
	if !consumerNameRe.MatchString(cons) || !strings.HasPrefix(cons, mod+".") {
		return f, fmt.Errorf("--consumer must be %s.<handler>", mod)
	}
	f.Consumer = cons
	parse := func(name, v string) (time.Time, error) {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			return time.Time{}, fmt.Errorf("--%s must be RFC 3339: %w", name, err)
		}
		return t.UTC(), nil
	}
	if from == "" {
		return f, errors.New("--from is required (RFC 3339)")
	}
	var err error
	if f.From, err = parse("from", from); err != nil {
		return f, err
	}
	f.To = now
	if to != "" {
		if f.To, err = parse("to", to); err != nil {
			return f, err
		}
	}
	if !f.From.Before(f.To) {
		return f, errors.New("--from must be before --to")
	}
	// processed_events keeps outbox_retention: older events could not be proven unhandled (F003 Clarifications 2026-11-29).
	if f.From.Before(now.Add(-outboxRetention)) {
		return f, fmt.Errorf("--from is older than outbox_retention (%s): replay older dead letters by hand", outboxRetention)
	}
	for _, t := range strings.Split(types, ",") {
		if t = strings.TrimSpace(t); t == "" {
			continue
		}
		if len(t) > 64 || !eventTypeRe.MatchString(t) {
			return f, fmt.Errorf("--event-type %q is not an event type", t)
		}
		f.EventTypes = append(f.EventTypes, t)
	}
	if len(errText) > 1000 {
		return f, errors.New("--error is longer than 1000 characters")
	}
	f.ErrorContains = errText
	return f, nil
}

func summarizeReplay(r outbox.DeadLetterReport, w io.Writer) {
	mode := "execute"
	if r.DryRun {
		mode = "dry run"
	}
	fmt.Fprintf(w, "worker replay %s %s (%s): %d dead letters, %d events, %d resolved\n", r.Consumer, r.RunID, mode, r.Rows, r.Events, r.Resolved)
	for _, o := range outbox.Outcomes {
		if n := r.Outcomes[o]; n > 0 {
			fmt.Fprintf(w, "  %-18s %d\n", o, n)
		}
	}
	for _, f := range r.Failures {
		fmt.Fprintf(w, "  failure: %s\n", f)
	}
}

func auditReplay(ctx context.Context, rec audit.Recorder, mod string, r outbox.DeadLetterReport, runErr error, code int,
	getenv func(string) string) error {
	ps, err := authz.SystemPlatformScope("dead-letter-replay")
	if err != nil {
		return err
	}
	ctx = tenancy.WithScope(tenancy.WithModule(ctx, mod), ps)
	actor := ""
	if getenv != nil {
		actor = strings.TrimSpace(getenv("EW_ACTOR"))
	}
	meta := map[string]any{"run_id": r.RunID.String(), "consumer": r.Consumer, "window_from": r.From.Format(time.RFC3339),
		"window_to": r.To.Format(time.RFC3339), "dead_letters": r.Rows, "events": r.Events, "dead_letters_resolved": r.Resolved,
		"exit_code": code}
	if len(r.EventTypes) > 0 {
		meta["event_types"] = strings.Join(r.EventTypes, ",")
	}
	if r.ErrorFilter != "" {
		meta["error_contains"] = r.ErrorFilter
	}
	for _, o := range outbox.Outcomes {
		meta[string(o)] = r.Outcomes[o]
	}
	result := audit.ResultSuccess
	if runErr != nil {
		result = audit.ResultFailure
	}
	return rec.Record(ctx, audit.Event{Action: "ops.dead_letters.replayed", TargetType: "consumer", TargetID: r.Consumer,
		Result: result, Reason: "worker replay run by " + valueOr(actor, "unknown"), Metadata: meta})
}

var errUnknownConsumer = errors.New("consumer not declared by the module")

// composeReplay builds a worker registry of profile "replay" (no relay, consumer, job nor HTTP runs — only the
// declarations) and returns the options of the declared consumer, the platform pool and audit recorder of the module.
func composeReplay(getenv func(string) string) func(mod, consumer string) (replayTarget, func(), error) {
	return func(mod, consumer string) (replayTarget, func(), error) {
		reg := module.NewRegistry("worker", replayJob, health.NewRegistry(buildinfo.Get("worker", replayJob)), getenv)
		// Some modules take their JetStream context while composing; the connection is lazy and never used (the
		// replay runs the handler in process, nothing is published or consumed).
		nc, err := connectLazyNATS(getenv)
		if err != nil {
			reg.Close()
			return replayTarget{}, nil, err
		}
		reg.SetNATS(nc)
		closeAll := func() { reg.Close(); nc.Close() }
		if _, err := wiring.Compose(reg); err != nil {
			return replayTarget{}, closeAll, err
		}
		o, ok := reg.ConsumerOptions(consumer)
		if !ok || o.Module != mod {
			return replayTarget{}, closeAll, fmt.Errorf("%w: %s", errUnknownConsumer, consumer)
		}
		core, err := reg.Core(mod)
		if err != nil {
			return replayTarget{}, closeAll, fmt.Errorf("module %s: %w", mod, err)
		}
		if core.Platform == nil {
			return replayTarget{}, closeAll, fmt.Errorf("no platform pool for module %s", mod)
		}
		return replayTarget{Consumer: o, DB: core.Platform, Audit: reg.AuditRecorder()}, closeAll, nil
	}
}
