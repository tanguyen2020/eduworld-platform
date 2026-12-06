package command

import (
	"context"
	"testing"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/question"
)

func paragraph(text any) map[string]any {
	return map[string]any{"blocks": []any{map[string]any{"type": "paragraph", "text": text}}}
}

// ADR-0056 §3 (ACTIVITY_ENGINE §6.4): an attempt on questions (ad-hoc, question set assignment, exam) records the
// language it displays — the language asked when every pinned question has it, else the content language the
// questions fall back to — never the requested language as such.
func TestItemsLanguage(t *testing.T) {
	both := question.Rendered{Language: "vi", Stem: paragraph(map[string]any{"vi": "Bảy nhân tám?", "en": "Seven times eight?"}),
		Payload: map[string]any{"options": []any{map[string]any{"id": "o_a", "content": paragraph(map[string]any{"vi": "năm mươi sáu", "en": "fifty-six"})}}}}
	viOnly := question.Rendered{Language: "vi", Stem: paragraph("7 × 8 = ?"),
		Payload: map[string]any{"options": []any{map[string]any{"id": "o_a", "content": paragraph("56")}}}}
	stemOnly := question.Rendered{Language: "vi", Stem: paragraph(map[string]any{"vi": "Bảy nhân tám?", "en": "Seven times eight?"}),
		Payload: map[string]any{"options": []any{map[string]any{"id": "o_a", "content": paragraph("năm mươi sáu")}}}}
	enOnly := question.Rendered{Language: "en", Stem: paragraph("What is 7 × 8?")}
	for _, tc := range []struct {
		name, accept string
		items        []question.Rendered
		want         string
	}{
		{"en asked, translated", "en-US,en;q=0.9", []question.Rendered{both}, "en"},
		{"en asked, vi only", "en-US", []question.Rendered{viOnly}, "vi"},
		{"en asked, one item without translation", "en-US", []question.Rendered{both, viOnly}, "vi"},
		{"en asked, option text not translated", "en-US", []question.Rendered{stemOnly}, "vi"},
		{"vi asked, vi content", "vi-VN", []question.Rendered{viOnly, both}, "vi"},
		{"vi asked, English subject", "vi-VN", []question.Rendered{enOnly}, "en"},
		{"no header", "", []question.Rendered{enOnly}, "en"},
		{"no item", "en-US", nil, "en"},
	} {
		if got := itemsLanguage(tc.accept, tc.items); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}

// F063-AC-13: the requested language of a pause or submit is the Accept-Language of that request (an empty header
// keeps the displayed language).
func TestRequestedLanguage(t *testing.T) {
	ctx := context.Background()
	if got := requestedLanguage(withRequestedLanguage(ctx, "en-US,en;q=0.9")); got != "en" {
		t.Errorf("en-US: %q", got)
	}
	if got := requestedLanguage(withRequestedLanguage(ctx, " ")); got != "" {
		t.Errorf("empty header: %q", got)
	}
}
