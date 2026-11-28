package httpx_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/clock"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/idempotency"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
)

// A public operation may be idempotent only with PublicIdempotencySubject (F135 registerStudent): the record is keyed by a
// subject derived from the body, never by a missing token; a subject error is answered before any store access.
func TestPublicIdempotencyNeedsSubject(t *testing.T) {
	p := newIDP(t)
	store := idempotency.NewStore(nil, 24*time.Hour, clock.System())
	s, err := httpx.NewServer(httpx.Deps{Auth: authCfg(p), Keys: noKeys{}, Resolver: &fakeResolver{}, Idempotency: store})
	if err != nil {
		t.Fatal(err)
	}
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusCreated) })
	op := httpx.Operation{ID: "registerX", Module: "identity", Method: http.MethodPost, Pattern: "/auth/x/register", Public: true,
		Tenant: httpx.TenantNone, Idempotency: httpx.IdempotencyRequired, SuccessStatus: http.StatusCreated}
	if err := s.Handle(op, ok); err == nil {
		t.Fatal("public idempotent operation without PublicIdempotencySubject was mounted")
	}
	op.ID = "registerY"
	op.PublicIdempotencySubject = func(body []byte) (uuid.UUID, error) {
		if !strings.Contains(string(body), "device_id") {
			return uuid.Nil, problem.Invalid("device_id", problem.SubInvalid, "required")
		}
		return uuid.NewSHA1(uuid.NameSpaceOID, body), nil
	}
	if err := s.Handle(op, ok); err != nil {
		t.Fatal(err)
	}
	call := func(key, body string) int {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/x/register", strings.NewReader(body))
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, req)
		return rec.Code
	}
	if c := call("", `{}`); c != http.StatusPreconditionRequired {
		t.Fatalf("missing key = %d, want 428", c)
	}
	key := uuid.Must(uuid.NewV7()).String()
	if c := call(key, `{"x":1}`); c != http.StatusUnprocessableEntity {
		t.Fatalf("subject error = %d, want 422", c)
	}
}
