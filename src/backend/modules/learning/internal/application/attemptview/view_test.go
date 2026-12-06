package attemptview

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/mathx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/question"
)

// F063-AC-17 (server side, F030-AC-08/AC-15, QUESTION_BANK §2): the answer feedback carries the lesson/learning material
// of the question's worked example after a wrong answer only; the option feedback is unchanged.
func TestAnswerFeedbackWorkedExample(t *testing.T) {
	lesson := uuid.MustParse("0f630000-0000-4000-8000-0000000000d1")
	opts := map[string]question.OptionFeedback{
		"o_a": {Feedback: json.RawMessage(`"Em đang cộng thay vì nhân."`)},
		"o_b": {Feedback: json.RawMessage(`"Đúng rồi."`)},
		"o_c": {MisconceptionTag: "add_for_mul"},
	}
	withRef := question.Feedback{Options: opts, WorkedExample: &question.WorkedExampleRef{ContentItemID: lesson, BlockID: "we_mul7"}}
	noRef := question.Feedback{Options: opts}

	cases := []struct {
		name     string
		fb       question.Feedback
		option   string
		wrong    bool
		wantNil  bool
		wantText string
		wantRef  *uuid.UUID
	}{
		{name: "wrong option with feedback and a worked example", fb: withRef, option: "o_a", wrong: true, wantText: "Em đang cộng thay vì nhân.", wantRef: &lesson},
		{name: "correct option: no worked example", fb: withRef, option: "o_b", wantText: "Đúng rồi."},
		{name: "wrong option without feedback text still points to the worked example", fb: withRef, option: "o_c", wrong: true, wantRef: &lesson},
		{name: "wrong answer of a type without options", fb: withRef, option: "", wrong: true, wantRef: &lesson},
		{name: "wrong answer, no worked example, no option feedback", fb: noRef, option: "o_c", wrong: true, wantNil: true},
		{name: "wrong option without a worked example", fb: noRef, option: "o_a", wrong: true, wantText: "Em đang cộng thay vì nhân."},
		{name: "correct answer without options", fb: withRef, option: "", wantNil: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := AnswerFeedback(tc.fb, tc.option, "vi", tc.wrong)
			if tc.wantNil {
				if got != nil {
					t.Fatalf("want nil, got %+v", *got)
				}
				return
			}
			if got == nil {
				t.Fatal("want a feedback, got nil")
			}
			if got.Text != tc.wantText || got.OptionID != tc.option {
				t.Fatalf("feedback %+v, want text %q option %q", *got, tc.wantText, tc.option)
			}
			switch {
			case tc.wantRef == nil && got.WorkedExampleRef != nil:
				t.Fatalf("unexpected worked_example_ref %s", got.WorkedExampleRef)
			case tc.wantRef != nil && (got.WorkedExampleRef == nil || *got.WorkedExampleRef != *tc.wantRef):
				t.Fatalf("worked_example_ref %v, want %s", got.WorkedExampleRef, tc.wantRef)
			}
		})
	}
}

// The AnswerFeedback JSON (learning.v1.yaml#/components/schemas/AnswerFeedback): worked_example_ref is the uuid of the
// lesson/learning material with its block_id (F149), omitted when there is none; text is always present.
func TestAnswerFeedbackJSON(t *testing.T) {
	lesson := uuid.MustParse("0f630000-0000-4000-8000-0000000000d1")
	fb := question.Feedback{WorkedExample: &question.WorkedExampleRef{ContentItemID: lesson, BlockID: "we_mul7"}}
	b, err := json.Marshal(AnswerFeedback(fb, "", "vi", true))
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `{"text":"","worked_example_ref":"0f630000-0000-4000-8000-0000000000d1","worked_example_block_id":"we_mul7"}` {
		t.Fatalf("json %s", b)
	}
	b, _ = json.Marshal(AnswerFeedback(question.Feedback{Options: map[string]question.OptionFeedback{"o_a": {Feedback: json.RawMessage(`"x"`)}}}, "o_a", "vi", true))
	if string(b) != `{"option_id":"o_a","text":"x"}` {
		t.Fatalf("json without ref %s", b)
	}
}

