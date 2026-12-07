package command

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/appscope"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/dto"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/audit"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/idempotency"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/ids"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/observability"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
)

// Limits and timings of the asynchronous school import (importSchools, F011 T039; ADMIN_PORTAL §3.16) [Proposed].
const (
	SchoolImportMaxBytes = CsvImportMax // 10 MB, as the other CSV imports (csv_import_max)
	SchoolImportMaxRows  = 20000        // data rows of one file (importSchools description)
	SchoolImportMaxErrs  = 1000         // SchoolImportJob.errors maxItems
	// SchoolImportRequeueAfter: a queued job not picked up for this long is enqueued again (lost publish).
	SchoolImportRequeueAfter = time.Minute
	// SchoolImportQueuedTTL: a job still queued after this long has failed (failure "timeout").
	SchoolImportQueuedTTL = time.Hour
	// SchoolImportRunTimeout: a job running for this long without finishing has failed (failure "timeout").
	SchoolImportRunTimeout = 30 * time.Minute
	schoolImportJobName    = "school-import"
)

// Status and failure codes of a school import job (SchoolImportJob.status; failures are reported as one error
// on row 1, the header, since the contract has no failure field).
const (
	SchoolImportQueued    = "queued"
	SchoolImportRunning   = "running"
	SchoolImportSucceeded = "succeeded"
	SchoolImportFailed    = "failed"

	SchoolImportMalware       = "malware_detected"
	SchoolImportUnreadable    = "unreadable_csv"
	SchoolImportMissingColumn = "missing_column"
	SchoolImportTooManyRows   = "too_many_rows"
	SchoolImportTimeout       = "timeout"
)

// schoolImportColumns are the CSV columns (importSchools); the first five are required, unknown ones are ignored.
var schoolImportColumns = []string{"code", "name_vi", "school_level", "grade_min", "grade_max", "name_en", "province_code", "moet_code", "address"}

const schoolImportRequired = 5

// SchoolImportView maps a job to the API.
func SchoolImportView(j *write.SchoolImportJob) dto.SchoolImportJob {
	out := dto.SchoolImportJob{ImportID: j.ID, Status: j.Status, DryRun: j.DryRun, TargetTenantID: j.Target, TotalRows: j.TotalRows,
		CreatedRows: j.CreatedRows, UpdatedRows: j.UpdatedRows, ErrorRows: j.ErrorRows, Errors: make([]dto.SchoolImportRowError, 0, len(j.Errors)),
		CreatedAt: j.CreatedAt, FinishedAt: j.FinishedAt}
	for _, e := range j.Errors {
		out.Errors = append(out.Errors, dto.SchoolImportRowError(e))
	}
	return out
}

// CreateSchoolImportInput is importSchools: the CSV file of the multipart body and dry_run (default true).
type CreateSchoolImportInput struct {
	File   []byte
	DryRun *bool
}

// CreateSchoolImportHandler accepts a school import (202).
type CreateSchoolImportHandler interface {
	Handle(ctx context.Context, in CreateSchoolImportInput) (dto.SchoolImportJob, error)
}

// CreateSchoolImport implements importSchools: platform.catalog.write, the target tenant is the X-Tenant-Id of the
// request (R8), the file goes to the private bucket, the job row and its audit are written in one transaction with
// the idempotency record (R10), then one school_import job is queued (re-queued by WatchSchoolImports if lost).
type CreateSchoolImport struct {
	UoW     write.UnitOfWork
	Imports write.SchoolImportRepository
	Storage port.ObjectWriter
	Jobs    port.SchoolImportJobQueue
	Audit   write.Auditor
}

