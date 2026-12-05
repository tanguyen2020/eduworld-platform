//go:build integration

package integration

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/infrastructure/seedfiles"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/testkit"
)

// TestConsoleSeedFiles (F110, F111 DEV seed): the console seed of module game — the grade-3 two-phase party_optional boss,
// the collective_count co-op quest with an interdependent step of two roles, the festival of th-demo-a live from the
// run time — publishes through the real publish rules once its placeholders are replaced the way cmd/seed-content
// replaces them on a stack (learning ids, tenant id, "now±…" times); the boss assignments of the same file are the
// ones make seed-game writes.
func TestConsoleSeedFiles(t *testing.T) {
	ctx := context.Background()
	e := setup(ctx, t, envOpts{})
	e.publishWorld(ctx, t)
	root := filepath.Join(testkit.RepoRoot(t), "src", "backend", "modules", "game", "seed")
	economy, err := seedfiles.Economy(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.publish(ctx, t, economy, "seed economy"); err != nil {
		t.Fatal(err)
	}
	now := e.clock.Now().UTC().Truncate(time.Second)
	ids := strings.NewReplacer(
		"0193a5f4-6c1e-7b2a-9d1f-0000001100a1", bossActivityG3, // the DEV quiz of make seed-content
		"0193a5f4-6c1e-7b2a-9d1f-0000001100c1", clueMeasure, // the two DEV clue cards
		"0193a5f4-6c1e-7b2a-9d1f-0000001100c2", clueMap,
		"0193a5f4-6c1e-7b2a-9d1f-0000001100f1", e.tenantA.String(), // th-demo-a
		`"now-10m"`, `"`+now.Add(-10*time.Minute).Format(time.RFC3339)+`"`,
		`"now+14d"`, `"`+now.Add(14*24*time.Hour).Format(time.RFC3339)+`"`)
	var items []command.ContentItem
	for _, f := range []struct{ file, typ string }{
		{"boss.math.g3.dev_lantern_guardian.v1.json", write.ItemBoss},
		{"quest.math.g3.dev_lantern_coop.v1.json", write.ItemQuest},
		{"event.festival.dev_live_lanterns.v1.json", write.ItemEvent},
	} {
		raw, err := os.ReadFile(filepath.Join(root, "console", f.file)) //nolint:gosec // repository seed file
		if err != nil {
			t.Fatal(err)
		}
		s := ids.Replace(string(raw))
		if strings.Contains(s, `"now`) || strings.Contains(s, "-0000001100") {
			t.Fatalf("%s: placeholder left", f.file)
		}
		items = append(items, command.ContentItem{Type: f.typ, Payload: []byte(s)})
	}
	res, err := e.publish(ctx, t, items, "DEV console seed")
	if err != nil || res.Published != 3 {
		t.Fatalf("publish: %+v %#v", res, err)
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM game.boss_versions WHERE code = 'math.boss.dev_lantern_guardian'
		AND mode = 'party_optional' AND phase_count = 2 AND grade_levels @> '[3]'`); n != 1 {
		t.Fatalf("boss versions: %d", n)
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM game.event_runs WHERE status = 'scheduled' AND starts_at <= $1 AND ends_at > $1`, now); n != 1 {
		t.Fatalf("festival run covering now: %d", n)
	}
	bosses, err := seedfiles.BossAssignments(root)
	if err != nil || len(bosses) != 1 || bosses[0].QuestID != "0193a5f4-6c1e-7b2a-9d1f-000000110101" || bosses[0].Tenants[0] != "th-demo-a" {
		t.Fatalf("boss assignments %v %v", bosses, err)
	}
}
