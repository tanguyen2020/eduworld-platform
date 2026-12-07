package devseed

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/mathx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/question"
)

// otherPaint is a fill/stroke that is not currentColor or none: the game tints formulas with its Theme (F063-AC-19).
var otherPaint = regexp.MustCompile(`(fill|stroke)="(?:[^"cn]|c[^u]|n[^o])[^"]*"`)

// F063 quickstart scenarios 2–5, 9, 10 (LOCAL_DEVELOPMENT §5): the player seed of the repository is platform content of
// th-demo-a only, in vi only, with [DEV] stems; the quiz has formulas whose LaTeX passes the server allowlist and whose
// SVG survives the server sanitizer in monochrome, 2 hint levels per question and a feedback on every option; the
// interactive exercise covers the other auto-graded types; the quiz inline-math writes its formulas inside the texts
// (ADR-0111, checkInlineMathQuiz); the assignments give the quiz in practice (hints, feedback) and graded with
// result_release manual, the exercise in practice and the inline-math quiz in practice (follow_latest), to DEMOA1 khối 3.
func TestPlayerSeedFilesValid(t *testing.T) {
	var f LessonFile
	if err := LoadJSON(seedPath("content", "player_g3.dev.json"), &f); err != nil {
		t.Fatal(err)
	}
	if f.GradeLevel != 3 || f.SubjectCode != "math" || len(f.Comment) == 0 || len(f.Media) != 0 || f.OwnerTenantCode != "" ||
		!slices.Equal(f.TenantCodes, []string{"th-demo-a"}) {
		t.Fatalf("unexpected header: grade %d, tenants %v, owner %q, media %d", f.GradeLevel, f.TenantCodes, f.OwnerTenantCode, len(f.Media))
	}
	questions := map[string]map[string]any{}
	for _, q := range f.Questions {
		if !strings.HasPrefix(q.Key, "devseed-pl-") {
			t.Fatalf("question %s: seed tag devseed-pl-*", q.Key)
		}
		blocks := q.Body["stem"].(map[string]any)["blocks"].([]any)
		if text, _ := blocks[0].(map[string]any)["text"].(string); !strings.HasPrefix(text, "[DEV] ") {
			t.Fatalf("question %s: the stem starts with [DEV]", q.Key)
		}
		for _, k := range []string{"answer_key", "feedback", "hints", "explanation", "correct_option_id"} {
			if _, ok := q.Body["render_payload"].(map[string]any)[k]; ok {
				t.Fatalf("question %s: %s in the render payload (R6)", q.Key, k)
			}
		}
		questions[q.Key] = q.Body
	}
	acts := map[string]LessonActivity{}
	for _, a := range f.Activities {
		acts[a.Key] = a
		fb := a.Config["feedback"].(map[string]any)
		in := a.Config["interaction"].(map[string]any)
		if fb["timing"] != "immediate" || in["hints_enabled"] != true {
			t.Fatalf("activity %s: immediate feedback and hints required (F063-AC-14…AC-16)", a.Key)
		}
	}
	quiz, ok := acts["formula-quiz"]
	if !ok || quiz.ActivityType != "quiz" {
		t.Fatal("formula-quiz quiz missing")
	}
	formulas := 0
	for _, key := range activityQuestions(t, quiz) {
		body := questions[key]
		if !slices.Contains([]string{"single_choice", "multiple_choice", "true_false", "image_based"}, body["type"].(string)) {
			t.Fatalf("question %s: type %v not allowed in a quiz", key, body["type"])
		}
		if hints, _ := body["hints"].([]any); len(hints) != 2 {
			t.Fatalf("question %s: 2 hint levels required (F063-AC-15, AC-16), got %d", key, len(hints))
		}
		if opts, ok := body["render_payload"].(map[string]any)["options"].([]any); ok {
			for _, o := range opts {
				if fb, _ := o.(map[string]any)["feedback"].(string); fb == "" || len([]rune(fb)) > 500 {
					t.Fatalf("question %s: every option needs a feedback ≤ 500 characters (F063-AC-14)", key)
				}
			}
		}
		formulas += checkFormulas(t, key, body)
	}
	if formulas < 5 {
		t.Fatalf("formulas in the quiz: %d", formulas)
	}
	checkInlineMathQuiz(t, acts, questions)
	// F063-AC-17 (scenario 5): question 1 of the quiz points to a worked example of a [DEV] lesson of the file that
	// shares its objective (the lesson objectives are given to the block, F024-AC-08).
	if err := f.Validate(); err != nil {
		t.Fatal(err)
	}
	ref, _ := questions["devseed-pl-f1"]["worked_example_ref"].(map[string]any)
	if len(f.Lessons) != 1 || ref == nil || ref["content_item_id"] != "{{lesson:"+f.Lessons[0].Key+"}}" ||
		!slices.Equal(f.Lessons[0].ObjectiveCodes, f.Questions[0].ObjectiveCodes) || f.Lessons[0].TopicCode != f.Questions[0].TopicCode {
		t.Fatalf("worked example of devseed-pl-f1: ref %v, lessons %+v", ref, f.Lessons)
	}
	if !slices.ContainsFunc(f.Lessons[0].Blocks, func(b any) bool {
		m, _ := b.(map[string]any)
		return m["kind"] == "worked_example" && m["id"] == ref["block_id"]
	}) {
		t.Fatalf("lesson %s has no worked_example block %v", f.Lessons[0].Key, ref["block_id"])
	}
	// A client without Lesson.worked_examples shows the title and the summary, which states the steps ([DEV]).
	if s := f.Lessons[0].Summary; !strings.HasPrefix(s, "[DEV] ") || !strings.Contains(s, "49 + 7 = 56") || !strings.Contains(s, "7 × 8 = 56") {
		t.Fatalf("lesson %s summary must state the steps: %q", f.Lessons[0].Key, s)
	}
	// F149-AC-14: step 1 of the worked example has a formula with its rendered SVG (lesson math_assets, checked like the
	// formulas of the quiz) and the example ends with a self_explain_prompt.
	var we map[string]any
	for _, b := range f.Lessons[0].Blocks {
		if m, _ := b.(map[string]any); m["id"] == ref["block_id"] {
			we = m
		}
	}
	steps, _ := we["steps"].([]any)
	if len(steps) != 3 || we["self_explain_prompt"] == nil {
		t.Fatalf("worked example %v: 3 steps and a self_explain_prompt", ref["block_id"])
	}
	if n := checkFormulaDocs(t, "lesson "+f.Lessons[0].Key, f.Lessons[0].MathAssets, steps[0]); n != 1 {
		t.Fatalf("step 1 of the worked example: %d formulas, want 1", n)
	}
	checkFormulaDocs(t, "lesson "+f.Lessons[0].Key, f.Lessons[0].MathAssets, f.Lessons[0].Blocks)
	types := []string{}
	for _, key := range activityQuestions(t, acts["all-types"]) {
		types = append(types, questions[key]["type"].(string))
	}
	slices.Sort(types)
	if acts["all-types"].ActivityType != "interactive_exercise" ||
		!slices.Equal(types, []string{"drag_drop", "fill_in_blank", "interactive", "matching", "numeric", "ordering", "short_answer"}) {
		t.Fatalf("interactive exercise types: %v", types)
	}
	// Every question passes the semantic validation of the server (F022-AC-02…05; interactive: a registered widget
	// version, its validator, config and params, F023-AC-09); a balance_scale question can be solved within max_moves
	// and the server grades the solving log correct (F023-AC-10, AC-11), a log that does not balance wrong.
	reg := question.Full()
	interactive := 0
	for _, q := range f.Questions {
		a := authoringOf(t, q.Key, q.Body)
		if err := reg.Validate(a, question.Limits{AssetsPerVersion: 50}); err != nil {
			t.Fatalf("question %s refused by the server validation: %v", q.Key, err)
		}
		if a.Type == question.Interactive {
			interactive++
			checkBalanceSolvable(t, reg, q.Key, a)
		}
	}
	if interactive != 1 {
		t.Fatalf("interactive questions: %d, want 1 (balance_scale)", interactive)
	}
	var af AssignmentFile
	if err := LoadJSON(seedPath("assignments", "demoa1_g3_player.dev.json"), &af); err != nil {
		t.Fatal(err)
	}
	if af.TenantCode != "th-demo-a" || af.SchoolCode != "DEMOA1" || af.Author != "ad.truong.a" {
		t.Fatalf("assignment file header %+v", af)
	}
	seen := map[string]bool{}
	for _, a := range af.Assignments {
		key, ok := strings.CutPrefix(a.Content, lessonActivityPrefix)
		if !ok || acts[key].Key == "" || a.GradeLevel != 3 || !strings.HasPrefix(a.Title, "[DEV] ") || a.MaxAttempts < 2 ||
			len(a.ExcludeUsernames) != 0 {
			t.Fatalf("assignment %+v", a)
		}
		release := a.ResultRelease
		if release == "" {
			release = "immediate"
		}
		latest := ""
		if a.FollowLatest {
			latest = "/latest"
		}
		seen[key+"/"+a.Mode+"/"+release+latest] = true
	}
	// The pinned practice quiz keeps the version it was assigned with (CONTENT_MODEL §5.2); the follow_latest one gives
	// every new attempt the current version, so a corrected seed (seed/README, re-run) reaches students through it.
	for _, want := range []string{"formula-quiz/practice/immediate", "formula-quiz/practice/immediate/latest", "all-types/practice/immediate",
		"all-types/practice/immediate/latest", "formula-quiz/graded/manual", "inline-math/practice/immediate/latest"} {
		if !seen[want] {
			t.Fatalf("assignment %s missing (got %v)", want, seen)
		}
	}
}