// Handle accepts the file.
func (h CreateSchoolImport) Handle(ctx context.Context, in CreateSchoolImportInput) (out dto.SchoolImportJob, err error) {
	ctx, done := observability.UseCase(ctx, "identity.command.CreateSchoolImport")
	defer func() { done(err) }()
	p, err := principal(ctx)
	if err != nil {
		return out, err
	}
	if err := authz.Require(ctx, p, authz.PermPlatformCatalogWrite, authz.Resource{}); err != nil {
		return out, err
	}
	if p.TenantID == nil {
		return out, problem.New(problem.TenantHeaderRequired, "")
	}
	target := *p.TenantID
	if _, err := appscope.TargetTenant(p, target); err != nil {
		return out, err
	}
	if len(in.File) == 0 {
		return out, problem.Invalid("file", problem.SubRequired, "a CSV file")
	}
	if len(in.File) > SchoolImportMaxBytes {
		return out, problem.New(problem.MediaTooLarge, "the file is larger than 10 MB")
	}
	pctx, err := asPlatform(ctx, p)
	if err != nil {
		return out, err
	}
	dry := true
	if in.DryRun != nil {
		dry = *in.DryRun
	}
	sum := sha256.Sum256(in.File)
	job := &write.SchoolImportJob{ID: ids.New(), Target: target, RequestedBy: p.UserID, SHA256: hex.EncodeToString(sum[:]),
		Size: int64(len(in.File)), DryRun: dry, Status: SchoolImportQueued, Attempt: 1, Errors: []write.SchoolImportRowError{}}
	job.StorageKey = "school-imports/" + target.String() + "/" + job.ID.String() + ".csv"
	// The object is written first: a failed transaction leaves an unreferenced object in the private bucket
	// (never read), a committed job always finds its file.
	if err := h.Storage.Put(pctx, job.StorageKey, in.File); err != nil {
		return out, problem.New(problem.Unavailable, "").Retry().Wrap(err)
	}
	err = h.UoW.Do(pctx, func(ctx context.Context) error {
		if err := h.Imports.CreateSchoolImport(ctx, job); err != nil {
			return err
		}
		if err := auditIn(ctx, h.Audit, target, audit.Event{Action: "school_import.requested", TargetType: "school_import",
			TargetID: job.ID.String(), Result: audit.ResultSuccess,
			Metadata: map[string]any{"size_bytes": job.Size, "sha256": job.SHA256, "dry_run": dry}}); err != nil {
			return err
		}
		out = SchoolImportView(job)
		return idempotency.SetResult(ctx, out)
	})
	if err != nil {
		return dto.SchoolImportJob{}, err
	}
	if err := h.Jobs.EnqueueSchoolImport(ctx, port.SchoolImportJob{ImportID: job.ID, Attempt: job.Attempt}); err != nil {
		// The job is stored: WatchSchoolImports queues it again after SchoolImportRequeueAfter.
		slog.WarnContext(ctx, "school import enqueue failed, left to the watcher", "import_id", job.ID.String(), "error", err)
	}
	return out, nil
}

// ProcessSchoolImport runs a queued school import in the jobs worker (subject ew.job.identity.sis.school_import):
// clamd scan, CSV read, then ImportSchools in the target tenant (dry run or apply), counters and row errors stored.
// The job claims the row (queued → running, optimistic on version) so a duplicate delivery does nothing, and only a
// message of the attempt stored on the row is processed. A transient failure (object storage, clamd, database) queues
// the next attempt (re-published by WatchSchoolImports after ImportRetryDelay with a new Nats-Msg-Id); the failure of
// attempt ImportMaxAttempts ends the job failed (scanner_unavailable / temporarily_unavailable). An unscanned file is
// never read (fail closed).
type ProcessSchoolImport struct {
	UoW     write.UnitOfWork
	Imports write.SchoolImportRepository
	Storage port.ObjectStorage
	Scanner port.MalwareScanner
	Import  ImportSchools
	Audit   write.Auditor
	Clock   func() time.Time
}

func (h ProcessSchoolImport) now() time.Time {
	if h.Clock != nil {
		return h.Clock().UTC()
	}
	return time.Now().UTC()
}

