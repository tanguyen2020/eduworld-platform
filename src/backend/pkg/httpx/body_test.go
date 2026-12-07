package httpx_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/clock"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/idempotency"
)

// uploadSpec has a multipart upload above the default body cap (x-max-body-bytes) and a JSON operation without one.
const uploadSpec = `openapi: 3.1.0
info: { title: t, version: "1" }
paths:
  /uploads:
    post:
      operationId: upload
      x-max-body-bytes: 3145728
      requestBody:
        required: true
        content:
          multipart/form-data:
            schema:
              type: object
              required: [file]
              additionalProperties: false
              properties:
                file: { type: string, format: binary, maxLength: 2097152 }
                dry_run: { type: boolean, default: true }
                note: { type: string, maxLength: 4 }
      responses: { "202": { description: ok } }
  /uploads-idem:
    post:
      operationId: uploadIdem
      x-max-body-bytes: 3145728
      requestBody:
        required: true
        content:
          multipart/form-data:
            schema:
              type: object
              required: [file]
              properties:
                file: { type: string, format: binary }
      responses: { "202": { description: ok } }
  /notes:
    post:
      operationId: note
      requestBody:
        required: true
        content:
          application/json:
            schema: { type: object, properties: { text: { type: string, maxLength: 4000000 } } }
      responses: { "201": { description: ok } }
`

var (
	uploadOp = httpx.Operation{ID: "upload", Module: "identity", Method: http.MethodPost, Pattern: "/uploads", Public: true,
		Tenant: httpx.TenantNone, SuccessStatus: http.StatusAccepted}
	uploadIdemOp = httpx.Operation{ID: "uploadIdem", Module: "identity", Method: http.MethodPost, Pattern: "/uploads-idem", Public: true,
		Tenant: httpx.TenantNone, Idempotency: httpx.IdempotencyRequired, SuccessStatus: http.StatusAccepted,
		PublicIdempotencySubject: func([]byte) (uuid.UUID, error) { return uuid.New(), nil }}
	noteOp = httpx.Operation{ID: "note", Module: "identity", Method: http.MethodPost, Pattern: "/notes", Public: true,
		Tenant: httpx.TenantNone, SuccessStatus: http.StatusCreated}
)