var (
	inlinePlaceholder = regexp.MustCompile(`\[\[math:[0-9a-f]{64}\]\]`)
	blockPlaceholder  = regexp.MustCompile(`\[\[math-block:[0-9a-f]{64}\]\]`)
)

// ADR-0111 (CONTENT_MODEL §9.1), live check of the placeholders (LOCAL_DEVELOPMENT §5.2): the quiz inline-math has one
// single_choice question whose formulas are all written inside its texts — `\( … \)` mid-sentence in the stem, with
// words around it in an answer option, in every option feedback and hint, and one `\[ … \]` between the sentences of
// the explanation — each with a rendered math asset (checkFormulas), so the transformation of the server
// (mathx.StudentRaw, mathx.Placehold) on the seed body gives placeholders whose formula has a stored SVG and no LaTeX.
func checkInlineMathQuiz(t *testing.T, acts map[string]LessonActivity, questions map[string]map[string]any) {
	t.Helper()
	quiz, ok := acts["inline-math"]
	if !ok || quiz.ActivityType != "quiz" || !strings.HasPrefix(quiz.Title, "[DEV] ") {
		t.Fatalf("inline-math quiz missing: %+v", quiz)
	}
	keys := activityQuestions(t, quiz)
	body := questions[keys[0]]
	if len(keys) != 1 || body == nil || body["type"] != "single_choice" {
		t.Fatalf("inline-math: one single_choice question, got %v", keys)
	}
	key := keys[0]
	raw, _ := json.Marshal(body)
	if strings.Contains(string(raw), `"type":"math"`) {
		t.Fatalf("question %s: formulas written inside the texts only, no math block", key)
	}
	// words and a formula in one text; mid = words on both sides of the first formula.
	withWords := func(s string, mid bool) bool {
		loc := delimitedFormula.FindStringIndex(s)
		if loc == nil || strings.TrimSpace(delimitedFormula.ReplaceAllString(s, "")) == "" {
			return false
		}
		return !mid || (strings.TrimSpace(s[:loc[0]]) != "" && strings.TrimSpace(s[loc[1]:]) != "")
	}
	firstText := func(doc any) string {
		blocks, _ := doc.(map[string]any)["blocks"].([]any)
		if len(blocks) == 0 {
			return ""
		}
		s, _ := blocks[0].(map[string]any)["text"].(string)
		return s
	}
	if s := firstText(body["stem"]); !strings.Contains(s, `\(`) || !withWords(s, true) {
		t.Fatalf("question %s: the stem has an inline formula mid-sentence: %q", key, s)
	}
	tiles := 0
	for _, o := range body["render_payload"].(map[string]any)["options"].([]any) {
		opt := o.(map[string]any)
		if withWords(firstText(opt["content"]), false) {
			tiles++
		}
		if fb, _ := opt["feedback"].(string); !strings.Contains(fb, `\(`) || !withWords(fb, false) {
			t.Fatalf("question %s: option %v feedback has an inline formula with words: %q", key, opt["id"], fb)
		}
	}
	if tiles < 2 {
		t.Fatalf("question %s: %d options with words and a formula, want ≥ 2", key, tiles)
	}
	hints, _ := body["hints"].([]any)
	for i, h := range hints {
		if s := firstText(h); !strings.Contains(s, `\(`) || !withWords(s, true) {
			t.Fatalf("question %s: hint %d has an inline formula mid-sentence: %q", key, i+1, s)
		}
	}
	if s := firstText(body["explanation"]); !strings.Contains(s, `\[`) || !strings.Contains(s, `\(`) ||
		!withWords(s[strings.Index(s, `\[`):], false) || strings.TrimSpace(s[:strings.Index(s, `\[`)]) == "" {
		t.Fatalf("question %s: the explanation has a \\[ … \\] formula between sentences and an inline one: %q", key, s)
	}
	if n := checkFormulas(t, key, body); n < 10 {
		t.Fatalf("question %s: %d formulas written in its texts, want ≥ 10", key, n)
	}
	// What a student receives (ADR-0111 §2, §3): each formula a placeholder of its stored SVG, at its place, with its
	// table; nothing of the LaTeX.
	var rendered []mathx.Rendered
	for _, a := range body["math_assets"].([]any) {
		m := a.(map[string]any)
		clean, err := mathx.SanitizeSVG([]byte(m["svg"].(string)), mathx.MathProfile, mathx.DefaultLimits.SVGMaxBytes)
		if err != nil {
			t.Fatal(err)
		}
		rendered = append(rendered, mathx.Rendered{Latex: m["latex"].(string), SVGAsset: mathx.Key(mathx.Hash(clean)),
			SpeechText: m["speech_text"].(string)})
	}
	url := func(k string) string { return "https://cdn.example.invalid/ew-media-public/" + k }
	var student strings.Builder
	for _, doc := range append([]any{body["stem"], body["render_payload"], body["explanation"]}, hints...) {
		b, _ := json.Marshal(doc)
		student.Write(mathx.StudentRaw(b, rendered, url))
	}
	refs := mathx.Refs(rendered, url)
	for _, o := range body["render_payload"].(map[string]any)["options"].([]any) {
		text, table := mathx.Placehold(o.(map[string]any)["feedback"].(string), refs, 20)
		if len(table) == 0 || !inlinePlaceholder.MatchString(text) {
			t.Fatalf("question %s: option feedback %q has no placeholder with its table", key, text)
		}
		student.WriteString(text)
	}
	out := student.String()
	for _, leak := range []string{`\(`, `\[`, `frac`, `"latex"`} {
		if strings.Contains(out, leak) {
			t.Fatalf("question %s: %s reaches the student: %s", key, leak, out)
		}
	}
	if n, b := len(inlinePlaceholder.FindAllString(out, -1)), len(blockPlaceholder.FindAllString(out, -1)); n < 10 || b != 1 {
		t.Fatalf("question %s: %d inline and %d block placeholders for the student, want ≥ 10 and 1: %s", key, n, b, out)
	}
}

