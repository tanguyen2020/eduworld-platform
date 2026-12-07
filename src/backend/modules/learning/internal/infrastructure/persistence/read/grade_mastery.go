package read

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/mastery"
)

// GradeMasteryModel implements read.GradeMasteryReadModel with explicit SQL in the read transaction of ctx (TenantScope:
// RLS T plus the explicit tenant filter).
type GradeMasteryModel struct{}

var _ read.GradeMasteryReadModel = GradeMasteryModel{}

// Student implements read.GradeMasteryReadModel (ref.students of the session tenant, deleted_at IS NULL).
func (GradeMasteryModel) Student(ctx context.Context, studentID uuid.UUID) (*read.StudentRef, error) {
	return ProgressModel{}.Student(ctx, studentID)
}

// CellLevels implements read.GradeMasteryReadModel. level_dist is {not_started, beginning, developing, proficient,
// mastered} (1-based in SQL); not_started is left out.
func (GradeMasteryModel) CellLevels(ctx context.Context, schoolID uuid.UUID, grade int) (mastery.CellLevels, error) {
	var c mastery.CellLevels
	q, err := sqlTx(ctx)
	if err != nil {
		return c, err
	}
	// tenancyguard:ok derived read model (no deleted_at, rows of deleted objectives are zeroed by the refresh); tenant of the session (RLS + infra.current_tenant_id())
	err = q.QueryRowContext(ctx, `SELECT COALESCE(sum(s.level_dist[2]), 0), COALESCE(sum(s.level_dist[3]), 0),
			COALESCE(sum(s.level_dist[4]), 0), COALESCE(sum(s.level_dist[5]), 0), COALESCE(max(s.students_with_evidence), 0)
		FROM learning.rm_grade_objective_stats s
		WHERE s.tenant_id = infra.current_tenant_id() AND s.school_id = $1 AND s.grade_level = $2 AND s.students_with_evidence > 0`,
		schoolID, grade).Scan(&c.Counts[0], &c.Counts[1], &c.Counts[2], &c.Counts[3], &c.Contributors)
	if err != nil {
		return c, fmt.Errorf("school grade mastery: %w", err)
	}
	return c, nil
}
