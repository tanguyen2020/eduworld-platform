package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strings"
	"testing"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	dir := filepath.Dir(file)
	for {
		if _, err := os.Stat(filepath.Join(dir, "AGENTS.md")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("repository root (AGENTS.md) not found")
		}
		dir = parent
	}
}

var (
	reCreateLoop   = regexp.MustCompile(`create_role\s+"\$\{m\}_([a-z_]+)"`)
	reCreateNamed  = regexp.MustCompile(`create_role\s+"?([a-z][a-z0-9_]*)"?\s`)
	reCreateRole   = regexp.MustCompile(`(?i)CREATE ROLE\s+"?([a-z][a-z0-9_]*)"?`)
	reGrantMember  = regexp.MustCompile(`(?m)^GRANT ([a-z][a-z0-9_]*) TO ([a-z]+)_migrator;`)
	reModulesArray = regexp.MustCompile(`(?m)^MODULES=\(([^)]*)\)`)
)

// scriptRoles returns the roles 02-roles.sh creates and, per module, the roles its migrator is granted membership of.
func scriptRoles(t *testing.T) (map[string]bool, map[string][]string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repoRoot(t), "deploy", "postgres", "init", "02-roles.sh"))
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	mods := reModulesArray.FindStringSubmatch(src)
	if mods == nil {
		t.Fatal("02-roles.sh: MODULES=(...) not found")
	}
	created := map[string]bool{}
	for _, s := range reCreateLoop.FindAllStringSubmatch(src, -1) {
		for _, m := range strings.Fields(mods[1]) {
			created[m+"_"+s[1]] = true
		}
	}
	for _, s := range reCreateNamed.FindAllStringSubmatch(src, -1) {
		created[s[1]] = true
	}
	for _, s := range reCreateRole.FindAllStringSubmatch(src, -1) {
		created[strings.ToLower(s[1])] = true
	}
	members := map[string][]string{}
	for _, s := range reGrantMember.FindAllStringSubmatch(src, -1) {
		members[s[2]] = append(members[s[2]], s[1])
	}
	return created, members
}

var (
	reLineComment  = regexp.MustCompile(`--[^\n]*`)
	reBlockComment = regexp.MustCompile(`(?s)/\*.*?\*/`)
	roleList       = `("?[a-z][a-z0-9_]*"?(?:\s*,\s*"?[a-z][a-z0-9_]*"?)*)`
	// Places where a statement names a role: grantees, new owner, default-privilege owner, policy roles, SET ROLE.
	roleRefs = []*regexp.Regexp{
		regexp.MustCompile(`\bgrant\s[^;]*?\bto\s+` + roleList),
		regexp.MustCompile(`\brevoke\s[^;]*?\bfrom\s+` + roleList),
		regexp.MustCompile(`\bowner\s+to\s+` + roleList),
		regexp.MustCompile(`\bfor\s+role\s+` + roleList),
		regexp.MustCompile(`\bcreate\s+policy\s[^;]*?\bto\s+` + roleList),
		regexp.MustCompile(`\bset\s+(?:local\s+|session\s+)?role\s+` + roleList),
	}
	// Built-in pseudo-roles and predefined roles that need no bootstrap.
	builtinRole = regexp.MustCompile(`^(public|current_user|current_role|session_user|pg_[a-z_]+)$`)
)

// migrationRoles returns the roles referenced by the module's migration files.
func migrationRoles(t *testing.T, module string) []string {
	t.Helper()
	dir := filepath.Join(repoRoot(t), "src", "backend", "modules", module, "migrations")
	files, err := filepath.Glob(filepath.Join(dir, "*.sql"))
	if err != nil || len(files) == 0 {
		t.Fatalf("%s: no migration files in %s (%v)", module, dir, err)
	}
	seen := map[string]bool{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		sql := strings.ToLower(reLineComment.ReplaceAllString(reBlockComment.ReplaceAllString(string(b), " "), " "))
		for _, re := range roleRefs {
			for _, m := range re.FindAllStringSubmatch(sql, -1) {
				for _, r := range strings.Split(m[1], ",") {
					r = strings.Trim(strings.TrimSpace(r), `"`)
					if !builtinRole.MatchString(r) {
						seen[r] = true
					}
				}
			}
		}
	}
	out := make([]string, 0, len(seen))
	for r := range seen {
		out = append(out, r)
	}
	sort.Strings(out)
	return out
}

// TestRequiredRolesMatchMigrationsAndRoleScript is the static CI guard: every role a migration references is in the
// preflight list of its module, every listed role (and migrator membership) is created by 02-roles.sh, and the list
// has no stale entry.
func TestRequiredRolesMatchMigrationsAndRoleScript(t *testing.T) {
	created, members := scriptRoles(t)
	if len(created) < len(Modules)*6 {
		t.Fatalf("02-roles.sh parse found only %d roles: %v", len(created), created)
	}
	if len(requiredRoles) != len(Modules) {
		t.Fatalf("requiredRoles has %d modules, want %d", len(requiredRoles), len(Modules))
	}
	for _, m := range Modules {
		listed := requiredRoles[m]
		refs := migrationRoles(t, m)
		if len(refs) == 0 {
			t.Errorf("%s: no role reference found in migrations (extractor broken?)", m)
		}
		for _, r := range refs {
			if !slices.Contains(listed, r) {
				t.Errorf("%s: migrations reference role %q, not in requiredRoles[%q] (cmd/migrate/roles.go)", m, r, m)
			}
		}
		for _, r := range listed {
			if !created[r] {
				t.Errorf("%s: required role %q is not created by deploy/postgres/init/02-roles.sh", m, r)
			}
			if !slices.Contains(refs, r) && !strings.HasPrefix(r, m+"_") {
				t.Errorf("%s: required role %q is neither referenced by the migrations nor a %s_* role", m, r, m)
			}
		}
		want := append([]string(nil), members[m]...)
		got := append([]string(nil), requiredMemberships[m]...)
		sort.Strings(want)
		sort.Strings(got)
		if !slices.Equal(want, got) {
			t.Errorf("%s: requiredMemberships = %v, 02-roles.sh grants %v to %s_migrator", m, got, want, m)
		}
		for _, r := range got {
			if !slices.Contains(listed, r) {
				t.Errorf("%s: membership role %q is not in requiredRoles", m, r)
			}
		}
	}
}

