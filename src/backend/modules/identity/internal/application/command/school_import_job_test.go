package command_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
)

// F011 T039: the CSV of importSchools (BOM, header, line numbers with row 1 = header, row errors, file failures).
func TestParseSchoolCSV(t *testing.T) {
	data := "\xef\xbb\xbfCode,name_vi,school_level,grade_min,grade_max,province_code,extra\n" +
		"th-1,TH Một,primary,1,5,vn.ha-noi,x\n" +
		",,,,,,\n" +
		"th-2,TH Hai,primary,một,5,,\n" +
		"th-3,TH Ba,primary,1,năm,,\n" +
		"th-4,TH Bốn,lower_secondary,6,9,,\n"
	rows, errs, failure := command.ParseSchoolCSV([]byte(data))
	if failure.Code != "" {
		t.Fatalf("failure = %+v", failure)
	}
	if len(rows) != 2 || rows[0].Row != 2 || rows[0].Code != "th-1" || rows[0].ProvinceCode != "vn.ha-noi" || rows[0].GradeMax != 5 ||
		rows[1].Row != 6 || rows[1].Code != "th-4" || rows[1].GradeMin != 6 {
		t.Fatalf("rows = %+v", rows)
	}
	if len(errs) != 2 || errs[0].Row != 4 || errs[0].Field != "grade_min" || errs[1].Row != 5 || errs[1].Field != "grade_max" ||
		errs[0].Code != string(problem.ValidationFailed) {
		t.Fatalf("row errors = %+v", errs)
	}

	if _, _, f := command.ParseSchoolCSV([]byte("code,name_vi,school_level,grade_min\n")); f.Code != command.SchoolImportMissingColumn || f.Field != "grade_max" || f.Row != 1 {
		t.Fatalf("missing column = %+v", f)
	}
	if _, _, f := command.ParseSchoolCSV(nil); f.Code != command.SchoolImportUnreadable {
		t.Fatalf("empty file = %+v", f)
	}
	var big strings.Builder
	big.WriteString("code,name_vi,school_level,grade_min,grade_max\n")
	for i := 0; i <= command.SchoolImportMaxRows; i++ {
		big.WriteString("c,n,primary,1,5\n")
	}
	if _, _, f := command.ParseSchoolCSV([]byte(big.String())); f.Code != command.SchoolImportTooManyRows {
		t.Fatalf("too many rows = %+v", f)
	}
}

type memSchoolImports struct {
	rows map[uuid.UUID]*write.SchoolImportJob
	scs  []tenancy.Scope
}

func (m *memSchoolImports) CreateSchoolImport(ctx context.Context, j *write.SchoolImportJob) error {
	sc, _ := tenancy.ScopeFrom(ctx)
	m.scs = append(m.scs, sc)
	c := *j
	c.CreatedAt, c.UpdatedAt, c.Version = time.Now().UTC(), time.Now().UTC(), 1
	j.CreatedAt, j.Version = c.CreatedAt, 1
	m.rows[j.ID] = &c
	return nil
}

func (m *memSchoolImports) GetSchoolImport(ctx context.Context, id uuid.UUID) (*write.SchoolImportJob, error) {
	sc, _ := tenancy.ScopeFrom(ctx)
	m.scs = append(m.scs, sc)
	r, ok := m.rows[id]
	if !ok {
		return nil, problem.New(problem.NotFound, "")
	}
	c := *r
	return &c, nil
}

func (m *memSchoolImports) SaveSchoolImport(_ context.Context, j *write.SchoolImportJob) error {
	r, ok := m.rows[j.ID]
	if !ok || r.Version != j.Version {
		return problem.New(problem.VersionMismatch, "")
	}
	j.Version++
	c := *j
	c.UpdatedAt = time.Now().UTC()
	m.rows[j.ID] = &c
	return nil
}

func (m *memSchoolImports) StaleSchoolImports(_ context.Context, cutoff time.Time, _ int) ([]write.SchoolImportJob, error) {
	var out []write.SchoolImportJob
	for _, r := range m.rows {
		if (r.Status == command.SchoolImportQueued || r.Status == command.SchoolImportRunning) && r.UpdatedAt.Before(cutoff) {
			out = append(out, *r)
		}
	}
	return out, nil
}