// activityQuestions returns the seed keys of the question placeholders of an activity.
func activityQuestions(t *testing.T, a LessonActivity) []string {
	t.Helper()
	var keys []string
	src := a.Config["content"].(map[string]any)["question_source"].(map[string]any)
	for _, q := range src["questions"].([]any) {
		ref := q.(map[string]any)["question_version_id"].(string)
		keys = append(keys, strings.TrimSuffix(strings.TrimPrefix(ref, "{{question:"), "}}"))
	}
	if len(keys) == 0 {
		t.Fatalf("activity %s has no question", a.Key)
	}
	return keys
}

// checkFormulas checks that every formula of a question — math block or written inside a text (`\( … \)`, `\[ … \]`,
// ADR-0111) of its stem, options, option feedback, hints and explanation — has a math asset (and every asset a
// formula) whose LaTeX passes the allowlist and whose SVG is kept whole by the sanitizer of the server in monochrome;
// it returns the number of formulas written.
func checkFormulas(t *testing.T, key string, body map[string]any) int {
	t.Helper()
	assets, _ := body["math_assets"].([]any)
	return checkFormulaDocs(t, "question "+key, assets, body["stem"], body["render_payload"], body["hints"], body["explanation"])
}

// delimitedFormula matches a formula written inside a text, like mathx (the delimiters of the portal editor).
var delimitedFormula = regexp.MustCompile(`\\\(([\s\S]*?)\\\)|\\\[([\s\S]*?)\\\]`)

