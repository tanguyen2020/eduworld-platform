package lesson

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
)

const (
	weAudio  = "0f149000-0000-4000-8000-0000000000a1"
	weAudio2 = "0f149000-0000-4000-8000-0000000000a2"
	weImage  = "0f149000-0000-4000-8000-0000000000b1"
	weSVG    = "math/" + "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" + ".svg"
)

// weBody is a lesson version body with a rich_text block, two worked examples (objectives, audio, a formula, an image)
// and an activity block, plus the stored formulas of the version.
var weBody = json.RawMessage(`{
  "completion_rule": "view_only",
  "blocks": [
    {"kind": "rich_text", "content": {"blocks": [{"type": "paragraph", "text": "Giới thiệu"}]}},
    {"kind": "worked_example", "id": "we_first", "title": {"vi": "Ví dụ 1"},
     "problem": {"blocks": [{"type": "paragraph", "text": "Tính 7 × 8"}], "audio_ref": "` + weAudio + `"},
     "steps": [
       {"content": {"blocks": [{"type": "paragraph", "text": "Bước một"}, {"type": "math", "latex": "7 \\times 8"}]}, "audio_ref": "` + weAudio2 + `"},
       {"content": {"blocks": [{"type": "image", "media_ref": "` + weImage + `", "alt": "Hình"}]}},
       {"content": {"blocks": [{"type": "paragraph", "text": "Bước ba"}, {"type": "math", "latex": "x^{9}"}]}}
     ],
     "objective_ids": ["0f149000-0000-4000-8000-0000000000e1"],
     "self_explain_prompt": {"blocks": [{"type": "paragraph", "text": "Vì sao?"}]}},
    {"kind": "activity", "activity_id": "0f149000-0000-4000-8000-0000000000f1"},
    {"kind": "worked_example", "id": "we_second",
     "problem": {"blocks": [{"type": "paragraph", "text": "Đề hai"}]},
     "steps": [{"content": {"blocks": [{"type": "paragraph", "text": "Một bước"}]}, "audio_ref": "` + weAudio + `"}],
     "objective_ids": ["0f149000-0000-4000-8000-0000000000e1"]}
  ],
  "math_assets": [{"latex": "7 \\times 8", "svg_asset": "` + weSVG + `", "speech_text": "bảy nhân tám"}]
}`)

// F149-AC-01, AC-02, AC-04 (CONTENT_MODEL §9.2, ADR-0055): the worked example blocks of a version in block order, steps in
// order, formulas as math_ref + speech_text from the stored math_assets, no LaTeX, no objective_ids, no other block.
func TestDisplayExamples(t *testing.T) {
	got, err := DisplayExamples(weBody)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != "we_first" || got[1].ID != "we_second" {
		t.Fatalf("examples %+v, want we_first then we_second", got)
	}
	first := got[0]
	if string(first.Title) != `{"vi":"Ví dụ 1"}` {
		t.Errorf("title %s", first.Title)
	}
	if len(first.Steps) != 3 || first.Steps[1].AudioRef != nil || first.Steps[0].AudioRef == nil || first.Steps[0].AudioRef.String() != weAudio2 {
		t.Fatalf("steps %+v", first.Steps)
	}
	if !strings.Contains(string(first.Steps[0].Content), "Bước một") || !strings.Contains(string(first.Steps[2].Content), "Bước ba") {
		t.Errorf("step order lost: %s / %s", first.Steps[0].Content, first.Steps[2].Content)
	}
	var step0 struct {
		Blocks []map[string]any `json:"blocks"`
	}
	if err := json.Unmarshal(first.Steps[0].Content, &step0); err != nil {
		t.Fatal(err)
	}
	m := step0.Blocks[1]
	if m["type"] != "math" || m["math_ref"] != weSVG || m["speech_text"] != "bảy nhân tám" {
		t.Errorf("math block %v, want math_ref + speech_text", m)
	}
	// A formula without its rendering loses the LaTeX and has no math_ref (F022-AC-05 refuses it at save time).
	var step2 struct {
		Blocks []map[string]any `json:"blocks"`
	}
	_ = json.Unmarshal(first.Steps[2].Content, &step2)
	if _, ok := step2.Blocks[1]["math_ref"]; ok {
		t.Errorf("unrendered formula got a math_ref: %v", step2.Blocks[1])
	}
	if !strings.Contains(string(first.SelfExplainPrompt), "Vì sao?") || got[1].SelfExplainPrompt != nil || got[1].Title != nil {
		t.Errorf("prompt %s / %s, title %s", first.SelfExplainPrompt, got[1].SelfExplainPrompt, got[1].Title)
	}
	b, _ := json.Marshal(got)
	for _, banned := range []string{`"latex"`, "objective_ids", "Giới thiệu", "activity_id", `"kind"`} {
		if strings.Contains(string(b), banned) {
			t.Errorf("display examples contain %s: %s", banned, b)
		}
	}
}

// MediaKeys gathers the audio_ref / media_ref of one example (problem, steps, image blocks), each once, in order.
func TestDisplayExampleMediaKeys(t *testing.T) {
	got, err := DisplayExamples(weBody)
	if err != nil {
		t.Fatal(err)
	}
	want := []uuid.UUID{uuid.MustParse(weAudio), uuid.MustParse(weAudio2), uuid.MustParse(weImage)}
	if keys := got[0].MediaKeys(); !slices.Equal(keys, want) {
		t.Errorf("media keys %v, want %v", keys, want)
	}
	if keys := got[1].MediaKeys(); !slices.Equal(keys, []uuid.UUID{uuid.MustParse(weAudio)}) {
		t.Errorf("media keys of the second example %v", keys)
	}
}

func TestDisplayExamplesNoneOrBroken(t *testing.T) {
	got, err := DisplayExamples(json.RawMessage(`{"blocks":[{"kind":"rich_text","content":{"blocks":[{"type":"paragraph","text":"x"}]}}]}`))
	if err != nil || len(got) != 0 {
		t.Fatalf("no worked example: %v %v", got, err)
	}
	if got, err := DisplayExamples(nil); err != nil || len(got) != 0 {
		t.Fatalf("empty body: %v %v", got, err)
	}
	if _, err := DisplayExamples(json.RawMessage(`{"blocks": 3}`)); err == nil {
		t.Fatal("a broken body must fail")
	}
}
