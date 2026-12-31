package i18n

import "strings"

// LangFromLocale maps a POSIX or BCP-47 locale tag (e.g. "pt_BR.UTF-8",
// "en-US") to one of the supported UI languages. Neutral/empty locales return
// "" so callers can keep their default; other languages fall back to English.
func LangFromLocale(locale string) string {
	l := strings.ToLower(strings.TrimSpace(locale))
	if l == "" || l == "c" || l == "posix" || strings.HasPrefix(l, "c.") || strings.HasPrefix(l, "posix.") {
		return ""
	}
	if strings.HasPrefix(l, "pt") {
		return LangPT
	}
	return LangEN
}
