package ui

import (
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
)

var (
	stdout io.Writer = os.Stdout
	stderr io.Writer = os.Stderr
)

// Success prints "✓ message" to stdout.
func Success(format string, a ...any) {
	printLine(stdout, successStyle.Render("✓")+" "+fmt.Sprintf(format, a...))
}

// Info prints a plain line to stdout.
func Info(format string, a ...any) {
	printLine(stdout, fmt.Sprintf(format, a...))
}

// Hint prints a faint line to stdout.
func Hint(format string, a ...any) {
	printLine(stdout, Faint(fmt.Sprintf(format, a...)))
}

// Warn prints "! message" to stderr.
func Warn(format string, a ...any) {
	printLine(stderr, warnStyle.Render("!")+" "+fmt.Sprintf(format, a...))
}

// Error prints "✗ Message" to stderr, capitalizing the error's first letter.
func Error(err error) {
	printLine(stderr, errorStyle.Render("✗")+" "+capitalize(err.Error()))
}

// LogWriter returns a writer that shows each line the standard logger writes
// as a warning.
func LogWriter() io.Writer {
	return logWriter{}
}

type logWriter struct{}

func (logWriter) Write(p []byte) (int, error) {
	Warn("%s", strings.TrimSuffix(string(p), "\n"))
	return len(p), nil
}

// printLine strips styling when w isn't a terminal, and color when NO_COLOR
// is set.
func printLine(w io.Writer, s string) {
	lipgloss.Fprintln(w, s)
}

func capitalize(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError {
		return s
	}
	return string(unicode.ToUpper(r)) + s[size:]
}
