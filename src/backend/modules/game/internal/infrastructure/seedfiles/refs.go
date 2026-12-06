package seedfiles

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// The world seed (NPC dialogues, story chapters, areas, levels) names content published by other seed paths: quests of
// make seed-game (seed/quests, seed/story) and of make seed-game-content (seed/minigames, seed/console), mini-game
// configs and bosses of make seed-game-content, items of the character catalog and of the economy. Nothing checks
// these ids at publish time (a dialogue or a chapter may name content published later), so a broken reference only
// shows up when a student clicks it (give_quest / open_minigame → 404). CheckReferences makes the seed refuse it.

// allGrades is the grade range of a dialogue without grade_levels.
var allGrades = []int{1, 2, 3, 4, 5, 6, 7, 8, 9}

// seedQuest is what the checks need of a seed quest.
type seedQuest struct {
	file    string
	grades  []int
	chapter string
	steps   []string
	prereqs []string
	minis   []string // minigame_config_id of its minigame steps
}

// seedRefs is the content the seed defines.
type seedRefs struct {
	quests    map[string]seedQuest
	minigames map[string][]int // minigame_config_id → grade_levels
	bosses    map[string]bool
	items     map[string]bool
	assigned  map[string][]string // quest / mini-game / boss id → tenant codes
	areas     map[string]map[string]bool
	chapters  map[string]bool
	npcs      map[string]bool  // npc ids with a dialogue
	npcGrades map[string][]int // npc id → grades admitted by the areas it stands in
}

