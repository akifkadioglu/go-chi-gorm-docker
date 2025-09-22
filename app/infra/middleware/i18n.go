package middleware

import (
	"net/http"
	"strings"

	"github.com/akifkadioglu/starter/app/shared"
)

// I18nMiddleware adds internationalization support to requests
func I18nMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get language from various sources (priority order)
		lang := getLanguageFromRequest(r)

		// Create localizer for the detected language
		localizer := shared.GlobalI18n.GetLocalizer(lang)

		// Add localizer and language to request context
		ctx := shared.WithLocalizer(r.Context(), localizer)
		ctx = shared.WithLanguage(ctx, lang)

		// Continue with updated context
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func getLanguageFromRequest(r *http.Request) string {
	// 1. Check URL parameter
	if lang := r.URL.Query().Get("lang"); lang != "" {
		return normalizeLanguage(lang)
	}

	// 2. Check X-Language header
	if lang := r.Header.Get("X-Language"); lang != "" {
		return normalizeLanguage(lang)
	}

	// 3. Check Accept-Language header
	if lang := r.Header.Get("Accept-Language"); lang != "" {
		// Parse the first language from Accept-Language header
		languages := strings.Split(lang, ",")
		if len(languages) > 0 {
			firstLang := strings.TrimSpace(languages[0])
			if qIndex := strings.Index(firstLang, ";"); qIndex != -1 {
				firstLang = firstLang[:qIndex]
			}
			return normalizeLanguage(firstLang)
		}
	}

	// 4. Default to English
	return "en"
}

func normalizeLanguage(lang string) string {
	// Convert to lowercase and handle common variations
	lang = strings.ToLower(strings.TrimSpace(lang))

	// Handle language-country codes (e.g., en-US -> en)
	if strings.Contains(lang, "-") {
		parts := strings.Split(lang, "-")
		lang = parts[0]
	}

	// For now, we only support English
	switch lang {
	case "en", "english":
		return "en"
	// case "tr", "turkish":
	// 	return "tr"
	default:
		return "en" // Default to English
	}
}