// Handle processes attempt `attempt` of the job once (a job that is not queued, or on another attempt, is left alone;
// attempt 0 is a message queued before attempts existed, i.e. attempt 1). A transient failure is recorded on the row
// and the message acknowledged: the retry is a new message.
func (h ProcessSchoolImport) Handle(ctx context.Context, importID uuid.UUID, attempt int) (err error) {
	ctx, done := observability.UseCase(ctx, "identity.command.ProcessSchoolImport")
	defer func() { done(err) }()
	sc, err := authz.SystemPlatformScope(schoolImportJobName)
	if err != nil {
		return err
	}
	pctx := tenancy.WithScope(ctx, sc)
	var job *write.SchoolImportJob
	claimed := false
	if err := h.UoW.Do(pctx, func(ctx context.Context) error {
		j, err := h.Imports.GetSchoolImport(ctx, importID)
		if err != nil {
			return err
		}
		if j.Status != SchoolImportQueued || jobAttempt(j.Attempt) != jobAttempt(attempt) {
			return nil // finished, running in another delivery, or a message of another attempt
		}
		j.Status = SchoolImportRunning
		if err := h.Imports.SaveSchoolImport(ctx, j); err != nil {
			return err
		}
		job, claimed = j, true
		return nil
	}); err != nil {
		var pe *problem.Error
		if errors.As(err, &pe) && (pe.Code == problem.NotFound || pe.Code == problem.VersionMismatch) {
			return nil // unknown job, or claimed by another delivery
		}
		return err
	}
	if !claimed {
		return nil
	}
	rows, rowErrs, failure, err := h.read(ctx, job)
	if err != nil {
		return h.retry(pctx, job, err) // transient (storage or scanner): next attempt, or failed after the last one
	}
	if failure.Code != "" {
		return h.finish(pctx, job, SchoolImportFailed, nil, []write.SchoolImportRowError{failure}, failure.Code)
	}
	esc, err := authz.EventScope(job.Target)
	if err != nil {
		return err
	}
	res, err := h.Import.run(tenancy.WithScope(ctx, esc), job.Target, rows, job.DryRun)
	if err != nil {
		return h.retry(pctx, job, err)
	}
	job.TotalRows = len(rows) + countRows(rowErrs) // rows read + rows rejected while reading
	for _, m := range res.Errors {
		rowErrs = append(rowErrs, write.SchoolImportRowError{Row: m.Row, Code: m.Code, Message: m.Message})
	}
	job.CreatedRows = res.CreatedRows
	return h.finish(pctx, job, SchoolImportSucceeded, rowErrs, nil, "")
}

func countRows(errs []write.SchoolImportRowError) int {
	seen := map[int]bool{}
	for _, e := range errs {
		seen[e.Row] = true
	}
	return len(seen)
}

// read scans and parses the file: err = retry later; failure = the job fails with this error on row 1.
func (h ProcessSchoolImport) read(ctx context.Context, job *write.SchoolImportJob) ([]SchoolImportRow, []write.SchoolImportRowError, write.SchoolImportRowError, error) {
	var none write.SchoolImportRowError
	data, err := h.load(ctx, job.StorageKey)
	if err != nil {
		return nil, nil, none, err
	}
	clean, sig, err := h.Scanner.Scan(ctx, bytes.NewReader(data))
	if err != nil {
		return nil, nil, none, scanError{err} // fail closed: no verdict, the file is not read
	}
	if !clean {
		return nil, nil, write.SchoolImportRowError{Row: 1, Code: SchoolImportMalware, Message: sig}, nil
	}
	rows, rowErrs, failure := ParseSchoolCSV(data)
	return rows, rowErrs, failure, nil
}

