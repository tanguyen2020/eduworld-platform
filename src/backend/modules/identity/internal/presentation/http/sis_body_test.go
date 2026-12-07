package http

import (
	"context"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx"
)

// The body cap of importSchools comes from the contract (x-max-body-bytes, enforced by httpx before the handler):
// it must be csv_import_max + the multipart envelope the handler allows, or a 10 MB file is refused before the
// handler (or the handler lets through what httpx never reads).
func TestSchoolImportBodyCapMatchesTheContract(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	spec, err := httpx.LoadSpec(context.Background(), filepath.Join(filepath.Dir(file), "..", "..", "..", "..", "..", "..", "..",
		"specs", "openapi", "eduworld-api.v1.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	item := spec.Paths.Find("/admin/schools:import")
	if item == nil || item.Post == nil {
		t.Fatal("importSchools is not in the spec")
	}
	got, ok := item.Post.Extensions[httpx.ExtMaxBodyBytes].(float64)
	if want := command.SchoolImportMaxBytes + multipartOverhead; !ok || int64(got) != int64(want) {
		t.Fatalf("%s of importSchools = %v, want csv_import_max + envelope = %d", httpx.ExtMaxBodyBytes, item.Post.Extensions[httpx.ExtMaxBodyBytes], want)
	}
	if h := item.Post.Responses.Status(202).Value.Headers["Location"]; h == nil {
		t.Fatal("the 202 of importSchools does not declare Location")
	}
}

// A replayed importSchools answer carries the Location of the job, as the first one (the record keeps only the body).
func TestSchoolImportReplayHeaders(t *testing.T) {
	id := uuid.New()
	h := schoolImportReplayHeaders([]byte(`{"import_id":"` + id.String() + `","status":"queued"}`))
	if got := h.Get("Location"); got != "/api/v1/admin/school-imports/"+id.String() {
		t.Fatalf("Location = %q", got)
	}
	if h := schoolImportReplayHeaders([]byte(`{"code":"X"}`)); h != nil {
		t.Fatalf("a body without import_id gave %v", h)
	}
	if Operations["importSchools"].ReplayHeaders == nil {
		t.Fatal("importSchools has no ReplayHeaders")
	}
}