func uploadServer(t *testing.T, h http.Handler, ops ...httpx.Operation) *httpx.Server {
	t.Helper()
	doc, err := openapi3.NewLoader().LoadFromData([]byte(uploadSpec))
	if err != nil {
		t.Fatal(err)
	}
	p := newIDP(t)
	// No database: only answers given before any store access are exercised here (the replay path runs in the
	// integration tests of importSchools).
	store := idempotency.NewStore(nil, 24*time.Hour, clock.System())
	s, err := httpx.NewServer(httpx.Deps{Auth: authCfg(p), Keys: noKeys{}, Resolver: &fakeResolver{}, Spec: doc, Idempotency: store})
	if err != nil {
		t.Fatal(err)
	}
	for _, op := range ops {
		if err := s.Handle(op, h); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

type formPart struct{ name, file, body string }

func multipartBody(t *testing.T, parts ...formPart) (string, []byte) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for _, p := range parts {
		var w io.Writer
		var err error
		if p.file != "" {
			w, err = mw.CreateFormFile(p.name, p.file)
		} else {
			w, err = mw.CreateFormField(p.name)
		}
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.WriteString(w, p.body)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	return mw.FormDataContentType(), buf.Bytes()
}

func send(s http.Handler, path, ctype string, body []byte, hdr map[string]string) (int, map[string]any, string) {
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", ctype)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out, rec.Body.String()
}

// sha of the file part the handler reads (the body reaches the handler intact after validation).
func fileSHA(w http.ResponseWriter, r *http.Request) {
	mr, err := r.MultipartReader()
	if err != nil {
		http.Error(w, err.Error(), http.StatusTeapot)
		return
	}
	for {
		p, err := mr.NextPart()
		if err != nil {
			break
		}
		if p.FormName() == "file" {
			h := sha256.New()
			_, _ = io.Copy(h, p)
			w.WriteHeader(http.StatusAccepted)
			_, _ = io.WriteString(w, `{"sha":"`+hex.EncodeToString(h.Sum(nil))+`"}`)
			return
		}
	}
	http.Error(w, "no file", http.StatusTeapot)
}

// x-max-body-bytes of the contract caps the body of its operation (above api_body_max = 1 MiB), the others keep the
// default; above the cap a file upload is 413 MEDIA_TOO_LARGE, a JSON body 400 BAD_REQUEST.
func TestBodyCapComesFromTheContract(t *testing.T) {
	s := uploadServer(t, http.HandlerFunc(fileSHA), uploadOp, noteOp)
	file := strings.Repeat("a,b,c\n", 300_000) // 1.8 MB: above api_body_max, below the file maxLength
	ctype, body := multipartBody(t, formPart{"file", "big.csv", file}, formPart{"dry_run", "", "false"})
	code, out, raw := send(s, "/api/v1/uploads", ctype, body, nil)
	sum := sha256.Sum256([]byte(file))
	if code != http.StatusAccepted || out["sha"] != hex.EncodeToString(sum[:]) {
		t.Fatalf("1.8 MB upload = %d %s", code, raw)
	}
	ctype, body = multipartBody(t, formPart{"file", "huge.csv", strings.Repeat("x", 3<<20)})
	if code, out, _ := send(s, "/api/v1/uploads", ctype, body, nil); code != http.StatusRequestEntityTooLarge || out["code"] != "MEDIA_TOO_LARGE" {
		t.Fatalf("above x-max-body-bytes = %d %v", code, out)
	}
	ctype, body = multipartBody(t, formPart{"file", "big.csv", strings.Repeat("x", 2<<20+1)})
	if code, out, _ := send(s, "/api/v1/uploads", ctype, body, nil); code != http.StatusRequestEntityTooLarge || out["code"] != "MEDIA_TOO_LARGE" {
		t.Fatalf("file above its maxLength = %d %v", code, out)
	}
	note, _ := json.Marshal(map[string]string{"text": strings.Repeat("x", 1<<20)})
	if code, out, _ := send(s, "/api/v1/notes", "application/json", note, nil); code != http.StatusBadRequest || out["code"] != "BAD_REQUEST" {
		t.Fatalf("JSON above api_body_max = %d %v", code, out)
	}
}

// The multipart body is validated against the object schema of the contract like a JSON body (422 per field).
func TestMultipartValidation(t *testing.T) {
	s := uploadServer(t, http.HandlerFunc(fileSHA), uploadOp)
	cases := []struct {
		name  string
		parts []formPart
		field string
		code  string
	}{
		{"missing file", []formPart{{"dry_run", "", "true"}}, "file", "REQUIRED"},
		{"dry_run not boolean", []formPart{{"file", "a.csv", "x"}, {"dry_run", "", "maybe"}}, "dry_run", "INVALID"},
		{"note too long", []formPart{{"file", "a.csv", "x"}, {"note", "", "12345"}}, "note", "MAX_LENGTH"},
		{"unknown part", []formPart{{"file", "a.csv", "x"}, {"other", "", "1"}}, "other", "INVALID"},
		{"repeated file", []formPart{{"file", "a.csv", "x"}, {"file", "b.csv", "y"}}, "file", "INVALID"},
	}
	for _, c := range cases {
		ctype, body := multipartBody(t, c.parts...)
		code, out, raw := send(s, "/api/v1/uploads", ctype, body, nil)
		if code != http.StatusUnprocessableEntity || !hasField(out, c.field, c.code) {
			t.Errorf("%s = %d %s", c.name, code, raw)
		}
	}
	ctype, body := multipartBody(t, formPart{"file", "a.csv", "x"})
	if code, out, _ := send(s, "/api/v1/uploads", ctype, body[:len(body)-12], nil); code != http.StatusBadRequest {
		t.Errorf("truncated multipart = %d %v", code, out)
	}
	if code, _, _ := send(s, "/api/v1/uploads", "multipart/form-data", body, nil); code != http.StatusBadRequest {
		t.Errorf("no boundary = %d", code)
	}
	if code, _, _ := send(s, "/api/v1/uploads", "application/json", []byte(`{}`), nil); code != http.StatusBadRequest {
		t.Errorf("JSON on a multipart operation = %d", code)
	}
}

func hasField(out map[string]any, field, code string) bool {
	list, _ := out["errors"].([]any)
	for _, e := range list {
		m, _ := e.(map[string]any)
		if m["field"] == field && m["code"] == code {
			return true
		}
	}
	return false
}

// The idempotency middleware reads the body once under the cap of the operation: above it → 413 before any store
// access; a malformed multipart body → 400 (its canonical hash cannot be computed).
func TestIdempotentUploadBodyChecks(t *testing.T) {
	s := uploadServer(t, http.HandlerFunc(fileSHA), uploadIdemOp)
	key := map[string]string{"Idempotency-Key": uuid.Must(uuid.NewV7()).String()}
	ctype, body := multipartBody(t, formPart{"file", "huge.csv", strings.Repeat("x", 3<<20)})
	if code, out, _ := send(s, "/api/v1/uploads-idem", ctype, body, key); code != http.StatusRequestEntityTooLarge {
		t.Fatalf("above x-max-body-bytes = %d %v", code, out)
	}
	ctype, body = multipartBody(t, formPart{"file", "a.csv", "x"})
	if code, out, _ := send(s, "/api/v1/uploads-idem", ctype, body[:len(body)-12], key); code != http.StatusBadRequest {
		t.Fatalf("truncated multipart = %d %v", code, out)
	}
}

// MaxBodyBytes has one source, the contract; ReplayHeaders needs an idempotent operation.
func TestBodyCapRegistration(t *testing.T) {
	doc, err := openapi3.NewLoader().LoadFromData([]byte(uploadSpec))
	if err != nil {
		t.Fatal(err)
	}
	s, err := httpx.NewServer(httpx.Deps{Auth: authCfg(newIDP(t)), Keys: noKeys{}, Resolver: &fakeResolver{}, Spec: doc})
	if err != nil {
		t.Fatal(err)
	}
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusAccepted) })
	op := uploadOp
	op.MaxBodyBytes = 1 << 20
	if err := s.Handle(op, ok); err == nil || !strings.Contains(err.Error(), "differs") {
		t.Fatalf("MaxBodyBytes different from x-max-body-bytes = %v", err)
	}
	op = noteOp
	op.MaxBodyBytes = 1 << 20
	if err := s.Handle(op, ok); err == nil || !strings.Contains(err.Error(), "not declared") {
		t.Fatalf("MaxBodyBytes without x-max-body-bytes = %v", err)
	}
	op = noteOp
	op.ReplayHeaders = func([]byte) http.Header { return nil }
	if err := s.Handle(op, ok); err == nil || !strings.Contains(err.Error(), "ReplayHeaders") {
		t.Fatalf("ReplayHeaders on a non-idempotent operation = %v", err)
	}
	op = uploadOp
	op.MaxBodyBytes = 3145728
	if err := s.Handle(op, ok); err != nil {
		t.Fatalf("MaxBodyBytes equal to x-max-body-bytes = %v", err)
	}
}
