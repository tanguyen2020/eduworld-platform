package write

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/ent"
	entschoolimport "github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/ent/schoolimport"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
)

// SchoolImportRepo implements write.SchoolImportRepository on platform.school_imports (G table, platform scope:
// identity_platform; the ent interceptor adds deleted_at IS NULL to every read, R27).
type SchoolImportRepo struct{}

var _ write.SchoolImportRepository = SchoolImportRepo{}

func schoolImportJob(r *ent.SchoolImport) *write.SchoolImportJob {
	out := &write.SchoolImportJob{ID: r.ID, Target: r.TargetTenantID, RequestedBy: r.RequestedBy, StorageKey: r.StorageKey,
		SHA256: r.FileSha256, Size: r.SizeBytes, DryRun: r.DryRun, Status: r.Status, TotalRows: r.TotalRows, CreatedRows: r.CreatedRows,
		UpdatedRows: r.UpdatedRows, ErrorRows: r.ErrorRows, FailureCode: r.FailureCode, Attempt: r.Attempt, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt, FinishedAt: r.FinishedAt,
		Version: r.Version, Errors: make([]write.SchoolImportRowError, 0, len(r.RowErrors))}
	for _, e := range r.RowErrors {
		re := write.SchoolImportRowError{}
		if v, ok := e["row"].(float64); ok {
			re.Row = int(v)
		} else if v, ok := e["row"].(int); ok {
			re.Row = v
		}
		re.Field, _ = e["field"].(string)
		re.Code, _ = e["code"].(string)
		re.Message, _ = e["message"].(string)
		out.Errors = append(out.Errors, re)
	}
	return out
}

func rowErrorsJSON(errs []write.SchoolImportRowError) []map[string]any {
	out := make([]map[string]any, 0, len(errs))
	for _, e := range errs {
		m := map[string]any{"row": e.Row, "code": e.Code}
		if e.Field != "" {
			m["field"] = e.Field
		}
		if e.Message != "" {
			m["message"] = e.Message
		}
		out = append(out, m)
	}
	return out
}

// CreateSchoolImport inserts a queued job.
func (SchoolImportRepo) CreateSchoolImport(ctx context.Context, j *write.SchoolImportJob) error {
	row, err := client(ctx).SchoolImport.Create().SetID(j.ID).SetTargetTenantID(j.Target).SetRequestedBy(j.RequestedBy).
		SetStorageKey(j.StorageKey).SetFileSha256(j.SHA256).SetSizeBytes(j.Size).SetDryRun(j.DryRun).SetStatus(j.Status).
		SetRowErrors(rowErrorsJSON(j.Errors)).SetAttempt(max(j.Attempt, 1)).Save(ctx)
	if err != nil {
		return err
	}
	j.CreatedAt, j.UpdatedAt, j.Attempt, j.Version = row.CreatedAt, row.UpdatedAt, row.Attempt, row.Version
	return nil
}

// GetSchoolImport loads a job.
func (SchoolImportRepo) GetSchoolImport(ctx context.Context, id uuid.UUID) (*write.SchoolImportJob, error) {
	r, err := client(ctx).SchoolImport.Get(ctx, id)
	if ent.IsNotFound(err) {
		return nil, problem.New(problem.NotFound, "")
	}
	if err != nil {
		return nil, err
	}
	return schoolImportJob(r), nil
}

// SaveSchoolImport stores the mutable fields (optimistic on version).
func (SchoolImportRepo) SaveSchoolImport(ctx context.Context, j *write.SchoolImportJob) error {
	n, err := client(ctx).SchoolImport.Update().Where(entschoolimport.ID(j.ID), entschoolimport.Version(j.Version)).
		SetStatus(j.Status).SetTotalRows(j.TotalRows).SetCreatedRows(j.CreatedRows).SetUpdatedRows(j.UpdatedRows).
		SetErrorRows(j.ErrorRows).SetRowErrors(rowErrorsJSON(j.Errors)).SetNillableFailureCode(j.FailureCode).
		SetNillableFinishedAt(j.FinishedAt).SetAttempt(max(j.Attempt, 1)).AddVersion(1).Save(ctx)
	if err != nil {
		return err
	}
	if n == 0 {
		return problem.New(problem.VersionMismatch, "the school import changed concurrently")
	}
	j.Version++
	return nil
}

// StaleSchoolImports lists queued or running jobs not updated since cutoff.
func (SchoolImportRepo) StaleSchoolImports(ctx context.Context, cutoff time.Time, limit int) ([]write.SchoolImportJob, error) {
	rows, err := client(ctx).SchoolImport.Query().
		Where(entschoolimport.StatusIn("queued", "running"), entschoolimport.UpdatedAtLT(cutoff)).
		Order(ent.Asc(entschoolimport.FieldUpdatedAt)).Limit(limit).All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]write.SchoolImportJob, 0, len(rows))
	for _, r := range rows {
		out = append(out, *schoolImportJob(r))
	}
	return out, nil
}
