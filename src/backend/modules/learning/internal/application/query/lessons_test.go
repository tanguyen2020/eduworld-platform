package query

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/media"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
)

// TEST FAKE (R17): lessonSession runs fn in place of a database read transaction.
type lessonSession struct{}

func (lessonSession) Read(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

// TEST FAKE: lessonModel serves one released version, pinned versions by id and the student's session.
type lessonModel struct {
	released *read.LessonVersionView
	pinned   map[uuid.UUID]*read.LessonVersionView
	session  *read.LessonSessionView
}

func (m lessonModel) Version(_ context.Context, _ uuid.UUID, versionID *uuid.UUID) (*read.LessonVersionView, error) {
	if versionID == nil {
		return m.released, nil
	}
	return m.pinned[*versionID], nil
}

func (m lessonModel) Session(context.Context, uuid.UUID, uuid.UUID) (*read.LessonSessionView, error) {
	return m.session, nil
}

func (lessonModel) Activities(context.Context, []uuid.UUID) (map[uuid.UUID]read.ActivityInfo, error) {
	return map[uuid.UUID]read.ActivityInfo{}, nil
}

// TEST FAKE: lessonMedia is the media library of the tenant (other methods panic); a missing asset is 404 like the
// read model (other tenant or soft-deleted).
type lessonMedia struct {
	read.MediaReadModel
	assets map[uuid.UUID]media.Asset
}

func (m lessonMedia) Asset(_ context.Context, id uuid.UUID) (media.Asset, error) {
	a, ok := m.assets[id]
	if !ok {
		return media.Asset{}, problem.New(problem.NotFound, "")
	}
	return a, nil
}

// TEST FAKE: lessonSigner signs every key with an expiry of now + ttl and records the buckets it signed.
type lessonSigner struct {
	ttl     time.Duration
	buckets *[]string
}

func (s lessonSigner) URL(bucket, key string, now time.Time) (string, *time.Time) {
	*s.buckets = append(*s.buckets, bucket)
	exp := now.Add(s.ttl)
	return "https://cdn.example.invalid/" + key + "?exp=" + exp.UTC().Format(time.RFC3339) + "&sig=x", &exp
}

const (
	lsAudio      = "0f149000-0000-4000-8000-0000000000a1"
	lsAudioBusy  = "0f149000-0000-4000-8000-0000000000a2"
	lsImage      = "0f149000-0000-4000-8000-0000000000b1"
	lsAudioGone  = "0f149000-0000-4000-8000-0000000000a3"
	lsSVG        = "math/bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb.svg"
	lsPinnedBody = `{"completion_rule":"view_only","blocks":[{"kind":"worked_example","id":"we_old","problem":{"blocks":[{"type":"paragraph","text":"Cũ"}]},
		"steps":[{"content":{"blocks":[{"type":"paragraph","text":"Bước cũ"}]}}],"objective_ids":["0f149000-0000-4000-8000-0000000000e1"]}]}`
)

var lsReleasedBody = `{"completion_rule":"view_only","blocks":[
  {"kind":"rich_text","content":{"blocks":[{"type":"paragraph","text":"Mở đầu"}]}},
  {"kind":"worked_example","id":"we_mul7_add","title":{"vi":"Nhân 7"},
   "problem":{"blocks":[{"type":"paragraph","text":"Tính 7 × 8 khi em đã nhớ 7 × 7 = 49"}],"audio_ref":"` + lsAudio + `"},
   "steps":[
     {"content":{"blocks":[{"type":"paragraph","text":"Bước 1"},{"type":"math","latex":"7 \\times 8"}]},"audio_ref":"` + lsAudioBusy + `"},
     {"content":{"blocks":[{"type":"image","media_ref":"` + lsImage + `","alt":"Hình"}]}},
     {"content":{"blocks":[{"type":"paragraph","text":"Bước 3"}]},"audio_ref":"` + lsAudioGone + `"}],
   "objective_ids":["0f149000-0000-4000-8000-0000000000e1"],
   "self_explain_prompt":{"blocks":[{"type":"paragraph","text":"Vì sao lại cộng thêm 7?"}]}}],
 "math_assets":[{"latex":"7 \\times 8","svg_asset":"` + lsSVG + `","speech_text":"bảy nhân tám"}]}`

func lessonQuery(t *testing.T, m lessonModel, buckets *[]string, now time.Time) Lessons {
	t.Helper()
	ready := media.Asset{Kind: media.KindAudio, Status: media.StatusReady, Bucket: media.BucketPrivate,
		Variants: map[string]media.Variant{"ogg": {Key: "media/a1/ogg.ogg"}, "mp3": {Key: "media/a1/mp3.mp3"}}}
	ready.ID = uuid.MustParse(lsAudio)
	busy := media.Asset{ID: uuid.MustParse(lsAudioBusy), Kind: media.KindAudio, Status: media.StatusProcessing, Bucket: media.BucketPrivate}
	img := media.Asset{ID: uuid.MustParse(lsImage), Kind: media.KindImage, Status: media.StatusReady, Bucket: media.BucketPrivate,
		Variants: map[string]media.Variant{"webp_256": {Key: "media/b1/webp_256.webp"}, "webp_1024": {Key: "media/b1/webp_1024.webp"},
			"png_1024": {Key: "media/b1/png_1024.png"}}}
	return Lessons{Session: lessonSession{}, Model: m,
		Media:  lessonMedia{assets: map[uuid.UUID]media.Asset{ready.ID: ready, busy.ID: busy, img.ID: img}},
		Signer: lessonSigner{ttl: 10 * time.Minute, buckets: buckets}, Clock: func() time.Time { return now }}
}

func studentCtx() context.Context {
	tenant := uuid.New()
	return authz.WithPrincipal(context.Background(), authz.NewPrincipal(authz.PrincipalData{UserID: uuid.New(), TenantID: &tenant,
		UserType: authz.UserTypeStudent}))
}

func lessonVersionOf(no int, body string) *read.LessonVersionView {
	return &read.LessonVersionView{LessonID: uuid.New(), VersionID: uuid.New(), VersionNo: no, Status: "published",
		Title: json.RawMessage(`{"vi":"Ví dụ mẫu"}`), Body: json.RawMessage(body)}
}

// F149-AC-01, AC-02, AC-03, AC-04: the released version (no session) gives its worked examples with formulas as math_ref +
// speech_text, signed URLs (media_signed_url_ttl) for the ready assets only, and no answer, LaTeX or objective of a block.
func TestGetLessonWorkedExamples(t *testing.T) {
	now := time.Date(2026, 12, 6, 8, 0, 0, 0, time.UTC)
	var buckets []string
	q := lessonQuery(t, lessonModel{released: lessonVersionOf(2, lsReleasedBody)}, &buckets, now)
	out, err := q.Get(studentCtx(), uuid.New())
	if err != nil {
		t.Fatal(err)
	}
	if len(out.WorkedExamples) != 1 {
		t.Fatalf("worked_examples %+v, want one", out.WorkedExamples)
	}
	we := out.WorkedExamples[0]
	if we.ID != "we_mul7_add" || len(we.Steps) != 3 || string(we.Title) != `{"vi":"Nhân 7"}` {
		t.Fatalf("example %+v", we)
	}
	if we.Steps[0].AudioRef == nil || we.Steps[0].AudioRef.String() != lsAudioBusy || we.Steps[1].AudioRef != nil {
		t.Errorf("step audio refs %+v", we.Steps)
	}
	if !strings.Contains(string(we.Steps[0].Content), `"math_ref":"`+lsSVG+`"`) || !strings.Contains(string(we.Steps[0].Content), `"speech_text":"bảy nhân tám"`) {
		t.Errorf("formula of step 1: %s", we.Steps[0].Content)
	}
	// F063-AC-18 (ADR-0055 §5): the formula also carries the CDN URL of its SVG in the public bucket.
	if !strings.Contains(string(we.Steps[0].Content), `"svg_url":"https://cdn.example.invalid/`+lsSVG) {
		t.Errorf("svg_url of the formula of step 1: %s", we.Steps[0].Content)
	}
	if !strings.Contains(string(we.SelfExplainPrompt), "Vì sao lại cộng thêm 7?") || !strings.Contains(string(we.Problem), "7 × 7 = 49") {
		t.Errorf("problem %s / prompt %s", we.Problem, we.SelfExplainPrompt)
	}
	// AC-03: the ready audio (ogg variant) and image (webp_1024) are signed; the processing and missing assets have no entry.
	if len(we.Media) != 2 {
		t.Fatalf("media %+v, want the 2 ready assets", we.Media)
	}
	byID := map[string]string{}
	for _, m := range we.Media {
		byID[m.AssetID.String()] = m.Kind + " " + m.URL
	}
	exp := now.Add(10 * time.Minute).Format(time.RFC3339)
	if got := byID[lsAudio]; got != "audio https://cdn.example.invalid/media/a1/ogg.ogg?exp="+exp+"&sig=x" {
		t.Errorf("audio entry %q", got)
	}
	if got := byID[lsImage]; got != "image https://cdn.example.invalid/media/b1/webp_1024.webp?exp="+exp+"&sig=x" {
		t.Errorf("image entry %q", got)
	}
	count := map[string]int{}
	for _, b := range buckets {
		count[b]++
	}
	if count[media.BucketPrivate] != 2 || count[media.BucketPublic] != 1 {
		t.Errorf("signed buckets %v, want the 2 private media and the public formula", buckets)
	}
	// AC-04: no answer field, LaTeX, block objective or other block reaches the response.
	b, _ := json.Marshal(out)
	for _, banned := range []string{"answer_key", "correct_option_id", "explanation", "hints", `"feedback"`, `"latex"`, "Mở đầu", "0f149000-0000-4000-8000-0000000000e1"} {
		if strings.Contains(string(b), banned) {
			t.Errorf("getLesson contains %s: %s", banned, b)
		}
	}
}

// F149-AC-05 (ADR-0043, R31): a student whose session pinned version 1 sees the worked examples of version 1 although
// version 2 is released.
func TestGetLessonWorkedExamplesOfThePinnedVersion(t *testing.T) {
	v1 := lessonVersionOf(1, lsPinnedBody)
	m := lessonModel{released: lessonVersionOf(2, lsReleasedBody), pinned: map[uuid.UUID]*read.LessonVersionView{v1.VersionID: v1},
		session: &read.LessonSessionView{LessonVersionID: v1.VersionID, Status: "in_progress"}}
	var buckets []string
	out, err := lessonQuery(t, m, &buckets, time.Now()).Get(studentCtx(), uuid.New())
	if err != nil {
		t.Fatal(err)
	}
	if out.Version != 1 || len(out.WorkedExamples) != 1 || out.WorkedExamples[0].ID != "we_old" || len(out.WorkedExamples[0].Media) != 0 {
		t.Fatalf("pinned lesson %+v", out)
	}
}

// F149-AC-01: a version without worked example block has no worked_examples field; the other Lesson fields are unchanged.
func TestGetLessonWithoutWorkedExamples(t *testing.T) {
	var buckets []string
	body := `{"completion_rule":"view_only","blocks":[{"kind":"rich_text","content":{"blocks":[{"type":"paragraph","text":"x"}]}}]}`
	out, err := lessonQuery(t, lessonModel{released: lessonVersionOf(3, body)}, &buckets, time.Now()).Get(studentCtx(), uuid.New())
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(out)
	if strings.Contains(string(b), "worked_examples") || !strings.Contains(string(b), `"completion_rule":"view_only"`) {
		t.Fatalf("lesson %s", b)
	}
	// Without a media library or signer (wiring of older tests), the examples come without media.
	q := Lessons{Session: lessonSession{}, Model: lessonModel{released: lessonVersionOf(2, lsReleasedBody)}}
	out, err = q.Get(studentCtx(), uuid.New())
	if err != nil || len(out.WorkedExamples) != 1 || out.WorkedExamples[0].Media != nil {
		t.Fatalf("no signer: %+v %v", out.WorkedExamples, err)
	}
}

// F149-AC-04: staff are refused as before (GAME_ACCESS_STUDENT_ONLY).
func TestGetLessonRefusesStaff(t *testing.T) {
	tenant := uuid.New()
	ctx := authz.WithPrincipal(context.Background(), authz.NewPrincipal(authz.PrincipalData{UserID: uuid.New(), TenantID: &tenant,
		UserType: authz.UserTypeStaff}))
	var buckets []string
	_, err := lessonQuery(t, lessonModel{released: lessonVersionOf(2, lsReleasedBody)}, &buckets, time.Now()).Get(ctx, uuid.New())
	var pe *problem.Error
	if !errors.As(err, &pe) || pe.Code != problem.GameAccessStudentOnly {
		t.Fatalf("staff: %v", err)
	}
}
