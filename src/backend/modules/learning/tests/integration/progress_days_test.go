//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	portwrite "github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/infrastructure/persistence/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/entx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
)

// progressDaysMismatches counts the days that progress_days and progress_daily (metric_version 1, grade 0 = NULL) do not
// share, per tenant × grade × subject × school × student; it also counts the rows whose n_days or bounds are wrong.
func (c *curEnv) progressDaysMismatches(ctx context.Context, t *testing.T) int {
	t.Helper()
	var n int
	if err := c.platform.QueryRowContext(ctx, `
		WITH p AS (SELECT tenant_id, COALESCE(grade_level, 0)::int AS grade_level, subject_id, school_id, student_id, bucket_date AS d
				FROM learning.progress_daily WHERE metric_version = 1),
			y AS (SELECT y.tenant_id, y.grade_level::int, y.subject_id, y.school_id, y.student_id, y.first_day + i AS d
				FROM learning.progress_days y CROSS JOIN LATERAL generate_series(0, length(y.days) - 1) AS i
				WHERE y.metric_version = 1 AND get_bit(y.days, i) = 1)
		SELECT (SELECT count(*) FROM p FULL JOIN y USING (tenant_id, grade_level, subject_id, school_id, student_id, d)
				WHERE p.d IS NULL OR y.d IS NULL)
			+ (SELECT count(*) FROM learning.progress_days
				WHERE n_days <> bit_count(days) OR length(days) <> last_day - first_day + 1)`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// F043 T029 (F043-AC-22): progress_days, the source of active_cells/active_students/active_by_grade, mirrors
// progress_daily in the statement of every upsert — one bit per day in the row of the school and grade recorded on the
// progress row, the bitmap growing at either end; a row first written without grade (student not yet projected) moves
// its day from grade 0 to the grade once it is known; another tenant never reads the rows (RLS).
func TestProgressDays(t *testing.T) {
	ctx := context.Background()
	c := newCurEnv(ctx, t)
	k := c.lmsSetup(ctx, t)
	subject := uuid.MustParse(k.s.qc.subject)
	add := func(student uuid.UUID, day time.Time) {
		t.Helper()
		if err := c.uow.Do(tenancy.WithScope(ctx, scopeOf(t, c.tenantA)), func(ctx context.Context) error {
			return write.MasteryRepo{}.AddDaily(ctx, portwrite.ProgressDelta{TenantID: c.tenantA, StudentID: student, SchoolID: k.school,
				SubjectID: subject, Day: day, ActivitiesCompleted: 1})
		}); err != nil {
			t.Fatal(err)
		}
	}
	type row struct {
		first, last, days string
		n                 int
	}
	get := func(student uuid.UUID, grade int) row {
		t.Helper()
		var r row
		err := c.platform.QueryRowContext(ctx, `SELECT COALESCE(max(first_day::text), ''), COALESCE(max(last_day::text), ''),
				COALESCE(max(days::text), ''), COALESCE(max(n_days), 0)
			FROM learning.progress_days WHERE tenant_id = $1 AND student_id = $2 AND subject_id = $3 AND grade_level = $4`,
			c.tenantA, student, subject, grade).Scan(&r.first, &r.last, &r.days, &r.n)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	date := func(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

	// Days across a year end (within the monthly partitions created by the migrations), the same day twice (one bit), then a day before first_day and one after last_day.
	an := c.users[hsAn].UserID
	add(an, date(2026, 12, 31))
	add(an, date(2027, 1, 1))
	add(an, date(2027, 1, 1))
	if r := get(an, 3); r.first != "2026-12-31" || r.last != "2027-01-01" || r.days != "11" || r.n != 2 {
		t.Fatalf("two days: %+v", r)
	}
	add(an, date(2026, 12, 28))
	add(an, date(2027, 1, 4))
	if r := get(an, 3); r.first != "2026-12-28" || r.last != "2027-01-04" || r.days != "10011001" || r.n != 4 {
		t.Fatalf("bitmap grown at both ends: %+v", r)
	}

	// A student not yet projected: the progress row has no grade (day in grade 0); once projected in grade 5 the next
	// upsert of the same day records grade 5 on the row (COALESCE) and the day moves to grade 5.
	ghost := uuid.New()
	add(ghost, date(2027, 3, 1))
	if r := get(ghost, 0); r.n != 1 || r.days != "1" {
		t.Fatalf("day of the unknown grade: %+v", r)
	}
	if _, err := c.platform.ExecContext(ctx, `INSERT INTO ref.students (student_id, tenant_id, school_id, grade_level, source_version)
		VALUES ($1, $2, $3, 5, 1)`, ghost, c.tenantA, k.school); err != nil {
		t.Fatal(err)
	}
	add(ghost, date(2027, 3, 1))
	if r := get(ghost, 0); r.n != 0 {
		t.Fatalf("grade 0 keeps the day: %+v", r)
	}
	if r := get(ghost, 5); r.n != 1 || r.first != "2027-03-01" {
		t.Fatalf("day of grade 5: %+v", r)
	}
	if n := c.progressDaysMismatches(ctx, t); n != 0 {
		t.Fatalf("progress_days differs from progress_daily on %d days/rows", n)
	}

	// RLS: a session of tenant B sees none of these rows.
	var seen int
	if err := c.uow.Do(tenancy.WithScope(ctx, scopeOf(t, c.tenantB)), func(ctx context.Context) error {
		tx, ok := entx.Tx(ctx)
		if !ok {
			return entx.ErrNoTransaction
		}
		return tx.QueryRowContext(ctx, `SELECT count(*) FROM learning.progress_days WHERE tenant_id = $1`, c.tenantA).Scan(&seen)
	}); err != nil || seen != 0 {
		t.Fatalf("tenant B reads %d rows of tenant A (%v)", seen, err)
	}
}
