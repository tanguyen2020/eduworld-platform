package query_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/dto"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/query"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/page"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
)

// fakeProvinces is a TEST DOUBLE of the catalog read model: it records the status filter it is asked for.
type fakeProvinces struct {
	read.OrgReadModel
	statuses []string
}

func (f *fakeProvinces) Provinces(_ context.Context, _, status string, _ *page.Cursor, _ int) ([]dto.Province, error) {
	f.statuses = append(f.statuses, status)
	return nil, nil
}

// F057-AC-12 and the contract of listProvinces: `status` defaults to active; `inactive` and `all` (every status, the
// province tab of the System Admin) need platform.catalog.write; any other value is 422.
func TestListProvincesStatus(t *testing.T) {
	codec, err := page.NewCodec([]byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatal(err)
	}
	admin, school := authztest.Platform("system_admin"), authztest.Staff(uuid.New(), "tenant_admin")
	for _, c := range []struct {
		name, status string
		p            authz.Principal
		want         string // status filter given to the read model
		code         problem.Code
	}{
		{"system admin, all", "all", admin, "", ""},
		{"system admin, inactive", "inactive", admin, "inactive", ""},
		{"system admin, default", "", admin, "active", ""},
		{"tenant user, active", "active", school, "active", ""},
		{"tenant user, default", "", school, "active", ""},
		{"tenant user, all", "all", school, "", problem.PermissionDenied},
		{"tenant user, inactive", "inactive", school, "", problem.PermissionDenied},
		{"unknown value", "former", admin, "", problem.ValidationFailed},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := &fakeProvinces{}
			_, err := query.Org{Model: m, Cursors: codec}.ListProvinces(authztest.Ctx(context.Background(), c.p), "VN", c.status, query.ListInput{})
			if c.code != "" {
				var pe *problem.Error
				if !errors.As(err, &pe) || pe.Code != c.code || len(m.statuses) != 0 {
					t.Fatalf("err = %v, reads = %v (want %s, no read)", err, m.statuses, c.code)
				}
				return
			}
			if err != nil || len(m.statuses) != 1 || m.statuses[0] != c.want {
				t.Fatalf("err = %v, filter = %q (want %q)", err, m.statuses, c.want)
			}
		})
	}
}
