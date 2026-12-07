package mastery

import "math"

// MinCellFloor is the smallest analytics_min_cell_size the collective figures accept (FR-ANL-016: k-anonymity of at
// least 5 students); a smaller configured value is raised to it.
const MinCellFloor = 5

// CellLevels is the level distribution of one school × grade cell (getMySchoolGradeMastery, F068 T040): Counts[i] is the
// number of (student, objective) pairs at the level of index i+1 (beginning … mastered) — not_started is not counted —
// and Contributors a lower bound of the distinct students with evidence in the cell.
type CellLevels struct {
	Counts       [4]int
	Contributors int
}

// ordered are the levels of index 0 (not_started) … 4 (mastered), as the contract enum MasteryLevel.
var ordered = [...]Level{NotStarted, Beginning, Developing, Proficient, Mastered}

// CellLevel is the one aggregate level of a school × grade (WORLD_DESIGN §4.1, the Spark Tree of the Main Hub): the mean
// index of the levelled pairs rounded half up, or ok = false ("not enough data") when the cell has fewer than minCell
// contributors (raised to MinCellFloor) or no levelled pair. It never exposes a count, a name or a per-student figure.
func CellLevel(c CellLevels, minCell int) (Level, bool) {
	minCell = max(minCell, MinCellFloor)
	if c.Contributors < minCell {
		return "", false
	}
	n, sum := 0, 0
	for i, k := range c.Counts {
		if k < 0 {
			return "", false
		}
		n += k
		sum += (i + 1) * k
	}
	if n == 0 {
		return "", false
	}
	i := int(math.Floor(float64(sum)/float64(n) + 0.5))
	return ordered[min(max(i, 1), len(ordered)-1)], true
}
