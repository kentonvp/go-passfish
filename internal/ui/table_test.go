package ui

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestTableAlignsColumnsByDisplayWidth(t *testing.T) {
	got := ansi.Strip(Table(
		[]string{"LOGIN", "USERNAME", "LAST USED"},
		[][]string{
			{"github", "mockuser", "2h ago"},
			{"日本銀行", "bob", "3d ago"},
		},
	))

	lines := strings.Split(got, "\n")
	if len(lines) != 4 {
		t.Fatalf("got %d lines, want header, rule and 2 rows:\n%s", len(lines), got)
	}
	header, rule, github, bank := lines[0], lines[1], lines[2], lines[3]
	if !strings.HasPrefix(header, "  LOGIN") {
		t.Errorf("header = %q, want it indented two spaces", header)
	}
	if strings.Trim(rule, " ─") != "" || !strings.Contains(rule, "─") {
		t.Errorf("rule = %q, want a line of ─", rule)
	}
	wantCol := lipgloss.Width(header[:strings.Index(header, "USERNAME")])
	for _, row := range []string{github, bank} {
		for _, username := range []string{"mockuser", "bob"} {
			if i := strings.Index(row, username); i >= 0 {
				if col := lipgloss.Width(row[:i]); col != wantCol {
					t.Errorf("username in %q starts at column %d, want %d", row, col, wantCol)
				}
			}
		}
	}
}

func TestTableStylesHeaderAndLastColumn(t *testing.T) {
	got := Table([]string{"LOGIN", "LAST USED"}, [][]string{{"github", "2h ago"}})

	if !strings.Contains(got, "\x1b[1m") {
		t.Errorf("header is not bold: %q", got)
	}
	if !strings.Contains(got, "\x1b[2m") {
		t.Errorf("last column is not faint: %q", got)
	}
}
