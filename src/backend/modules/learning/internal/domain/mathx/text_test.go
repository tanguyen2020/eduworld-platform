package mathx

import (
	"encoding/json"
	"strings"
	"testing"
)

// F063-AC-18 (ADR-0055 §5): the stored formulas of a version are indexed by LaTeX in their student form (svg_url +
// speech_text, no LaTeX in the value); a formula without a stored key or without a CDN URL is left out.
func TestRefs(t *testing.T) {
	a := Key(strings.Repeat("a", 64))
	refs := Refs([]Rendered{{Latex: ` \frac{1}{2} `, SVGAsset: a, SpeechText: "một phần hai"}, {Latex: `x`, SVGAsset: "../x.svg"}}, testURL)
	if len(refs) != 1 || refs[`\frac{1}{2}`].SVGURL != testURL(a) || refs[`\frac{1}{2}`].SHA256 != strings.Repeat("a", 64) ||
		refs[`\frac{1}{2}`].MathID != strings.Repeat("a", 64) || refs[`\frac{1}{2}`].SpeechText != "một phần hai" {
		t.Fatalf("refs: %+v", refs)
	}
	if got := Refs([]Rendered{{Latex: `x`, SVGAsset: a}}, nil); got != nil {
		t.Errorf("no signer: %+v", got)
	}
	if got := Refs([]Rendered{{Latex: `x`, SVGAsset: a}}, func(string) string { return "" }); got != nil {
		t.Errorf("no URL: %+v", got)
	}
}

// F063-AC-18: the `\( … \)` / `\[ … \]` formulas of an option feedback leave its text (never the LaTeX) and come as
// MathAssetRef in reading order, inline or block; an unrendered formula is dropped with no ref; limit caps the refs.
func TestSplitText(t *testing.T) {
	a, b := Key(strings.Repeat("a", 64)), Key(strings.Repeat("b", 64))
	formulas := Refs([]Rendered{{Latex: `\frac{1}{2}`, SVGAsset: a, SpeechText: "một phần hai"},
		{Latex: `6\times3=18`, SVGAsset: b, SpeechText: "sáu nhân ba bằng mười tám"}}, testURL)

	text, refs := SplitText(`Đúng rồi: \( \frac{1}{2} \) là một nửa, vì \[6\times3=18\] và \(\unrendered\) nhé.`, formulas, 20)
	if text != "Đúng rồi: là một nửa, vì và nhé." {
		t.Errorf("text: %q", text)
	}
	if len(refs) != 2 || refs[0].SVGURL != testURL(a) || refs[0].Display != DisplayInline || refs[0].SpeechText != "một phần hai" ||
		refs[1].SHA256 != strings.Repeat("b", 64) || refs[1].Display != DisplayBlock {
		t.Fatalf("refs: %+v", refs)
	}
	j, _ := json.Marshal(map[string]any{"text": text, "refs": refs})
	if strings.Contains(string(j), "frac") || strings.Contains(string(j), "times") || strings.Contains(string(j), `\\(`) ||
		strings.Contains(string(j), "latex") {
		t.Errorf("LaTeX reached the client: %s", j)
	}
	if text, refs := SplitText(`\(\frac{1}{2}\)`, formulas, 20); text != "" || len(refs) != 1 {
		t.Errorf("formula only: %q %+v", text, refs)
	}
	if _, refs := SplitText(`\(\frac{1}{2}\) \(\frac{1}{2}\)`, formulas, 1); len(refs) != 1 {
		t.Errorf("limit: %+v", refs)
	}
	// Without formulas or with an unclosed delimiter the text is unchanged.
	for _, in := range []string{"", "Đúng rồi.", `Mở \( mà không đóng`} {
		if text, refs := SplitText(in, formulas, 20); text != in || refs != nil {
			t.Errorf("%q: %q %+v", in, text, refs)
		}
	}
	// No CDN signer: the formula still leaves the text, with no ref.
	if text, refs := SplitText(`Bằng \(\frac{1}{2}\)`, nil, 20); text != "Bằng" || refs != nil {
		t.Errorf("no formulas: %q %+v", text, refs)
	}
}
