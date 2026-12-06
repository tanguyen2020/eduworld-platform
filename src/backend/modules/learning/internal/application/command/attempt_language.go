package command

import (
	"context"
	"strings"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/i18ntext"
)

type requestedLanguageKey struct{}

// withRequestedLanguage carries the language a student asks for (the Accept-Language of a start) to the view of the
// attempt: the attempt keeps the language it displays (ADR-0056 §3), translation_missing compares with the request
// (F063-AC-13). An empty header leaves ctx as is.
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
