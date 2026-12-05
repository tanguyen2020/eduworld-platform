package query

import (
	"context"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/dto"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/analytics"
)

// weakModel is a fake read.DashboardReader serving the LO heatmap rows and the LO titles only (other methods panic).
type weakModel struct {
	read.DashboardReader
	stats  []read.ObjectiveStat
	titles map[uuid.UUID]string
	asked  [][]uuid.UUID
}

func (m *weakModel) ObjectiveStats(context.Context, read.DashScope) ([]read.ObjectiveStat, error) {
	return m.stats, nil
}

func (m *weakModel) ObjectiveTitles(_ context.Context, sc read.DashScope, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	m.asked = append(m.asked, append([]uuid.UUID(nil), ids...))
	out := map[uuid.UUID]string{}
	for _, id := range ids {
		if t, ok := m.titles[id]; ok {
			out[id] = t
		}
	}
	return out, nil
}

// The weak LO card shows the LO title (description of the objective, at most 255 characters) as its main text: the titles
// are read once for the ≤ 20 objectives kept, an objective whose title cannot be read keeps the code only (lo_title absent).
func TestWeakObjectivesCarryTheLOTitle(t *testing.T) {
	long := strings.Repeat("Chia có dư ", 40) // 440 runes
	idA, idB, idC := uuid.New(), uuid.New(), uuid.New()
	stats := []read.ObjectiveStat{
		{GradeLevel: 3, ObjectiveID: idA, Code: "TOAN.3.CHIA_DU", YccdRef: "3.12", LevelDist: []int{0, 4, 0, 1, 0}},
		{GradeLevel: 3, ObjectiveID: idB, Code: "TOAN.3.NHAN", LevelDist: []int{0, 1, 1, 2, 0}},
		{GradeLevel: 3, ObjectiveID: idC, Code: "TOAN.3.CONG", LevelDist: []int{0, 0, 2, 2, 0}},
	}
	for i := 0; i < 25; i++ { // more weak objectives than the card keeps (20)
		stats = append(stats, read.ObjectiveStat{GradeLevel: 3, ObjectiveID: uuid.New(), Code: "TOAN.3.Z" + string(rune('A'+i)), LevelDist: []int{0, 1, 0, 9, 0}})
	}
	m := &weakModel{stats: stats, titles: map[uuid.UUID]string{idA: "Thực hiện được phép chia có dư", idB: long}}
	q := Dashboards{Model: m}
	mask := analytics.SuppressGrades(map[int]int{3: 30}, 5)
	var w dto.SchoolWidgets
	var meta read.RollupMeta
	sc := read.DashScope{TenantID: uuid.New()}
	if err := q.weakObjectives(context.Background(), sc, mask, &w, &meta); err != nil {
		t.Fatal(err)
	}
	if len(w.WeakObjectives) != 20 {
		t.Fatalf("weak objectives kept: %d", len(w.WeakObjectives))
	}
	if len(m.asked) != 1 || len(m.asked[0]) != 20 {
		t.Fatalf("titles must be read once for the objectives kept: %v", m.asked)
	}
	byID := map[uuid.UUID]dto.WeakObjectiveView{}
	for _, v := range w.WeakObjectives {
		byID[v.ObjectiveID] = v
	}
	if a := byID[idA]; a.LoTitle != "Thực hiện được phép chia có dư" || a.Code != "TOAN.3.CHIA_DU" || a.YccdRef != "3.12" {
		t.Fatalf("objective A: %+v", a)
	}
	if b := byID[idB]; utf8.RuneCountInString(b.LoTitle) != 255 || !strings.HasPrefix(long, b.LoTitle) {
		t.Fatalf("title of B must be cut to 255 runes: %d %q", utf8.RuneCountInString(b.LoTitle), b.LoTitle)
	}
	if c := byID[idC]; c.LoTitle != "" || c.Code != "TOAN.3.CONG" {
		t.Fatalf("objective C has no readable title: %+v", c)
	}
}

// No weak objective: the titles are not read at all.
func TestWeakObjectivesWithoutRowsSkipTheTitles(t *testing.T) {
	m := &weakModel{}
	var w dto.SchoolWidgets
	var meta read.RollupMeta
	if err := (Dashboards{Model: m}).weakObjectives(context.Background(), read.DashScope{}, analytics.SuppressGrades(map[int]int{3: 30}, 5), &w, &meta); err != nil {
		t.Fatal(err)
	}
	if len(w.WeakObjectives) != 0 || len(m.asked) != 0 {
		t.Fatalf("weak %v asked %v", w.WeakObjectives, m.asked)
	}
}
