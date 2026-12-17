package ui

import (
	"bytes"
	"errors"
	"log"
	"strings"
	"testing"
)

// captureOutput sends the package's stdout and stderr to buffers. Buffers
// aren't terminals, so styling is stripped, as it is when output is piped.
func captureOutput(t *testing.T) (*bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	t.Setenv("CLICOLOR_FORCE", "0")
	var out, errOut bytes.Buffer
	oldOut, oldErr := stdout, stderr
	stdout, stderr = &out, &errOut
	t.Cleanup(func() { stdout, stderr = oldOut, oldErr })
	return &out, &errOut
}

func TestSuccessPrintsCheckToStdout(t *testing.T) {
	out, errOut := captureOutput(t)

	Success("Saved %s", Bold("github"))

	if got, want := out.String(), "✓ Saved github\n"; got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
	if errOut.Len() != 0 {
		t.Errorf("stderr = %q, want nothing", errOut.String())
	}
}

func TestInfoAndHintPrintPlainLinesToStdout(t *testing.T) {
	out, _ := captureOutput(t)

	Info("passfish is %s", "ready")
	Hint("No logins yet")

	if got, want := out.String(), "passfish is ready\nNo logins yet\n"; got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
}

func TestWarnPrintsToStderr(t *testing.T) {
	out, errOut := captureOutput(t)

	Warn("could not copy %s", "github")

	if got, want := errOut.String(), "! could not copy github\n"; got != want {
		t.Errorf("stderr = %q, want %q", got, want)
	}
	if out.Len() != 0 {
		t.Errorf("stdout = %q, want nothing", out.String())
	}
}

func TestErrorCapitalizesMessage(t *testing.T) {
	_, errOut := captureOutput(t)

	Error(errors.New("incorrect passphrase"))

	if got, want := errOut.String(), "✗ Incorrect passphrase\n"; got != want {
		t.Errorf("stderr = %q, want %q", got, want)
	}
}

func TestLogWriterShowsLogLinesAsWarnings(t *testing.T) {
	_, errOut := captureOutput(t)
	logger := log.New(LogWriter(), "", 0)

	logger.Printf("%s was accessible to other users", "/tmp/vault.db")

	if got, want := errOut.String(), "! /tmp/vault.db was accessible to other users\n"; got != want {
		t.Errorf("stderr = %q, want %q", got, want)
	}
}

func TestBoldAndFaintAddStyling(t *testing.T) {
	for name, styled := range map[string]string{"Bold": Bold("x"), "Faint": Faint("x")} {
		if !strings.Contains(styled, "\x1b[") {
			t.Errorf("%s(%q) = %q, want ANSI styling", name, "x", styled)
		}
	}
}
