// Package seedfiles reads the seed files of module game (src/backend/modules/game/seed): the world seed v1 of F071 —
// areas, story chapters, level packages and NPC dialogues — as authored payloads for command.PublishGameContent.
package seedfiles

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/application/port/write"
)

// World reads seed/world/{areas,levels,story_chapters}.v1.json (arrays) and seed/world/npc_dialogues/*.json (one dialogue
// per file) under dir (the seed directory of module game).
func World(dir string) ([]command.ContentItem, error) {
	root := filepath.Join(dir, "world")
	var out []command.ContentItem
	for _, f := range []struct{ file, typ string }{{"areas.v1.json", write.ItemWorldArea}, {"levels.v1.json", write.ItemLevel},
		{"story_chapters.v1.json", write.ItemStoryChapter}} {
		raw, err := os.ReadFile(filepath.Join(root, f.file)) //nolint:gosec // repository seed path
		if err != nil {
			return nil, err
		}
		var items []json.RawMessage
		if err := json.Unmarshal(raw, &items); err != nil {
			return nil, fmt.Errorf("%s: %w", f.file, err)
		}
		for _, it := range items {
			out = append(out, command.ContentItem{Type: f.typ, Payload: it})
		}
	}
	files, err := filepath.Glob(filepath.Join(root, "npc_dialogues", "*.json"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	for _, f := range files {
		raw, err := os.ReadFile(f) //nolint:gosec // repository seed path
		if err != nil {
			return nil, err
		}
		out = append(out, command.ContentItem{Type: write.ItemNPCDialogue, Payload: raw})
	}
	return out, nil
}

// Quests reads seed/quests/*.v1.json (one quest per file, quest.schema.json v2) except assignments.v1.json.
func Quests(dir string) ([]command.ContentItem, error) {
	files, err := filepath.Glob(filepath.Join(dir, "quests", "*.v1.json"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	var out []command.ContentItem
	for _, f := range files {
		if filepath.Base(f) == "assignments.v1.json" {
			continue
		}
		raw, err := os.ReadFile(f) //nolint:gosec // repository seed path
		if err != nil {
			return nil, err
		}
		out = append(out, command.ContentItem{Type: write.ItemQuest, Payload: raw})
	}
	return out, nil
}

// QuestAssignment is one entry of seed/quests/assignments.v1.json: the tenant codes a seed quest is assigned to.
type QuestAssignment struct {
	QuestID string   `json:"quest_id"`
	Tenants []string `json:"tenants"`
}

// QuestAssignments reads seed/quests/assignments.v1.json.
func QuestAssignments(dir string) ([]QuestAssignment, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "quests", "assignments.v1.json")) //nolint:gosec // repository seed path
	if err != nil {
		return nil, err
	}
	var doc struct {
		Assignments []QuestAssignment `json:"assignments"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("assignments.v1.json: %w", err)
	}
	return doc.Assignments, nil
}

// Progression reads the F074 seed: seed/progression/curve.default.v1.json (the platform curve) and
// seed/progression/reward-rules.v1.json (an array: one reward rule per XP source of PROGRESSION_SYSTEM §3.1).
func Progression(dir string) ([]command.ContentItem, error) {
	root := filepath.Join(dir, "progression")
	curve, err := os.ReadFile(filepath.Join(root, "curve.default.v1.json")) //nolint:gosec // repository seed path
	if err != nil {
		return nil, err
	}
	out := []command.ContentItem{{Type: write.ItemProgressionCurve, Payload: curve}}
	raw, err := os.ReadFile(filepath.Join(root, "reward-rules.v1.json")) //nolint:gosec // repository seed path
	if err != nil {
		return nil, err
	}
	var rules []json.RawMessage
	if err := json.Unmarshal(raw, &rules); err != nil {
		return nil, fmt.Errorf("reward-rules.v1.json: %w", err)
	}
	for _, r := range rules {
		out = append(out, command.ContentItem{Type: write.ItemRewardRule, Payload: r})
	}
	return out, nil
}

// Economy reads the F075 seed of seed/economy (arrays of payloads): items.v1.json (item.schema.json), shop-items.v1.json,
// collections.v1.json, achievements.v1.json — items first so the shop items and collections find them.
func Economy(dir string) ([]command.ContentItem, error) {
	root := filepath.Join(dir, "economy")
	var out []command.ContentItem
	for _, f := range []struct{ file, typ string }{{"items.v1.json", write.ItemGameItem}, {"shop-items.v1.json", write.ItemShopItem},
		{"collections.v1.json", write.ItemCollection}, {"achievements.v1.json", write.ItemAchievement}} {
		raw, err := os.ReadFile(filepath.Join(root, f.file)) //nolint:gosec // repository seed path
		if err != nil {
			return nil, err
		}
		var docs []json.RawMessage
		if err := json.Unmarshal(raw, &docs); err != nil {
			return nil, fmt.Errorf("%s: %w", f.file, err)
		}
		for _, d := range docs {
			out = append(out, command.ContentItem{Type: f.typ, Payload: d})
		}
	}
	return out, nil
}

// ShopAssignments reads seed/economy/assignments.v1.json: the shop items assigned to some tenants only (DEV seed).
func ShopAssignments(dir string) ([]QuestAssignment, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "economy", "assignments.v1.json")) //nolint:gosec // repository seed path
	if err != nil {
		return nil, err
	}
	var doc struct {
		Assignments []struct {
			ShopItemID string   `json:"shop_item_id"`
			Tenants    []string `json:"tenants"`
		} `json:"assignments"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("economy assignments.v1.json: %w", err)
	}
	out := make([]QuestAssignment, 0, len(doc.Assignments))
	for _, a := range doc.Assignments {
		out = append(out, QuestAssignment{QuestID: a.ShopItemID, Tenants: a.Tenants})
	}
	return out, nil
}

// LiveOps reads seed/liveops/{templates,season-tracks,events}.v1.json (arrays): the F077 platform content (event
// templates, season tracks, platform events).
func LiveOps(dir string) ([]command.ContentItem, error) {
	root := filepath.Join(dir, "liveops")
	var out []command.ContentItem
	for _, f := range []struct{ file, typ string }{{"templates.v1.json", write.ItemEventTemplate}, {"season-tracks.v1.json", write.ItemSeasonTrack},
		{"events.v1.json", write.ItemEvent}} {
		raw, err := os.ReadFile(filepath.Join(root, f.file)) //nolint:gosec // repository seed path
		if err != nil {
			return nil, err
		}
		var docs []json.RawMessage
		if err := json.Unmarshal(raw, &docs); err != nil {
			return nil, fmt.Errorf("%s: %w", f.file, err)
		}
		for _, d := range docs {
			out = append(out, command.ContentItem{Type: f.typ, Payload: d})
		}
	}
	return out, nil
}

// TemplateAssignments reads seed/liveops/assignments.v1.json: the event templates assigned to tenants (DEV seed).
func TemplateAssignments(dir string) ([]QuestAssignment, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "liveops", "assignments.v1.json")) //nolint:gosec // repository seed path
	if err != nil {
		return nil, err
	}
	var doc struct {
		Assignments []struct {
			TemplateID string   `json:"template_id"`
			Tenants    []string `json:"tenants"`
		} `json:"assignments"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("liveops assignments.v1.json: %w", err)
	}
	out := make([]QuestAssignment, 0, len(doc.Assignments))
	for _, a := range doc.Assignments {
		out = append(out, QuestAssignment{QuestID: a.TemplateID, Tenants: a.Tenants})
	}
	return out, nil
}

// MiniGames reads the F073 seed (seed/minigames): the mini-game configs (minigame_config) and the sample quest with a
// minigame step. The configs are published only with the learning facade (validateMinigameQuestionSource checks their
// question source against the Question Bank, F073-AC-02): never published without that check.
func MiniGames(dir string) ([]command.ContentItem, error) {
	files, err := filepath.Glob(filepath.Join(dir, "minigames", "*.v1.json"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	var out []command.ContentItem
	for _, f := range files {
		base := filepath.Base(f)
		if base == "assignments.v1.json" {
			continue
		}
		raw, err := os.ReadFile(f) //nolint:gosec // repository seed path
		if err != nil {
			return nil, err
		}
		typ := write.ItemMiniGameConfig
		if strings.HasPrefix(base, "quest.") {
			typ = write.ItemQuest
		}
		out = append(out, command.ContentItem{Type: typ, Payload: raw})
	}
	return out, nil
}

// BossAssignments reads the boss_assignments of seed/console/assignments.v1.json (F110 DEV seed): the bosses published
// through the Game Operations Console (cmd/seed-content, they need the learning activity ids of the running stack) and
// assigned here because resource_type boss is not assignable through assignToTenants yet. No file = none.
func BossAssignments(dir string) ([]QuestAssignment, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "console", "assignments.v1.json")) //nolint:gosec // repository seed path
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var doc struct {
		Bosses []struct {
			BossID  string   `json:"boss_id"`
			Tenants []string `json:"tenants"`
		} `json:"boss_assignments"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("console assignments.v1.json: %w", err)
	}
	out := make([]QuestAssignment, 0, len(doc.Bosses))
	for _, a := range doc.Bosses {
		out = append(out, QuestAssignment{QuestID: a.BossID, Tenants: a.Tenants})
	}
	return out, nil
}