// F149-AC-06 (QUESTION_BANK §2): with worked_example_ref the feedback also names the block_id of the pinned question
// version; a correct answer or a question without a reference has neither.
func TestAnswerFeedbackWorkedExampleBlockID(t *testing.T) {
	lesson := uuid.MustParse("0f149000-0000-4000-8000-0000000000d1")
	opts := map[string]question.OptionFeedback{"o_a": {Feedback: json.RawMessage(`"Em đang cộng."`)}, "o_b": {Feedback: json.RawMessage(`"Đúng."`)}}
	withRef := question.Feedback{Options: opts, WorkedExample: &question.WorkedExampleRef{ContentItemID: lesson, BlockID: "we_mul7_add"}}
	if got := AnswerFeedback(withRef, "o_a", "vi", true); got == nil || got.WorkedExampleBlockID != "we_mul7_add" {
		t.Fatalf("wrong answer: %+v, want worked_example_block_id we_mul7_add", got)
	}
	if got := AnswerFeedback(withRef, "", "vi", true); got == nil || got.WorkedExampleBlockID != "we_mul7_add" {
		t.Fatalf("wrong answer without options: %+v", got)
	}
	if got := AnswerFeedback(withRef, "o_b", "vi", false); got == nil || got.WorkedExampleBlockID != "" {
		t.Fatalf("correct answer: %+v, want no block id", got)
	}
	if got := AnswerFeedback(question.Feedback{Options: opts}, "o_a", "vi", true); got == nil || got.WorkedExampleBlockID != "" {
		t.Fatalf("no reference: %+v, want no block id", got)
	}
	b, _ := json.Marshal(AnswerFeedback(withRef, "", "vi", true))
	if string(b) != `{"text":"","worked_example_ref":"0f149000-0000-4000-8000-0000000000d1","worked_example_block_id":"we_mul7_add"}` {
		t.Fatalf("json %s", b)
	}
}

// F063-AC-18 (ADR-0055 §5): the formulas of an option feedback (`\( … \)` in the text of the version) leave the text and
// come as AnswerFeedback.math_assets — svg_url + speech_text + display, in reading order, never the LaTeX; a feedback
// that is a formula alone is still a feedback.
func TestAnswerFeedbackMathAssets(t *testing.T) {
	sha := strings.Repeat("c", 64)
	url := func(key string) string { return "https://cdn.test/ew-media-public/" + key }
	formulas := mathx.Refs([]mathx.Rendered{{Latex: `\frac{3}{4}`, SVGAsset: mathx.Key(sha), SpeechText: "ba phần tư"}}, url)
	fb := question.Feedback{Formulas: formulas, Options: map[string]question.OptionFeedback{
		"o_a": {Feedback: jsonOf(map[string]string{"vi": `Đúng rồi: \(\frac{3}{4}\) là ba phần tư.`, "en": `Right: \(\frac{3}{4}\)`})},
		"o_b": {Feedback: jsonOf(`\[\frac{3}{4}\]`)},
	}}
	got := AnswerFeedback(fb, "o_a", "vi", false)
	if got == nil || got.Text != "Đúng rồi: là ba phần tư." || len(got.MathAssets) != 1 {
		t.Fatalf("feedback: %+v", got)
	}
	m := got.MathAssets[0]
	if m.MathID != sha || m.SHA256 != sha || m.SVGURL != url(mathx.Key(sha)) || m.SpeechText != "ba phần tư" || m.Display != mathx.DisplayInline {
		t.Fatalf("formula: %+v", m)
	}
	b, _ := json.Marshal(got)
	if strings.Contains(string(b), "frac") || strings.Contains(string(b), "latex") {
		t.Fatalf("LaTeX reached the client: %s", b)
	}
	if en := AnswerFeedback(fb, "o_a", "en", false); en == nil || en.Text != "Right:" || len(en.MathAssets) != 1 {
		t.Fatalf("en: %+v", en)
	}
	only := AnswerFeedback(fb, "o_b", "vi", false)
	if only == nil || only.Text != "" || len(only.MathAssets) != 1 || only.MathAssets[0].Display != mathx.DisplayBlock {
		t.Fatalf("formula only: %+v", only)
	}
	// Without a CDN signer there is no MathAssetRef (svg_url is required) and the formula still leaves the text.
	fb.Formulas = nil
	if got := AnswerFeedback(fb, "o_b", "vi", false); got != nil {
		t.Fatalf("no svg_url: %+v", got)
	}
}

func jsonOf(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}
