package attemptview

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/mathx"
)

// F063-AC-18, ADR-0111: a hint or the immediate explanation is one plain text whose formulas — math blocks and
// `\( … \)` / `\[ … \]` written in its paragraphs — are placeholders at their place, with their MathAssetRef in
// reading order (once each, at most limit) — never the LaTeX.
func TestStudentText(t *testing.T) {
	sa, sb, sc := strings.Repeat("a", 64), strings.Repeat("b", 64), strings.Repeat("c", 64)
	url := func(key string) string { return "https://cdn.test/ew-media-public/" + key }
	rendered := []mathx.Rendered{{Latex: `6\times3=18`, SVGAsset: mathx.Key(sa), SpeechText: "sáu nhân ba bằng mười tám"},
		{Latex: `\frac{1}{2}`, SVGAsset: mathx.Key(sb), SpeechText: "một phần hai"}, {Latex: `y`, SVGAsset: mathx.Key(sc), SpeechText: "y"}}
	stored, _ := json.Marshal(map[string]any{"blocks": []any{
		map[string]any{"type": "paragraph", "text": map[string]any{"vi": `Có 3 túi \(\frac{1}{2}\) nên`, "en": "3 bags of 6"}},
		map[string]any{"type": "math", "latex": `6\times3=18`},
		map[string]any{"type": "list", "items": []any{`và \(y\)`}},
		map[string]any{"type": "math", "latex": `\unrendered`},
	}})
	student := mathx.StudentRaw(stored, rendered, url)

	text, refs := StudentText(student, "vi", 4000, 50)
	want := "Có 3 túi [[math:" + sb + "]] nên [[math-block:" + sa + "]] và [[math:" + sc + "]]"
	if text != want {
		t.Errorf("text: %q", text)
	}
	if len(refs) != 3 || refs[0].MathID != sb || refs[1].SVGURL != url(mathx.Key(sa)) || refs[2].SpeechText != "y" {
		t.Fatalf("refs: %+v", refs)
	}
	j, _ := json.Marshal(map[string]any{"t": text, "r": refs})
	for _, bad := range []string{"latex", "times", "frac", `\(`, "unrendered"} {
		if strings.Contains(string(j), bad) {
			t.Errorf("LaTeX reached the client (%s): %s", bad, j)
		}
	}
	if text, refs := StudentText(student, "vi", 4000, 1); len(refs) != 1 || strings.Count(text, "[[math") != 1 {
		t.Errorf("limit: %q %+v", text, refs)
	}
	// Cut inside a placeholder: the broken placeholder leaves with its formula.
	if text, refs := StudentText(student, "vi", 20, 50); text != "Có 3 túi " || refs != nil {
		t.Errorf("cut: %q %+v", text, refs)
	}
	// Without a CDN signer no formula has svg_url: none stays in the text.
	if text, refs := StudentText(mathx.StudentRaw(stored, rendered, nil), "vi", 4000, 50); strings.Contains(text, "[[math") || refs != nil {
		t.Errorf("no svg_url: %q %+v", text, refs)
	}
	for _, in := range []string{``, `null`} {
		if text, refs := StudentText(json.RawMessage(in), "vi", 4000, 50); text != "" || refs != nil {
			t.Errorf("%q: %q %+v", in, text, refs)
		}
	}
	if text, _ := StudentText(json.RawMessage(`"Chỉ có chữ"`), "vi", 4000, 50); text != "Chỉ có chữ" {
		t.Errorf("plain: %q", text)
	}
}
