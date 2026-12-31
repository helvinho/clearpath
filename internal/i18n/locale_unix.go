//go:build !windows

package i18n

import (
	"os"
	"strings"
)

// SystemLang detects the user's preferred UI language from POSIX locale
// environment variables, honoring the standard LC_ALL > LC_MESSAGES > LANG
// precedence. It returns "" when the locale is unset or neutral.
func SystemLang() string {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			return LangFromLocale(v)
		}
	}
	return ""
}
