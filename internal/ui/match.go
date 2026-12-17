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
)

// matchTitles returns the indexes of rows whose titles contain filter's
// letters in order, ignoring case. Exact matches come first, then prefixes,
// then substrings, then the rest; within a tier rows keep their given order,
// so the most recently used login wins a tie.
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
