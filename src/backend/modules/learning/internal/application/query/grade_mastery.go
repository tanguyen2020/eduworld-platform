package query

import (
	"context"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/dto"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/mastery"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/observability"
)

// SchoolGradeMastery reads the one aggregate mastery level of the school × grade of the playing student (F068 T040, the
// Spark Tree of the Main Hub, WORLD_DESIGN §4.1): the school and the grade come from the student's own projection in the
// session tenant — never from the request — and the answer carries no name, rank, count nor per-student figure.
type SchoolGradeMastery struct {
	Session read.Session
	Model   read.GradeMasteryReadModel
	// MinCellSize is analytics_min_cell_size (CONFIG_DEFAULTS; raised to mastery.MinCellFloor).
	MinCellSize int
}

// Mine is getMySchoolGradeMastery: insufficient_data when the student has no school × grade in the session tenant or the
// cell is under MinCellSize contributors.
func (q SchoolGradeMastery) Mine(ctx context.Context) (out dto.SchoolGradeMasteryView, err error) {
	ctx, done := observability.UseCase(ctx, "learning.query.GetMySchoolGradeMastery")
	defer func() { done(err) }()
	p, err := student(ctx)
	if err != nil {
		return out, err
	}
	out = dto.SchoolGradeMasteryView{Status: dto.GradeMasteryInsufficient}
	err = q.Session.Read(ctx, func(ctx context.Context) error {
		s, err := q.Model.Student(ctx, p.UserID)
		if err != nil || s == nil || s.GradeLevel < 1 {
			return err
		}
		c, err := q.Model.CellLevels(ctx, s.SchoolID, s.GradeLevel)
		if err != nil {
			return err
		}
		if level, ok := mastery.CellLevel(c, q.MinCellSize); ok {
			l := string(level)
			out = dto.SchoolGradeMasteryView{Status: dto.GradeMasteryAvailable, Level: &l}
		}
		return nil
	})
	return out, err
}
