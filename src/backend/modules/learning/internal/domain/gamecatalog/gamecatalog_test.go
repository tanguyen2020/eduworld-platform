package gamecatalog

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func intp(n int) *int { return &n }

func TestNormalizeReleased(t *testing.T) {
	vid, o1, o2 := uuid.New(), uuid.New(), uuid.New()
	e, err := Normalize(Entry{ItemType: TypeQuest, ItemID: uuid.New(), VersionID: &vid, Version: intp(2), Published: true,
		TitleVi: strings.Repeat("ố", 300), TitleEn: "Stars", GradeLevels: []int{4, 3, 4}, ObjectiveIDs: []uuid.UUID{o1, o2, o1, uuid.Nil},
		Minutes: intp(10)})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(e.GradeLevels, []int{3, 4}) || !slices.Equal(e.ObjectiveIDs, []uuid.UUID{o1, o2}) || len([]rune(e.TitleVi)) != MaxTitleRunes {
		t.Fatalf("normalized: %+v", e)
	}
	if ti := e.Title(); ti["en"] != "Stars" || ti["vi"] == "" {
		t.Fatalf("title: %v", ti)
	}
	// A withdrawn item keeps only its identity.
	w, err := Normalize(Entry{ItemType: TypeMinigame, ItemID: e.ItemID, TitleVi: "x", GradeLevels: []int{42}})
	if err != nil || w.VersionID != nil || len(w.GradeLevels) != 0 || w.TitleVi != "" {
		t.Fatalf("withdrawn: %+v %v", w, err)
	}
	if len((Entry{}).Title()) != 0 {
		t.Fatal("empty title")
	}
}

func TestNormalizeRefuses(t *testing.T) {
	vid := uuid.New()
	ok := func() Entry { return Entry{ItemType: TypeQuest, ItemID: uuid.New(), VersionID: &vid, Published: true} }
	many := make([]uuid.UUID, MaxObjectives+1)
	for i := range many {
		many[i] = uuid.New()
	}
	cases := map[string]func(*Entry){
		"type":       func(e *Entry) { e.ItemType = "challenge" },
		"id":         func(e *Entry) { e.ItemID = uuid.Nil },
		"version":    func(e *Entry) { e.VersionID = nil },
		"version no": func(e *Entry) { e.Version = intp(0) },
		"grade":      func(e *Entry) { e.GradeLevels = []int{0} },
		"objectives": func(e *Entry) { e.ObjectiveIDs = many },
		"minutes":    func(e *Entry) { e.Minutes = intp(601) },
		"thumbnail":  func(e *Entry) { e.ThumbnailURL = strings.Repeat("a", MaxThumbURL+1) },
	}
	for name, mut := range cases {
		e := ok()
		mut(&e)
		if _, err := Normalize(e); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestAssignmentOf(t *testing.T) {
	id := uuid.New()
	if a, ok, err := AssignmentOf("game", TypeQuest, id, true); err != nil || !ok || a.ItemID != id || !a.Assigned {
		t.Fatalf("quest: %+v %v %v", a, ok, err)
	}
	for _, c := range [][2]string{{"learning", "question_set"}, {"game", "item"}, {"competition", "tournament_template"}, {"learning", TypeQuest}} {
		if _, ok, err := AssignmentOf(c[0], c[1], id, true); ok || err != nil {
			t.Errorf("%v must be ignored", c)
		}
	}
	if _, _, err := AssignmentOf("game", TypeMinigame, uuid.Nil, false); !errors.Is(err, ErrInvalid) {
		t.Fatalf("nil id: %v", err)
	}
}
