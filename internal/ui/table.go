package ui

import (
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
)

// Table lays rows out under bold headers and a faint rule, with the last
// column faint. Columns are measured in display cells, so wide characters
// line up.
func Table(headers []string, rows [][]string) string {
	last := len(headers) - 1
	t := table.New().
		Headers(headers...).
		Rows(rows...).
		Border(lipgloss.NormalBorder()).
		BorderTop(false).
		BorderBottom(false).
		BorderLeft(false).
		BorderRight(false).
		BorderColumn(false).
		BorderRow(false).
		BorderHeader(true).
		BorderStyle(faintStyle).
		StyleFunc(func(row, col int) lipgloss.Style {
			style := lipgloss.NewStyle()
			if col < last {
				style = style.PaddingRight(2)
			}
			switch {
			case row == table.HeaderRow:
				return style.Bold(true)
			case col == last:
				return style.Faint(true)
			}
			return style
		})
	return lipgloss.NewStyle().MarginLeft(2).Render(t.String())
}
