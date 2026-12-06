//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/infrastructure/seedfiles"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/testkit"
)

const (
	questNumberBridge = "0193a5f4-6c1e-7b2a-9d1f-000000071111"
	questOldWell      = "0193a5f4-6c1e-7b2a-9d1f-000000071112"
)

// The DEV main quests of story chapters 1–6 (seed/story) pass the quest publish checks against the world seed (schema,
// NPCs, areas, discoveries) and run again unchanged; Mr. Numbers hands out the chapter-1 quest to grade 3 and grade 7
// (both dialogues give_quest …071111 — the live Godot run of F071 T048 got 404 on it and on mini-game …071401), the
// chained quest waits for it, a chapter-4 quest of the history zone (grades 4–9) stays hidden from grade 3.
func TestStorySeedQuests(t *testing.T) {
	ctx := context.Background()
	e := setup(ctx, t, envOpts{})
	e.publishWorld(ctx, t)
	items, err := seedfiles.StoryQuests(filepath.Join(testkit.RepoRoot(t), "src", "backend", "modules", "game", "seed"))
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 12 {
		t.Fatalf("story quests: %d", len(items))
	}
	e.publishQuests(ctx, t, items, e.tenantA)
	if again, err := e.publish(ctx, t, items, "seed again"); err != nil || again.Published != 0 || again.Unchanged != 12 {
		t.Fatalf("seed again: %+v %v", again, err)
	}
	an := e.newStudent(ctx, t, e.tenantA, e.schoolA, "active") // grade 3
	dung := e.newStudent(ctx, t, e.tenantA, e.schoolA, "active")
	e.setGrade(ctx, t, dung, 7)
	for _, s := range []student{an, dung} {
		d := e.dialogue(t, s, "npc.mr_numbers", "")
		if d.status != http.StatusOK || !strings.Contains(d.raw, questNumberBridge) || strings.Contains(d.raw, "000000071401") {
			t.Fatalf("dialogue of Mr. Numbers: %d %s", d.status, d.raw)
		}
		r := e.accept(t, s, e.gtoken(s), questNumberBridge, "")
		if r.status != http.StatusOK || r.body["status"] != "active" || stepStatus(r, "meet_mr_numbers") != "active" {
			t.Fatalf("give_quest of Mr. Numbers: %d %s", r.status, r.raw)
		}
	}
	if r := e.accept(t, an, e.gtoken(an), questOldWell, ""); r.status != http.StatusForbidden || !strings.Contains(r.raw, questNumberBridge) {
		t.Fatalf("chained quest before the first: %d %s", r.status, r.raw)
	}
	if r := e.accept(t, an, e.gtoken(an), "0193a5f4-6c1e-7b2a-9d1f-000000071141", ""); r.status != http.StatusNotFound {
		t.Fatalf("history quest for grade 3: %d %s", r.status, r.raw)
	}
	var names []string
	for _, it := range items {
		var m struct {
			Name map[string]string `json:"name"`
		}
		_ = json.Unmarshal(it.Payload, &m)
		if !strings.HasPrefix(m.Name["vi"], "[DEV] ") || !strings.HasPrefix(m.Name["en"], "[DEV] ") {
			names = append(names, m.Name["vi"])
		}
	}
	if len(names) > 0 {
		t.Fatalf("story quests without [DEV] (R17): %v", names)
	}
}