type memObjects struct {
	data map[string][]byte
	err  error
}

func (m *memObjects) Put(_ context.Context, key string, b []byte) error {
	if m.err != nil {
		return m.err
	}
	m.data[key] = append([]byte(nil), b...)
	return nil
}
func (m *memObjects) PresignPut(context.Context, string, int64, time.Duration) (string, error) {
	return "", nil
}
func (m *memObjects) Head(_ context.Context, key string) (int64, error) {
	b, ok := m.data[key]
	if !ok {
		return 0, port.ErrObjectNotFound
	}
	return int64(len(b)), nil
}
func (m *memObjects) Open(_ context.Context, key string) (io.ReadCloser, error) {
	if m.err != nil {
		return nil, m.err
	}
	b, ok := m.data[key]
	if !ok {
		return nil, port.ErrObjectNotFound
	}
	return io.NopCloser(bytes.NewReader(b)), nil
}

type schoolQueue struct{ jobs []port.SchoolImportJob }

func (q *schoolQueue) EnqueueSchoolImport(_ context.Context, j port.SchoolImportJob) error {
	q.jobs = append(q.jobs, j)
	return nil
}

type sigScanner struct{}

func (sigScanner) Scan(_ context.Context, r io.Reader) (bool, string, error) {
	b, _ := io.ReadAll(r)
	if bytes.Contains(b, []byte("EICAR")) {
		return false, "Eicar-Test-Signature", nil
	}
	return true, "", nil
}

// inTenant is the System Admin resolved into a tenant by X-Tenant-Id.
func inTenant(p authz.Principal, tenant uuid.UUID) authz.Principal {
	d := p.PrincipalData
	d.TenantID = &tenant
	return authz.NewPrincipal(d)
}

// F011 T039: importSchools stores the file and a queued job in the platform scope, then queues it; authz first.
func TestCreateSchoolImport(t *testing.T) {
	ctx := context.Background()
	target := uuid.New()
	repo, objects, queue, au := &memSchoolImports{rows: map[uuid.UUID]*write.SchoolImportJob{}}, &memObjects{data: map[string][]byte{}}, &schoolQueue{}, &fakeAudit{}
	h := command.CreateSchoolImport{UoW: &fakeUoW{}, Imports: repo, Storage: objects, Jobs: queue, Audit: au}
	sa := authztest.Platform("system_admin")
	in := authztest.Ctx(ctx, inTenant(sa, target))
	file := []byte("code,name_vi,school_level,grade_min,grade_max\nth-1,TH,primary,1,5\n")

	out, err := h.Handle(in, command.CreateSchoolImportInput{File: file})
	if err != nil {
		t.Fatal(err)
	}
	if out.Status != command.SchoolImportQueued || !out.DryRun || out.TargetTenantID != target || out.Errors == nil {
		t.Fatalf("view = %+v", out)
	}
	row := repo.rows[out.ImportID]
	if row == nil || len(row.SHA256) != 64 || row.Size != int64(len(file)) || !bytes.Equal(objects.data[row.StorageKey], file) ||
		!strings.HasPrefix(row.StorageKey, "school-imports/"+target.String()+"/") {
		t.Fatalf("stored = %+v", row)
	}
	if _, ok := repo.scs[0].(tenancy.PlatformScope); !ok {
		t.Fatalf("job row written in scope %#v, want the platform scope", repo.scs[0])
	}
	if len(queue.jobs) != 1 || queue.jobs[0].ImportID != out.ImportID {
		t.Fatalf("queued = %+v", queue.jobs)
	}
	if len(au.events) != 1 || au.events[0].Action != "school_import.requested" {
		t.Fatalf("audit = %+v", au.events)
	}

	apply := false
	if out, err := h.Handle(in, command.CreateSchoolImportInput{File: file, DryRun: &apply}); err != nil || out.DryRun {
		t.Fatalf("apply = %+v %v", out, err)
	}
	expect := func(name string, err error, code problem.Code) {
		t.Helper()
		var pe *problem.Error
		if !errors.As(err, &pe) || pe.Code != code {
			t.Fatalf("%s: %v, want %s", name, err, code)
		}
	}
	_, err = h.Handle(in, command.CreateSchoolImportInput{})
	expect("no file", err, problem.ValidationFailed)
	_, err = h.Handle(in, command.CreateSchoolImportInput{File: make([]byte, command.SchoolImportMaxBytes+1)})
	expect("too large", err, problem.MediaTooLarge)
	_, err = h.Handle(authztest.Ctx(ctx, sa), command.CreateSchoolImportInput{File: file})
	expect("no X-Tenant-Id", err, problem.TenantHeaderRequired)
	authztest.ExpectDenied(t, func() error {
		_, err := h.Handle(authztest.Ctx(ctx, authztest.Staff(target, "tenant_admin")), command.CreateSchoolImportInput{File: file})
		return err
	}())
	objects.err = errors.New("storage down")
	_, err = h.Handle(in, command.CreateSchoolImportInput{File: file})
	expect("storage down", err, problem.Unavailable)
	if len(repo.rows) != 2 || len(queue.jobs) != 2 {
		t.Fatalf("a refused request stored or queued a job: %d rows, %d jobs", len(repo.rows), len(queue.jobs))
	}
}