// textFormulas lists the trimmed LaTeX of the formulas written inside the strings of doc (the server looks them up by
// trimmed LaTeX in the math_assets of the version).
func textFormulas(doc any) []string {
	var out []string
	var walk func(v any)
	walk = func(v any) {
		switch x := v.(type) {
		case string:
			for _, m := range delimitedFormula.FindAllStringSubmatch(x, -1) {
				out = append(out, strings.TrimSpace(m[1]+m[2]))
			}
		case map[string]any:
			for _, e := range x {
				walk(e)
			}
		case []any:
			for _, e := range x {
				walk(e)
			}
		}
	}
	walk(doc)
	return out
}

// checkFormulaDocs applies the rules of checkFormulas to the formulas of docs and their math assets.
func checkFormulaDocs(t *testing.T, what string, assets []any, docs ...any) int {
	t.Helper()
	var latex []string
	var walk func(v any)
	walk = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			if x["type"] == "math" {
				latex = append(latex, x["latex"].(string))
			}
			for _, e := range x {
				walk(e)
			}
		case []any:
			for _, e := range x {
				walk(e)
			}
		}
	}
	for _, d := range docs {
		walk(d)
		latex = append(latex, textFormulas(d)...)
	}
	distinct := slices.Clone(latex)
	slices.Sort(distinct)
	distinct = slices.Compact(distinct)
	if len(latex) == 0 || len(assets) != len(distinct) {
		t.Fatalf("%s: %d distinct formulas, %d math assets", what, len(distinct), len(assets))
	}
	for _, a := range assets {
		m := a.(map[string]any)
		l, _ := m["latex"].(string)
		svg, _ := m["svg"].(string)
		speech, _ := m["speech_text"].(string)
		if !slices.Contains(latex, l) || speech == "" {
			t.Fatalf("%s: asset %q without its math block or speech text", what, l)
		}
		if err := mathx.ValidateLatex(l, mathx.DefaultLimits); err != nil {
			t.Fatalf("%s: LaTeX %q refused: %v", what, l, err)
		}
		clean, err := mathx.SanitizeSVG([]byte(svg), mathx.MathProfile, mathx.DefaultLimits.SVGMaxBytes)
		if err != nil || !strings.Contains(string(clean), "<path") || !strings.Contains(svg, `fill="currentColor"`) || otherPaint.MatchString(svg) {
			t.Fatalf("%s: SVG of %q not a monochrome MathJax SVG kept by the sanitizer (%v)", what, l, err)
		}
	}
	return len(latex)
}

