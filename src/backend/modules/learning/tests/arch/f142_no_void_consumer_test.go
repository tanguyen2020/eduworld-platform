// Package arch holds architecture tests of module learning that read the source tree.
package arch

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// F142-AC-22 (T031): a void of a match result never changes a learning record — module learning has no consumer of
// match.voided (no subject, no event type, no handler in its source), so the attempts, evidence and mastery written
// for the match stay as they were (ADR-0109).
func TestF142NoMatchVoidedConsumer(t *testing.T) {
	root := filepath.Join("..", "..")
	n := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "tests" || d.Name() == "ent" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		n++
		s := string(b)
		for _, bad := range []string{`"match.voided"`, "match_voided", "MatchVoided", "match_void"} {
			if strings.Contains(s, bad) {
				t.Errorf("%s mentions %s: module learning must not consume match.voided", path, bad)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if n < 50 {
		t.Fatalf("only %d files scanned", n)
	}
}
