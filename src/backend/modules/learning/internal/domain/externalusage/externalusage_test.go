package externalusage

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func intp(n int) *int { return &n }

func TestRefTypeOfGameItem(t *testing.T) {
	for in, want := range map[string]string{"quest": RefQuest, "minigame_config": RefMinigame, "challenge": RefChallenge} {
		if got, ok := RefTypeOfGameItem(in); !ok || got != want {
			t.Errorf("%s → %q %v", in, got, ok)
		}
	}
	for _, in := range []string{"world_area", "reward_rule", "shop_item", ""} {
		if _, ok := RefTypeOfGameItem(in); ok {
			t.Errorf("%s must not be a referrer", in)
		}
	}
}

func TestNormalizeDedupesAndBoundsTitle(t *testing.T) {
	vid, a := uuid.New(), uuid.New()
	r, err := Normalize(Release{RefType: RefQuest, RefID: uuid.New(), VersionID: &vid, Version: intp(2), Title: strings.Repeat("ă", 300), HasRefs: true,
		Refs: []ContentRef{{ContentType: ContentActivity, ContentID: a, Version: intp(3)}, {ContentType: ContentActivity, ContentID: a},
			{ContentType: ContentLesson, ContentID: a}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Refs) != 2 || r.Refs[0].Version == nil || *r.Refs[0].Version != 3 || r.Refs[1].ContentType != ContentLesson {
		t.Fatalf("refs: %+v", r.Refs)
	}
	if n := len([]rune(r.Title)); n != MaxTitleRunes {
		t.Fatalf("title runes: %d", n)
	}
}

func TestNormalizeRefuses(t *testing.T) {
	vid, nilID := uuid.New(), uuid.Nil
	many := make([]ContentRef, MaxRefs+1)
	for i := range many {
		many[i] = ContentRef{ContentType: ContentActivity, ContentID: uuid.New()}
	}
	ok := func() Release {
		return Release{RefType: RefCompetition, RefID: uuid.New(), VersionID: &vid, HasRefs: true}
	}
	cases := map[string]func(*Release){
		"ref type":       func(r *Release) { r.RefType = "world_area" },
		"ref id":         func(r *Release) { r.RefID = uuid.Nil },
		"empty version":  func(r *Release) { r.VersionID = &nilID },
		"version number": func(r *Release) { r.Version = intp(0) },
		"unpublish refs": func(r *Release) {
			r.VersionID, r.Refs = nil, []ContentRef{{ContentType: ContentActivity, ContentID: uuid.New()}}
		},
		"too many refs": func(r *Release) { r.Refs = many },
		"content type":  func(r *Release) { r.Refs = []ContentRef{{ContentType: "question", ContentID: uuid.New()}} },
		"content id":    func(r *Release) { r.Refs = []ContentRef{{ContentType: ContentLesson}} },
		"content version": func(r *Release) {
			r.Refs = []ContentRef{{ContentType: ContentLesson, ContentID: uuid.New(), Version: intp(0)}}
		},
	}
	for name, mut := range cases {
		r := ok()
		mut(&r)
		if _, err := Normalize(r); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := Normalize(Release{RefType: RefChallenge, RefID: uuid.New()}); err != nil {
		t.Fatalf("unpublish: %v", err)
	}
}
