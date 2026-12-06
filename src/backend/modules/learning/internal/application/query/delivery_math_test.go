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
	cs []question.Content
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
