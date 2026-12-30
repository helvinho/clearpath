package search

import (
	"strings"
	"unicode"
)

// foldMap strips common Latin and Portuguese diacritics for accent-insensitive search.
var foldMap = map[rune]rune{
	'á': 'a', 'à': 'a', 'â': 'a', 'ã': 'a', 'ä': 'a', 'å': 'a', 'ā': 'a', 'ă': 'a', 'ą': 'a',
	'é': 'e', 'è': 'e', 'ê': 'e', 'ë': 'e', 'ē': 'e', 'ĕ': 'e', 'ė': 'e', 'ę': 'e', 'ě': 'e',
	'í': 'i', 'ì': 'i', 'î': 'i', 'ï': 'i', 'ĩ': 'i', 'ī': 'i', 'ĭ': 'i', 'į': 'i',
	'ó': 'o', 'ò': 'o', 'ô': 'o', 'õ': 'o', 'ö': 'o', 'ø': 'o', 'ō': 'o', 'ŏ': 'o', 'ő': 'o',
	'ú': 'u', 'ù': 'u', 'û': 'u', 'ü': 'u', 'ũ': 'u', 'ū': 'u', 'ŭ': 'u', 'ů': 'u', 'ű': 'u', 'ų': 'u',
	'ç': 'c', 'ć': 'c', 'ĉ': 'c', 'ċ': 'c', 'č': 'c',
	'ñ': 'n', 'ń': 'n', 'ņ': 'n', 'ň': 'n',
	'ý': 'y', 'ÿ': 'y', 'ŷ': 'y',
	'ś': 's', 'ŝ': 's', 'ş': 's', 'š': 's',
	'ź': 'z', 'ż': 'z', 'ž': 'z',
	'ď': 'd', 'đ': 'd', 'ð': 'd',
	'ł': 'l',
}

// Fold lowercases s and removes combining marks / common Latin diacritics.
func Fold(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range strings.ToLower(s) {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		if mapped, ok := foldMap[r]; ok {
			b.WriteRune(mapped)
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func isWordBoundary(r rune) bool {
	return r == ' ' || r == '_' || r == '-' || r == '.' || r == '/' || r == '\\'
}

// Match performs accent-insensitive fuzzy matching of query against candidate.
// Higher scores indicate better matches:
// exact > prefix > word-boundary substring > substring > ordered subsequence.
func Match(query, candidate string) (bool, int) {
	q := Fold(strings.TrimSpace(query))
	if q == "" {
		return true, 0
	}
	c := Fold(candidate)
	if c == "" {
		return false, 0
	}

	if q == c {
		return true, 1000
	}
	if strings.HasPrefix(c, q) {
		return true, 800 - (len(c) - len(q))
	}

	// Check substring match (bonus if starting on a word boundary).
	if idx := strings.Index(c, q); idx >= 0 {
		prefixRunes := []rune(c[:idx])
		if len(prefixRunes) > 0 && isWordBoundary(prefixRunes[len(prefixRunes)-1]) {
			return true, 650 - idx
		}
		return true, 500 - idx
	}

	// Ordered subsequence match with consecutive and word-boundary bonuses.
	qr := []rune(q)
	cr := []rune(c)
	qi := 0
	score := 100
	consecutive := 0
	lastMatch := -2

	for ci, r := range cr {
		if qi >= len(qr) {
			break
		}
		if r == qr[qi] {
			if ci == lastMatch+1 {
				consecutive++
				score += 20 * consecutive
			} else {
				consecutive = 0
				score += 5
			}
			if ci == 0 || isWordBoundary(cr[ci-1]) {
				score += 25
			}
			if lastMatch >= 0 && ci-lastMatch > 1 {
				score -= (ci - lastMatch - 1)
			}
			lastMatch = ci
			qi++
		}
	}

	if qi < len(qr) {
		return false, 0
	}
	score -= len(cr) - len(qr)
	if score < 1 {
		score = 1
	}
	return true, score
}
