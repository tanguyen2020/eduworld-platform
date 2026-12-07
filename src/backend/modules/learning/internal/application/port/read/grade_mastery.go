package read

import (
	"context"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/mastery"
)

// GradeMasteryReadModel reads the Spark Tree aggregate of getMySchoolGradeMastery (F068 T040) in the scope of ctx (tenant
// of the session, RLS T): the student's own projected school and grade, then the level distribution of that school ×
// grade from the read model rm_grade_objective_stats (refreshed by the job read-model-refresh, LEARNING_ANALYTICS §5).
type GradeMasteryReadModel interface {
	// Student returns the projected student of the session tenant (nil when unknown there).
	Student(ctx context.Context, studentID uuid.UUID) (*StudentRef, error)
	// CellLevels sums the levelled pairs of the objectives of the school × grade; Contributors is the largest number of
	// students with evidence on one objective (a lower bound of the distinct students, so the small-cell check is safe).
	CellLevels(ctx context.Context, schoolID uuid.UUID, grade int) (mastery.CellLevels, error)
}
