package mathx

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"sort"
	"strings"
)

// Rendered is a stored formula: its LaTeX, the key of its sanitized SVG (math/<sha256>.svg) and its speech text.
type Rendered struct {
	Latex      string `json:"latex"`
	SVGAsset   string `json:"svg_asset"`
	SpeechText string `json:"speech_text"`
}

// SVGKeyPattern is the shape of a stored formula key (question.schema.json#/$defs/mathDisplay/svg_asset).
var SVGKeyPattern = regexp.MustCompile(`^math/[0-9a-f]{64}\.svg$`)

// Hash returns the hex sha256 of a sanitized SVG: its identity and immutable key (F027-AC-15).
func Hash(sanitized []byte) string {
	h := sha256.Sum256(sanitized)
	return hex.EncodeToString(h[:])
}

// Key returns the object key of a sanitized SVG hash.
func Key(sha string) string { return "math/" + sha + ".svg" }

// Block is the math block of a render payload (F027-AC-14, ADR-0055 §5): the client shows the SVG of math_ref and
// reads speech_text, so it never needs MathJax. The LaTeX stays out of the student payload (F022 render contract,
// OQ F027-3); WithLatex keeps it for CMS views and snapshots.
func Block(r Rendered, withLatex bool) map[string]any {
	b := map[string]any{"type": "math", "math_ref": r.SVGAsset, "speech_text": r.SpeechText}
	if withLatex {
		b["latex"] = r.Latex
	}
	return b
}

// TableKey is the key of the formula table of a student rich content or payload (ADR-0111): the MathAssetRef of the
// placeholders of its texts.
const TableKey = "math_assets"

// Transform rewrites the math blocks ({"type":"math","latex":…}) of a decoded rich content in place with Block,
// using the rendered formulas by LaTeX; withLatex keeps the LaTeX in the block. A formula without rendering loses
// its LaTeX in a student payload (the save rules refuse it before, F022-AC-05).
//
// A student payload (withLatex false) also loses the delimited formulas `\( … \)` / `\[ … \]` written inside its texts
// (ADR-0111): each becomes the placeholder of its stored SVG at its place (Placeholder) and its MathAssetRef — math_id,
// sha256, speech_text; svg_url is added by WithSVGURL — goes to the table `math_assets` of the nearest rich content
// (an object with blocks) or, outside any, of the root object. Each formula is listed once per table, in reading order
// (blocks in order, object keys sorted). A formula without rendering is dropped from the text; a text outside any
// object (a bare string document) only loses its formulas.
func Transform(v any, rendered []Rendered, withLatex bool) any {
	byLatex := make(map[string]Rendered, len(rendered))
	shaOf := make(map[string]string, len(rendered))
	speech := make(map[string]string, len(rendered))
	for _, r := range rendered {
		byLatex[r.Latex] = r
		if SVGKeyPattern.MatchString(r.SVGAsset) {
			sha := strings.TrimSuffix(strings.TrimPrefix(r.SVGAsset, "math/"), ".svg")
			shaOf[strings.TrimSpace(r.Latex)] = sha
			speech[sha] = r.SpeechText
		}
	}
	t := transformer{byLatex: byLatex, shaOf: shaOf, speech: speech, withLatex: withLatex}
	root, isMap := v.(map[string]any)
	if withLatex || !isMap {
		return t.rec(v, nil)
	}
	if _, ok := root["blocks"].([]any); ok {
		return t.rec(v, nil)
	}
	tb := &table{seen: map[string]bool{}}
	out := t.rec(root, tb)
	tb.attach(root)
	return out
}

// table is the formula table of a rich content or payload being transformed.
type table struct {
	seen map[string]bool
	list []any
}

func (tb *table) attach(m map[string]any) {
	if len(tb.list) > 0 {
		m[TableKey] = tb.list
	}
}

type transformer struct {
	byLatex   map[string]Rendered
	shaOf     map[string]string // trimmed LaTeX → sha256 of the stored SVG
	speech    map[string]string // sha256 → speech text
	withLatex bool
}

func (tr transformer) rec(x any, tb *table) any {
	switch t := x.(type) {
	case map[string]any:
		tr.mathBlock(t)
		own := tb
		if _, ok := t["blocks"].([]any); ok && !tr.withLatex {
			own = &table{seen: map[string]bool{}}
		}
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if k == TableKey && !tr.withLatex {
				continue
			}
			t[k] = tr.rec(t[k], own)
		}
		if own != tb {
			own.attach(t)
		}
		return t
	case []any:
		for i := range t {
			t[i] = tr.rec(t[i], tb)
		}
		return t
	case string:
		if tr.withLatex || (!strings.Contains(t, `\(`) && !strings.Contains(t, `\[`)) {
			return t
		}
		out := replaceDelimited(t, func(latex string) string { return tr.shaOf[latex] })
		if tb == nil {
			out, _ = Table(out, nil, 0)
			return out
		}
		for _, m := range placeholder.FindAllStringSubmatch(out, -1) {
			if tb.seen[m[2]] {
				continue
			}
			tb.seen[m[2]] = true
			entry := map[string]any{"math_id": m[2], "sha256": m[2]}
			if s := tr.speech[m[2]]; s != "" {
				entry["speech_text"] = s
			}
			tb.list = append(tb.list, entry)
		}
		return out
	}
	return x
}

// mathBlock rewrites a math block in place (Block); other objects are left as they are.
func (tr transformer) mathBlock(t map[string]any) {
	if t["type"] != "math" {
		return
	}
	l, ok := t["latex"].(string)
	if !ok {
		return
	}
	if !tr.withLatex {
		delete(t, "latex")
	}
	if r, ok := tr.byLatex[l]; ok {
		for k, val := range Block(r, tr.withLatex) {
			t[k] = val
		}
	}
}
