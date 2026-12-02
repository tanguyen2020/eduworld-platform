package contract

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/dto"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/preview"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/question"
)

// specSchemas loads the components of an OpenAPI file of specs/openapi (relative to it).
func specSchemas(t *testing.T, rel string) openapi3.Schemas {
	t.Helper()
	_, file, _, _ := runtime.Caller(0) // src/backend/modules/learning/tests/contract → repository root
	path := filepath.Join(filepath.Dir(file), "..", "..", "..", "..", "..", "..", "specs", "openapi", rel)
	loader := openapi3.NewLoader()
	loader.IsExternalRefsAllowed = true
	doc, err := loader.LoadFromFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return doc.Components.Schemas
}

// previewSession is a LearningPreviewSession built the way Preview.render does it (command/preview.go): the render of
// a question of the bank, the stem next to render_payload, both localized to the display language.
func previewSession(t *testing.T, typ question.Type) []byte {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	b, err := os.ReadFile(filepath.Join(filepath.Dir(file), "..", "..", "internal", "domain", "question", "testdata", "qb_examples", string(typ)+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Stem          json.RawMessage      `json:"stem"`
		RenderPayload json.RawMessage      `json:"render_payload"`
		AnswerKey     json.RawMessage      `json:"answer_key"`
		ScoringRule   question.ScoringRule `json:"scoring_rule"`
		MaxScore      float64              `json:"max_score"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	render, _, err := question.SplitFeedback(f.RenderPayload)
	if err != nil {
		t.Fatal(err)
	}
	c := question.Content{VersionID: uuid.New(), Type: typ, Stem: f.Stem, Render: render, AnswerKey: f.AnswerKey, Scoring: f.ScoringRule,
		MaxScore: f.MaxScore, Language: "vi"}
	r, _, err := question.Base().Render(c, 7)
	if err != nil {
		t.Fatal(err)
	}
	payload, _ := preview.Localize(r.Payload, "vi").(map[string]any)
	item := command.PreviewItem{Position: 1, QuestionVersionID: c.VersionID, Type: r.Type, Stem: preview.Localize(r.Stem, "vi"),
		RenderPayload: payload, MaxScore: r.MaxScore}
	out, err := json.Marshal(command.PreviewView{ID: uuid.New(), Items: []command.PreviewItem{item}})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// jsonKeys are the JSON keys of a struct value as encoding/json writes them.
func jsonKeys(t *testing.T, v any) []string {
	t.Helper()
	b, _ := json.Marshal(v)
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Contract drift of QuestionRender (2026-11-29, [Confirmed — owner "chốt hết"]): module learning sends the stem of a
// preview item next to render_payload (QUESTION_BANK §2: stem is its own field), so QuestionRender declares `stem` in
// the public bundle and in the module spec; every key the server writes — preview items (command.PreviewItem) and attempt
// items (dto.QuestionRenderView) — is a declared property, and a preview session of each base type validates against
// LearningPreviewSession.
func TestQuestionRenderDeclaresWhatTheServerSends(t *testing.T) {
	for _, rel := range []string{"eduworld-api.v1.yaml", filepath.Join("modules", "learning.v1.yaml")} {
		t.Run(rel, func(t *testing.T) {
			schemas := specSchemas(t, rel)
			qr, session := schemas["QuestionRender"], schemas["LearningPreviewSession"]
			if qr == nil || session == nil {
				t.Fatal("QuestionRender / LearningPreviewSession missing")
			}
			stem := qr.Value.Properties["stem"]
			if stem == nil {
				t.Fatal("QuestionRender does not declare stem, which module learning sends next to render_payload")
			}
			if stem.Value.MaxProps == nil || len(stem.Value.Required) == 0 || stem.Value.Required[0] != "blocks" {
				t.Errorf("stem is a richContent (maxProperties, required blocks): %+v", stem.Value)
			}
			for _, k := range append(jsonKeys(t, command.PreviewItem{}), jsonKeys(t, dto.QuestionRenderView{})...) {
				if qr.Value.Properties[k] == nil {
					t.Errorf("the server writes %q, QuestionRender does not declare it", k)
				}
			}
			for _, typ := range []question.Type{question.SingleChoice, question.MultipleChoice, question.TrueFalse, question.FillInBlank,
				question.Numeric, question.Matching, question.Ordering, question.DragDrop} {
				var doc any
				if err := json.Unmarshal(previewSession(t, typ), &doc); err != nil {
					t.Fatal(err)
				}
				if err := session.Value.VisitJSON(doc); err != nil {
					t.Errorf("%s: preview session does not validate against LearningPreviewSession: %v", typ, err)
				}
				items := doc.(map[string]any)["items"].([]any)
				if s, ok := items[0].(map[string]any)["stem"].(map[string]any); !ok || s["blocks"] == nil {
					t.Errorf("%s: the preview item carries no stem next to render_payload: %v", typ, items[0])
				}
			}
		})
	}
}
