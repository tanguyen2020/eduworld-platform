// Package attemptview builds the views of the Activity & Attempt Engine shared by its commands (the stored idempotent
// responses) and its queries (F030): render payloads without answers, attempts, item feedback after grading.
package attemptview

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/dto"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/activity"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/attempt"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/i18ntext"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/mathx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/question"
)

// ActivityBody decodes the activity fields of a version body (ActivityDefinitionInput minus the metadata columns).
type ActivityBody struct {
	ActivityType     string          `json:"activity_type"`
	Instructions     json.RawMessage `json:"instructions,omitempty"`
	Difficulty       *int            `json:"difficulty,omitempty"`
	TimeLimitSeconds *int            `json:"time_limit_seconds,omitempty"`
	RewardRuleID     *uuid.UUID      `json:"reward_rule_id,omitempty"`
	Config           json.RawMessage `json:"config,omitempty"`
	MathAssets       json.RawMessage `json:"math_assets,omitempty"`
	// InstructionsAudioRef is the voice-over of the instructions (g1_3, CONTENT_MODEL §8.1).
	InstructionsAudioRef *uuid.UUID `json:"instructions_audio_ref,omitempty"`
}

// ParseBody decodes the body of an activity version.
func ParseBody(body json.RawMessage) ActivityBody {
	var a ActivityBody
	_ = json.Unmarshal(body, &a)
	return a
}

// Source is an activity version with its plugin and parsed config.
type Source struct {
	Doc     dto.Doc
	Version dto.DocVersion
	Body    ActivityBody
	Config  activity.Config
	Plugin  activity.Plugin
	// Grade is the grade of the student of an attempt (game-scored plugins: no speed bonus for grades 1–5); nil outside
	// an attempt or when unknown.
	Grade *int
}

// DomainVersion is what the plugin reads of the version.
func (s Source) DomainVersion() activity.Version {
	return activity.Version{ActivityID: s.Doc.ID, VersionID: s.Version.ID, VersionNo: s.Version.VersionNo, Type: activity.Type(s.Body.ActivityType),
		Config: s.Config, TimeLimitSeconds: s.Body.TimeLimitSeconds, ObjectiveIDs: s.Version.ObjectiveIDs, StudentGrade: s.Grade}
}

// TimeLimit is time_limit_seconds of the activity, or the timer of a timed quiz.
func (s Source) TimeLimit() *int {
	if s.Body.TimeLimitSeconds != nil {
		return s.Body.TimeLimitSeconds
	}
	if t := s.Config.Content.Timed; t != nil && t.TotalSeconds > 0 {
		n := t.TotalSeconds
		return &n
	}
	return nil
}

func plainString(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	return ""
}

// Render builds the ActivityRender of a version for a display language (no answer, scoring or option feedback):
// title and instructions in want (else content_language), translation_missing when want has no translation, the
// formulas of the version as MathAssetRef with their CDN URL mathURL(math/<sha256>.svg) (ADR-0055, never the LaTeX).
func Render(src Source, reg *activity.Registry, want string, mathURL func(key string) string) dto.ActivityRenderView {
	lang := src.Version.ContentLanguage
	title, served := i18ntext.Resolve(src.Version.Title, want, lang)
	r := dto.ActivityRenderView{ActivityID: src.Doc.ID, ActivityVersionID: src.Version.ID, Version: src.Version.VersionNo,
		ActivityType: src.Body.ActivityType, Title: plainString(title), TimeLimitSeconds: src.TimeLimit(),
		RenderPayload: src.Plugin.BuildRenderPayload(src.DomainVersion()), MinClientVersion: reg.MinClientVersion(src.Body.ActivityType),
		ContentLanguage: lang}
	if refs := mathx.AssetRefs(src.Body.MathAssets, mathURL); len(refs) > 0 {
		r.MathAssets, _ = json.Marshal(refs)
	}
	// ADR-0111: the delimited formulas of the title and instructions are placeholders naming math_assets, never the LaTeX.
	formulas := mathx.Refs(VersionFormulas(src.Body.MathAssets), mathURL)
	r.Title = placehold(r.Title, formulas)
	if len(src.Body.Instructions) > 0 {
		ins, s := i18ntext.Resolve(src.Body.Instructions, want, lang)
		r.Instructions = placehold(plainString(ins), formulas)
		if s != want {
			served = s
		}
	}
	r.DisplayLanguage = dto.LocaleOf(served)
	r.TranslationMissing = served != want
	return r
}

// placehold turns the delimited formulas of a short activity text into placeholders of ActivityRender.math_assets.
func placehold(text string, formulas map[string]mathx.AssetRef) string {
	out, _ := mathx.Placehold(text, formulas, 100)
	return out
}

// TranslationMissing reports whether the version has no translation of its title or instructions into requested
// (F063-AC-13): an attempt keeps the language it displayed (ADR-0056 §3), the label compares with the language the
// student asks for now.
func TranslationMissing(src Source, requested string) bool {
	if _, served := i18ntext.Resolve(src.Version.Title, requested, src.Version.ContentLanguage); served != requested {
		return true
	}
	if len(src.Body.Instructions) > 0 {
		if _, served := i18ntext.Resolve(src.Body.Instructions, requested, src.Version.ContentLanguage); served != requested {
			return true
		}
	}
	return false
}

