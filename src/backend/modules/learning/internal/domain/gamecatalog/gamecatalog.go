// Package gamecatalog holds the rules of the school catalog of the quests and mini-games of module game (F041 T049,
// F041-AC-30, OQ F041-2): the projection ref.game_activity_catalog (released version and catalog block of each item,
// from content.published / content.rolled_back / content.unpublished) and ref.game_activities (assignment of an item to
// a tenant, from tenant_data.assigned / tenant_data.unassigned). listGameActivities lists an item for a tenant only when
// it is both released and assigned to that tenant.
package gamecatalog

import (
	"errors"
	"fmt"
	"slices"
	"unicode/utf8"

	"github.com/google/uuid"
)

// Item types of the catalog (content.published item_type, tenant_data resource_type).
const (
	TypeQuest    = "quest"
	TypeMinigame = "minigame_config"
)

// OwnerModule is the owner_module of tenant_data.assigned for the catalog items.
const OwnerModule = "game"

// Limits of the catalog block (content.published.catalog, CHECKs of ref.game_activity_catalog).
const (
	MaxTitleRunes  = 255
	MaxObjectives  = 50
	MaxGradeLevels = 9
	MaxMinutes     = 600
	MaxThumbURL    = 2048
)

// ErrInvalid marks a release the projection refuses (the consumer dead-letters it).
var ErrInvalid = errors.New("game catalog entry refused")

// IsItemType reports whether a game item type belongs to the school catalog.
func IsItemType(t string) bool { return t == TypeQuest || t == TypeMinigame }

// Entry is the released state of one catalog item: Published with its version and catalog block, or withdrawn
// (Published false, no version).
type Entry struct {
	ItemType     string
	ItemID       uuid.UUID
	VersionID    *uuid.UUID
	Version      *int
	Published    bool
	TitleVi      string
	TitleEn      string
	GradeLevels  []int
	ObjectiveIDs []uuid.UUID
	SubjectID    *uuid.UUID
	Minutes      *int
	ThumbnailURL string
}

// Normalize validates an entry and returns it with sorted unique grades, unique objectives (first kept) and bounded
// titles.
func Normalize(e Entry) (Entry, error) {
	if !IsItemType(e.ItemType) {
		return e, fmt.Errorf("%w: item_type %q is not a catalog type", ErrInvalid, e.ItemType)
	}
	if e.ItemID == uuid.Nil {
		return e, fmt.Errorf("%w: item_id is required", ErrInvalid)
	}
	if !e.Published {
		return Entry{ItemType: e.ItemType, ItemID: e.ItemID}, nil
	}
	if e.VersionID == nil || *e.VersionID == uuid.Nil {
		return e, fmt.Errorf("%w: a released item needs its version", ErrInvalid)
	}
	if e.Version != nil && *e.Version < 1 {
		return e, fmt.Errorf("%w: version must be at least 1", ErrInvalid)
	}
	grades := slices.Clone(e.GradeLevels)
	for _, g := range grades {
		if g < 1 || g > 9 {
			return e, fmt.Errorf("%w: grade %d out of 1..9", ErrInvalid, g)
		}
	}
	slices.Sort(grades)
	grades = slices.Compact(grades)
	if len(grades) > MaxGradeLevels {
		return e, fmt.Errorf("%w: too many grades", ErrInvalid)
	}
	seen := map[uuid.UUID]bool{}
	objectives := make([]uuid.UUID, 0, len(e.ObjectiveIDs))
	for _, o := range e.ObjectiveIDs {
		if o == uuid.Nil || seen[o] {
			continue
		}
		seen[o] = true
		objectives = append(objectives, o)
	}
	if len(objectives) > MaxObjectives {
		return e, fmt.Errorf("%w: more than %d objectives", ErrInvalid, MaxObjectives)
	}
	if e.Minutes != nil && (*e.Minutes < 1 || *e.Minutes > MaxMinutes) {
		return e, fmt.Errorf("%w: estimated_minutes out of 1..%d", ErrInvalid, MaxMinutes)
	}
	if len(e.ThumbnailURL) > MaxThumbURL {
		return e, fmt.Errorf("%w: thumbnail_url longer than %d", ErrInvalid, MaxThumbURL)
	}
	e.GradeLevels, e.ObjectiveIDs = grades, objectives
	e.TitleVi, e.TitleEn = truncate(e.TitleVi), truncate(e.TitleEn)
	return e, nil
}

// Title returns the bilingual title as stored in title_i18n (empty languages left out).
func (e Entry) Title() map[string]string {
	out := map[string]string{}
	if e.TitleVi != "" {
		out["vi"] = e.TitleVi
	}
	if e.TitleEn != "" {
		out["en"] = e.TitleEn
	}
	return out
}

// Assignment is one tenant_data.assigned / tenant_data.unassigned of a catalog item for the tenant of the event.
type Assignment struct {
	ItemType string
	ItemID   uuid.UUID
	Assigned bool
}

// AssignmentOf maps a tenant_data payload to a catalog assignment; ok is false for resources outside the catalog
// (other owner modules or resource types), which the consumer ignores.
func AssignmentOf(ownerModule, resourceType string, resourceID uuid.UUID, assigned bool) (a Assignment, ok bool, err error) {
	if ownerModule != OwnerModule || !IsItemType(resourceType) {
		return a, false, nil
	}
	if resourceID == uuid.Nil {
		return a, false, fmt.Errorf("%w: resource_id is required", ErrInvalid)
	}
	return Assignment{ItemType: resourceType, ItemID: resourceID, Assigned: assigned}, true, nil
}

func truncate(s string) string {
	if utf8.RuneCountInString(s) <= MaxTitleRunes {
		return s
	}
	return string([]rune(s)[:MaxTitleRunes])
}
