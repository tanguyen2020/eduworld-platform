package mastery

import "testing"

// F068 T040: one aggregate level per school × grade, "not enough data" under analytics_min_cell_size (floor 5).
func TestCellLevel(t *testing.T) {
	for _, tc := range []struct {
		name    string
		c       CellLevels
		minCell int
		want    Level
		ok      bool
	}{
		{"small cell", CellLevels{Counts: [4]int{0, 0, 9, 9}, Contributors: 4}, 5, "", false},
		{"floor raises a smaller setting", CellLevels{Counts: [4]int{0, 0, 9, 9}, Contributors: 3}, 2, "", false},
		{"larger setting", CellLevels{Counts: [4]int{0, 0, 9, 9}, Contributors: 6}, 10, "", false},
		{"no levelled pair", CellLevels{Contributors: 7}, 5, "", false},
		{"negative count", CellLevels{Counts: [4]int{-1, 3, 0, 0}, Contributors: 5}, 5, "", false},
		{"all beginning", CellLevels{Counts: [4]int{5, 0, 0, 0}, Contributors: 5}, 5, Beginning, true},
		{"mean 2.5 rounds up", CellLevels{Counts: [4]int{0, 1, 1, 0}, Contributors: 5}, 5, Proficient, true},
		{"mean 2.4 rounds down", CellLevels{Counts: [4]int{1, 2, 1, 1}, Contributors: 5}, 5, Developing, true},
		{"all mastered", CellLevels{Counts: [4]int{0, 0, 0, 8}, Contributors: 8}, 5, Mastered, true},
		{"mean 3.5", CellLevels{Counts: [4]int{0, 0, 1, 1}, Contributors: 5}, 5, Mastered, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := CellLevel(tc.c, tc.minCell)
			if got != tc.want || ok != tc.ok {
				t.Fatalf("CellLevel(%+v, %d) = %q %v, want %q %v", tc.c, tc.minCell, got, ok, tc.want, tc.ok)
			}
		})
	}
}
