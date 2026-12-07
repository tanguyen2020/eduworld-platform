package httpx

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"mime"
	"net/http"
	"strings"

	"github.com/getkin/kin-openapi/routers"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/idempotency"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
)

// DefaultMaxBodyBytes is api_body_max (CONFIG_DEFAULTS, API_DESIGN §6): the largest request body core-api reads for
// an operation that declares no x-max-body-bytes. It matches the largest body_max of the gateway routes that serve
// JSON (1 MB); an upload above it must declare its own cap in the contract.
const DefaultMaxBodyBytes int64 = 1 << 20

// ExtMaxBodyBytes is the OpenAPI extension that declares Operation.MaxBodyBytes: the request body cap of one operation
// (e.g. importSchools: csv_import_max + the multipart envelope). check-routes.mjs checks that the gateway route
// serving the operation lets that many bytes through.
const ExtMaxBodyBytes = "x-max-body-bytes"

// maxBodyBytes is the body cap of op (DefaultMaxBodyBytes when not declared).
func maxBodyBytes(op Operation) int64 {
	if op.MaxBodyBytes > 0 {
		return op.MaxBodyBytes
	}
	return DefaultMaxBodyBytes
}

// specMaxBody reads x-max-body-bytes of the spec operation: it fills Operation.MaxBodyBytes when the registration
// leaves it 0, and must match it otherwise (one source: the contract).
func specMaxBody(op Operation, route *routers.Route) (Operation, error) {
	raw, ok := route.Operation.Extensions[ExtMaxBodyBytes]
	if !ok {
		if op.MaxBodyBytes != 0 {
			return op, fmt.Errorf("httpx: operation %s: MaxBodyBytes %d is not declared as %s in the spec", op.ID, op.MaxBodyBytes, ExtMaxBodyBytes)
		}
		return op, nil
	}
	var n int64
	switch v := raw.(type) {
	case float64:
		if v != math.Trunc(v) || v > math.MaxInt64 {
			return op, fmt.Errorf("httpx: operation %s: %s must be an integer", op.ID, ExtMaxBodyBytes)
		}
		n = int64(v)
	case int:
		n = int64(v)
	case int64:
		n = v
	default:
		return op, fmt.Errorf("httpx: operation %s: %s must be an integer, got %T", op.ID, ExtMaxBodyBytes, raw)
	}
	switch {
	case n <= 0:
		return op, fmt.Errorf("httpx: operation %s: %s must be positive", op.ID, ExtMaxBodyBytes)
	case op.MaxBodyBytes != 0 && op.MaxBodyBytes != n:
		return op, fmt.Errorf("httpx: operation %s: MaxBodyBytes %d differs from %s %d of the spec", op.ID, op.MaxBodyBytes, ExtMaxBodyBytes, n)
	}
	op.MaxBodyBytes = n
	return op, nil
}

// limitBody caps the request body of an operation (http.MaxBytesReader): a read past the cap fails, and the
// middleware or handler reading it answers (tooLarge).
func limitBody(limit int64, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Body != nil && r.Body != http.NoBody {
			r.Body = http.MaxBytesReader(w, r.Body, limit)
		}
		next.ServeHTTP(w, r)
	})
}

// multipartBoundary returns the boundary of a multipart Content-Type ("" for any other body).
func multipartBoundary(contentType string) (string, bool) {
	mt, params, err := mime.ParseMediaType(contentType)
	if err != nil || !strings.HasPrefix(mt, "multipart/") {
		return "", false
	}
	return params["boundary"], true
}

// tooLarge is the answer to a body above the cap of its operation: 413 MEDIA_TOO_LARGE for a file upload
// (multipart, the contract declares 413), 400 BAD_REQUEST for any other body.
func tooLarge(r *http.Request) error {
	if _, ok := multipartBoundary(r.Header.Get("Content-Type")); ok {
		return problem.New(problem.MediaTooLarge, "the request body is larger than this operation accepts")
	}
	return problem.New(problem.BadRequest, "request body too large or unreadable")
}

// bufferedBody is a request body read once into memory by bufferBody.
type bufferedBody struct {
	*bytes.Reader
	data []byte
}

func (bufferedBody) Close() error { return nil }

// bufferBody reads the whole (capped) body once and makes it readable again: r.Body for the handler, and the same
// bytes for the next readers (canonical hash, multipart validation), which stream them without a copy. The buffer is
// sized from Content-Length when it is known and within the cap (no regrowth copies of a 10 MB upload). A body already
// buffered is returned as is.
func bufferBody(r *http.Request, limit int64) ([]byte, error) {
	if b, ok := r.Body.(*bufferedBody); ok {
		return b.data, nil
	}
	if r.Body == nil || r.Body == http.NoBody {
		return nil, nil
	}
	size := int64(bytes.MinRead)
	if r.ContentLength > 0 && r.ContentLength <= limit {
		size = r.ContentLength + bytes.MinRead // ReadFrom keeps MinRead free for the read that sees EOF
	}
	buf := bytes.NewBuffer(make([]byte, 0, size))
	_, err := buf.ReadFrom(io.LimitReader(r.Body, limit+1))
	body := buf.Bytes()
	var mbe *http.MaxBytesError
	switch {
	case errors.As(err, &mbe) || int64(len(body)) > limit:
		return nil, tooLarge(r)
	case err != nil:
		return nil, problem.New(problem.BadRequest, "request body too large or unreadable")
	}
	r.Body = &bufferedBody{Reader: bytes.NewReader(body), data: body}
	r.ContentLength = int64(len(body))
	return body, nil
}

// requestHash is the hash of an idempotent request body: the canonical multipart hash (boundary-independent, a browser
// retry draws a new boundary) for a multipart body, the canonical JSON hash otherwise (idempotency.Hash).
func requestHash(r *http.Request, body []byte) ([32]byte, error) {
	boundary, ok := multipartBoundary(r.Header.Get("Content-Type"))
	if !ok {
		return idempotency.Hash(body), nil
	}
	h, err := idempotency.HashMultipart(bytes.NewReader(body), boundary)
	if err != nil {
		return h, problem.New(problem.BadRequest, "unreadable multipart body").Wrap(err)
	}
	return h, nil
}