// authoringOf builds the authoring form the server validates from the body of a seed question (math_assets keep the
// latex of each formula; the server stores the SVG as svg_asset).
func authoringOf(t *testing.T, key string, body map[string]any) question.Authoring {
	t.Helper()
	raw := func(k string) json.RawMessage {
		if body[k] == nil {
			return nil
		}
		b, err := json.Marshal(body[k])
		if err != nil {
			t.Fatalf("question %s: %s: %v", key, k, err)
		}
		return b
	}
	a := question.Authoring{Type: question.Type(body["type"].(string)), Stem: raw("stem"), RenderPayload: raw("render_payload"),
		AnswerKey: raw("answer_key"), Explanation: raw("explanation"), Language: "vi"}
	a.MaxScore, _ = body["max_score"].(float64)
	for k, v := range map[string]any{"scoring_rule": &a.Scoring, "hints": &a.Hints, "math_assets": &a.MathAssets} {
		if b := raw(k); b != nil {
			if err := json.Unmarshal(b, v); err != nil {
				t.Fatalf("question %s: %s: %v", key, k, err)
			}
		}
	}
	return a
}

// checkBalanceSolvable finds the smallest set of the offered weights that balances the left pan of a balance_scale
// question within max_moves and grades its placing log, then a log that leaves the scale unbalanced.
func checkBalanceSolvable(t *testing.T, reg *question.Registry, key string, a question.Authoring) {
	t.Helper()
	var p struct {
		Widget        string `json:"widget"`
		WidgetVersion string `json:"widget_version"`
		Config        struct {
			Left      []int `json:"left_weights"`
			Available []int `json:"available_weights"`
			MaxMoves  int   `json:"max_moves"`
		} `json:"config"`
	}
	if err := json.Unmarshal(a.RenderPayload, &p); err != nil || p.Widget != "balance_scale" || p.WidgetVersion != "1.0" {
		t.Fatalf("question %s: not a balance_scale@1.0 question (%v)", key, err)
	}
	if !a.Scoring.RequireActionLog {
		t.Fatalf("question %s: require_action_log so the server replays the log of the client", key)
	}
	target := 0
	for _, w := range p.Config.Left {
		target += w
	}
	var best []int
	n := len(p.Config.Available)
	for mask := 1; mask < 1<<n; mask++ {
		var set []int
		sum := 0
		for i, w := range p.Config.Available {
			if mask&(1<<i) != 0 {
				set, sum = append(set, w), sum+w
			}
		}
		if sum == target && (best == nil || len(set) < len(best)) {
			best = set
		}
	}
	if best == nil || len(best) > p.Config.MaxMoves {
		t.Fatalf("question %s: no set of %v weighs %d within %d moves", key, p.Config.Available, target, p.Config.MaxMoves)
	}
	h, err := reg.Handler(question.Interactive)
	if err != nil {
		t.Fatal(err)
	}
	grade := func(right []int) bool {
		log := make([]map[string]any, 0, len(right))
		for i, w := range right {
			log = append(log, map[string]any{"t_ms": i * 1000, "action": "place", "args": map[string]any{"w": w}})
		}
		resp, _ := json.Marshal(map[string]any{"state": map[string]any{"right_weights": right}, "action_log": log})
		frac, _, _, err := h.Grade(question.Content{Type: a.Type, Render: a.RenderPayload, AnswerKey: a.AnswerKey, Scoring: a.Scoring,
			MaxScore: a.MaxScore}, resp)
		if err != nil {
			t.Fatalf("question %s: grade %v: %v", key, right, err)
		}
		return frac == 1
	}
	if !grade(best) || grade(best[:len(best)-1]) {
		t.Fatalf("question %s: %v must balance %d and %v must not", key, best, target, best[:len(best)-1])
	}
}
