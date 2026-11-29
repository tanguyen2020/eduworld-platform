package devtool

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// The dev tool runs only against a developer stack: EW_ENV must be exactly local (never dev, staging or production).
func TestGuard(t *testing.T) {
	for _, tc := range []struct {
		env string
		ok  bool
	}{{"local", true}, {" LOCAL ", true}, {"", false}, {"dev", false}, {"staging", false}, {"production", false}, {"test", false}} {
		err := Guard(tc.env)
		if (err == nil) != tc.ok {
			t.Fatalf("Guard(%q) = %v, want ok=%v", tc.env, err, tc.ok)
		}
		if err != nil && !errors.Is(err, ErrNotLocal) {
			t.Fatalf("Guard(%q): %v is not ErrNotLocal", tc.env, err)
		}
	}
}

// Members are split into parties of size members (the last party may be smaller but never a party of one: a single
// leftover joins the previous party).
func TestGroups(t *testing.T) {
	ids := make([]uuid.UUID, 10)
	for i := range ids {
		ids[i] = uuid.New()
	}
	for _, tc := range []struct {
		n, size int
		want    []int
	}{{10, 4, []int{4, 4, 2}}, {9, 4, []int{4, 5}}, {8, 4, []int{4, 4}}, {2, 4, []int{2}}, {10, 0, []int{10}}, {1, 4, nil}} {
		got := Groups(ids[:tc.n], tc.size)
		if len(got) != len(tc.want) {
			t.Fatalf("Groups(%d, %d) = %d groups, want %v", tc.n, tc.size, len(got), tc.want)
		}
		seen := 0
		for i, g := range got {
			if len(g) != tc.want[i] {
				t.Fatalf("Groups(%d, %d)[%d] = %d members, want %v", tc.n, tc.size, i, len(g), tc.want)
			}
			for _, id := range g {
				if id != ids[seen] {
					t.Fatalf("Groups(%d, %d): order changed", tc.n, tc.size)
				}
				seen++
			}
		}
	}
}

// Members repeated in the input are added once; a party needs at least two distinct students.
func TestDistinct(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	if got := Distinct([]uuid.UUID{a, b, a, uuid.Nil, b}); len(got) != 2 || got[0] != a || got[1] != b {
		t.Fatalf("Distinct: %v", got)
	}
}
