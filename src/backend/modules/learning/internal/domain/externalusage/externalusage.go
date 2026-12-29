// Package externalusage holds the rules of the projection content.external_usages (F108 T034, F078 T040 learning
// side, OQ F054-3): which game and competition configs reference learning content, read by getContentUsages
// (FR-CNT-008). Module game and module competition publish the references (content_refs[]) of each released version;
// module learning never calls them (AGENTS R29).
package externalusage

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
)

// Referrer kinds (ContentUsage.ref_type).
const (
	RefQuest       = "quest"
	RefMinigame    = "minigame"
	RefChallenge   = "challenge"
	RefCompetition = "competition"
)

// Referenced learning content kinds (content_refs[].content_type of both producers).
const (
	ContentActivity    = "activity"
	ContentQuestionSet = "question_set"
	ContentLesson      = "lesson"
)

// MaxRefs bounds content_refs[] of one version (maxItems of both event schemas).
const MaxRefs = 200

// MaxTitleRunes bounds the title kept for a referrer (ContentUsage.title maxLength).
const MaxTitleRunes = 255

// ErrInvalid marks a release the projection refuses (the consumer dead-letters it).
var ErrInvalid = errors.New("external usage refused")

// gameRefTypes maps the game content.published item_type of the referrers to ref_type; other game items (areas,
// rewards, shop…) are not listed by getContentUsages (spec F078: quest, mini-game, challenge).
var gameRefTypes = map[string]string{"quest": RefQuest, "minigame_config": RefMinigame, "challenge": RefChallenge}

// RefTypeOfGameItem returns the ref_type of a game item_type and whether it is a referrer.
func RefTypeOfGameItem(itemType string) (string, bool) {
	t, ok := gameRefTypes[itemType]
	return t, ok
}

// ContentRef is one learning content reference of a released version; Version nil follows the latest version.
type ContentRef struct {
	ContentType string
	ContentID   uuid.UUID
	Version     *int
}

// Release is one move of the release pointer of a referrer: publish or rollback (VersionID set) or unpublish (nil).
// HasRefs tells whether Refs is the full reference list of the version (content.published, competition events) or
// absent (game content.rolled_back: the version was projected when it was published).
type Release struct {
	RefType   string
	RefID     uuid.UUID
	VersionID *uuid.UUID
	Version   *int
	Title     string
	HasRefs   bool
	Refs      []ContentRef
}

// Normalize validates a release and returns it with unique references (first occurrence kept) and a bounded title.
func Normalize(r Release) (Release, error) {
	switch r.RefType {
	case RefQuest, RefMinigame, RefChallenge, RefCompetition:
	default:
		return r, fmt.Errorf("%w: unknown ref_type %q", ErrInvalid, r.RefType)
	}
	if r.RefID == uuid.Nil {
		return r, fmt.Errorf("%w: ref_id is required", ErrInvalid)
	}
	if r.VersionID != nil && *r.VersionID == uuid.Nil {
		return r, fmt.Errorf("%w: version id is empty", ErrInvalid)
	}
	if r.Version != nil && *r.Version < 1 {
		return r, fmt.Errorf("%w: version must be at least 1", ErrInvalid)
	}
	if r.VersionID == nil && (r.Version != nil || len(r.Refs) > 0) {
		return r, fmt.Errorf("%w: an unpublished referrer has no version and no references", ErrInvalid)
	}
	if len(r.Refs) > MaxRefs {
		return r, fmt.Errorf("%w: more than %d content_refs", ErrInvalid, MaxRefs)
	}
	seen := make(map[string]bool, len(r.Refs))
	refs := make([]ContentRef, 0, len(r.Refs))
	for _, c := range r.Refs {
		switch c.ContentType {
		case ContentActivity, ContentQuestionSet, ContentLesson:
		default:
			return r, fmt.Errorf("%w: unknown content_type %q", ErrInvalid, c.ContentType)
		}
		if c.ContentID == uuid.Nil {
			return r, fmt.Errorf("%w: content_id is required", ErrInvalid)
		}
		if c.Version != nil && *c.Version < 1 {
			return r, fmt.Errorf("%w: content version must be at least 1", ErrInvalid)
		}
		k := c.ContentType + ":" + c.ContentID.String()
		if seen[k] {
			continue
		}
		seen[k] = true
		refs = append(refs, c)
	}
	r.Refs = refs
	r.Title = truncate(r.Title, MaxTitleRunes)
	return r, nil
}

func truncate(s string, n int) string {
	rs := []rune(s)
	if len(rs) <= n {
		return s
	}
	return string(rs[:n])
}
