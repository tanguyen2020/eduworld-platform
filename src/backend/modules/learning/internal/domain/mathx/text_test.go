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

// F063-AC-18, ADR-0111: the `\( … \)` / `\[ … \]` formulas of an option feedback become placeholders at their place
// (never the LaTeX) with their MathAssetRef in reading order, once each; an unrendered formula is dropped; limit caps
// the table and a placeholder over the limit leaves the text.
func TestPlacehold(t *testing.T) {
	sa, sb := strings.Repeat("a", 64), strings.Repeat("b", 64)
	formulas := Refs([]Rendered{{Latex: `\frac{1}{2}`, SVGAsset: Key(sa), SpeechText: "một phần hai"},
		{Latex: `6\times3=18`, SVGAsset: Key(sb), SpeechText: "sáu nhân ba bằng mười tám"}}, testURL)

	text, refs := Placehold(`Đúng rồi: \( \frac{1}{2} \) là một nửa, vì \[6\times3=18\] và \(\unrendered\) nhé, \(\frac{1}{2}\).`, formulas, 20)
	want := "Đúng rồi: [[math:" + sa + "]] là một nửa, vì [[math-block:" + sb + "]] và  nhé, [[math:" + sa + "]]."
	if text != want {
		t.Errorf("text: %q", text)
	}
	if len(refs) != 2 || refs[0].SVGURL != testURL(Key(sa)) || refs[0].Display != "" || refs[0].SpeechText != "một phần hai" ||
		refs[1].SHA256 != sb || refs[1].MathID != sb {
		t.Fatalf("refs: %+v", refs)
	}
	j, _ := json.Marshal(map[string]any{"text": text, "refs": refs})
	if strings.Contains(string(j), "frac") || strings.Contains(string(j), "times") || strings.Contains(string(j), `\(`) ||
		strings.Contains(string(j), "latex") {
		t.Errorf("LaTeX reached the client: %s", j)
	}
	if text, refs := Placehold(`\(\frac{1}{2}\)`, formulas, 20); text != "[[math:"+sa+"]]" || len(refs) != 1 {
		t.Errorf("formula only: %q %+v", text, refs)
	}
	if text, refs := Placehold(`\(\frac{1}{2}\) và \(6\times3=18\)`, formulas, 1); text != "[[math:"+sa+"]] và " || len(refs) != 1 {
		t.Errorf("limit: %q %+v", text, refs)
	}
	// Without formulas or with an unclosed delimiter the text is unchanged.
	for _, in := range []string{"", "Đúng rồi.", `Mở \( mà không đóng`} {
		if text, refs := Placehold(in, formulas, 20); text != in || refs != nil {
			t.Errorf("%q: %q %+v", in, text, refs)
		}
	}
	// No CDN signer: the formula still leaves the text, with no ref.
	if text, refs := Placehold(`Bằng \(\frac{1}{2}\)`, nil, 20); text != "Bằng " || refs != nil {
		t.Errorf("no formulas: %q %+v", text, refs)
	}
	// A placeholder written by an author for a formula the version does not have leaves the text.
	if text, refs := Placehold("Giả [[math:"+strings.Repeat("c", 64)+"]]", formulas, 20); text != "Giả " || refs != nil {
		t.Errorf("forged placeholder: %q %+v", text, refs)
	}
}

// ADR-0111: a channel without a formula table reads each formula as its speech text.
func TestSpeak(t *testing.T) {
	sa := strings.Repeat("a", 64)
	lookup := map[string]AssetRef{sa: {MathID: sa, SpeechText: "một phần hai"}}
	if got := Speak("Lấy [[math:"+sa+"]] của 8, rồi [[math-block:"+strings.Repeat("d", 64)+"]] xong.", lookup); got != "Lấy một phần hai của 8, rồi xong." {
		t.Errorf("speak: %q", got)
	}
	if got := Speak("Không có", nil); got != "Không có" {
		t.Errorf("plain: %q", got)
	}
}
