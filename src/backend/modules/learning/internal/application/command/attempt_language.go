package command

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/i18ntext"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/question"
)

type requestedLanguageKey struct{}

// withRequestedLanguage carries the language a student asks for (the Accept-Language of a start, pause or submit) to
// the view of the attempt: the attempt keeps the language it displays (ADR-0056 §3), translation_missing compares with
// the request (F063-AC-13). An empty header leaves ctx as is.
func withRequestedLanguage(ctx context.Context, acceptLanguage string) context.Context {
	if strings.TrimSpace(acceptLanguage) == "" {
		return ctx
	}
	return context.WithValue(ctx, requestedLanguageKey{}, i18ntext.Locale(acceptLanguage))
}

// requestedLanguage is the language set by withRequestedLanguage ("" = none: compare with the displayed language).
func requestedLanguage(ctx context.Context) string {
	s, _ := ctx.Value(requestedLanguageKey{}).(string)
	return s
}

// itemsLanguage is the language an attempt on questions only (ad-hoc, question set assignment, exam) displays and
// records (ADR-0056 §3, ACTIVITY_ENGINE §6.4) [Proposed]: the language asked when every pinned question has it (stem and
// render payload; a plain string is written in the content_language of its version), else the other language — the one
// the questions without translation fall back to. No item: the language asked.
func itemsLanguage(acceptLanguage string, items []question.Rendered) string {
	want := i18ntext.Locale(acceptLanguage)
	for _, it := range items {
		doc, err := json.Marshal(map[string]any{"stem": it.Stem, "payload": it.Payload})
		if err != nil {
			continue
		}
		lang := it.Language
		if lang == "" {
			lang = i18ntext.VI
		}
		if _, served := i18ntext.Resolve(doc, want, lang); served != want {
			return i18ntext.Other(want)
		}
	}
	return want
}