// The extractor must see the cases this guard exists for.
func TestMigrationRolesFindsBootstrapRoles(t *testing.T) {
	if refs := migrationRoles(t, "learning"); !slices.Contains(refs, "learning_search_reader") {
		t.Errorf("learning refs %v lack learning_search_reader", refs)
	}
	if refs := migrationRoles(t, "identity"); !slices.Contains(refs, "identity_membership_reader") {
		t.Errorf("identity refs %v lack identity_membership_reader", refs)
	}
	if refs := migrationRoles(t, "chat"); !slices.Contains(refs, "chat_purger") {
		t.Errorf("chat refs %v lack chat_purger", refs)
	}
}

func TestRoleStateError(t *testing.T) {
	if err := roleStateError("learning", roleState{}); err != nil {
		t.Fatalf("empty state: %v", err)
	}
	err := roleStateError("learning", roleState{Missing: []string{"learning_search_reader", "learning_dashboard"}})
	if err == nil {
		t.Fatal("missing roles: no error")
	}
	for _, want := range []string{"learning: role preflight failed, nothing applied",
		"missing cluster roles: learning_dashboard, learning_search_reader",
		"run deploy/postgres/init/02-roles.sh (idempotent) as superuser first"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q lacks %q", err, want)
		}
	}
	err = roleStateError("identity", roleState{NotMember: []membership{{"identity_migrator", "identity_membership_reader"}}})
	if err == nil || !strings.Contains(err.Error(), "missing role memberships: identity_migrator in identity_membership_reader") ||
		!strings.Contains(err.Error(), "02-roles.sh") {
		t.Errorf("membership error = %v", err)
	}
}

func TestClusterRequirementsCoverEveryModule(t *testing.T) {
	roles, members := clusterRequirements()
	for _, m := range Modules {
		for _, r := range requiredRoles[m] {
			if !slices.Contains(roles, r) {
				t.Errorf("cluster roles lack %q of %s", r, m)
			}
		}
	}
	if !slices.IsSorted(roles) || len(slices.Compact(slices.Clone(roles))) != len(roles) {
		t.Errorf("roles not sorted/unique: %v", roles)
	}
	want := []membership{{"identity_migrator", "identity_membership_reader"}, {"learning_migrator", "learning_search_reader"}}
	if !slices.Equal(members, want) {
		t.Errorf("memberships = %v, want %v", members, want)
	}
}

// The preflight runs once, over the first target's connection, for every module's roles: a missing learning role
// stops `--module=identity` (the first release job) and `--all` before any atlas runs (the atlas command here does
// not exist, so reaching it would fail with a different error).
func TestRunPreflightsClusterBeforeApplying(t *testing.T) {
	getenv := func(k string) string {
		if strings.HasSuffix(k, "_MIGRATOR_DSN") {
			return "postgres://unused/" + k
		}
		return ""
	}
	var looked []string
	lookup := func(_ context.Context, dsn string, roles []string, _ []membership) (roleState, error) {
		looked = append(looked, dsn)
		if slices.Contains(roles, "learning_search_reader") {
			return roleState{Missing: []string{"learning_search_reader"}}, nil
		}
		return roleState{}, nil
	}
	for _, targets := range [][]string{Modules, {"identity"}} {
		looked = nil
		err := run(context.Background(), targets, t.TempDir(), "atlas-must-not-run", getenv, lookup)
		if err == nil || !strings.Contains(err.Error(),
			"identity: role preflight failed, nothing applied: missing cluster roles: learning_search_reader") {
			t.Fatalf("run %v error = %v", targets, err)
		}
		if !slices.Equal(looked, []string{"postgres://unused/EW_DB_IDENTITY_MIGRATOR_DSN"}) {
			t.Errorf("run %v lookups = %v, want one on identity", targets, looked)
		}
	}

	boom := errors.New("connection refused")
	err := run(context.Background(), []string{"game"}, t.TempDir(), "atlas-must-not-run", getenv,
		func(context.Context, string, []string, []membership) (roleState, error) { return roleState{}, boom })
	if !errors.Is(err, boom) || !strings.Contains(err.Error(), "game: role preflight") {
		t.Errorf("lookup failure = %v", err)
	}

	err = run(context.Background(), []string{"chat"}, t.TempDir(), "atlas-must-not-run",
		func(string) string { return "" }, lookup)
	if err == nil || !strings.Contains(err.Error(), "EW_DB_CHAT_MIGRATOR_DSN") {
		t.Errorf("missing DSN = %v", err)
	}
}

func TestSelectModules(t *testing.T) {
	if got, err := selectModules("", true); err != nil || !slices.Equal(got, Modules) {
		t.Errorf("--all = %v, %v", got, err)
	}
	if got, err := selectModules("learning", false); err != nil || !slices.Equal(got, []string{"learning"}) {
		t.Errorf("--module=learning = %v, %v", got, err)
	}
	for _, c := range []struct {
		mod string
		all bool
	}{{"learning", true}, {"", false}, {"nope", false}} {
		if _, err := selectModules(c.mod, c.all); err == nil {
			t.Errorf("selectModules(%q, %v): no error", c.mod, c.all)
		}
	}
}
