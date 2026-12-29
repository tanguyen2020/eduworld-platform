package contract

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
)

// clearable are the optional fields a draft merge patch may clear with null (QuestionAuthoringPatch, F053 Clarifications
// 2026-12-10); the backend already clears them (command.QuestionFields.apply, persistence ClearX).
var clearable = []string{"explanation", "hints", "worked_example_ref", "audio_exempt_reason", "min_response_ms", "change_note"}

const questionPatchPath = "/cms/learning/questions/{question_id}/versions/{version}"

func patchRoute(t *testing.T, doc *openapi3.T) *routers.Route {
	t.Helper()
	item := doc.Paths.Find(questionPatchPath)
	if item == nil || item.Patch == nil || item.Patch.OperationID != "updateQuestionDraft" {
		t.Fatalf("updateQuestionDraft is not PATCH %s", questionPatchPath)
	}
	return &routers.Route{Spec: doc, Path: questionPatchPath, PathItem: item, Method: http.MethodPatch, Operation: item.Patch}
}

// validatePatch runs the request validation of the httpx chain (openapi3filter, as pkg/httpx validate) on a draft patch.
func validatePatch(t *testing.T, route *routers.Route, body map[string]any) error {
	t.Helper()
	b, _ := json.Marshal(body)
	r := httptest.NewRequest(http.MethodPatch, "/api/v1/cms/learning/questions/0b9d1f0e-5f43-4c1e-9a55-2f6f0c2a7a10/versions/1", bytes.NewReader(b))
	r.Header.Set("Content-Type", "application/merge-patch+json")
	r.Header.Set("If-Match", `W/"1"`)
	return openapi3filter.ValidateRequest(context.Background(), &openapi3filter.RequestValidationInput{
		Request:    r,
		PathParams: map[string]string{"question_id": "0b9d1f0e-5f43-4c1e-9a55-2f6f0c2a7a10", "version": "1"},
		Route:      route,
		Options:    &openapi3filter.Options{AuthenticationFunc: openapi3filter.NoopAuthenticationFunc, MultiError: true},
	})
}

// F053 bug "a saved optional field cannot be cleared": updateQuestionDraft is a JSON merge patch (RFC 7396) whose body
// accepts null on the clearable optional fields, and only there; createQuestion keeps the null-free input.
func TestQuestionDraftPatchClearsOptionalFields(t *testing.T) {
	doc := spec(t)
	if err := doc.Validate(context.Background()); err != nil {
		t.Fatalf("spec: %v", err)
	}
	route := patchRoute(t, doc)
	for _, f := range clearable {
		if err := validatePatch(t, route, map[string]any{f: nil}); err != nil {
			t.Errorf("%s: null refused: %v", f, err)
		}
	}
	all := map[string]any{}
	for _, f := range clearable {
		all[f] = nil
	}
	if err := validatePatch(t, route, all); err != nil {
		t.Errorf("every clearable field null: %v", err)
	}
	for _, f := range []string{"subject_id", "topic_id", "curriculum_version_id", "difficulty", "grade_levels", "type", "stem", "tags"} {
		if err := validatePatch(t, route, map[string]any{f: nil}); err == nil {
			t.Errorf("%s: null accepted, the field is required for a question", f)
		}
	}
	// the values keep the limits of QuestionAuthoringInput
	if err := validatePatch(t, route, map[string]any{"change_note": string(bytes.Repeat([]byte("x"), 501))}); err == nil {
		t.Error("change_note of 501 characters accepted")
	}
	if err := validatePatch(t, route, map[string]any{"min_response_ms": -1}); err == nil {
		t.Error("min_response_ms -1 accepted")
	}
	if err := validatePatch(t, route, map[string]any{"explanation": map[string]any{"blocks": []any{}}, "change_note": "sửa"}); err != nil {
		t.Errorf("values refused: %v", err)
	}
}

// QuestionAuthoringPatch mirrors QuestionAuthoringInput (R33: the patch is the input with null on the clearable fields):
// same property names, and every other property has the same schema.
func TestQuestionAuthoringPatchMirrorsInput(t *testing.T) {
	doc := spec(t)
	in := doc.Components.Schemas["QuestionAuthoringInput"].Value
	patch := doc.Components.Schemas["QuestionAuthoringPatch"].Value
	if in == nil || patch == nil {
		t.Fatal("QuestionAuthoringInput or QuestionAuthoringPatch missing")
	}
	names := func(s *openapi3.Schema) []string {
		var out []string
		for k := range s.Properties {
			out = append(out, k)
		}
		slices.Sort(out)
		return out
	}
	if a, b := names(in), names(patch); !slices.Equal(a, b) {
		t.Fatalf("properties differ:\ninput %v\npatch %v", a, b)
	}
	for k, p := range patch.Properties {
		ip := in.Properties[k]
		if slices.Contains(clearable, k) {
			if !p.Value.Type.Includes("null") || ip.Value.Type.Includes("null") {
				t.Errorf("%s: patch must add null (patch %v, input %v)", k, p.Value.Type, ip.Value.Type)
			}
			continue
		}
		a, _ := json.Marshal(ip)
		b, _ := json.Marshal(p)
		if !bytes.Equal(a, b) {
			t.Errorf("%s differs from QuestionAuthoringInput:\ninput %s\npatch %s", k, a, b)
		}
	}
	// the response and createQuestion stay null-free
	create := doc.Paths.Find("/cms/learning/questions").Post.RequestBody.Value.Content.Get("application/json").Schema.Ref
	if create != "#/components/schemas/QuestionAuthoringInput" {
		t.Errorf("createQuestion body is %s", create)
	}
}
