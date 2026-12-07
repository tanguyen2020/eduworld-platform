package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/routers"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
)

// formValueMax bounds a non-file part whose schema has no maxLength (a file part is never held in memory here).
const formValueMax = 64 << 10

// multipartSchema is the object schema of the multipart/form-data body of the operation, nil when it has none.
func multipartSchema(route *routers.Route) *openapi3.Schema {
	if route == nil || route.Operation == nil || route.Operation.RequestBody == nil || route.Operation.RequestBody.Value == nil {
		return nil
	}
	mt := route.Operation.RequestBody.Value.Content.Get("multipart/form-data")
	if mt == nil || mt.Schema == nil || mt.Schema.Value == nil {
		return nil
	}
	return mt.Schema.Value
}

// validateMultipart checks a multipart body against the object schema of the contract (ADR-0041, F002-AC-25) as the
// JSON validation does: a missing required part → REQUIRED, a value that breaks its property schema → INVALID or
// MAX_LENGTH (422 VALIDATION_FAILED), an unknown part → INVALID when additionalProperties is false. A file part
// (format binary) is streamed and counted, never copied; above its maxLength (bytes) → 413 MEDIA_TOO_LARGE.
// The body is read once into memory (already done by the idempotency middleware), capped by limit.
func validateMultipart(r *http.Request, schema *openapi3.Schema, boundary string, limit int64, required bool) error {
	if boundary == "" {
		return problem.New(problem.BadRequest, "a multipart body needs a boundary")
	}
	data, err := bufferBody(r, limit)
	if err != nil {
		return err
	}
	pe := problem.New(problem.ValidationFailed, "request validation failed")
	if len(data) == 0 {
		if required {
			pe.AddField("body", problem.SubRequired, "required")
			return pe
		}
		return nil
	}
	closed := schema.AdditionalProperties.Has != nil && !*schema.AdditionalProperties.Has
	seen := map[string]bool{}
	mr := multipart.NewReader(bytes.NewReader(data), boundary)
	for {
		p, err := mr.NextPart()
		if err == io.EOF { //nolint:errorlint // only a bare io.EOF is the final boundary; a wrapped one is a truncated body
			break
		}
		if err != nil {
			return formError(r, err)
		}
		if err := checkPart(r, p, schema, closed, seen, pe); err != nil {
			return err
		}
		_ = p.Close()
	}
	for _, name := range schema.Required {
		if !seen[name] {
			pe.AddField(name, problem.SubRequired, "required")
		}
	}
	if len(pe.Fields) > 0 {
		return pe
	}
	return nil
}

// checkPart validates one part; field violations go to pe, an unreadable or too large body is returned.
func checkPart(r *http.Request, p *multipart.Part, schema *openapi3.Schema, closed bool, seen map[string]bool, pe *problem.Error) error {
	name := p.FormName()
	ref := schema.Properties[name]
	if name == "" || ref == nil || ref.Value == nil {
		if closed {
			pe.AddField(orDefault(name, "body"), problem.SubInvalid, "unknown part")
		}
		_, err := io.Copy(io.Discard, p)
		return formReadError(r, err)
	}
	prop := ref.Value
	if seen[name] && !prop.Type.Is(openapi3.TypeArray) {
		pe.AddField(name, problem.SubInvalid, "repeated part")
	}
	seen[name] = true
	if prop.Type.Is(openapi3.TypeString) && prop.Format == "binary" {
		n, err := io.Copy(io.Discard, p)
		if err != nil {
			return formReadError(r, err)
		}
		if prop.MaxLength != nil && uint64(n) > *prop.MaxLength { //nolint:gosec // io.Copy never returns a negative count
			return problem.New(problem.MediaTooLarge, "the file is larger than this operation accepts")
		}
		return nil
	}
	maxBytes := int64(formValueMax)
	if prop.MaxLength != nil && *prop.MaxLength < formValueMax/utf8.UTFMax {
		maxBytes = int64(*prop.MaxLength) * utf8.UTFMax //nolint:gosec // bounded just above
	}
	raw, err := io.ReadAll(io.LimitReader(p, maxBytes+1))
	if err != nil {
		return formReadError(r, err)
	}
	if int64(len(raw)) > maxBytes {
		pe.AddField(name, problem.SubMaxLength, "too long")
		_, err := io.Copy(io.Discard, p)
		return formReadError(r, err)
	}
	v, ok := formValue(prop, raw)
	if !ok {
		pe.AddField(name, problem.SubInvalid, "invalid value")
		return nil
	}
	if err := prop.VisitJSON(v, openapi3.MultiErrors()); err != nil {
		bad := false
		collect(err, []string{name}, pe, &bad)
	}
	return nil
}

// formValue converts the text of a part to the JSON value its schema describes.
func formValue(s *openapi3.Schema, raw []byte) (any, bool) {
	text := string(raw)
	switch {
	case s.Type.Is(openapi3.TypeBoolean):
		b, err := strconv.ParseBool(strings.TrimSpace(text))
		return b, err == nil
	case s.Type.Is(openapi3.TypeInteger), s.Type.Is(openapi3.TypeNumber):
		f, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
		return f, err == nil
	case s.Type.Is(openapi3.TypeObject), s.Type.Is(openapi3.TypeArray):
		var v any
		return v, json.Unmarshal(raw, &v) == nil
	default:
		return text, utf8.ValidString(text)
	}
}

// formError maps a multipart read error: a body above the cap → tooLarge, anything else → 400 BAD_REQUEST.
func formError(r *http.Request, err error) error {
	var mbe *http.MaxBytesError
	if errors.As(err, &mbe) {
		return tooLarge(r)
	}
	return problem.New(problem.BadRequest, "unreadable multipart body")
}

func formReadError(r *http.Request, err error) error {
	if err == nil {
		return nil
	}
	return formError(r, err)
}