// AttemptRender is the ActivityRender of an attempt: the texts in the language the attempt displays (pinned at start),
// translation_missing against requested (the Accept-Language of the request; "" = the pinned language).
func AttemptRender(src Source, reg *activity.Registry, pinned, requested string, mathURL func(key string) string) dto.ActivityRenderView {
	r := Render(src, reg, pinned, mathURL)
	if requested != "" {
		r.TranslationMissing = TranslationMissing(src, requested)
	}
	return r
}

// Items builds QuestionRender of the items (the render DTO plus its stem; never an answer).
func Items(items []attempt.Item, rendered []question.Rendered) []dto.QuestionRenderView {
	byID := map[uuid.UUID]question.Rendered{}
	for _, r := range rendered {
		byID[r.QuestionVersionID] = r
	}
	out := make([]dto.QuestionRenderView, 0, len(items))
	for _, it := range items {
		out = append(out, Item(it, byID[it.QuestionVersionID]))
	}
	return out
}

// Item builds the QuestionRender of one item.
func Item(it attempt.Item, r question.Rendered) dto.QuestionRenderView {
	payload := map[string]any{}
	for k, v := range r.Payload {
		payload[k] = v
	}
	if _, ok := payload["stem"]; !ok && r.Stem != nil {
		payload["stem"] = r.Stem
	}
	return dto.QuestionRenderView{Position: it.Position, QuestionVersionID: it.QuestionVersionID, Type: it.QuestionType,
		RenderPayload: payload, MaxScore: it.MaxScore, HintCount: r.HintCount}
}

// Attempt is the Attempt view of an attempt (server_time = now).
func Attempt(a attempt.Attempt, items []dto.QuestionRenderView, saved []dto.SavedResponseView, render *dto.ActivityRenderView,
	ev *dto.EvaluationView, now time.Time) dto.AttemptView {
	v := dto.AttemptView{AttemptID: a.ID, ActivityID: a.ActivityID, ActivityType: a.ActivityType, Mode: string(a.Mode), Status: string(a.Status),
		ContextType: a.ContextType, ContextID: a.ContextID, StartedAt: a.StartedAt, DeadlineAt: a.DeadlineAt, SubmittedAt: a.SubmittedAt,
		ServerTime: now, FeedbackTiming: string(a.Feedback), PausedAt: a.PausedAt, RecommendationID: a.RecommendationID,
		DisplayLanguage: dto.LocaleOf(a.DisplayLanguage), Items: items, SavedResponses: saved, Render: render, Evaluation: ev}
	if v.Items == nil {
		v.Items = []dto.QuestionRenderView{}
	}
	if v.SavedResponses == nil {
		v.SavedResponses = []dto.SavedResponseView{}
	}
	if a.ActivityID != nil {
		id := a.SourceVersionID
		v.ActivityVersionID = &id
	}
	return v
}

// AnswerFeedback returns the AnswerFeedback of an answer, called only where the feedback timing lets the item feedback
// show (ACTIVITY_ENGINE §8.1, §8.2): the feedback of the chosen option ("" for none or a type without options) and,
// after a wrong answer, the lesson/learning material of the worked example of the pinned version (worked_example_ref,
// QUESTION_BANK §2, F063-AC-17) with its block_id (worked_example_block_id, F149-AC-06). The `\( … \)` / `\[ … \]`
// formulas of the option feedback become placeholders at their place in the text and their MathAssetRef come in
// math_assets (svg_url + speech_text, at most 20, never the LaTeX, F063-AC-18, ADR-0111). Nil when there is nothing
// to show.
func AnswerFeedback(fb question.Feedback, optionID, lang string, wrong bool) *dto.AnswerFeedbackView {
	var text string
	var formulas []mathx.AssetRef
	if o, ok := fb.Options[optionID]; ok && optionID != "" {
		text, formulas = mathx.Placehold(RichText(o.Feedback, lang), fb.Formulas, 20)
		text, formulas = FitText(text, 2000, ByID(formulas), 20)
	}
	var ref *uuid.UUID
	var block string
	if wrong && fb.WorkedExample != nil && fb.WorkedExample.ContentItemID != uuid.Nil {
		id := fb.WorkedExample.ContentItemID
		ref, block = &id, fb.WorkedExample.BlockID
	}
	if text == "" && len(formulas) == 0 && ref == nil {
		return nil
	}
	return &dto.AnswerFeedbackView{OptionID: optionID, Text: text, MathAssets: formulas, WorkedExampleRef: ref, WorkedExampleBlockID: block}
}

// SelectedOption is the option a stored response chose (single choice, or the first of a multiple choice), "" otherwise.
func SelectedOption(response json.RawMessage) string {
	var r struct {
		OptionID  string   `json:"option_id"`
		OptionIDs []string `json:"option_ids"`
	}
	if json.Unmarshal(response, &r) != nil {
		return ""
	}
	if r.OptionID != "" {
		return r.OptionID
	}
	if len(r.OptionIDs) > 0 {
		return r.OptionIDs[0]
	}
	return ""
}

