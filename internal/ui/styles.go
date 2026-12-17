// Package ui draws passfish in the terminal: styled output, prompts and the
// login picker. It knows nothing about vaults or logins; callers pass plain
// strings and small structs.
package ui

import "charm.land/lipgloss/v2"

// Only the 16 standard ANSI colors, so output follows the user's terminal theme.
var (
	accentStyle  = lipgloss.NewStyle().Foreground(lipgloss.Blue)
	successStyle = lipgloss.NewStyle().Foreground(lipgloss.Green)
	errorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Red)
	warnStyle    = lipgloss.NewStyle().Foreground(lipgloss.Yellow)
	boldStyle    = lipgloss.NewStyle().Bold(true)
	faintStyle   = lipgloss.NewStyle().Faint(true)
)

func Bold(s string) string {
	return boldStyle.Render(s)
}

func Faint(s string) string {
	return faintStyle.Render(s)
}
