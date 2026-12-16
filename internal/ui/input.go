package ui

import (
	"bufio"
	"errors"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

// ErrCancelled means the user backed out of a prompt or the picker.
var ErrCancelled = errors.New("cancelled")

var errNoInput = errors.New("input ended before an answer was given")

var (
	stdin      io.Reader = os.Stdin
	reader     *bufio.Reader
	isTerminal = func() bool {
		return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
	}
	stdinIsTerminal = func() bool {
		f, ok := stdin.(*os.File)
		return ok && term.IsTerminal(int(f.Fd()))
	}
)

// Interactive reports whether passfish can draw prompts and the picker:
// stdin and stdout must both be terminals.
func Interactive() bool {
	return isTerminal()
}

// readLine prints prompt and reads one line. Every plain prompt shares one
// reader, so piped input meant for a later prompt isn't swallowed by an
// earlier one.
func readLine(prompt string) (string, error) {
	printPrompt(prompt)
	if reader == nil {
		reader = bufio.NewReader(stdin)
	}
	line, err := reader.ReadString('\n')
	if errors.Is(err, io.EOF) && line != "" {
		err = nil
	}
	if errors.Is(err, io.EOF) {
		return "", errNoInput
	}
	if err != nil {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

// readSecretLine reads like readLine, but without echoing when stdin is a
// terminal, as when only stdout is redirected.
func readSecretLine(prompt string) (string, error) {
	if !stdinIsTerminal() {
		return readLine(prompt)
	}
	printPrompt(prompt)
	secret, err := term.ReadPassword(int(stdin.(*os.File).Fd()))
	printLine(stdout, "")
	if errors.Is(err, io.EOF) {
		return "", errNoInput
	}
	if err != nil {
		return "", err
	}
	return string(secret), nil
}

func printPrompt(prompt string) {
	io.WriteString(stdout, prompt)
}
