package read

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port/read"
)

var (
	_ read.SchoolDirectory = QualityModel{}
	_ read.SchoolDirectory = CurriculumSettingsModel{}
)

// schoolOfTenant reports whether schoolID is a school of the session tenant in the projection ref.schools (primary key
// lookup in the read transaction of ctx).
func schoolOfTenant(ctx context.Context, schoolID uuid.UUID) (bool, error) {
	tx, err := sqlTx(ctx)
	if err != nil {
		return false, err
	}
	var ok bool
	// tenancyguard:ok projection ref.schools (no deleted_at) of the session tenant (RLS + infra.current_tenant_id())
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM ref.schools WHERE school_id = $1 AND tenant_id = infra.current_tenant_id())`,
		schoolID).Scan(&ok); err != nil {
		return false, fmt.Errorf("school of tenant: %w", err)
	}
	return ok, nil
}

// SchoolOfTenant implements read.SchoolDirectory.
func (QualityModel) SchoolOfTenant(ctx context.Context, schoolID uuid.UUID) (bool, error) {
	return schoolOfTenant(ctx, schoolID)
}

// SchoolOfTenant implements read.SchoolDirectory.
func (CurriculumSettingsModel) SchoolOfTenant(ctx context.Context, schoolID uuid.UUID) (bool, error) {
	return schoolOfTenant(ctx, schoolID)
}
