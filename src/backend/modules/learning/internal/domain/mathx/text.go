package mathx

import (
	"regexp"
	"strings"
)

// DisplayInline is MathAssetRef.display of a formula written inline in a text (`\( … \)`).
const DisplayInline = "inline"

// delimited matches the formulas written inside a text (CONTENT_MODEL §9.1): inline `\( … \)`, display `\[ … \]` —
// the delimiters of the portal (ops-ui math/delimiters.ts); an unclosed delimiter stays text.
var delimited = regexp.MustCompile(`\\\(([\s\S]*?)\\\)|\\\[([\s\S]*?)\\\]`)

// RefOf is the MathAssetRef of a stored formula: math_id = sha256 of its SVG, svg_url = url(svg_asset). ok is false
// when the formula has no stored key or url gives no URL (a MathAssetRef always has svg_url). Never the LaTeX.
func RefOf(r Rendered, url func(key string) string) (AssetRef, bool) {
	if url == nil || !SVGKeyPattern.MatchString(r.SVGAsset) {
		return AssetRef{}, false
	}
	u := url(r.SVGAsset)
	if u == "" {
		return AssetRef{}, false
	}
	sha := strings.TrimSuffix(strings.TrimPrefix(r.SVGAsset, "math/"), ".svg")
	return AssetRef{MathID: sha, SVGURL: u, SHA256: sha, SpeechText: r.SpeechText}, true
}

// Refs indexes the student form of the stored formulas of a version by their LaTeX (server side only: the keys are
// LaTeX and never leave the server). Formulas without a stored key or URL are left out; nil when none.
func Refs(rendered []Rendered, url func(key string) string) map[string]AssetRef {
	var out map[string]AssetRef
	for _, r := range rendered {
		ref, ok := RefOf(r, url)
		if !ok {
			continue
		}
		if out == nil {
			out = make(map[string]AssetRef, len(rendered))
		}
		out[strings.TrimSpace(r.Latex)] = ref
	}
	return out
}

// SplitText takes the delimited formulas out of a short text as a student receives it (an option feedback,
// AnswerFeedback.math_assets, F063-AC-18, ADR-0055 §5): text is the text without any formula — the LaTeX never reaches
// the client — and refs are the formulas found in formulas (Refs), in reading order, display inline for `\( … \)` and
// block for `\[ … \]`, at most limit. A formula without a stored SVG is dropped from the text with no ref.
func SplitText(text string, formulas map[string]AssetRef, limit int) (string, []AssetRef) {
	if !strings.Contains(text, `\(`) && !strings.Contains(text, `\[`) {
		return text, nil
	}
	var refs []AssetRef
	var b strings.Builder
	last := 0
	for _, m := range delimited.FindAllStringSubmatchIndex(text, -1) {
		b.WriteString(text[last:m[0]])
		b.WriteByte(' ')
		last = m[1]
		latex, display := "", DisplayInline
		if m[2] >= 0 {
			latex = text[m[2]:m[3]]
		} else {
			latex, display = text[m[4]:m[5]], DisplayBlock
		}
		if ref, ok := formulas[strings.TrimSpace(latex)]; ok && len(refs) < limit {
			ref.Display = display
			refs = append(refs, ref)
		}
	}
	b.WriteString(text[last:])
	return strings.Join(strings.Fields(b.String()), " "), refs
}
