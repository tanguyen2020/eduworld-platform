// Package arch holds architecture tests of module competition that read the source tree.
package arch

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// funcCalls parses the Go files of dir (no tests) and returns, per function or method name, the selector and identifier
// names it calls, plus the identifiers it references.
func funcCalls(t *testing.T, dir string) (calls map[string][]string, refs map[string][]string) {
	t.Helper()
	calls, refs = map[string][]string{}, map[string][]string{}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, e.Name()), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			name := fd.Name.Name
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.CallExpr:
					switch fn := x.Fun.(type) {
					case *ast.SelectorExpr:
						calls[name] = append(calls[name], fn.Sel.Name)
					case *ast.Ident:
						calls[name] = append(calls[name], fn.Name)
					}
				case *ast.Ident:
					refs[name] = append(refs[name], x.Name)
				}
				return true
			})
		}
	}
	return calls, refs
}

func callersOf(calls map[string][]string, callee string) []string {
	var out []string
	for fn, cs := range calls {
		if slices.Contains(cs, callee) {
			out = append(out, fn)
		}
	}
	slices.Sort(out)
	return out
}

// F142-AC-02 (T011): the consequences of a void — the approved state, the compensating Points entries (source
// match_void), the rating recompute jobs and the bracket note — are written by ApproveMatchVoid (command.Integrity
// .ApproveVoid) only. Signals and reviews never reach them; no other use case of the module writes them.
func TestF142OnlyApproveAppliesVoid(t *testing.T) {
	calls, refs := funcCalls(t, filepath.Join("..", "..", "internal", "application", "command"))
	if len(calls) < 50 {
		t.Fatalf("only %d functions scanned", len(calls))
	}
	want := map[string][]string{
		"InsertRecompute":  {"recomputes"},
		"recomputes":       {"ApproveVoid"},
		"InsertAnnotation": {"ApproveVoid"},
		"compensatePoints": {"ApproveVoid"},
		"Approve":          {"ApproveVoid"},
	}
	for callee, callers := range want {
		if got := callersOf(calls, callee); !slices.Equal(got, callers) {
			t.Errorf("%s is called by %v, want only %v", callee, got, callers)
		}
	}
	// The source match_void of the Points ledger is written by compensatePoints only (the events of ApproveVoid read it).
	var users []string
	for fn, ids := range refs {
		if slices.Contains(ids, "sourceMatchVoid") {
			users = append(users, fn)
		}
	}
	slices.Sort(users)
	if !slices.Equal(users, []string{"compensatePoints"}) {
		t.Errorf("sourceMatchVoid used by %v, want only compensatePoints", users)
	}
	// SaveVoid only in the decisions (approve, reject); OpenReviewFromSignals never touches a void.
	if got := callersOf(calls, "SaveVoid"); !slices.Equal(got, []string{"ApproveVoid", "RejectVoid"}) {
		t.Errorf("SaveVoid called by %v", got)
	}
	for _, forbidden := range []string{"SaveVoid", "InsertVoid", "InsertRecompute", "InsertAnnotation", "InsertPoints", "SaveRating"} {
		if slices.Contains(calls["OpenReviewFromSignals"], forbidden) {
			t.Errorf("OpenReviewFromSignals calls %s", forbidden)
		}
	}
}

var voidTableWrite = regexp.MustCompile(`(?is)\b(INSERT\s+INTO|UPDATE)\s+competition\.(match_voids|rating_recomputes|bracket_node_annotations)\b`)

// F142-AC-02 (T011): only the integrity store writes the void tables (no other repository of the module).
func TestF142VoidTablesWrittenByIntegrityStore(t *testing.T) {
	dir := filepath.Join("..", "..", "internal", "infrastructure", "persistence")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if voidTableWrite.Match(b) {
			seen++
			if e.Name() != "integrity.go" {
				t.Errorf("%s writes a void table", e.Name())
			}
		}
	}
	if seen != 1 {
		t.Fatalf("void table writers: %d", seen)
	}
}