// CheckReferences reports, in a stable order, every reference of the seed under dir (the seed directory of module
// game) that does not resolve: quests, mini-games and items named by NPC dialogue actions and conditions, main quests
// and bosses of the story chapters (and their chapter), areas, spawn points, NPCs and quests named by the areas and
// level packages, chapters, prerequisites and mini-games named by the seed quests. A quest or mini-game the world
// hands out must also admit every grade that can reach it and be assigned to every tenant chapter 0 is assigned to
// (else the student gets a 404). An empty result means the seed is consistent.
func CheckReferences(dir string) ([]string, error) {
	s, err := loadRefs(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	add := func(file, format string, a ...any) { out = append(out, file+": "+fmt.Sprintf(format, a...)) }
	worldTenants, err := s.chapterZeroTenants(dir)
	if err != nil {
		return nil, err
	}
	handedOut := func(file, what, id string, grades []int) {
		q, ok := s.quests[id]
		if !ok {
			add(file, "%s quest %s is not in the seed", what, id)
			return
		}
		s.checkHandedOut(add, file, what+" quest", id, q.grades, grades, worldTenants)
	}
	// NPC dialogues.
	files, err := filepath.Glob(filepath.Join(dir, "world", "npc_dialogues", "*.json"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	for _, f := range files {
		var d dialogueDoc
		if err := readJSON(f, &d); err != nil {
			return nil, err
		}
		file := rel(dir, f)
		grades := d.GradeLevels
		if len(grades) == 0 {
			grades = allGrades
		}
		if g, ok := s.npcGrades[d.NPCID]; ok {
			grades = intersect(grades, g) // a grade that cannot enter the NPC's areas never talks to it
		}
		action := func(a dialogueAction, grades []int) {
			switch a.Type {
			case "give_quest":
				handedOut(file, "give_quest", a.QuestID, grades)
			case "complete_step":
				q, ok := s.quests[a.QuestID]
				if !ok {
					add(file, "complete_step quest %s is not in the seed", a.QuestID)
				} else if !slices.Contains(q.steps, a.StepID) {
					add(file, "complete_step: quest %s has no step %s", a.QuestID, a.StepID)
				}
			case "open_minigame":
				g, ok := s.minigames[a.MiniGameConfigID]
				if !ok {
					add(file, "open_minigame %s is not a mini-game config of the seed", a.MiniGameConfigID)
					return
				}
				s.checkHandedOut(add, file, "open_minigame", a.MiniGameConfigID, g, grades, worldTenants)
			case "play_emote":
				if !s.items[a.EmoteID] {
					add(file, "play_emote %s is not an item of the seed", a.EmoteID)
				}
			}
		}
		for _, e := range d.EntryPoints {
			s.checkCondition(add, file, e.Condition)
		}
		for _, n := range d.Nodes {
			for _, a := range n.Actions {
				action(a, grades)
			}
			for _, c := range n.Choices {
				s.checkCondition(add, file, c.Condition)
				g := grades
				if c.Condition != nil && len(c.Condition.GradeLevelIn) > 0 {
					g = intersect(grades, c.Condition.GradeLevelIn)
				}
				for _, a := range c.Actions {
					action(a, g)
				}
			}
		}
	}
	// Story chapters: main quests (of that chapter, admitting every grade a chapter has) and bosses.
	var chapters []chapterDoc
	if err := readJSON(filepath.Join(dir, "world", "story_chapters.v1.json"), &chapters); err != nil {
		return nil, err
	}
	for _, c := range chapters {
		file := "world/story_chapters.v1.json " + c.ChapterCode
		for _, id := range c.MainQuestIDs {
			q, ok := s.quests[id]
			if !ok {
				add(file, "main quest %s is not in the seed", id)
				continue
			}
			if q.chapter != c.ChapterCode {
				add(file, "main quest %s (%s) belongs to chapter %q", id, q.file, q.chapter)
			}
			s.checkHandedOut(add, file, "main quest", id, q.grades, nil, worldTenants)
		}
		if c.BossID != nil && !s.bosses[*c.BossID] {
			add(file, "boss %s is not in the seed", *c.BossID)
		}
		if c.UnlockRule.AfterChapter != "" && !s.chapters[c.UnlockRule.AfterChapter] {
			add(file, "unlock_rule.after_chapter %s is not a chapter", c.UnlockRule.AfterChapter)
		}
	}
	// Areas (zones): portals, NPCs, quest unlocks; level packages.
	var areas []areaDoc
	if err := readJSON(filepath.Join(dir, "world", "areas.v1.json"), &areas); err != nil {
		return nil, err
	}
	for _, a := range areas {
		file := "world/areas.v1.json " + a.AreaID
		for _, p := range a.Layout.Portals {
			spawns, ok := s.areas[p.TargetAreaID]
			switch {
			case !ok:
				add(file, "portal %s: area %s is not in the seed", p.PortalID, p.TargetAreaID)
			case p.TargetSpawnPointID != "" && !spawns[p.TargetSpawnPointID]:
				add(file, "portal %s: area %s has no spawn point %s", p.PortalID, p.TargetAreaID, p.TargetSpawnPointID)
			}
		}
		// collection_id of a collectible is a display key of the zone (counted by exploration), not an economy id.
		for _, i := range a.Layout.Interactables {
			if i.Kind == "npc" && !s.npcs[i.NPCID] {
				add(file, "npc %s has no dialogue in the seed", i.NPCID)
			}
		}
		if a.UnlockRule != nil && a.UnlockRule.QuestCompleted != nil {
			handedOut(file, "unlock_rule.quest_completed", a.UnlockRule.QuestCompleted.QuestID, nil)
		}
	}
	var levels []struct {
		LevelID string `json:"level_id"`
		AreaID  string `json:"area_id"`
	}
	if err := readJSON(filepath.Join(dir, "world", "levels.v1.json"), &levels); err != nil {
		return nil, err
	}
	for _, l := range levels {
		if _, ok := s.areas[l.AreaID]; !ok {
			add("world/levels.v1.json "+l.LevelID, "area %s is not in the seed", l.AreaID)
		}
	}
	// Seed quests: chapter, prerequisites, mini-game steps.
	ids := make([]string, 0, len(s.quests))
	for id := range s.quests {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		q := s.quests[id]
		if q.chapter != "" && !s.chapters[q.chapter] {
			add(q.file, "story_chapter_code %s is not a chapter", q.chapter)
		}
		for _, p := range q.prereqs {
			if _, ok := s.quests[p]; !ok {
				add(q.file, "prerequisite quest %s is not in the seed", p)
			}
		}
		for _, m := range q.minis {
			if _, ok := s.minigames[m]; !ok {
				add(q.file, "minigame step %s is not a mini-game config of the seed", m)
			}
		}
	}
	sort.Strings(out)
	return out, nil
}

// checkHandedOut checks that content the world hands out admits the grades that reach it (nil = no grade check) and
// is assigned to every tenant of chapter 0.
func (s seedRefs) checkHandedOut(add func(string, string, ...any), file, what, id string, has, reach []int, tenants []string) {
	if missing := minus(reach, has); len(missing) > 0 {
		add(file, "%s %s does not admit grades %v that reach it", what, id, missing)
	}
	if missing := minusStr(tenants, s.assigned[id]); len(missing) > 0 {
		add(file, "%s %s is not assigned to %v", what, id, missing)
	}
}

func (s seedRefs) checkCondition(add func(string, string, ...any), file string, c *dialogueCondition) {
	if c == nil {
		return
	}
	if c.QuestStatus != nil {
		q, ok := s.quests[c.QuestStatus.QuestID]
		if !ok {
			add(file, "condition quest_status %s is not in the seed", c.QuestStatus.QuestID)
		} else if c.QuestStatus.StepID != "" && !slices.Contains(q.steps, c.QuestStatus.StepID) {
			add(file, "condition quest_status: quest %s has no step %s", c.QuestStatus.QuestID, c.QuestStatus.StepID)
		}
	}
	for _, sub := range append(slices.Clone(c.All), c.Any...) {
		s.checkCondition(add, file, sub)
	}
}

// chapterZeroTenants returns the tenants the main quests of chapter 0 are assigned to: the tenants that start the story.
func (s seedRefs) chapterZeroTenants(dir string) ([]string, error) {
	var chapters []chapterDoc
	if err := readJSON(filepath.Join(dir, "world", "story_chapters.v1.json"), &chapters); err != nil {
		return nil, err
	}
	var out []string
	for _, c := range chapters {
		if !c.UnlockRule.FirstEntry {
			continue
		}
		for _, id := range c.MainQuestIDs {
			for _, t := range s.assigned[id] {
				if !slices.Contains(out, t) {
					out = append(out, t)
				}
			}
		}
	}
	sort.Strings(out)
	return out, nil
}

// loadRefs reads what the seed defines.
func loadRefs(dir string) (seedRefs, error) {
	s := seedRefs{quests: map[string]seedQuest{}, minigames: map[string][]int{}, bosses: map[string]bool{}, items: map[string]bool{},
		assigned: map[string][]string{}, areas: map[string]map[string]bool{}, chapters: map[string]bool{}, npcs: map[string]bool{},
		npcGrades: map[string][]int{}}
	// Quests and assignments of make seed-game; configs, quests, bosses and assignments of make seed-game-content.
	for _, sub := range []string{"quests", "story", "minigames", "console"} {
		files, err := filepath.Glob(filepath.Join(dir, sub, "*.json"))
		if err != nil {
			return s, err
		}
		sort.Strings(files)
		for _, f := range files {
			base := filepath.Base(f)
			if base == "learning_refs.json" {
				continue
			}
			if base == "assignments.v1.json" {
				if err := s.loadAssignments(f); err != nil {
					return s, err
				}
				continue
			}
			if err := s.loadContent(dir, f); err != nil {
				return s, err
			}
		}
	}
	// Items: default items of the character catalog and economy items.
	var defaults []struct {
		ItemID string `json:"item_id"`
	}
	if err := readJSON(filepath.Join(dir, "items.default.v1.json"), &defaults); err != nil {
		return s, err
	}
	var economy []struct {
		ItemID string `json:"item_id"`
	}
	if err := readJSON(filepath.Join(dir, "economy", "items.v1.json"), &economy); err != nil {
		return s, err
	}
	for _, it := range append(defaults, economy...) {
		s.items[it.ItemID] = true
	}
	var areas []areaDoc
	if err := readJSON(filepath.Join(dir, "world", "areas.v1.json"), &areas); err != nil {
		return s, err
	}
	for _, a := range areas {
		spawns := map[string]bool{}
		for _, p := range a.Layout.SpawnPoints {
			spawns[p.SpawnPointID] = true
		}
		s.areas[a.AreaID] = spawns
		grades := a.AccessPolicy.GradeLevels
		if len(grades) == 0 {
			grades = allGrades
		}
		for _, i := range a.Layout.Interactables {
			if i.Kind == "npc" {
				for _, g := range grades {
					if !slices.Contains(s.npcGrades[i.NPCID], g) {
						s.npcGrades[i.NPCID] = append(s.npcGrades[i.NPCID], g)
					}
				}
			}
		}
	}
	var chapters []chapterDoc
	if err := readJSON(filepath.Join(dir, "world", "story_chapters.v1.json"), &chapters); err != nil {
		return s, err
	}
	for _, c := range chapters {
		s.chapters[c.ChapterCode] = true
	}
	files, err := filepath.Glob(filepath.Join(dir, "world", "npc_dialogues", "*.json"))
	if err != nil {
		return s, err
	}
	for _, f := range files {
		var d dialogueDoc
		if err := readJSON(f, &d); err != nil {
			return s, err
		}
		s.npcs[d.NPCID] = true
	}
	return s, nil
}

// loadContent reads one content file: its kind is its top-level id field, in the order of cmd/seed-content.
func (s seedRefs) loadContent(dir, f string) error {
	var doc struct {
		MiniGameConfigID string `json:"minigame_config_id"`
		BossID           string `json:"boss_id"`
		QuestID          string `json:"quest_id"`
		GradeLevels      []int  `json:"grade_levels"`
		StoryChapterCode string `json:"story_chapter_code"`
		Prerequisites    *struct {
			CompletedQuestIDs []string `json:"completed_quest_ids"`
		} `json:"prerequisites"`
		Steps []struct {
			StepID           string `json:"step_id"`
			MiniGameConfigID string `json:"minigame_config_id"`
		} `json:"steps"`
	}
	if err := readJSON(f, &doc); err != nil {
		return err
	}
	switch {
	case doc.MiniGameConfigID != "":
		s.minigames[doc.MiniGameConfigID] = doc.GradeLevels
	case doc.BossID != "":
		s.bosses[doc.BossID] = true
	case doc.QuestID != "":
		q := seedQuest{file: rel(dir, f), grades: doc.GradeLevels, chapter: doc.StoryChapterCode}
		if doc.Prerequisites != nil {
			q.prereqs = doc.Prerequisites.CompletedQuestIDs
		}
		for _, st := range doc.Steps {
			q.steps = append(q.steps, st.StepID)
			if st.MiniGameConfigID != "" {
				q.minis = append(q.minis, st.MiniGameConfigID)
			}
		}
		s.quests[doc.QuestID] = q
	}
	return nil
}

// loadAssignments reads an assignments.v1.json of any seed path (the id field names the resource).
func (s seedRefs) loadAssignments(f string) error {
	var doc map[string]json.RawMessage
	if err := readJSON(f, &doc); err != nil {
		return err
	}
	for key, raw := range doc {
		if strings.HasPrefix(key, "$") {
			continue
		}
		var entries []map[string]any
		if err := json.Unmarshal(raw, &entries); err != nil {
			return fmt.Errorf("%s %s: %w", f, key, err)
		}
		for _, e := range entries {
			var id string
			for _, k := range []string{"quest_id", "boss_id", "minigame_config_id", "shop_item_id", "template_id"} {
				if v, ok := e[k].(string); ok {
					id = v
					break
				}
			}
			tenants, _ := e["tenants"].([]any)
			for _, t := range tenants {
				if code, ok := t.(string); ok {
					s.assigned[id] = append(s.assigned[id], code)
				}
			}
		}
	}
	return nil
}

type dialogueAction struct {
	Type             string `json:"type"`
	QuestID          string `json:"quest_id"`
	StepID           string `json:"step_id"`
	MiniGameConfigID string `json:"minigame_config_id"`
	EmoteID          string `json:"emote_id"`
}

type dialogueCondition struct {
	QuestStatus *struct {
		QuestID string `json:"quest_id"`
		StepID  string `json:"step_id"`
	} `json:"quest_status"`
	GradeLevelIn []int                `json:"grade_level_in"`
	All          []*dialogueCondition `json:"all"`
	Any          []*dialogueCondition `json:"any"`
}

type dialogueDoc struct {
	NPCID       string `json:"npc_id"`
	GradeLevels []int  `json:"grade_levels"`
	EntryPoints []struct {
		Condition *dialogueCondition `json:"condition"`
	} `json:"entry_points"`
	Nodes []struct {
		Actions []dialogueAction `json:"actions"`
		Choices []struct {
			Condition *dialogueCondition `json:"condition"`
			Actions   []dialogueAction   `json:"actions"`
		} `json:"choices"`
	} `json:"nodes"`
}

type chapterDoc struct {
	ChapterCode  string   `json:"chapter_code"`
	MainQuestIDs []string `json:"main_quest_ids"`
	BossID       *string  `json:"boss_id"`
	UnlockRule   struct {
		FirstEntry   bool   `json:"first_entry"`
		AfterChapter string `json:"after_chapter"`
	} `json:"unlock_rule"`
}

type areaDoc struct {
	AreaID       string `json:"area_id"`
	AccessPolicy struct {
		GradeLevels []int `json:"grade_levels"`
	} `json:"access_policy"`
	UnlockRule *struct {
		QuestCompleted *struct {
			QuestID string `json:"quest_id"`
		} `json:"quest_completed"`
	} `json:"unlock_rule"`
	Layout struct {
		SpawnPoints []struct {
			SpawnPointID string `json:"spawn_point_id"`
		} `json:"spawn_points"`
		Portals []struct {
			PortalID           string `json:"portal_id"`
			TargetAreaID       string `json:"target_area_id"`
			TargetSpawnPointID string `json:"target_spawn_point_id"`
		} `json:"portals"`
		Interactables []struct {
			Kind  string `json:"kind"`
			NPCID string `json:"npc_id"`
		} `json:"interactables"`
	} `json:"layout"`
}

func readJSON(path string, v any) error {
	raw, err := os.ReadFile(path) //nolint:gosec // repository seed path
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, v); err != nil {
		return fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	return nil
}

func rel(dir, f string) string {
	r, err := filepath.Rel(dir, f)
	if err != nil {
		return f
	}
	return filepath.ToSlash(r)
}

func intersect(a, b []int) []int {
	var out []int
	for _, x := range a {
		if slices.Contains(b, x) {
			out = append(out, x)
		}
	}
	return out
}

func minus(a, b []int) []int {
	var out []int
	for _, x := range a {
		if !slices.Contains(b, x) {
			out = append(out, x)
		}
	}
	return out
}

func minusStr(a, b []string) []string {
	var out []string
	for _, x := range a {
		if !slices.Contains(b, x) {
			out = append(out, x)
		}
	}
	return out
}
