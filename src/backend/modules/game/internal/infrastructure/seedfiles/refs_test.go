package seedfiles

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var seedDir = filepath.Join("..", "..", "..", "seed")

// Every quest, mini-game, boss and item the world seed names (NPC dialogue actions and conditions, story chapter main
// quests and bosses, zone portals, NPCs and unlocks, level packages) exists in the seed, admits the grades that reach
// it and is assigned to the tenants that start the story — so give_quest / open_minigame never answer 404 on the
// seeded stack (live Godot run of F071 T048: Ông Số handed out quest …071111 and mini-game …071401, neither seeded).
func TestSeedReferencesResolve(t *testing.T) {
	problems, err := CheckReferences(seedDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range problems {
		t.Error(p)
	}
}

// The check itself catches each kind of broken reference (on one copy of the seed, each edit undone after its case).
func TestCheckReferencesCatchesBrokenSeed(t *testing.T) {
	const numbers15 = "world/npc_dialogues/mr_numbers.1-5.v1.json"
	const numbers69 = "world/npc_dialogues/mr_numbers.6-9.v1.json"
	cases := []struct {
		name, file, old, new, want string
	}{
		{"missing quest", numbers15, `"quest_id": "0193a5f4-6c1e-7b2a-9d1f-000000071111"`, `"quest_id": "0193a5f4-6c1e-7b2a-9d1f-0000000711ff"`,
			"give_quest quest 0193a5f4-6c1e-7b2a-9d1f-0000000711ff is not in the seed"},
		{"missing mini-game", numbers15, `"minigame_config_id": "01936b2e-7c4a-7d10-9a3e-5b1c2d3e5a01"`,
			`"minigame_config_id": "0193a5f4-6c1e-7b2a-9d1f-000000071401"`, "open_minigame 0193a5f4-6c1e-7b2a-9d1f-000000071401 is not a mini-game config"},
		{"mini-game of another grade", numbers15, `"grade_level_in": [`, `"grade_level_in": [1, `,
			"open_minigame 01936b2e-7c4a-7d10-9a3e-5b1c2d3e5a01 does not admit grades [1]"},
		{"quest of another grade", numbers69, `"quest_id": "0193a5f4-6c1e-7b2a-9d1f-000000071111"`, `"quest_id": "0193a5f4-6c1e-7b2a-9d1f-000000072001"`,
			"give_quest quest 0193a5f4-6c1e-7b2a-9d1f-000000072001 does not admit grades [6 7 8 9]"},
		{"chapter quest missing", "world/story_chapters.v1.json", `"0193a5f4-6c1e-7b2a-9d1f-000000071162"`, `"0193a5f4-6c1e-7b2a-9d1f-0000000711fe"`,
			"main quest 0193a5f4-6c1e-7b2a-9d1f-0000000711fe is not in the seed"},
		{"quest of another chapter", "world/story_chapters.v1.json", `"0193a5f4-6c1e-7b2a-9d1f-000000071162"`, `"0193a5f4-6c1e-7b2a-9d1f-000000071111"`,
			"belongs to chapter \"chapter.1.number_kingdom\""},
		{"quest not assigned", "story/assignments.v1.json", `"quest_id": "0193a5f4-6c1e-7b2a-9d1f-000000071111"`, `"quest_id": "0193a5f4-6c1e-7b2a-9d1f-0000000711fd"`,
			"quest 0193a5f4-6c1e-7b2a-9d1f-000000071111 is not assigned to"},
		{"missing emote", "world/npc_dialogues/buzzy.1-9.v1.json", `"emote_wave"`, `"emote_nope"`, "play_emote emote_nope is not an item"},
		{"portal to nowhere", "world/areas.v1.json", `"target_spawn_point_id": "main_hub.from_math"`, `"target_spawn_point_id": "main_hub.from_nowhere"`,
			"has no spawn point main_hub.from_nowhere"},
		{"missing prerequisite", "story/main.ch1.old_well.v1.json", `"0193a5f4-6c1e-7b2a-9d1f-000000071111"`, `"0193a5f4-6c1e-7b2a-9d1f-0000000711fc"`,
			"prerequisite quest 0193a5f4-6c1e-7b2a-9d1f-0000000711fc is not in the seed"},
	}
	dir := copySeed(t)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			edit(t, filepath.Join(dir, c.file), c.old, c.new)
			problems, err := CheckReferences(dir)
			if err != nil {
				t.Fatal(err)
			}
			if !contains(problems, c.want) {
				t.Fatalf("want %q in %v", c.want, problems)
			}
		})
	}
}

func copySeed(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "seed")
	if err := os.CopyFS(dir, os.DirFS(seedDir)); err != nil {
		t.Fatal(err)
	}
	return dir
}

func edit(t *testing.T, path, old, new string) {
	t.Helper()
	raw, err := os.ReadFile(path) //nolint:gosec // test copy
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), old) {
		t.Fatalf("%s has no %s", path, old)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(raw), old, new, 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.WriteFile(path, raw, 0o600); err != nil {
			t.Error(err)
		}
	})
}

func contains(problems []string, want string) bool {
	for _, p := range problems {
		if strings.Contains(p, want) {
			return true
		}
	}
	return false
}
