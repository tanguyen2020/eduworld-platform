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

// placeholder matches the formula placeholders of a student text (ADR-0111): `[[math:<sha256>]]` for a formula in the
// line, `[[math-block:<sha256>]]` for a formula on its own line; <sha256> is the math_id of a MathAssetRef of the table
// that goes with the text.
var placeholder = regexp.MustCompile(`\[\[math(-block)?:([0-9a-f]{64})\]\]`)

// Placeholder is the placeholder of the formula sha (math_id) in a student text (ADR-0111): block for a formula shown
// on its own line (`\[ … \]` or a math block), inline otherwise.
func Placeholder(sha string, block bool) string {
	if block {
		return "[[math-block:" + sha + "]]"
	}
	return "[[math:" + sha + "]]"
}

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

// replaceDelimited replaces every delimited formula of text with the placeholder of its stored SVG, found by its
// trimmed LaTeX with sha (sha256 of the SVG, "" when the formula has no stored SVG: the formula is dropped). The
// LaTeX never stays in the result.
func replaceDelimited(text string, sha func(latex string) string) string {
	if !strings.Contains(text, `\(`) && !strings.Contains(text, `\[`) {
		return text
	}
	return delimited.ReplaceAllStringFunc(text, func(m string) string {
		s := sha(strings.TrimSpace(m[2 : len(m)-2]))
		if s == "" {
			return ""
		}
		return Placeholder(s, strings.HasPrefix(m, `\[`))
	})
}

// Table keeps, in the order of their placeholders, the formulas of a student text (ADR-0111): every placeholder of the
// result names a MathAssetRef of refs (math_id), each formula once; a placeholder whose formula is not in lookup
// (math_id → MathAssetRef) or does not fit in limit leaves the text. The refs carry no display: the placeholder says
// whether the formula is inline or on its own line. Nil refs when the text has no placeholder left.
func Table(text string, lookup map[string]AssetRef, limit int) (string, []AssetRef) {
	if !strings.Contains(text, "[[math") {
		return text, nil
	}
	var refs []AssetRef
	seen := map[string]bool{}
	out := placeholder.ReplaceAllStringFunc(text, func(m string) string {
		sha := placeholder.FindStringSubmatch(m)[2]
		if seen[sha] {
			return m
		}
		ref, ok := lookup[sha]
		if !ok || len(refs) >= limit {
			return ""
		}
		seen[sha] = true
		ref.Display = ""
		refs = append(refs, ref)
		return m
	})
	return out, refs
}

// Placehold turns the delimited formulas of a short text as a student receives it (an option feedback, activity
// instructions; F063-AC-18, ADR-0055 §5, ADR-0111) into placeholders at their place, with the table of their formulas
// (Table, at most limit): the LaTeX never reaches the client. formulas are the stored formulas of the version by LaTeX
// (Refs); a formula without a stored SVG is dropped from the text.
func Placehold(text string, formulas map[string]AssetRef, limit int) (string, []AssetRef) {
	if !strings.Contains(text, `\(`) && !strings.Contains(text, `\[`) && !strings.Contains(text, "[[math") {
		return text, nil
	}
	lookup := make(map[string]AssetRef, len(formulas))
	for _, r := range formulas {
		lookup[r.MathID] = r
	}
	return Table(replaceDelimited(text, func(latex string) string { return formulas[latex].MathID }), lookup, limit)
}

// Speak replaces the placeholders of a student text with the speech text of their formula (lookup by math_id; nothing
// when unknown): the plain-text form for a channel that carries no formula table.
func Speak(text string, lookup map[string]AssetRef) string {
	if !strings.Contains(text, "[[math") {
		return text
	}
	out := placeholder.ReplaceAllStringFunc(text, func(m string) string {
		return " " + lookup[placeholder.FindStringSubmatch(m)[2]].SpeechText + " "
	})
	return strings.Join(strings.Fields(out), " ")
}
