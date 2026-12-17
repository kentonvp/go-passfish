package ui

import (
	"slices"
	"strings"
	"unicode/utf8"
)

// Match tiers, best first.
const (
	exactMatch = iota
	prefixMatch
	substringMatch
	subsequenceMatch
	typoMatch
)

// minTypoFilterLength keeps short filters from matching nearly everything
// once a typo is allowed.
const minTypoFilterLength = 4

// matchTitles returns the indexes of rows whose titles contain filter's
// letters in order, ignoring case. Exact matches come first, then prefixes,
// then substrings, then the rest. Last come titles that start within one typo
// of a filter of four or more letters. Within a tier rows keep their given
// order, so the most recently used login wins a tie.
func matchTitles(rows []Row, filter string) []int {
	type match struct{ index, tier int }
	var matches []match
	for i, row := range rows {
		if tier, ok := matchTier(row.Title, filter); ok {
			matches = append(matches, match{i, tier})
		}
	}
	slices.SortStableFunc(matches, func(a, b match) int { return a.tier - b.tier })

	indexes := make([]int, len(matches))
	for i, m := range matches {
		indexes[i] = m.index
	}
	return indexes
}

func matchTier(title, filter string) (int, bool) {
	title, filter = strings.ToLower(title), strings.ToLower(filter)
	switch {
	case title == filter:
		return exactMatch, true
	case strings.HasPrefix(title, filter):
		return prefixMatch, true
	case strings.Contains(title, filter):
		return substringMatch, true
	case isSubsequence(title, filter):
		return subsequenceMatch, true
	case utf8.RuneCountInString(filter) >= minTypoFilterLength && prefixTypos(title, filter) <= 1:
		return typoMatch, true
	}
	return 0, false
}

func isSubsequence(s, sub string) bool {
	for _, r := range sub {
		i := strings.IndexRune(s, r)
		if i < 0 {
			return false
		}
		s = s[i+utf8.RuneLen(r):]
	}
	return true
}

// prefixTypos returns the fewest typos that turn filter into the start of
// title. A typo is a wrong, missing or extra letter, or two neighboring
// letters swapped.
func prefixTypos(title, filter string) int {
	t, f := []rune(title), []rune(filter)
	// d[i][j] is the number of typos between f[:i] and t[:j].
	d := make([][]int, len(f)+1)
	for i := range d {
		d[i] = make([]int, len(t)+1)
		d[i][0] = i
	}
	for j := range d[0] {
		d[0][j] = j
	}
	for i := 1; i <= len(f); i++ {
		for j := 1; j <= len(t); j++ {
			substitution := 1
			if f[i-1] == t[j-1] {
				substitution = 0
			}
			d[i][j] = min(d[i-1][j]+1, d[i][j-1]+1, d[i-1][j-1]+substitution)
			if i > 1 && j > 1 && f[i-1] == t[j-2] && f[i-2] == t[j-1] {
				d[i][j] = min(d[i][j], d[i-2][j-2]+1)
			}
		}
	}
	return slices.Min(d[len(f)])
}
