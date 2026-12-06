package attemptview

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/mathx"
)

// F063-AC-18: the immediate feedback carries the formulas of the explanation (already math_ref + speech_text +
// svg_url, mathx.StudentRaw) as explanation_math_assets, in reading order, next to the plain text — never the LaTeX.
func TestRichMath(t *testing.T) {
	a, b := mathx.Key(strings.Repeat("a", 64)), mathx.Key(strings.Repeat("b", 64))
	url := func(key string) string { return "https://cdn.test/ew-media-public/" + key }
	rendered := []mathx.Rendered{{Latex: `6\times3=18`, SVGAsset: a, SpeechText: "sáu nhân ba bằng mười tám"},
		{Latex: `\frac{1}{2}`, SVGAsset: b, SpeechText: "một phần hai"}}
	stored, _ := json.Marshal(map[string]any{"blocks": []any{
		map[string]any{"type": "paragraph", "text": map[string]any{"vi": "Có 3 túi, mỗi túi 6 quả nên", "en": "3 bags of 6"}},
		map[string]any{"type": "math", "latex": `6\times3=18`},
		map[string]any{"type": "paragraph", "text": "và"},
		map[string]any{"type": "math", "latex": `\frac{1}{2}`},
		map[string]any{"type": "math", "latex": `\unrendered`},
	}})
	student := mathx.StudentRaw(stored, rendered, url)

	refs := RichMath(student, "vi", 50)
	if len(refs) != 2 || refs[0].SHA256 != strings.Repeat("a", 64) || refs[1].SpeechText != "một phần hai" ||
		refs[0].SVGURL != url(a) || refs[0].Display != mathx.DisplayBlock {
		t.Fatalf("refs: %+v", refs)
	}
	if got := RichText(student, "vi"); got != "Có 3 túi, mỗi túi 6 quả nên và" {
		t.Errorf("text: %q", got)
	}
	j, _ := json.Marshal(refs)
	if strings.Contains(string(j), "latex") || strings.Contains(string(j), "times") || strings.Contains(string(j), "frac") {
		t.Errorf("LaTeX reached the client: %s", j)
	}
	if got := RichMath(student, "vi", 1); len(got) != 1 {
		t.Errorf("limit: %+v", got)
	}
	// Without a CDN signer the blocks have no svg_url: no MathAssetRef (svg_url is required by the contract).
	if got := RichMath(mathx.StudentRaw(stored, rendered, nil), "vi", 50); got != nil {
		t.Errorf("no svg_url: %+v", got)
	}
	for _, in := range []string{``, `null`, `"Chỉ có chữ"`, `{"blocks":[{"type":"paragraph","text":"a"}]}`} {
		if got := RichMath(json.RawMessage(in), "vi", 50); got != nil {
			t.Errorf("%q: %+v", in, got)
		}
	}
}
