//go:build integration

package main

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	tcexec "github.com/testcontainers/testcontainers-go/exec"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/testkit"
)

// fakeAtlasMarker is set only while TestRolePreflightOnExistingCluster runs; the child process re-executed as the
// atlas command (TestFakeAtlas) appends its arguments to that file instead of migrating.
const fakeAtlasMarker = "EW_TEST_FAKE_ATLAS_MARKER"

// TestFakeAtlas is not a test: it stands in for the atlas CLI when the test binary is re-executed by run().
func TestFakeAtlas(t *testing.T) {
	path := os.Getenv(fakeAtlasMarker)
	if path == "" {
		t.Skip("only runs as the fake atlas command")
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	args := os.Args
	for i, a := range args {
		if a == "--" {
			args = args[i+1:]
			break
		}
	}
	if _, err := f.WriteString(strings.Join(args, " ") + "\n"); err != nil {
		t.Fatal(err)
	}
}

// An existing cluster initialised before a role was added (learning_search_reader, ADR-0113): migrate fails before
// anything is applied and names the role and the bootstrap script; after rerunning 02-roles.sh it proceeds, and the
// real learning migrations (GRANTs to learning_search_reader included) apply.
func TestRolePreflightOnExistingCluster(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	defer cancel()
	cl := testkit.StartCluster(ctx, t, false)
	su := cl.DSN("postgres", "postgres")
	learningDSN := cl.ModuleDSN("learning", "migrator")
	getenv := func(k string) string {
		for _, m := range Modules {
			if k == "EW_DB_"+strings.ToUpper(m)+"_MIGRATOR_DSN" {
				return cl.ModuleDSN(m, "migrator")
			}
		}
		return ""
	}
	marker := filepath.Join(t.TempDir(), "atlas-calls")
	t.Setenv(fakeAtlasMarker, marker)
	fakeAtlas := os.Args[0] + " -test.run=^TestFakeAtlas$ --"
	root := filepath.Join(testkit.RepoRoot(t), "src", "backend")

	atlasCalls := func() []string {
		b, err := os.ReadFile(marker)
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			t.Fatal(err)
		}
		return strings.Split(strings.TrimSpace(string(b)), "\n")
	}
	assertNothingApplied := func(step string) {
		t.Helper()
		if calls := atlasCalls(); len(calls) != 0 {
			t.Fatalf("%s: atlas ran %v", step, calls)
		}
		if v, err := appliedVersion(ctx, learningDSN); err != nil || v != "" {
			t.Fatalf("%s: learning revision = %q, %v; want none", step, v, err)
		}
	}

	// A fresh cluster has every role: the preflight passes.
	if err := preflightRoles(ctx, "learning", learningDSN, lookupRoles); err != nil {
		t.Fatalf("fresh cluster preflight: %v", err)
	}

	// The cluster as it was before ADR-0113: no learning_search_reader.
	superExec(ctx, t, su, `DROP ROLE learning_search_reader`)
	for _, targets := range [][]string{{"learning"}, {"identity"}, Modules} {
		err := run(ctx, targets, root, fakeAtlas, getenv, lookupRoles)
		want := targets[0] + ": role preflight failed, nothing applied: missing cluster roles: learning_search_reader; " +
			"run deploy/postgres/init/02-roles.sh (idempotent) as superuser first"
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("run %v: error = %v, want %q", targets, err, want)
		}
	}
	assertNothingApplied("missing role")

	// The role exists but the migrator is not a member (cannot take over the SECURITY DEFINER function).
	superExec(ctx, t, su, `CREATE ROLE learning_search_reader NOLOGIN BYPASSRLS`)
	err := run(ctx, []string{"learning"}, root, fakeAtlas, getenv, lookupRoles)
	if err == nil || !strings.Contains(err.Error(),
		"missing role memberships: learning_migrator in learning_search_reader; run deploy/postgres/init/02-roles.sh") {
		t.Fatalf("membership missing: error = %v", err)
	}
	assertNothingApplied("missing membership")

	// The remedy: rerun the idempotent bootstrap as superuser.
	code, out, err := cl.Container.Exec(ctx, []string{"bash", "/docker-entrypoint-initdb.d/02-roles.sh"},
		tcexec.WithEnv([]string{"POSTGRES_USER=postgres", "EW_DB_ROLE_PASSWORD=" + testkit.Password}))
	if err != nil || code != 0 {
		b, _ := io.ReadAll(out)
		t.Fatalf("rerun 02-roles.sh: exit %d, %v: %s", code, err, b)
	}
	if err := run(ctx, []string{"learning"}, root, fakeAtlas, getenv, lookupRoles); err != nil {
		t.Fatalf("after bootstrap: %v", err)
	}
	calls := atlasCalls()
	if len(calls) != 1 || !strings.HasPrefix(calls[0], "migrate apply --dir file://") ||
		!strings.Contains(calls[0], "/modules/learning/migrations --url "+learningDSN) {
		t.Fatalf("after bootstrap: atlas calls = %v", calls)
	}

	// And the real learning migrations, GRANTs to the recreated role included, apply on this cluster.
	cl.Migrate(ctx, t, "learning")
	if v, err := appliedVersion(ctx, learningDSN); err != nil || v < "20270208000001" {
		t.Fatalf("learning revision after migrate = %q, %v", v, err)
	}
}

func superExec(ctx context.Context, t *testing.T, dsn, sql string) {
	t.Helper()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	if _, err := conn.Exec(ctx, sql); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}
