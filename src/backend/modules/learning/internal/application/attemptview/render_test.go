package attemptview

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/dto"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/activity"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/activity/plugins"
)

func quizSource(t *testing.T, title string, mathAssets string) (Source, *activity.Registry) {
	t.Helper()
	reg := plugins.Registry()
	p, ok := reg.Get(activity.Quiz)
	if !ok {
		t.Fatal("no quiz plugin")
	}
	cfg, err := activity.ParseConfig(json.RawMessage(`{"content":{"question_source":{"kind":"questions","questions":[{"question_version_id":"` +
		uuid.NewString() + `"}]}},"interaction":{"shuffle_items":false,"shuffle_options":false},"evaluation":{"strategies":["auto"],` +
		`"max_score":10,"pass_threshold":0.5},"feedback":{"timing":"immediate"},"completion_rule":{"mode":"submit"}}`))
	if err != nil {
		t.Fatal(err)
	}
	body := `{"activity_type":"quiz","instructions":"Trả lời từng câu."`
	if mathAssets != "" {
		body += `,"math_assets":` + mathAssets
	}
	body += `}`
	return Source{Doc: dto.Doc{ID: uuid.New()}, Version: dto.DocVersion{ID: uuid.New(), VersionNo: 1, Title: json.RawMessage(title),
		ContentLanguage: "vi", Body: json.RawMessage(body)}, Body: ParseBody(json.RawMessage(body)), Config: cfg, Plugin: p}, reg
}

func cdnURL(key string) string { return "https://cdn.test/ew-media-public/" + key }

// F063-AC-13 (ADR-0056): a student who asked for English on a Vietnamese-only activity gets the Vietnamese text with
// translation_missing = true and display_language = the language served.
func TestRenderTranslationMissing(t *testing.T) {
	src, reg := quizSource(t, `"Luyện bảng nhân"`, "")
	en := Render(src, reg, "en", cdnURL)
	if !en.TranslationMissing || en.DisplayLanguage != dto.LocaleOf("vi") || en.Title != "Luyện bảng nhân" {
		t.Fatalf("en on a vi activity: %+v", en)
	}
	if vi := Render(src, reg, "vi", cdnURL); vi.TranslationMissing {
		t.Fatalf("vi on a vi activity: %+v", vi)
	}
	both, reg := quizSource(t, `{"vi":"Luyện bảng nhân","en":"Times tables"}`, "")
	both.Body.Instructions = json.RawMessage(`{"vi":"Trả lời.","en":"Answer."}`)
	if r := Render(both, reg, "en", cdnURL); r.TranslationMissing || r.Title != "Times tables" || r.DisplayLanguage != dto.LocaleOf("en") {
		t.Fatalf("translated activity: %+v", r)
	}
}

// F063-AC-18 (ADR-0055): ActivityRender.math_assets are MathAssetRef with the CDN svg_url, never the stored LaTeX.
func TestRenderMathAssets(t *testing.T) {
	sha := strings.Repeat("c", 64)
	src, reg := quizSource(t, `"Phân số"`, `[{"latex":"\\frac{3}{4}","svg_asset":"math/`+sha+`.svg","speech_text":"ba phần tư"}]`)
	r := Render(src, reg, "vi", cdnURL)
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		MathAssets []map[string]any `json:"math_assets"`
	}
	_ = json.Unmarshal(b, &v)
	if len(v.MathAssets) != 1 || v.MathAssets[0]["svg_url"] != "https://cdn.test/ew-media-public/math/"+sha+".svg" ||
		v.MathAssets[0]["math_id"] != sha || v.MathAssets[0]["speech_text"] != "ba phần tư" {
		t.Fatalf("math_assets: %s", b)
	}
	if strings.Contains(string(b), "latex") || strings.Contains(string(b), "svg_asset") {
		t.Fatalf("stored formula fields reached the client: %s", b)
	}
	none, reg := quizSource(t, `"Không công thức"`, "")
	if b, _ := json.Marshal(Render(none, reg, "vi", cdnURL)); strings.Contains(string(b), "math_assets") {
		t.Fatalf("empty math_assets: %s", b)
	}
}