// F011 T039: a job claims its row once; malware and unreadable files fail the job with one error on row 1; a
// transient storage error puts the job back in the queue; the watcher re-queues a lost job and fails a stuck one.
func TestProcessAndWatchSchoolImports(t *testing.T) {
	ctx := context.Background()
	repo, objects, au := &memSchoolImports{rows: map[uuid.UUID]*write.SchoolImportJob{}}, &memObjects{data: map[string][]byte{}}, &fakeAudit{}
	add := func(body, status string, age time.Duration) *write.SchoolImportJob {
		id := uuid.New()
		key := "school-imports/x/" + id.String() + ".csv"
		objects.data[key] = []byte(body)
		j := &write.SchoolImportJob{ID: id, Target: uuid.New(), StorageKey: key, DryRun: true, Status: status, Version: 1, Attempt: 1,
			CreatedAt: time.Now().UTC().Add(-age), UpdatedAt: time.Now().UTC().Add(-age)}
		repo.rows[id] = j
		return j
	}
	p := command.ProcessSchoolImport{UoW: &fakeUoW{}, Imports: repo, Storage: objects, Scanner: sigScanner{}, Audit: au}

	infected := add("EICAR", command.SchoolImportQueued, 0)
	if err := p.Handle(ctx, infected.ID, 1); err != nil {
		t.Fatal(err)
	}
	if r := repo.rows[infected.ID]; r.Status != command.SchoolImportFailed || len(r.Errors) != 1 || r.Errors[0].Code != command.SchoolImportMalware ||
		r.Errors[0].Row != 1 || r.FinishedAt == nil || r.FailureCode == nil {
		t.Fatalf("infected = %+v", r)
	}
	missing := add("code,name_vi\n", command.SchoolImportQueued, 0)
	if err := p.Handle(ctx, missing.ID, 1); err != nil {
		t.Fatal(err)
	}
	if r := repo.rows[missing.ID]; r.Status != command.SchoolImportFailed || r.Errors[0].Code != command.SchoolImportMissingColumn {
		t.Fatalf("missing column = %+v", r)
	}
	if len(au.events) != 2 || au.events[0].Action != "school_import.processed" {
		t.Fatalf("audit = %+v", au.events)
	}
	// A finished job is left alone (duplicate delivery), an unknown one too.
	if err := p.Handle(ctx, infected.ID, 1); err != nil || len(au.events) != 2 {
		t.Fatalf("redelivery = %v, %d audits", err, len(au.events))
	}
	if err := p.Handle(ctx, uuid.New(), 1); err != nil {
		t.Fatalf("unknown job = %v", err)
	}

	transient := add("code,name_vi,school_level,grade_min,grade_max\n", command.SchoolImportQueued, 0)
	objects.err = errors.New("storage down")
	if err := p.Handle(ctx, transient.ID, 1); err != nil {
		t.Fatalf("a transient error is recorded on the row, the message acknowledged: %v", err)
	}
	objects.err = nil
	if r := repo.rows[transient.ID]; r.Status != command.SchoolImportQueued || r.Attempt != 2 || r.FinishedAt != nil {
		t.Fatalf("after a transient error = %+v, want queued again for attempt 2", r)
	}

	queue := &schoolQueue{}
	w := command.WatchSchoolImports{UoW: &fakeUoW{}, Imports: repo, Jobs: queue, Audit: au}
	lost := add("x", command.SchoolImportQueued, 5*time.Minute)
	old := add("x", command.SchoolImportQueued, 2*time.Hour)
	stuck := add("x", command.SchoolImportRunning, time.Hour)
	n, err := w.RunOnce(ctx)
	if err != nil || n != 1 || len(queue.jobs) != 1 || queue.jobs[0].ImportID != lost.ID {
		t.Fatalf("watch = %d %v %+v", n, err, queue.jobs)
	}
	for _, id := range []uuid.UUID{old.ID, stuck.ID} {
		if r := repo.rows[id]; r.Status != command.SchoolImportFailed || r.Errors[0].Code != command.SchoolImportTimeout {
			t.Fatalf("stuck job = %+v", r)
		}
	}
}

