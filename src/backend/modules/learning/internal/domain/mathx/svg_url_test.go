package mathx

import (
	"encoding/json"
	"strings"
	"testing"
)

func testURL(key string) string { return "https://cdn.test/ew-media-public/" + key }

// F063-AC-18 (ADR-0055 §5): every math block of a student payload carries the absolute CDN URL of its SVG (svg_url)
// next to math_ref, so the game downloads the formula without guessing the bucket; a block whose math_ref is not a
// stored key gets no URL.
func TestWithSVGURL(t *testing.T) {
	key := Key(strings.Repeat("a", 64))
	var doc any
	_ = json.Unmarshal([]byte(`{"stem":{"blocks":[{"type":"paragraph","text":"Tính"},{"type":"math","math_ref":"`+key+`","speech_text":"ba phần tư"}]},`+
		`"options":[{"id":"o_a","content":{"blocks":[{"type":"math","math_ref":"../../secret.svg"}]}}]}`), &doc)
	out := WithSVGURL(doc, testURL)
	b, _ := json.Marshal(out)
	var blocks []map[string]any
	var rec func(any)
	rec = func(x any) {
		switch v := x.(type) {
		case map[string]any:
			if v["type"] == "math" {
				blocks = append(blocks, v)
			}
			for _, e := range v {
				rec(e)
			}
		case []any:
			for _, e := range v {
				rec(e)
			}
		}
	}
	rec(out)
	if len(blocks) != 2 {
		t.Fatalf("blocks: %s", b)
	}
	for _, m := range blocks {
		switch m["math_ref"] {
		case key:
			if m["svg_url"] != "https://cdn.test/ew-media-public/"+key || m["speech_text"] != "ba phần tư" {
				t.Errorf("stored formula: %v", m)
			}
		default:
			if _, ok := m["svg_url"]; ok {
				t.Errorf("URL for a key that is not a stored formula: %v", m)
			}
		}
	}
	if WithSVGURL(nil, testURL) != nil {
		t.Error("nil stays nil")
	}
	raw := RawWithSVGURL(json.RawMessage(`{"blocks":[{"type":"math","math_ref":"`+key+`"}]}`), testURL)
	if !strings.Contains(string(raw), `"svg_url":"https://cdn.test/ew-media-public/`+key+`"`) {
		t.Errorf("raw rich content: %s", raw)
	}
	if got := RawWithSVGURL(json.RawMessage(`{"blocks":[]}`), testURL); string(got) != `{"blocks":[]}` {
		t.Errorf("content without formula changed: %s", got)
	}
}

// ActivityRender.math_assets (MathAssetRef, ADR-0055): the stored formulas of the version ({latex, svg_asset,
// speech_text}) reach the student as {math_id, svg_url, sha256, speech_text} — never the LaTeX.
func TestAssetRefs(t *testing.T) {
	sha := strings.Repeat("b", 64)
	raw := json.RawMessage(`[{"latex":"\\frac{3}{4}","svg_asset":"math/` + sha + `.svg","speech_text":"ba phần tư"},{"latex":"x","svg_asset":"bad"}]`)
	refs := AssetRefs(raw, testURL)
	if len(refs) != 1 {
		t.Fatalf("refs: %+v", refs)
	}
	r := refs[0]
	if r.MathID != sha || r.SHA256 != sha || r.SVGURL != "https://cdn.test/ew-media-public/math/"+sha+".svg" || r.SpeechText != "ba phần tư" {
		t.Fatalf("ref: %+v", r)
	}
	b, _ := json.Marshal(refs)
	if strings.Contains(string(b), "latex") || strings.Contains(string(b), "frac") {
		t.Fatalf("LaTeX reached the client: %s", b)
	}
	if AssetRefs(nil, testURL) != nil || AssetRefs(json.RawMessage(`null`), testURL) != nil {
		t.Fatal("no formula → nil")
	}
}

// F063-AC-18: an explanation (stored with the LaTeX of its formulas) reaches a student or a preview with math_ref,
// speech_text and svg_url instead of the LaTeX; a content without formula is unchanged.
func TestStudentRaw(t *testing.T) {
	key := Key(strings.Repeat("c", 64))
	rendered := []Rendered{{Latex: `x^2`, SVGAsset: key, SpeechText: "x bình phương"}}
	raw := StudentRaw(json.RawMessage(`{"blocks":[{"type":"paragraph","text":"Ta có"},{"type":"math","latex":"x^2"}]}`), rendered, testURL)
	for _, want := range []string{`"math_ref":"` + key + `"`, `"svg_url":"https://cdn.test/ew-media-public/` + key + `"`, `"speech_text":"x bình phương"`, `"text":"Ta có"`} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("no %s in %s", want, raw)
		}
	}
	if strings.Contains(string(raw), "latex") {
		t.Errorf("LaTeX kept: %s", raw)
	}
	for _, in := range []string{``, `null`, `{"blocks":[]}`} {
		if got := StudentRaw(json.RawMessage(in), rendered, testURL); string(got) != in {
			t.Errorf("%q changed: %s", in, got)
		}
	}
}

// F063-AC-18: a student math block becomes a MathAssetRef shown on its own line; a block without a stored key or
// without svg_url (a MathAssetRef always has one) is not a formula reference.
func TestBlockRef(t *testing.T) {
	sha := strings.Repeat("d", 64)
	r, ok := BlockRef(map[string]any{"type": "math", "math_ref": Key(sha), "svg_url": "https://cdn.test/x.svg", "speech_text": "một phần hai"})
	if !ok || r.MathID != sha || r.SHA256 != sha || r.SVGURL != "https://cdn.test/x.svg" || r.SpeechText != "một phần hai" || r.Display != DisplayBlock {
		t.Fatalf("ref: %+v %v", r, ok)
	}
	for _, b := range []map[string]any{
		{"type": "math", "math_ref": Key(sha)},
		{"type": "math", "math_ref": "../../secret.svg", "svg_url": "https://cdn.test/x.svg"},
		{"type": "paragraph", "math_ref": Key(sha), "svg_url": "https://cdn.test/x.svg"},
	} {
		if _, ok := BlockRef(b); ok {
			t.Errorf("accepted %v", b)
		}
	}
}
