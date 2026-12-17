package ui

import (
	"slices"
	"testing"
)

func rowsTitled(titles ...string) []Row {
	rows := make([]Row, len(titles))
	for i, title := range titles {
		rows[i] = Row{Title: title}
	}
	return rows
}

func matchedTitles(rows []Row, filter string) []string {
	var got []string
	for _, i := range matchTitles(rows, filter) {
		got = append(got, rows[i].Title)
	}
	return got
}

func TestMatchTitlesRanksExactThenPrefixThenSubstringThenSubsequence(t *testing.T) {
	rows := rowsTitled("my-git-server", "gmail-it", "aws-prod", "gitlab", "Git", "github")

	got := matchedTitles(rows, "git")

	want := []string{"Git", "gitlab", "github", "my-git-server", "gmail-it"}
	if !slices.Equal(got, want) {
		t.Errorf("matches for git = %v, want %v", got, want)
	}
}

func TestMatchTitlesKeepsGivenOrderWithinATier(t *testing.T) {
	rows := rowsTitled("gitlab", "github", "gitea")

	if got := matchedTitles(rows, "gi"); !slices.Equal(got, []string{"gitlab", "github", "gitea"}) {
		t.Errorf("matches for gi = %v, want the given order", got)
	}
}

func TestMatchTitlesIgnoresCase(t *testing.T) {
	rows := rowsTitled("GitHub", "École", "aws-prod")

	if got := matchedTitles(rows, "GITH"); !slices.Equal(got, []string{"GitHub"}) {
		t.Errorf("matches for GITH = %v, want [GitHub]", got)
	}
	if got := matchedTitles(rows, "éc"); !slices.Equal(got, []string{"École"}) {
		t.Errorf("matches for éc = %v, want [École]", got)
	}
}

func TestMatchTitlesMatchesLettersInOrderOnly(t *testing.T) {
	rows := rowsTitled("github", "日本銀行")

	tests := []struct {
		filter string
		want   []string
	}{
		{"githb", []string{"github"}},
		{"ghb", []string{"github"}},
		{"bhg", nil},
		{"本行", []string{"日本銀行"}},
		{"行本", nil},
	}
	for _, tt := range tests {
		if got := matchedTitles(rows, tt.filter); !slices.Equal(got, tt.want) {
			t.Errorf("matches for %q = %v, want %v", tt.filter, got, tt.want)
		}
	}
}

func TestMatchTitlesAllowsOneTypo(t *testing.T) {
	rows := rowsTitled("github", "aws-prod")

	tests := []struct {
		filter string
		want   []string
	}{
		{"gihtub", []string{"github"}},
		{"gothub", []string{"github"}},
		{"giithub", []string{"github"}},
		{"gitjh", []string{"github"}},
		{"aws-prdo", []string{"aws-prod"}},
		{"gihtbu", nil},
		{"gti", nil},
	}
	for _, tt := range tests {
		if got := matchedTitles(rows, tt.filter); !slices.Equal(got, tt.want) {
			t.Errorf("matches for %q = %v, want %v", tt.filter, got, tt.want)
		}
	}
}

func TestMatchTitlesRanksTyposLast(t *testing.T) {
	rows := rowsTitled("github", "go-to-hub")

	if got := matchedTitles(rows, "gothub"); !slices.Equal(got, []string{"go-to-hub", "github"}) {
		t.Errorf("matches for gothub = %v, want [go-to-hub github]", got)
	}
}

func TestMatchTitlesWithEmptyFilterKeepsEveryRow(t *testing.T) {
	rows := rowsTitled("gitlab", "aws-prod", "github")

	if got := matchedTitles(rows, ""); !slices.Equal(got, []string{"gitlab", "aws-prod", "github"}) {
		t.Errorf("matches for an empty filter = %v, want every row in order", got)
	}
}