// downScanner is a TEST DOUBLE (R17) of clamd when it cannot be reached (live run 2026-12-07: "clamav: dial tcp:
// lookup clamav: no such host"); it counts the files handed to it.
type downScanner struct{ calls int }

func (s *downScanner) Scan(context.Context, io.Reader) (bool, string, error) {
	s.calls++
	return false, "", errors.New("clamav: dial tcp: lookup clamav: no such host")
}

// Fix of the live run 2026-12-07 (quickstart §6): clamd unavailable → each failed attempt queues the next one under a
// new attempt number (new Nats-Msg-Id), published by the watcher only after its backoff; a message of an older
// attempt (duplicate) is ignored; the failure of attempt ImportMaxAttempts ends the job failed scanner_unavailable
// (never read unscanned, no timeout wait).
func TestSchoolImportRetriesWhenTheScannerIsDown(t *testing.T) {
	ctx := context.Background()
	repo, objects, au := &memSchoolImports{rows: map[uuid.UUID]*write.SchoolImportJob{}}, &memObjects{data: map[string][]byte{}}, &fakeAudit{}
	id := uuid.New()
	key := "school-imports/x/" + id.String() + ".csv"
	objects.data[key] = []byte("code,name_vi,school_level,grade_min,grade_max\nth-1,TH,primary,1,5\n")
	repo.rows[id] = &write.SchoolImportJob{ID: id, Target: uuid.New(), StorageKey: key, DryRun: true, Status: command.SchoolImportQueued,
		Attempt: 1, Version: 1, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	scanner := &downScanner{}
	p := command.ProcessSchoolImport{UoW: &fakeUoW{}, Imports: repo, Storage: objects, Scanner: scanner, Audit: au}
	queue := &schoolQueue{}
	offset := time.Duration(0)
	w := command.WatchSchoolImports{UoW: &fakeUoW{}, Imports: repo, Jobs: queue, Audit: au, Clock: func() time.Time { return time.Now().Add(offset) }}

	for attempt := 1; attempt <= command.ImportMaxAttempts; attempt++ {
		if err := p.Handle(ctx, id, attempt); err != nil {
			t.Fatalf("attempt %d: %v", attempt, err)
		}
		if scanner.calls != attempt {
			t.Fatalf("attempt %d: scanner called %d times", attempt, scanner.calls)
		}
		r := repo.rows[id]
		if attempt == command.ImportMaxAttempts {
			break
		}
		if r.Status != command.SchoolImportQueued || r.Attempt != attempt+1 {
			t.Fatalf("after attempt %d = %+v, want queued attempt %d", attempt, r, attempt+1)
		}
		// A duplicate of the attempt that just failed (or of any older one) does nothing.
		if err := p.Handle(ctx, id, attempt); err != nil || scanner.calls != attempt || repo.rows[id].Version != r.Version {
			t.Fatalf("duplicate of attempt %d = %v, %d scans", attempt, err, scanner.calls)
		}
		// The watcher waits for the backoff, then publishes the next attempt once per run.
		queue.jobs, offset = nil, 0
		if n, err := w.RunOnce(ctx); err != nil || n != 0 {
			t.Fatalf("before the backoff of attempt %d: %d %v", attempt, n, err)
		}
		offset = command.ImportRetryDelay(attempt) + time.Second
		if n, err := w.RunOnce(ctx); err != nil || n != 1 || queue.jobs[0].ImportID != id || queue.jobs[0].Attempt != attempt+1 {
			t.Fatalf("after the backoff of attempt %d: %d %v %+v", attempt, n, err, queue.jobs)
		}
	}
	r := repo.rows[id]
	if r.Status != command.SchoolImportFailed || r.FailureCode == nil || *r.FailureCode != command.ImportScannerUnavailable ||
		len(r.Errors) != 1 || r.Errors[0].Row != 1 || r.Errors[0].Code != command.ImportScannerUnavailable || r.FinishedAt == nil ||
		r.TotalRows != 0 || r.CreatedRows != 0 {
		t.Fatalf("after the last attempt = %+v", r)
	}
	if len(au.events) != 1 || au.events[0].Metadata["failure"] != command.ImportScannerUnavailable {
		t.Fatalf("audit = %+v", au.events)
	}
	// A late message of any attempt leaves the failed job alone.
	if err := p.Handle(ctx, id, command.ImportMaxAttempts); err != nil || scanner.calls != command.ImportMaxAttempts {
		t.Fatalf("late message = %v, %d scans", err, scanner.calls)
	}
}

func TestImportRetryDelay(t *testing.T) {
	want := []time.Duration{0, 30 * time.Second, time.Minute, 2 * time.Minute, 4 * time.Minute, 5 * time.Minute, 5 * time.Minute}
	for n, d := range want {
		if got := command.ImportRetryDelay(n); got != d {
			t.Errorf("ImportRetryDelay(%d) = %s, want %s", n, got, d)
		}
	}
}

// downSchoolQueue is a TEST DOUBLE (R17) of IDENTITY_SIS_JOBS when NATS refuses every publish.
type downSchoolQueue struct{ calls int }

func (q *downSchoolQueue) EnqueueSchoolImport(context.Context, port.SchoolImportJob) error {
	q.calls++
	return errors.New("nats: no responders available for request")
}

// The requeue fails closed: a publish that fails leaves the job queued (visible) and does not stop the batch; the
// error names every job; a job whose publishes keep failing ends failed "timeout" after SchoolImportQueuedTTL.
func TestWatchSchoolImportsFailsClosedWhenThePublishFails(t *testing.T) {
	ctx := context.Background()
	repo, au := &memSchoolImports{rows: map[uuid.UUID]*write.SchoolImportJob{}}, &fakeAudit{}
	created := time.Now().UTC()
	ids := []uuid.UUID{uuid.New(), uuid.New()}
	for n, id := range ids {
		repo.rows[id] = &write.SchoolImportJob{ID: id, Target: uuid.New(), Status: command.SchoolImportQueued, Attempt: n + 1,
			Version: 1, CreatedAt: created, UpdatedAt: created}
	}
	queue := &downSchoolQueue{}
	offset := command.SchoolImportRequeueAfter + time.Second
	w := command.WatchSchoolImports{UoW: &fakeUoW{}, Imports: repo, Jobs: queue, Audit: au, Clock: func() time.Time { return created.Add(offset) }}
	n, err := w.RunOnce(ctx)
	if err == nil || n != 0 || queue.calls != 2 {
		t.Fatalf("publish failures = %d %v, %d publishes (want both tried)", n, err, queue.calls)
	}
	for _, id := range ids {
		if !strings.Contains(err.Error(), id.String()) {
			t.Fatalf("error %q does not name %s", err, id)
		}
		if r := repo.rows[id]; r.Status != command.SchoolImportQueued || r.FinishedAt != nil {
			t.Fatalf("after a failed publish = %+v, want still queued", r)
		}
	}
	offset = command.SchoolImportQueuedTTL + time.Second
	if _, err := w.RunOnce(ctx); err != nil {
		t.Fatal(err)
	}
	for _, id := range ids {
		if r := repo.rows[id]; r.Status != command.SchoolImportFailed || r.FailureCode == nil || *r.FailureCode != command.SchoolImportTimeout ||
			len(r.Errors) != 1 || r.Errors[0].Code != command.SchoolImportTimeout {
			t.Fatalf("after the queued TTL = %+v", r)
		}
	}
	if len(au.events) != 2 {
		t.Fatalf("audits = %d", len(au.events))
	}
}