func (h ProcessSchoolImport) load(ctx context.Context, key string) ([]byte, error) {
	rc, err := h.Storage.Open(ctx, key)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rc.Close() }()
	data, err := io.ReadAll(io.LimitReader(rc, SchoolImportMaxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > SchoolImportMaxBytes {
		return nil, fmt.Errorf("school import %s: stored file larger than the limit", key)
	}
	return data, nil
}

// retry records a transient failure of the claimed job: the next attempt is queued (published by WatchSchoolImports
// after ImportRetryDelay), or, after attempt ImportMaxAttempts, the job fails with one error on row 1. It returns nil
// (the message is acknowledged: the retry is a new message) unless the row could not be stored; the job then stays
// running and the watcher fails it after SchoolImportRunTimeout.
func (h ProcessSchoolImport) retry(ctx context.Context, job *write.SchoolImportJob, cause error) error {
	code := importFailureCode(cause)
	failed := jobAttempt(job.Attempt)
	if failed >= ImportMaxAttempts {
		slog.WarnContext(ctx, "school import failed after its last attempt", "import_id", job.ID.String(), "attempt", failed,
			"failure", code, "error", cause)
		return h.finish(ctx, job, SchoolImportFailed, nil, []write.SchoolImportRowError{{Row: 1, Code: code}}, code)
	}
	if err := h.UoW.Do(ctx, func(ctx context.Context) error {
		job.Status, job.Attempt = SchoolImportQueued, failed+1
		return h.Imports.SaveSchoolImport(ctx, job)
	}); err != nil {
		return errors.Join(cause, fmt.Errorf("school import %s: queue attempt %d: %w", job.ID, failed+1, err))
	}
	slog.WarnContext(ctx, "school import attempt failed, retried later", "import_id", job.ID.String(), "attempt", failed,
		"failure", code, "retry_in", ImportRetryDelay(failed).String(), "error", cause)
	return nil
}

// finish stores the outcome (errors sorted by row, at most SchoolImportMaxErrs) and audits it in the target tenant
// (counts and codes only, no row content).
func (h ProcessSchoolImport) finish(ctx context.Context, job *write.SchoolImportJob, status string, rowErrs, failure []write.SchoolImportRowError, code string) error {
	errs := append(append([]write.SchoolImportRowError{}, failure...), rowErrs...)
	sort.SliceStable(errs, func(i, j int) bool { return errs[i].Row < errs[j].Row })
	job.ErrorRows = countRows(rowErrs)
	if len(errs) > SchoolImportMaxErrs {
		errs = errs[:SchoolImportMaxErrs]
	}
	now := h.now()
	job.Status, job.Errors, job.FinishedAt = status, errs, &now
	if code != "" {
		job.FailureCode = &code
	}
	return h.UoW.Do(ctx, func(ctx context.Context) error {
		if err := h.Imports.SaveSchoolImport(ctx, job); err != nil {
			return err
		}
		meta := map[string]any{"status": status, "dry_run": job.DryRun, "total_rows": job.TotalRows, "created_rows": job.CreatedRows,
			"error_rows": job.ErrorRows, "actor": "system:" + schoolImportJobName}
		if code != "" {
			meta["failure"] = code
		}
		return auditIn(ctx, h.Audit, job.Target, audit.Event{Action: "school_import.processed", TargetType: "school_import",
			TargetID: job.ID.String(), Result: audit.ResultSuccess, Metadata: meta})
	})
}

// ParseSchoolCSV reads a school import file (UTF-8, optional BOM, header row): rows with their CSV line, the
// errors of unreadable rows, or a failure of the whole file (unreadable, missing column, too many rows).
func ParseSchoolCSV(data []byte) ([]SchoolImportRow, []write.SchoolImportRowError, write.SchoolImportRowError) {
	var none write.SchoolImportRowError
	r := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))))
	r.FieldsPerRecord = -1
	r.ReuseRecord = false
	header, err := r.Read()
	if err != nil {
		return nil, nil, write.SchoolImportRowError{Row: 1, Code: SchoolImportUnreadable}
	}
	col := map[string]int{}
	for i, h := range header {
		col[strings.ToLower(strings.TrimSpace(h))] = i
	}
	for _, c := range schoolImportColumns[:schoolImportRequired] {
		if _, ok := col[c]; !ok {
			return nil, nil, write.SchoolImportRowError{Row: 1, Field: c, Code: SchoolImportMissingColumn}
		}
	}
	var rows []SchoolImportRow
	var errs []write.SchoolImportRowError
	for line := 2; ; line++ {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if line-1 > SchoolImportMaxRows {
			return nil, nil, write.SchoolImportRowError{Row: 1, Code: SchoolImportTooManyRows, Message: "at most 20000 rows"}
		}
		if err != nil {
			var pe *csv.ParseError
			if !errors.As(err, &pe) {
				return nil, nil, write.SchoolImportRowError{Row: 1, Code: SchoolImportUnreadable}
			}
			errs = append(errs, write.SchoolImportRowError{Row: line, Code: string(problem.ValidationFailed), Message: "unreadable CSV row"})
			continue
		}
		get := func(name string) string {
			if i, ok := col[name]; ok && i < len(rec) {
				return strings.TrimSpace(rec[i])
			}
			return ""
		}
		if empty(rec) {
			continue
		}
		row := SchoolImportRow{Row: line, Code: get("code"), NameVi: get("name_vi"), NameEn: get("name_en"), ProvinceCode: get("province_code"),
			MoetCode: get("moet_code"), SchoolLevel: get("school_level"), Address: get("address")}
		var bad string
		if row.GradeMin, err = strconv.Atoi(get("grade_min")); err != nil {
			bad = "grade_min"
		} else if row.GradeMax, err = strconv.Atoi(get("grade_max")); err != nil {
			bad = "grade_max"
		}
		if bad != "" {
			errs = append(errs, write.SchoolImportRowError{Row: line, Field: bad, Code: string(problem.ValidationFailed), Message: "an integer grade"})
			continue
		}
		rows = append(rows, row)
	}
	return rows, errs, none
}

