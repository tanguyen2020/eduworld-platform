//go:build integration

package integration

import (
	"context"
	"errors"
	"io"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/query"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/messaging"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/persistence/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/persistence/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/sis/contract"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/sis/csvreader"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/testkit"
)

// flakyScanner is a TEST DOUBLE (R17) of the clamd adapter: while down it fails like an unreachable clamd (live run
// 2026-12-07: "clamav: dial tcp: lookup clamav: no such host"), otherwise it behaves as eicarScanner. It counts scans.
type flakyScanner struct {
	down  atomic.Bool
	calls atomic.Int32
}

func (s *flakyScanner) Scan(ctx context.Context, r io.Reader) (bool, string, error) {
	s.calls.Add(1)
	if s.down.Load() {
		return false, "", errors.New("clamav: dial tcp: lookup clamav: no such host")
	}
	return eicarScanner{}.Scan(ctx, r)
}

// Fix of the live run 2026-12-07 (quickstart F011 §6) with the real IDENTITY_SIS_JOBS stream and consumer: clamd is
// down → every attempt of the school import is a new message (school-import:<id>:<attempt>) that JetStream accepts and
// the worker runs; a duplicate of the same attempt is dropped by JetStream, a message of an older attempt is ignored
// by the handler; attempt import_job_max_attempts ends the import failed scanner_unavailable with nothing imported
// (fail closed). A second import recovers when clamd comes back (attempt 2 succeeds).
func TestSchoolImportRetryOverJetStream(t *testing.T) {
	ctx := context.Background()
	e := setup(ctx, t)
	_, natsURL := testkit.StartNATS(ctx, t)
	nc, err := nats.Connect(natsURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(nc.Close)
	js, err := jetstream.New(nc)
	if err != nil {
		t.Fatal(err)
	}
	if err := messaging.EnsureSisJobsStream(ctx, js, 1); err != nil {
		t.Fatal(err)
	}
	tid := uuid.New()
	if _, err := e.platform.ExecContext(ctx, `INSERT INTO platform.tenants (tenant_id, created_at, updated_at, code, name, tenant_type, keycloak_org_alias, settings)
		VALUES ($1, now(), now(), 'pgd-sir', 'PGD SIR', 'unit', 'pgd-sir', '{}')`, tid); err != nil {
		t.Fatal(err)
	}
	store, queue, scanner := &memStorage{objects: map[string][]byte{}}, messaging.JobQueue{JS: js}, &flakyScanner{}
	scanner.down.Store(true)
	create := command.CreateSchoolImport{UoW: e.uow, Imports: write.SchoolImportRepo{}, Storage: store, Jobs: queue, Audit: e.deps.Audit}
	sd := command.SchoolDeps{UoW: e.uow, Tenants: write.TenantRepo{}, Schools: write.SchoolRepo{}, Catalog: write.CatalogRepo{},
		Events: e.deps.Events, Audit: e.deps.Audit}
	process := command.ProcessSchoolImport{UoW: e.uow, Imports: write.SchoolImportRepo{}, Storage: store, Scanner: scanner,
		Import: command.ImportSchools{SchoolDeps: sd, Savepoints: e.uow}, Audit: e.deps.Audit}
	later := time.Duration(0)
	watch := command.WatchSchoolImports{UoW: e.uow, Imports: write.SchoolImportRepo{}, Jobs: queue, Audit: e.deps.Audit,
		Clock: func() time.Time { return time.Now().Add(later) }}
	get := query.SchoolImports{Model: read.SchoolImportModel{Session: e.read}}
	sa := authztest.Ctx(ctx, systemAdminIn(tid))
	platform := authztest.Ctx(ctx, authztest.Platform("system_admin"))

	type delivery struct {
		id      uuid.UUID
		attempt int
	}
	delivered := make(chan delivery, 64)
	jctx, cancel := context.WithCancel(ctx)
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		_ = messaging.ConsumeSisJobs(jctx, js, messaging.SisJobHandlers{SchoolImport: func(ctx context.Context, j port.SchoolImportJob) error {
			err := process.Handle(ctx, j.ImportID, j.Attempt)
			delivered <- delivery{j.ImportID, j.Attempt}
			return err
		}})
	}()
	t.Cleanup(func() { cancel(); <-stopped })
	next := func(id uuid.UUID) int {
		t.Helper()
		for {
			select {
			case d := <-delivered:
				if d.id == id {
					return d.attempt
				}
			case <-time.After(20 * time.Second):
				t.Fatalf("no delivery of %s", id)
			}
		}
	}
	state := func(id uuid.UUID) (status string, attempt int) {
		t.Helper()
		if err := e.platform.QueryRowContext(ctx, `SELECT status, attempt FROM platform.school_imports WHERE school_import_id = $1`, id).
			Scan(&status, &attempt); err != nil {
			t.Fatal(err)
		}
		return status, attempt
	}
	info := func() uint64 {
		t.Helper()
		s, err := js.Stream(ctx, messaging.SisJobsStream)
		if err != nil {
			t.Fatal(err)
		}
		si, err := s.Info(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return si.State.Msgs
	}

	const file = "code,name_vi,school_level,grade_min,grade_max\nsir-1,TH Một,primary,1,5\n"
	apply := false
	out, err := create.Handle(sa, command.CreateSchoolImportInput{File: []byte(file), DryRun: &apply})
	if err != nil {
		t.Fatal(err)
	}
	id := out.ImportID
	for attempt := 1; attempt <= command.ImportMaxAttempts; attempt++ {
		if got := next(id); got != attempt {
			t.Fatalf("delivered attempt %d, want %d", got, attempt)
		}
		if n := int(scanner.calls.Load()); n != attempt {
			t.Fatalf("attempt %d: %d scans", attempt, n)
		}
		if attempt == command.ImportMaxAttempts {
			break
		}
		if status, a := state(id); status != command.SchoolImportQueued || a != attempt+1 {
			t.Fatalf("after attempt %d: %s attempt %d", attempt, status, a)
		}
		// The same attempt again: JetStream drops the duplicate (same Nats-Msg-Id) ...
		ack, err := js.PublishMsg(ctx, &nats.Msg{Subject: messaging.SchoolImportSubj, Data: []byte(`{"import_id":"` + id.String() + `","attempt":1}`)},
			jetstream.WithMsgID(messaging.SchoolImportMsgID(port.SchoolImportJob{ImportID: id, Attempt: 1})))
		if err != nil || !ack.Duplicate {
			t.Fatalf("duplicate of attempt 1 accepted: %+v %v", ack, err)
		}
		// ... and a message of an older attempt that does get through is ignored by the handler (no scan).
		if err := process.Handle(ctx, id, attempt); err != nil || int(scanner.calls.Load()) != attempt {
			t.Fatalf("old attempt %d: %v, %d scans", attempt, err, scanner.calls.Load())
		}
		// The watcher publishes the next attempt only after its backoff.
		later = 0
		if n, err := watch.RunOnce(ctx); err != nil || n != 0 {
			t.Fatalf("attempt %d published before its backoff: %d %v", attempt+1, n, err)
		}
		later = command.ImportRetryDelay(attempt) + time.Second
		if n, err := watch.RunOnce(ctx); err != nil || n != 1 {
			t.Fatalf("watch after the backoff of attempt %d = %d %v", attempt, n, err)
		}
		// Published again while it waits for the worker: same id, dropped by JetStream (0 once the worker took it).
		if n, err := watch.RunOnce(ctx); err != nil || n > 1 {
			t.Fatalf("second watch run = %d %v", n, err)
		}
	}
	if n := info(); n > 1 {
		t.Fatalf("messages left in the work queue = %d", n)
	}
	v, err := get.Get(platform, id)
	if err != nil || v.Status != command.SchoolImportFailed || len(v.Errors) != 1 || v.Errors[0].Row != 1 ||
		v.Errors[0].Code != command.ImportScannerUnavailable || v.FinishedAt == nil || v.TotalRows != 0 {
		t.Fatalf("after the last attempt = %+v %v", v, err)
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM platform.school_imports WHERE school_import_id = $1 AND failure_code = 'scanner_unavailable'`, id); n != 1 {
		t.Fatal("failure_code not stored")
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM org.schools WHERE tenant_id = $1`, tid); n != 0 {
		t.Fatalf("an unscanned file was imported: %d schools", n)
	}
	// Nothing more is published for a finished job.
	later = time.Hour - time.Minute
	if n, err := watch.RunOnce(ctx); err != nil || n != 0 {
		t.Fatalf("watch after the end = %d %v", n, err)
	}

	// Recovery: clamd fails once, then answers; attempt 2 imports the file.
	out, err = create.Handle(sa, command.CreateSchoolImportInput{File: []byte(file), DryRun: &apply})
	if err != nil {
		t.Fatal(err)
	}
	if got := next(out.ImportID); got != 1 {
		t.Fatalf("first delivery attempt %d", got)
	}
	scanner.down.Store(false)
	later = command.ImportRetryDelay(1) + time.Second
	if n, err := watch.RunOnce(ctx); err != nil || n != 1 {
		t.Fatalf("watch = %d %v", n, err)
	}
	if got := next(out.ImportID); got != 2 {
		t.Fatalf("second delivery attempt %d", got)
	}
	if v, err := get.Get(platform, out.ImportID); err != nil || v.Status != command.SchoolImportSucceeded || v.CreatedRows != 1 {
		t.Fatalf("recovered import = %+v %v", v, err)
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM org.schools WHERE tenant_id = $1 AND code = 'sir-1' AND deleted_at IS NULL`, tid); n != 1 {
		t.Fatalf("recovered import created %d schools", n)
	}
}

// The same fix for the student CSV import (createSisImport; live run 2026-12-07: stuck at validating): clamd down →
// queued with the next attempt (import:<id>:<attempt>), a message of an older attempt is ignored, the watcher publishes
// the next attempt after its backoff, attempt import_job_max_attempts ends the import failed (audit failure
// scanner_unavailable) without reading the file; clamd back → the next import completes on its second attempt.
func TestSisImportRetriesWhenTheScannerIsDown(t *testing.T) {
	ctx := context.Background()
	e := setup(ctx, t)
	a := seedTenant(ctx, t, e.platform, "pgd-imp-retry")
	ta, school := uuid.MustParse(a.tenant), uuid.MustParse(a.school)
	sa := authztest.Ctx(ctx, authztest.Platform("system_admin"))
	conns := command.SisConnections{UoW: e.uow, Connections: write.SisConnectionRepo{}, Audit: e.deps.Audit}
	conn, err := conns.Create(sa, ta, "csv_import", "pilot")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conns.SetSchools(sa, conn.ID, []uuid.UUID{school}, "pilot"); err != nil {
		t.Fatal(err)
	}
	v, err := contract.New()
	if err != nil {
		t.Fatal(err)
	}
	store, queue, scanner := &memStorage{objects: map[string][]byte{}}, &queueSpy{}, &flakyScanner{}
	scanner.down.Store(true)
	create := command.CreateSisImport{UoW: e.uow, Imports: write.SisSyncRepo{}, Storage: store, Audit: e.deps.Audit}
	run := command.SisRun{UoW: e.uow, Savepoints: e.uow, Connections: write.SisConnectionRepo{}, Sync: write.SisSyncRepo{},
		Missing: write.SisSyncRepo{}, Rules: write.SisSyncRepo{}, Transfers: write.SisSyncRepo{}, Students: write.StudentRepo{},
		Events: e.deps.Events, Audit: e.deps.Audit}
	process := command.ProcessSisImport{UoW: e.uow, Imports: write.SisSyncRepo{}, Storage: store, Scanner: scanner,
		Parser: csvreader.Parser{V: v}, Run: run, Audit: e.deps.Audit}
	later := time.Duration(0)
	watch := command.WatchSisImports{UoW: e.uow, Imports: write.SisSyncRepo{}, Storage: store, Jobs: queue,
		Clock: func() time.Time { return time.Now().Add(later) }}
	get := query.SisImports{Model: read.SisImportModel{Session: e.read}}
	admin := authztest.Ctx(ctx, authztest.Staff(ta, "school_admin"))
	const body = "student_external_id,school_external_id,student_code,full_name,grade_level,status,login_username\n" +
		"HS-R1,TH-A,001,An,3,active,hs.retry.an\n"
	upload := func() uuid.UUID {
		t.Helper()
		dry := false
		imp, err := create.Handle(admin, command.CreateSisImportInput{SchoolID: school, FileName: "students.csv", Size: int64(len(body)),
			EntityKinds: []string{"students"}, DryRun: &dry})
		if err != nil {
			t.Fatal(err)
		}
		var key string
		if err := e.platform.QueryRowContext(ctx, `SELECT storage_key FROM sis.sis_imports WHERE import_id = $1`, imp.ImportID).Scan(&key); err != nil {
			t.Fatal(err)
		}
		store.mu.Lock()
		store.objects[key] = []byte(body)
		store.mu.Unlock()
		return imp.ImportID
	}
	// dispatch runs the watcher and hands the queued jobs to the worker; it returns the attempts handled.
	dispatch := func() []int {
		t.Helper()
		queue.jobs = nil
		if _, err := watch.RunOnce(ctx); err != nil {
			t.Fatal(err)
		}
		var attempts []int
		for _, j := range queue.jobs {
			attempts = append(attempts, j.Attempt)
			if err := process.Handle(ctx, j.TenantID, j.ImportID, j.Attempt); err != nil {
				t.Fatal(err)
			}
		}
		return attempts
	}
	state := func(id uuid.UUID) (status string, attempt int) {
		t.Helper()
		if err := e.platform.QueryRowContext(ctx, `SELECT status, attempt FROM sis.sis_imports WHERE import_id = $1`, id).Scan(&status, &attempt); err != nil {
			t.Fatal(err)
		}
		return status, attempt
	}

	id := upload()
	for attempt := 1; attempt <= command.ImportMaxAttempts; attempt++ {
		later = 0
		if attempt > 1 {
			if got := dispatch(); len(got) != 0 {
				t.Fatalf("attempt %d published before its backoff: %v", attempt, got)
			}
			later = command.ImportRetryDelay(attempt-1) + time.Second
		}
		if got := dispatch(); len(got) != 1 || got[0] != attempt {
			t.Fatalf("dispatched %v, want attempt %d", got, attempt)
		}
		if n := int(scanner.calls.Load()); n != attempt {
			t.Fatalf("attempt %d: %d scans", attempt, n)
		}
		if attempt == command.ImportMaxAttempts {
			break
		}
		if status, a := state(id); status != "queued" || a != attempt+1 {
			t.Fatalf("after attempt %d: %s attempt %d (want queued, never stuck at validating)", attempt, status, a)
		}
		if err := process.Handle(ctx, ta, id, attempt); err != nil || int(scanner.calls.Load()) != attempt { // older attempt: ignored
			t.Fatalf("old attempt %d: %v, %d scans", attempt, err, scanner.calls.Load())
		}
	}
	got, err := get.Get(admin, school, id)
	if err != nil || got.Status != "failed" || got.SyncRunID != nil {
		t.Fatalf("after the last attempt = %+v %v", got, err)
	}
	if n := count(ctx, t, e.relay, `SELECT count(*) FROM infra.outbox_events WHERE event_type = 'audit.recorded'
		AND envelope->'payload'->>'action' = 'sis_import.processed' AND envelope->'payload'->'metadata'->>'failure' = 'scanner_unavailable'`); n != 1 {
		t.Fatalf("scanner_unavailable audits = %d", n)
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM identity.users WHERE username = 'hs.retry.an'`); n != 0 {
		t.Fatal("an unscanned file was applied")
	}
	later = 10 * time.Minute
	if got := dispatch(); len(got) != 0 {
		t.Fatalf("a failed import was published again: %v", got)
	}

	// Recovery on the second attempt.
	later = 0
	id = upload()
	if got := dispatch(); len(got) != 1 || got[0] != 1 {
		t.Fatalf("first dispatch %v", got)
	}
	scanner.down.Store(false)
	later = command.ImportRetryDelay(1) + time.Second
	if got := dispatch(); len(got) != 1 || got[0] != 2 {
		t.Fatalf("second dispatch %v", got)
	}
	if got, err := get.Get(admin, school, id); err != nil || got.Status != "completed" || *got.RowsApplied != 1 {
		t.Fatalf("recovered import = %+v %v", got, err)
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM identity.users WHERE username = 'hs.retry.an'`); n != 1 {
		t.Fatalf("recovered import created %d users", n)
	}
}

// downCsvQueue is a TEST DOUBLE (R17) of IDENTITY_SIS_JOBS when NATS refuses every publish.
type downCsvQueue struct{}

func (downCsvQueue) EnqueueCsvImport(context.Context, port.CsvImportJob) error {
	return errors.New("nats: no responders available for request")
}

// The requeue of a student CSV import fails closed: the next attempt cannot be published → the import stays queued
// (visible, the error returned to the job runner) and ends failed "timeout" after ImportQueuedTTL, never lost; an
// import claimed by a worker that never finished (validating past ImportRunTimeout: crashed worker, lost delivery)
// ends failed "timeout" too; both audited with failure timeout.
func TestSisImportWatchFailsClosed(t *testing.T) {
	ctx := context.Background()
	e := setup(ctx, t)
	a := seedTenant(ctx, t, e.platform, "pgd-imp-closed")
	ta, school := uuid.MustParse(a.tenant), uuid.MustParse(a.school)
	sa := authztest.Ctx(ctx, authztest.Platform("system_admin"))
	conns := command.SisConnections{UoW: e.uow, Connections: write.SisConnectionRepo{}, Audit: e.deps.Audit}
	conn, err := conns.Create(sa, ta, "csv_import", "pilot")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conns.SetSchools(sa, conn.ID, []uuid.UUID{school}, "pilot"); err != nil {
		t.Fatal(err)
	}
	v, err := contract.New()
	if err != nil {
		t.Fatal(err)
	}
	store, scanner := &memStorage{objects: map[string][]byte{}}, &flakyScanner{}
	scanner.down.Store(true)
	create := command.CreateSisImport{UoW: e.uow, Imports: write.SisSyncRepo{}, Storage: store, Audit: e.deps.Audit}
	process := command.ProcessSisImport{UoW: e.uow, Imports: write.SisSyncRepo{}, Storage: store, Scanner: scanner,
		Parser: csvreader.Parser{V: v}, Audit: e.deps.Audit}
	later := time.Duration(0)
	clock := func() time.Time { return time.Now().Add(later) }
	down := command.WatchSisImports{UoW: e.uow, Imports: write.SisSyncRepo{}, Storage: store, Jobs: downCsvQueue{}, Audit: e.deps.Audit, Clock: clock}
	admin := authztest.Ctx(ctx, authztest.Staff(ta, "school_admin"))
	const body = "student_external_id,school_external_id,student_code,full_name,grade_level,status,login_username\n" +
		"HS-C1,TH-A,001,An,3,active,hs.closed.an\n"
	upload := func() uuid.UUID {
		t.Helper()
		dry := true
		imp, err := create.Handle(admin, command.CreateSisImportInput{SchoolID: school, FileName: "students.csv", Size: int64(len(body)),
			EntityKinds: []string{"students"}, DryRun: &dry})
		if err != nil {
			t.Fatal(err)
		}
		var key string
		if err := e.platform.QueryRowContext(ctx, `SELECT storage_key FROM sis.sis_imports WHERE import_id = $1`, imp.ImportID).Scan(&key); err != nil {
			t.Fatal(err)
		}
		store.mu.Lock()
		store.objects[key] = []byte(body)
		store.mu.Unlock()
		return imp.ImportID
	}
	state := func(id uuid.UUID) (status string, attempt int) {
		t.Helper()
		if err := e.platform.QueryRowContext(ctx, `SELECT status, attempt FROM sis.sis_imports WHERE import_id = $1`, id).Scan(&status, &attempt); err != nil {
			t.Fatal(err)
		}
		return status, attempt
	}

	// Attempt 1 fails transiently (clamd down) → queued for attempt 2; NATS then refuses every publish.
	queued := upload()
	if err := process.Handle(ctx, ta, queued, 1); err != nil {
		t.Fatal(err)
	}
	if s, at := state(queued); s != "queued" || at != 2 {
		t.Fatalf("after attempt 1: %s %d", s, at)
	}
	later = command.ImportRetryDelay(1) + time.Second
	if n, err := down.RunOnce(ctx); err == nil || n != 0 || !strings.Contains(err.Error(), queued.String()) {
		t.Fatalf("publish failure = %d %v (want the error, nothing queued)", n, err)
	}
	if s, at := state(queued); s != "queued" || at != 2 {
		t.Fatalf("after a failed publish: %s %d (want still queued attempt 2)", s, at)
	}

	// A second import claimed by a worker that crashed (validating, never finished).
	stuck := upload()
	if _, err := e.platform.ExecContext(ctx, `UPDATE sis.sis_imports SET status = 'validating', version = version + 1 WHERE import_id = $1`, stuck); err != nil {
		t.Fatal(err)
	}
	later = 0
	if n, err := down.RunOnce(ctx); err != nil || n != 0 { // before the backoff and the timeouts: nothing to do
		t.Fatalf("early run = %d %v", n, err)
	}
	if s, _ := state(stuck); s != "validating" {
		t.Fatalf("a running import failed before its timeout: %s", s)
	}

	later = command.ImportQueuedTTL + time.Minute
	if _, err := down.RunOnce(ctx); err != nil {
		t.Fatalf("expiry run = %v", err)
	}
	for _, id := range []uuid.UUID{queued, stuck} {
		if s, _ := state(id); s != "failed" {
			t.Fatalf("import %s = %s, want failed (timeout)", id, s)
		}
		if n := count(ctx, t, e.relay, `SELECT count(*) FROM infra.outbox_events WHERE event_type = 'audit.recorded'
			AND envelope->'payload'->>'action' = 'sis_import.processed' AND envelope->'payload'->>'target_id' = $1
			AND envelope->'payload'->'metadata'->>'failure' = 'timeout'`, id.String()); n != 1 {
			t.Fatalf("timeout audits of %s = %d", id, n)
		}
	}
	if int(scanner.calls.Load()) != 1 {
		t.Fatalf("scans = %d (an expired import was processed)", scanner.calls.Load())
	}
}
