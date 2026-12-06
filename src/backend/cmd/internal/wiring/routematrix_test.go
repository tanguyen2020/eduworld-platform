package wiring_test

import (
	"bufio"
	"context"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/tanguyen2020/eduworld-platform/src/backend/cmd/internal/wiring"
	"github.com/tanguyen2020/eduworld-platform/src/backend/tools/routematrix/matrix"
)

// uncoveredBaseline lists the mounted operations that existed without their authztest.Cover cases when the check
// moved to the real routes (F002 T060): debt to pay down, never to grow.
const uncoveredBaseline = "test/authz/uncovered_baseline.txt"

// F002 T060 (OQ F011-3, F002-AC-28): the role/tenant authorization matrix applies to every operation really mounted
// by pkg/module.Registry on core-api — not only to the httpx.Operation literals the command routematrix can parse —
// so the operations built with op(...) helpers (identity, game, chat, competition) are checked too. An operation
// lacking a required case fails unless it is in the baseline; a baseline entry that is now covered (or no longer
// mounted) fails too, so the baseline only shrinks.
func TestRouteMatrixCoversMountedOperations(t *testing.T) {
	r := registry(t, "core-api", "")
	c, err := wiring.ComposeCoreAPI(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}
	mounted := map[string]string{}
	for _, op := range c.Server.Operations() {
		mounted[op.ID] = op.Module
	}
	root := repoRoot(t)
	spec, err := os.ReadFile(filepath.Join(root, "specs", "openapi", "eduworld-api.v1.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	m, err := matrix.Gen(spec)
	if err != nil {
		t.Fatal(err)
	}
	backend := filepath.Join(root, "src", "backend")
	problems, err := matrix.CheckMounted(m, backend, mounted)
	if err != nil {
		t.Fatal(err)
	}
	baseline := readBaseline(t, filepath.Join(backend, uncoveredBaseline))
	failing := map[string]bool{}
	for _, p := range problems {
		id := problemOperation(p)
		failing[id] = true
		if !baseline[id] {
			t.Errorf("%s", p)
		}
	}
	var stale []string
	for id := range baseline {
		if !failing[id] {
			stale = append(stale, id)
		}
	}
	sort.Strings(stale)
	for _, id := range stale {
		t.Errorf("%s: operation %s is covered now (or no longer mounted): remove it from the baseline", uncoveredBaseline, id)
	}
	t.Logf("%d mounted operations, %d in the uncovered baseline", len(mounted), len(baseline))
}

// problemOperation extracts the operation id of a matrix problem ("...: operation <id> ...").
func problemOperation(p string) string {
	_, rest, ok := strings.Cut(p, ": operation ")
	if !ok {
		return p
	}
	id, _, _ := strings.Cut(rest, " ")
	return id
}

func readBaseline(t *testing.T, path string) map[string]bool {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	out := map[string]bool{}
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		id, _, _ := strings.Cut(line, " ")
		out[id] = true
	}
	if err := s.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}
