// Command routematrix builds the authorization test matrix from the merged public spec and checks that
// every implemented operation has its required authorization tests (F002 T049, F002-AC-28, NFR-SEC-006).
//
//	go run ./tools/routematrix gen     # write test/authz/matrix_gen.json
//	go run ./tools/routematrix check   # fail when matrix is stale or an implemented operation lacks tests
//
// Required cases: role_denied for every authenticated operation; cross_tenant (tenant A/B → 404) when
// the operation takes X-Tenant-Id or an id in its path. Here an operation is implemented when a non-test Go
// file has an httpx.Operation literal with that ID; every operation really mounted by pkg/module.Registry,
// however it is built, is checked by TestRouteMatrixCoversMountedOperations (cmd/internal/wiring, F002 T060)
// with the same library (package matrix). A test covers cases by calling
// authztest.Cover(t, "<operationId>", authztest.CrossTenant, authztest.RoleDenied) with literals.
// Facade operations (internal specs) are covered by facade tests (make test-contract), not here.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/tanguyen2020/eduworld-platform/src/backend/tools/routematrix/matrix"
)

func main() {
	root := "."
	specPath := filepath.Join("..", "..", "specs", "openapi", "eduworld-api.v1.yaml")
	if len(os.Args) < 2 || (os.Args[1] != "gen" && os.Args[1] != "check") {
		fmt.Fprintln(os.Stderr, "usage: routematrix gen|check")
		os.Exit(2)
	}
	if err := run(os.Args[1], root, specPath); err != nil {
		fmt.Fprintln(os.Stderr, "routematrix:", err)
		os.Exit(1)
	}
}

func run(cmd, root, specPath string) error {
	b, err := os.ReadFile(specPath)
	if err != nil {
		return err
	}
	m, err := matrix.Gen(b)
	if err != nil {
		return err
	}
	out, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	out = append(out, '\n')
	target := filepath.Join(root, matrix.MatrixFile)
	if cmd == "gen" {
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, out, 0o644)
	}
	var problems []string
	if cur, err := os.ReadFile(target); err != nil || !bytes.Equal(bytes.ReplaceAll(cur, []byte("\r\n"), []byte("\n")), out) {
		problems = append(problems, matrix.MatrixFile+" is stale: run `make gen`")
	}
	more, err := matrix.Check(m, root)
	if err != nil {
		return err
	}
	problems = append(problems, more...)
	for _, p := range problems {
		fmt.Println(p)
	}
	if len(problems) > 0 {
		return fmt.Errorf("%d problem(s)", len(problems))
	}
	fmt.Printf("routematrix: %d operations in the contract, 0 problems\n", len(m))
	return nil
}
