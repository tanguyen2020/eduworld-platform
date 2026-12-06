package mathx

import (
	"encoding/json"
	"strings"
)

// WithSVGURL adds svg_url — the absolute CDN URL of the stored SVG given by url(math_ref) — to every math block of a
// decoded student payload whose math_ref is a stored formula key (F063-AC-18, ADR-0055 §5), in place; nil stays nil.
// The game downloads the formula by svg_url and never has to know the bucket of the CDN.
func WithSVGURL(v any, url func(key string) string) any {
	if url == nil {
		return v
	}
	var rec func(any)
	rec = func(x any) {
		switch t := x.(type) {
		case map[string]any:
			if t["type"] == "math" {
				if ref, ok := t["math_ref"].(string); ok && SVGKeyPattern.MatchString(ref) {
					if u := url(ref); u != "" {
						t["svg_url"] = u
					}
				}
			}
			// A MathAssetRef of a formula table (Transform, ADR-0111): math_id = sha256 of the stored SVG.
			if sha, ok := t["sha256"].(string); ok && t["type"] == nil && t["math_id"] == sha && SVGKeyPattern.MatchString(Key(sha)) {
				if _, has := t["svg_url"]; !has {
					if u := url(Key(sha)); u != "" {
						t["svg_url"] = u
					}
				}
			}
			for _, val := range t {
				rec(val)
			}
		case []any:
			for _, val := range t {
				rec(val)
			}
		}
	}
	rec(v)
	return v
}

// AssetRef is MathAssetRef of the learning contract: a pre-rendered formula for the student (no LaTeX).
type AssetRef struct {
	MathID     string `json:"math_id"`
	SVGURL     string `json:"svg_url"`
	SHA256     string `json:"sha256,omitempty"`
	SpeechText string `json:"speech_text,omitempty"`
	// Display is "block" for a math block of a rich content (BlockRef); empty for the formulas of a version and in a
	// formula table (ADR-0111: the placeholder in the text says inline or own line).
	Display string `json:"display,omitempty"`
}

// DisplayBlock is MathAssetRef.display of a formula shown on its own line.
const DisplayBlock = "block"

// BlockRef is the MathAssetRef of a student math block ({type: math, math_ref, svg_url, speech_text}, StudentRaw):
// ok is false when the block has no stored formula key or no svg_url (a MathAssetRef always has svg_url).
func BlockRef(block map[string]any) (AssetRef, bool) {
	ref, _ := block["math_ref"].(string)
	u, _ := block["svg_url"].(string)
	if block["type"] != "math" || !SVGKeyPattern.MatchString(ref) || u == "" {
		return AssetRef{}, false
	}
	speech, _ := block["speech_text"].(string)
	sha := strings.TrimSuffix(strings.TrimPrefix(ref, "math/"), ".svg")
	return AssetRef{MathID: sha, SVGURL: u, SHA256: sha, SpeechText: speech, Display: DisplayBlock}, true
}

// AssetRefs turns the stored formulas of a version (math_assets: [{latex, svg_asset, speech_text}],
// question.schema.json#/$defs/mathDisplay) into MathAssetRef for the student: math_id = sha256 of the SVG, svg_url =
// url(svg_asset); an entry without a stored key or URL is skipped and the LaTeX never leaves the server. Nil when none.
func AssetRefs(raw json.RawMessage, url func(key string) string) []AssetRef {
	if len(raw) == 0 || url == nil {
		return nil
	}
	var stored []Rendered
	if json.Unmarshal(raw, &stored) != nil {
		return nil
	}
	var out []AssetRef
	for _, r := range stored {
		if ref, ok := RefOf(r, url); ok {
			out = append(out, ref)
		}
	}
	return out
}

// RawWithSVGURL is WithSVGURL on an encoded rich content (a worked example problem, step or prompt, F149): raw is
// returned unchanged when it is empty, not JSON or has no stored formula.
func RawWithSVGURL(raw json.RawMessage, url func(key string) string) json.RawMessage {
	if len(raw) == 0 || url == nil || (!strings.Contains(string(raw), `"math_ref"`) && !strings.Contains(string(raw), `"sha256"`)) {
		return raw
	}
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return raw
	}
	b, err := json.Marshal(WithSVGURL(v, url))
	if err != nil {
		return raw
	}
	return b
}

// StudentRaw turns an encoded rich content stored with the LaTeX of its formulas (an explanation, a feedback, a hint)
// into what a student or a preview receives (F063-AC-18, ADR-0055 §5): every math block becomes math_ref + speech_text
// with the CDN URL of its SVG (svg_url, when url is set) and loses its LaTeX, and every delimited formula of its texts
// becomes a placeholder with its MathAssetRef in the math_assets of the rich content (Transform, ADR-0111). raw is
// returned unchanged when it is empty, not JSON or has no formula.
func StudentRaw(raw json.RawMessage, rendered []Rendered, url func(key string) string) json.RawMessage {
	s := string(raw)
	if len(raw) == 0 || (!strings.Contains(s, `"math"`) && !strings.Contains(s, `\\(`) && !strings.Contains(s, `\\[`)) {
		return raw
	}
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return raw
	}
	b, err := json.Marshal(WithSVGURL(Transform(v, rendered, false), url))
	if err != nil {
		return raw
	}
	return b
}
