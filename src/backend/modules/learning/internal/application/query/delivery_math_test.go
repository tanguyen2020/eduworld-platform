package query

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/mathx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/question"
)

type directSession struct{}

func (directSession) Read(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

// deliverable is a fake read.DeliveryReader serving the render data of fixed versions (other methods panic).
type deliverable struct {
	read.DeliveryReader
	cs  []question.Content
	exp json.RawMessage
	fb  question.Feedback
}

func (d deliverable) Deliverable(context.Context, []uuid.UUID) ([]question.Content, error) {
	return d.cs, nil
}

// F063-AC-18 (live run 2026-12-06, quickstart step 3): the formulas of a delivered question — stem and options — carry
// the absolute CDN URL of their SVG (svg_url, ew-media-public) next to math_ref; the LaTeX never reaches the client.
func TestDeliveryRenderMathSVGURL(t *testing.T) {
	stemKey := mathx.Key(strings.Repeat("d", 64))
	optKey := mathx.Key(strings.Repeat("e", 64))
	c := question.Content{VersionID: uuid.New(), Type: question.SingleChoice, MaxScore: 1, Language: "vi",
		Stem: json.RawMessage(`{"blocks":[{"type":"paragraph","text":"Tính"},{"type":"math","latex":"\\frac{3}{4}"}]}`),
		Render: json.RawMessage(`{"options":[{"id":"o_a","content":{"blocks":[{"type":"math","latex":"\\frac{1}{2}"}]}},` +
			`{"id":"o_b","content":{"blocks":[{"type":"paragraph","text":"6"}]}}],"shuffle_options":false}`),
		Scoring: question.ScoringRule{Mode: question.ModeAllOrNothing},
		MathAssets: []question.MathAsset{{Latex: `\frac{3}{4}`, SVGAsset: stemKey, SpeechText: "ba phần tư"},
			{Latex: `\frac{1}{2}`, SVGAsset: optKey, SpeechText: "một phần hai"}}}
	d := Delivery{Session: directSession{}, Reader: deliverable{cs: []question.Content{c}}, Registry: question.Base(),
		MathURL: func(key string) string { return "https://cdn.test/ew-media-public/" + key }}
	out, _, err := d.Render(context.Background(), []uuid.UUID{c.VersionID}, 7)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(map[string]any{"stem": out[0].Stem, "payload": out[0].Payload})
	for _, key := range []string{stemKey, optKey} {
		if !strings.Contains(string(b), `"svg_url":"https://cdn.test/ew-media-public/`+key+`"`) {
			t.Errorf("no svg_url for %s: %s", key, b)
		}
	}
	if strings.Contains(string(b), "frac") {
		t.Errorf("LaTeX reached the client: %s", b)
	}
}

func (d deliverable) Explanation(context.Context, uuid.UUID) (json.RawMessage, []question.MathAsset, error) {
	return d.exp, d.cs[0].MathAssets, nil
}

// F063-AC-18 (ADR-0055 §5): the explanation of a graded item (review, immediate feedback, exam analysis) shows its
// formulas as math_ref + speech_text with the CDN URL of the SVG (svg_url), as the stem; the LaTeX stays on the server.
func TestDeliveryExplanationMathSVGURL(t *testing.T) {
	key := mathx.Key(strings.Repeat("f", 64))
	c := question.Content{VersionID: uuid.New(), Language: "vi",
		MathAssets: []question.MathAsset{{Latex: `\frac{3}{4}`, SVGAsset: key, SpeechText: "ba phần tư"}}}
	exp := json.RawMessage(`{"blocks":[{"type":"paragraph","text":{"vi":"Vì","en":"Because"}},{"type":"math","latex":"\\frac{3}{4}"}]}`)
	d := Delivery{Session: directSession{}, Reader: deliverable{cs: []question.Content{c}, exp: exp},
		MathURL: func(key string) string { return "https://cdn.test/ew-media-public/" + key }}
	out, err := d.Explanation(context.Background(), c.VersionID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `"math_ref":"`+key+`"`) || !strings.Contains(string(out), `"svg_url":"https://cdn.test/ew-media-public/`+key+`"`) ||
		!strings.Contains(string(out), `"speech_text":"ba phần tư"`) || !strings.Contains(string(out), `"en":"Because"`) {
		t.Errorf("explanation formula: %s", out)
	}
	if strings.Contains(string(out), "frac") || strings.Contains(string(out), "latex") {
		t.Errorf("LaTeX reached the client: %s", out)
	}
	none, err := (Delivery{Session: directSession{}, Reader: deliverable{cs: []question.Content{c}}}).Explanation(context.Background(), c.VersionID)
	if err != nil || len(none) != 0 {
		t.Errorf("no explanation: %s %v", none, err)
	}
}

func (d deliverable) Feedback(context.Context, uuid.UUID) (question.Feedback, []question.MathAsset, error) {
	return d.fb, d.cs[0].MathAssets, nil
}

// F063-AC-18 (ADR-0055 §5): the answer side of a graded item carries the student form of the formulas of the version
// by LaTeX (svg_url + speech_text), so AnswerFeedback can take the `\( … \)` formulas out of the option feedback.
func TestDeliveryFeedbackFormulas(t *testing.T) {
	key := mathx.Key(strings.Repeat("f", 64))
	c := question.Content{VersionID: uuid.New(), MathAssets: []question.MathAsset{{Latex: `\frac{3}{4}`, SVGAsset: key, SpeechText: "ba phần tư"}}}
	fb := question.Feedback{Options: map[string]question.OptionFeedback{"o_a": {Feedback: json.RawMessage(`"Đúng: \\(\\frac{3}{4}\\)"`)}}}
	d := Delivery{Session: directSession{}, Reader: deliverable{cs: []question.Content{c}, fb: fb},
		MathURL: func(key string) string { return "https://cdn.test/ew-media-public/" + key }}
	out, err := d.Feedback(context.Background(), c.VersionID)
	if err != nil {
		t.Fatal(err)
	}
	ref, ok := out.Formulas[`\frac{3}{4}`]
	if !ok || ref.SVGURL != "https://cdn.test/ew-media-public/"+key || ref.SpeechText != "ba phần tư" || len(out.Options) != 1 {
		t.Fatalf("feedback: %+v", out)
	}
	none, err := (Delivery{Session: directSession{}, Reader: deliverable{cs: []question.Content{c}, fb: fb}}).Feedback(context.Background(), c.VersionID)
	if err != nil || none.Formulas != nil {
		t.Errorf("no signer: %+v %v", none.Formulas, err)
	}
}
