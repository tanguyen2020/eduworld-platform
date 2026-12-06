package lesson

import (
	"bytes"
	"encoding/json"
	"slices"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/mathx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/media"
)

// DisplayExample is a worked example block as a student sees it (CONTENT_MODEL §9.2, F149): only the fields defined for
// the learner — id, title, problem, steps (content, audio_ref) and self_explain_prompt — with every formula turned into
// {type: math, math_ref, speech_text} like the render payload of a question (ADR-0055, F027-AC-14). No objective_ids,
// no LaTeX, no other block of the lesson. A worked example has no answer key and is not mastery evidence.
type DisplayExample struct {
	ID                string
	Title             json.RawMessage
	Problem           json.RawMessage
	Steps             []Step
	SelfExplainPrompt json.RawMessage
}

// displayBody reads the worked example blocks and the stored formulas (math_assets) of a version body.
type displayBody struct {
	Blocks     []Block          `json:"blocks"`
	MathAssets []mathx.Rendered `json:"math_assets"`
}

// DisplayExamples returns the worked example blocks of a lesson version body in block order (steps in order), safe to
// show to a student; an empty body gives none, a body that cannot be decoded is an error.
func DisplayExamples(body json.RawMessage) ([]DisplayExample, error) {
	if isNull(body) {
		return nil, nil
	}
	var b displayBody
	if err := json.Unmarshal(body, &b); err != nil {
		return nil, err
	}
	var out []DisplayExample
	for _, bl := range b.Blocks {
		if bl.Kind != KindWorkedExample {
			continue
		}
		e := DisplayExample{ID: bl.ID, Problem: displayRich(bl.Problem, b.MathAssets), Steps: make([]Step, 0, len(bl.Steps))}
		if !isNull(bl.Title) {
			e.Title = compact(bl.Title)
		}
		if !isNull(bl.SelfExplainPrompt) {
			e.SelfExplainPrompt = displayRich(bl.SelfExplainPrompt, b.MathAssets)
		}
		for _, st := range bl.Steps {
			s := Step{Content: displayRich(st.Content, b.MathAssets)}
			if st.AudioRef != nil {
				id := *st.AudioRef
				s.AudioRef = &id
			}
			e.Steps = append(e.Steps, s)
		}
		out = append(out, e)
	}
	return out, nil
}

// displayRich rewrites the math blocks of a rich content with the stored formulas, without LaTeX (mathx.Transform with
// withLatex = false: a formula without rendering loses its LaTeX and has no math_ref).
func displayRich(raw json.RawMessage, rendered []mathx.Rendered) json.RawMessage {
	if isNull(raw) {
		return nil
	}
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return nil
	}
	b, err := json.Marshal(mathx.Transform(v, rendered, false))
	if err != nil {
		return nil
	}
	return b
}

// MediaKeys lists the media assets an example references (audio_ref of the problem and of each step, media_ref of image,
// audio and video blocks — media.RefKeys), each once, in first-seen order.
func (e DisplayExample) MediaKeys() []uuid.UUID {
	var out []uuid.UUID
	add := func(id uuid.UUID) {
		if id != uuid.Nil && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	walk := func(raw json.RawMessage) {
		if isNull(raw) {
			return
		}
		var v any
		if json.Unmarshal(raw, &v) != nil {
			return
		}
		var rec func(any)
		rec = func(x any) {
			switch t := x.(type) {
			case map[string]any:
				for _, k := range media.RefKeys {
					if s, ok := t[k].(string); ok {
						if id, err := uuid.Parse(s); err == nil {
							add(id)
						}
					}
				}
				keys := make([]string, 0, len(t))
				for k := range t {
					keys = append(keys, k)
				}
				slices.Sort(keys)
				for _, k := range keys {
					rec(t[k])
				}
			case []any:
				for _, val := range t {
					rec(val)
				}
			}
		}
		rec(v)
	}
	walk(e.Problem)
	for _, s := range e.Steps {
		if s.AudioRef != nil {
			add(*s.AudioRef)
		}
		walk(s.Content)
	}
	walk(e.SelfExplainPrompt)
	return out
}

// compact returns raw without insignificant spaces (jsonb prints a space after each colon).
func compact(raw json.RawMessage) json.RawMessage {
	var b bytes.Buffer
	if json.Compact(&b, raw) != nil {
		return nil
	}
	return b.Bytes()
}
