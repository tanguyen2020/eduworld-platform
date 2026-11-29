package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// F001 T055 (OQ F020-2, F020-AC-19): every modcall.Op call site whose Operation is a string literal — directly or
// through a helper returning modcall.Op — names an operation of the callee internal spec whose x-allowed-callers
// include the calling module. The fixture tree breaks the rule seven ways.
func TestOperationCallSites(t *testing.T) {
	dir := filepath.Join("testdata", "opcalls")
	ops, err := loadOperations(filepath.Join(dir, "specs"))
	if err != nil {
		t.Fatal(err)
	}
	got, st, err := OperationViolations(mp, dir, ops)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"cmd/internal/wiring/peers.go:21: createAttempt is not an operation of specs/openapi/modules/chat.internal.v1.yaml",
		"modules/game/internal/infrastructure/modules/learning.go:11: module game is not in x-allowed-callers of learning.executeTenantCloneStep",
		"modules/game/internal/infrastructure/modules/learning.go:12: noSuchOperation is not an operation of specs/openapi/modules/learning.internal.v1.yaml",
		"modules/game/internal/infrastructure/modules/learning.go:13: Caller \"competition\" differs from the owning module game",
		"modules/game/internal/infrastructure/modules/learning.go:24: module game is not in x-allowed-callers of learning.executeTenantCloneStep",
		"modules/game/internal/infrastructure/modules/learning.go:30: module game is not in x-allowed-callers of learning.executeTenantCloneStep",
		"modules/identity/internal/infrastructure/modules/gateway.go:23: module identity is not in x-allowed-callers of chat.screenText",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("violations:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if st.Checked != 16 || st.Unresolved != 1 || st.UnresolvedAt[0] != "modules/game/internal/infrastructure/modules/learning.go:25" {
		t.Fatalf("stats %+v, want 16 checked and 1 unresolved (bossOp(dynamic), learning.go:25)", st)
	}
}

func TestLoadOperations(t *testing.T) {
	ops, err := loadOperations(filepath.Join("testdata", "opcalls", "specs"))
	if err != nil {
		t.Fatal(err)
	}
	if c := ops["learning"]["executeTenantCloneStep"]; len(c) != 1 || c[0] != "identity" {
		t.Fatalf("executeTenantCloneStep callers %v", c)
	}
	if _, ok := ops["chat"]["createAttempt"]; ok {
		t.Fatal("createAttempt is not a chat operation")
	}
}