// Truncate cuts s to n runes.
func Truncate(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}

// FitText cuts a student text with formula placeholders to maxRunes runes without splitting a placeholder, then keeps
// the table of the placeholders left (mathx.Table: lookup by math_id, at most limit, reading order).
func FitText(text string, maxRunes int, lookup map[string]mathx.AssetRef, limit int) (string, []mathx.AssetRef) {
	if r := []rune(text); len(r) > maxRunes {
		text = string(r[:maxRunes])
		if i := strings.LastIndex(text, "[["); i >= 0 && !strings.Contains(text[i:], "]]") {
			text = text[:i]
		}
	}
	return mathx.Table(text, lookup, limit)
}

// ByID indexes MathAssetRef by math_id.
func ByID(refs []mathx.AssetRef) map[string]mathx.AssetRef {
	out := make(map[string]mathx.AssetRef, len(refs))
	for _, r := range refs {
		out[r.MathID] = r
	}
	return out
}

// RichText flattens a learning text (string, i18n object or richContent blocks) to plain text in lang.
func RichText(raw json.RawMessage, lang string) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	resolved, _ := i18ntext.Resolve(raw, lang, lang)
	var v any
	if json.Unmarshal(resolved, &v) != nil {
		return ""
	}
	var parts []string
	var rec func(x any)
	rec = func(x any) {
		switch t := x.(type) {
		case string:
			parts = append(parts, t)
		case map[string]any:
			if s, ok := t["text"].(string); ok {
				parts = append(parts, s)
				return
			}
			if b, ok := t["blocks"]; ok {
				rec(b)
				return
			}
			for _, k := range []string{lang, "vi", "en"} {
				if s, ok := t[k]; ok {
					rec(s)
					return
				}
			}
		case []any:
			for _, e := range t {
				rec(e)
			}
		}
	}
	rec(v)
	return strings.TrimSpace(strings.Join(parts, " "))
}

// StudentText flattens a learning text as a student receives it (mathx.StudentRaw: math blocks are math_ref +
// speech_text + svg_url, the delimited formulas of the texts are placeholders with the table math_assets of their rich
// content, ADR-0111) to one plain text in lang, at most max runes, with the table of its formulas (at most limit): a
// math block becomes a block placeholder at its place, every placeholder of the text names a MathAssetRef of the table
// (HintResult.hint, ActivityResponseResult.explanation + explanation_math_assets, F063-AC-18). A formula without
// svg_url leaves the text; the LaTeX never reaches this point.
func StudentText(raw json.RawMessage, lang string, maxRunes, limit int) (string, []mathx.AssetRef) {
	if len(raw) == 0 || string(raw) == "null" {
		return "", nil
	}
	resolved, _ := i18ntext.Resolve(raw, lang, lang)
	var v any
	if json.Unmarshal(resolved, &v) != nil {
		return "", nil
	}
	lookup := map[string]mathx.AssetRef{}
	var parts []string
	var rec func(x any)
	rec = func(x any) {
		switch t := x.(type) {
		case string:
			parts = append(parts, t)
		case map[string]any:
			if refs, ok := t[mathx.TableKey].([]any); ok {
				for _, e := range refs {
					if m, ok := e.(map[string]any); ok {
						if r, ok := tableRef(m); ok {
							lookup[r.MathID] = r
						}
					}
				}
			}
			if r, ok := mathx.BlockRef(t); ok {
				lookup[r.MathID] = r
				parts = append(parts, mathx.Placeholder(r.MathID, true))
				return
			}
			if s, ok := t["text"].(string); ok {
				parts = append(parts, s)
				return
			}
			for _, k := range []string{"blocks", "items"} {
				if b, ok := t[k]; ok {
					rec(b)
					return
				}
			}
		case []any:
			for _, e := range t {
				rec(e)
			}
		}
	}
	rec(v)
	return FitText(strings.TrimSpace(strings.Join(parts, " ")), maxRunes, lookup, limit)
}

// tableRef reads a MathAssetRef of a formula table (math_id = sha256, svg_url required).
func tableRef(m map[string]any) (mathx.AssetRef, bool) {
	id, _ := m["math_id"].(string)
	u, _ := m["svg_url"].(string)
	if id == "" || u == "" {
		return mathx.AssetRef{}, false
	}
	sha, _ := m["sha256"].(string)
	speech, _ := m["speech_text"].(string)
	return mathx.AssetRef{MathID: id, SVGURL: u, SHA256: sha, SpeechText: speech}, true
}

// VersionFormulas decodes the stored formulas of a version (math_assets: [{latex, svg_asset, speech_text}]); nil when
// none or not readable.
func VersionFormulas(raw json.RawMessage) []mathx.Rendered {
	var out []mathx.Rendered
	if len(raw) == 0 || json.Unmarshal(raw, &out) != nil {
		return nil
	}
	return out
}
