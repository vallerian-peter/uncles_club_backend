package utils

import (
	"net/http"
	"strings"
)

// DefaultLocale is used when no supported language is requested.
const DefaultLocale = "en"

// SupportedLocales lists BCP47-style prefixes we translate (first match wins).
var SupportedLocales = []string{"sw", "en"}

// LocaleFromRequest resolves UI language for API errors.
// Priority: X-Locale header, then Accept-Language, then DefaultLocale.
func LocaleFromRequest(r *http.Request) string {
	if r == nil {
		return DefaultLocale
	}
	if v := strings.TrimSpace(r.Header.Get("X-Locale")); v != "" {
		return normalizeLocaleTag(v)
	}
	if v := strings.TrimSpace(r.Header.Get("Accept-Language")); v != "" {
		return parseAcceptLanguage(v)
	}
	return DefaultLocale
}

func normalizeLocaleTag(raw string) string {
	lower := strings.ToLower(raw)
	for _, loc := range SupportedLocales {
		if lower == loc || strings.HasPrefix(lower, loc+"-") {
			return loc
		}
	}
	return DefaultLocale
}

// parseAcceptLanguage handles values like "sw-TZ,sw;q=0.9,en;q=0.8".
func parseAcceptLanguage(header string) string {
	parts := strings.Split(header, ",")
	for _, part := range parts {
		tag := strings.TrimSpace(strings.Split(part, ";")[0])
		if tag == "" {
			continue
		}
		base := strings.ToLower(strings.Split(tag, "-")[0])
		for _, loc := range SupportedLocales {
			if base == loc {
				return loc
			}
		}
	}
	return DefaultLocale
}
