package tui

import (
	"strings"
	"unicode"
)

// StripANSI removes ANSI CSI escape sequences so display width can be computed accurately.
func StripANSI(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	inEsc := false
	inCSI := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inCSI {
			if c >= 0x40 && c <= 0x7e {
				inCSI = false
			}
			continue
		}
		if inEsc {
			if c == '[' {
				inCSI = true
			}
			inEsc = false
			continue
		}
		if c == 0x1b {
			inEsc = true
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

// RuneWidth returns the approximate terminal column width of a rune.
// Zero for combining marks; 2 for CJK/fullwidth/emoji blocks; 1 for standard BMP glyphs.
func RuneWidth(r rune) int {
	if r == 0 || r < 0x20 || (r >= 0x7f && r < 0xa0) {
		return 0
	}
	if unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) || unicode.Is(unicode.Cf, r) {
		return 0
	}
	if isWideRune(r) {
		return 2
	}
	return 1
}

func isWideRune(r rune) bool {
	return (r >= 0x1100 && r <= 0x115f) ||
		(r >= 0x2e80 && r <= 0xa4cf) ||
		(r >= 0xac00 && r <= 0xd7a3) ||
		(r >= 0xf900 && r <= 0xfaff) ||
		(r >= 0xfe10 && r <= 0xfe19) ||
		(r >= 0xfe30 && r <= 0xfe6f) ||
		(r >= 0xff00 && r <= 0xff60) ||
		(r >= 0xffe0 && r <= 0xffe6) ||
		(r >= 0x1f300 && r <= 0x1faff) ||
		(r >= 0x20000 && r <= 0x2fffd) ||
		(r >= 0x30000 && r <= 0x3fffd)
}

// DisplayWidth returns the visible column width of s (ignoring ANSI escape sequences).
func DisplayWidth(s string) int {
	plain := StripANSI(s)
	w := 0
	for _, r := range plain {
		w += RuneWidth(r)
	}
	return w
}

// Truncate trims plain text s to at most maxCols terminal columns, appending `…` when truncated.
func Truncate(s string, maxCols int) string {
	if maxCols <= 0 {
		return ""
	}
	if DisplayWidth(s) <= maxCols {
		return s
	}
	if maxCols == 1 {
		return "…"
	}
	var b strings.Builder
	w := 0
	limit := maxCols - 1
	for _, r := range s {
		rw := RuneWidth(r)
		if w+rw > limit {
			break
		}
		b.WriteRune(r)
		w += rw
	}
	b.WriteRune('…')
	return b.String()
}

// PadRight pads s (which may contain ANSI escapes) with trailing spaces up to cols visible columns.
func PadRight(s string, cols int) string {
	w := DisplayWidth(s)
	if w >= cols {
		return s
	}
	return s + strings.Repeat(" ", cols-w)
}
