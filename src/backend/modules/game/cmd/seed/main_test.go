package main

import (
	"os"
	"strings"
	"testing"
)

// F145-AC-14 (T018): make seed-game writes no boss assignment any more — the console bosses are assigned by make
// seed-game-content through the System Admin API (assignToTenants resource_type boss, ADR-0029), so this command neither
// reads boss_assignments nor assigns ItemBoss through the seed use case.
func TestSeedGameAssignsNoBoss(t *testing.T) {
	src, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"BossAssignments(", "ItemBoss"} {
		if strings.Contains(string(src), s) {
			t.Errorf("cmd/seed still uses %s: boss assignments go through the System Admin API (F145)", s)
		}
	}
}
