package contract

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// F135-AC-27 (TC-AUTH-102, TC-CHAT-047): a self-registered student has exactly the features of every common-tenant student —
// no code path may read the account source to grant or restrict a feature. account_source is allowed only in module
// identity's admin read path (lists, evidence) and its writers; every other module, and every feature package of identity
// (chat policy, game login, bootstrap, settings…), must not mention it.
func TestAccountSourceOnlyInAdminPaths(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	backend := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	allowed := []string{
		"modules/identity/ent/",        // generated client + schema
		"modules/identity/migrations/", // column + backfill
		"modules/identity/tests/",      // tests
		"modules/identity/internal/application/dto/org.go",
		"modules/identity/internal/application/port/read/",
		"modules/identity/internal/application/port/write/ports.go",
		"modules/identity/internal/application/query/school_scope.go",
		"modules/identity/internal/application/query/platform_users.go",
		"modules/identity/internal/application/command/self_registration.go",
		"modules/identity/internal/application/command/common_tenant.go",
		"modules/identity/internal/infrastructure/persistence/read/grade_students.go",
		"modules/identity/internal/infrastructure/persistence/read/platform_users.go",
		"modules/identity/internal/infrastructure/persistence/write/account_repo.go",
		"modules/identity/internal/presentation/http/handlers.go",
		"modules/identity/internal/presentation/http/platform_users.go",
	}
	var offenders []string
	err := filepath.WalkDir(filepath.Join(backend, "modules"), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") {
			return err
		}
		rel, _ := filepath.Rel(backend, p)
		rel = filepath.ToSlash(rel)
		for _, a := range allowed {
			if strings.HasPrefix(rel, a) {
				return nil
			}
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		s := string(b)
		if strings.Contains(s, "account_source") || strings.Contains(s, "AccountSource") {
			offenders = append(offenders, rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(offenders) > 0 {
		t.Fatalf("account source read outside the admin paths of module identity (F135-AC-27): %v", offenders)
	}
}