func empty(rec []string) bool {
	for _, v := range rec {
		if strings.TrimSpace(v) != "" {
			return false
		}
	}
	return true
}

// WatchSchoolImports publishes the next attempt of a school import whose attempt failed transiently (after
// ImportRetryDelay, Nats-Msg-Id school-import:<id>:<attempt>), re-queues one whose message was lost (queued for
// SchoolImportRequeueAfter) and fails the ones stuck past SchoolImportQueuedTTL (queued) or SchoolImportRunTimeout
// (running). Jobs worker, platform scope (job school-import).
type WatchSchoolImports struct {
	UoW     write.UnitOfWork
	Imports write.SchoolImportRepository
	Jobs    port.SchoolImportJobQueue
	Audit   write.Auditor
	Clock   func() time.Time
	Batch   int
}

// schoolImportDispatchAfter is how long a queued job waits before the watcher publishes it: attempt 1 was published
// by CreateSchoolImport (published again after SchoolImportRequeueAfter if lost), attempt n > 1 is published
// ImportRetryDelay(n-1) after attempt n-1 failed.
func schoolImportDispatchAfter(attempt int) time.Duration {
	if a := jobAttempt(attempt); a > 1 {
		return ImportRetryDelay(a - 1)
	}
	return SchoolImportRequeueAfter
}

// RunOnce checks one batch and returns the number of jobs queued again.
func (h WatchSchoolImports) RunOnce(ctx context.Context) (int, error) {
	sc, err := authz.SystemPlatformScope(schoolImportJobName)
	if err != nil {
		return 0, err
	}
	pctx := tenancy.WithScope(ctx, sc)
	now := time.Now().UTC()
	if h.Clock != nil {
		now = h.Clock().UTC()
	}
	batch := h.Batch
	if batch <= 0 {
		batch = 100
	}
	var jobs []write.SchoolImportJob
	if err := h.UoW.Do(pctx, func(ctx context.Context) error {
		var err error
		jobs, err = h.Imports.StaleSchoolImports(ctx, now.Add(-min(SchoolImportRequeueAfter, ImportRetryBase)), batch)
		return err
	}); err != nil {
		return 0, err
	}
	proc := ProcessSchoolImport{UoW: h.UoW, Imports: h.Imports, Audit: h.Audit, Clock: h.Clock}
	queued := 0
	var errs []error
	for i := range jobs {
		j := &jobs[i]
		expired := (j.Status == SchoolImportQueued && now.Sub(j.CreatedAt) > SchoolImportQueuedTTL) ||
			(j.Status == SchoolImportRunning && now.Sub(j.UpdatedAt) > SchoolImportRunTimeout)
		switch {
		case expired:
			if err := proc.finish(pctx, j, SchoolImportFailed, nil, []write.SchoolImportRowError{{Row: 1, Code: SchoolImportTimeout}},
				SchoolImportTimeout); err != nil && !versionMismatch(err) { // a version mismatch: finished meanwhile
				errs = append(errs, err)
			}
		case j.Status == SchoolImportQueued && now.Sub(j.UpdatedAt) >= schoolImportDispatchAfter(j.Attempt):
			// Same attempt, same Nats-Msg-Id: a message still in the stream is not duplicated; the next attempt of a
			// transient failure has a new id and is always accepted.
			attempt := jobAttempt(j.Attempt)
			if err := h.Jobs.EnqueueSchoolImport(ctx, port.SchoolImportJob{ImportID: j.ID, Attempt: attempt}); err != nil {
				// Fail closed: the job stays queued (visible), is published again at the next run and fails "timeout"
				// after SchoolImportQueuedTTL; the other jobs of the batch are still handled.
				slog.WarnContext(ctx, "school import publish failed, retried at the next run", "import_id", j.ID.String(),
					"attempt", attempt, "error", err)
				errs = append(errs, fmt.Errorf("school import %s: publish attempt %d: %w", j.ID, attempt, err))
				continue
			}
			queued++
		}
	}
	return queued, errors.Join(errs...)
}
