package ui

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"
)

// withPipedInput makes the package behave as if input were piped in: it reads
// lines from input and uses plain prompts instead of drawing forms.
func withPipedInput(t *testing.T, input string) (*bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	oldStdin, oldReader, oldIsTerminal := stdin, reader, isTerminal
	stdin, reader = strings.NewReader(input), nil
	isTerminal = func() bool { return false }
	t.Cleanup(func() { stdin, reader, isTerminal = oldStdin, oldReader, oldIsTerminal })
	return captureOutput(t)
}

func requireNonEmpty(s string) error {
	if s == "" {
		return errors.New("value cannot be empty")
	}
	return nil
}

func TestInputReadsSuccessiveLines(t *testing.T) {
	out, errOut := withPipedInput(t, "github\nmockuser\n")

	login, err := Input("Login", nil)
	if err != nil {
		t.Fatal(err)
	}
	username, err := Input("Username", nil)
	if err != nil {
		t.Fatal(err)
	}

	if login != "github" || username != "mockuser" {
		t.Errorf("got %q, %q; want github, mockuser", login, username)
	}
	if got, want := errOut.String(), "Login: Username: "; got != want {
		t.Errorf("stderr = %q, want %q", got, want)
	}
	if out.Len() != 0 {
		t.Errorf("stdout = %q, want nothing", out.String())
	}
}

func TestInputAcceptsLastLineWithoutNewline(t *testing.T) {
	withPipedInput(t, "github")

	got, err := Input("Login", nil)

	if err != nil || got != "github" {
		t.Errorf("Input() = %q, %v; want github, nil", got, err)
	}
}

func TestInputAsksAgainUntilValid(t *testing.T) {
	_, errOut := withPipedInput(t, "\ngithub\n")

	got, err := Input("Login", requireNonEmpty)

	if err != nil || got != "github" {
		t.Errorf("Input() = %q, %v; want github, nil", got, err)
	}
	if !strings.Contains(errOut.String(), "✗ Value cannot be empty") {
		t.Errorf("stderr = %q, want the validation error", errOut.String())
	}
}

func TestInputFailsWhenInputEnds(t *testing.T) {
	withPipedInput(t, "")

	if _, err := Input("Login", nil); !errors.Is(err, errNoInput) {
		t.Errorf("Input() error = %v, want errNoInput", err)
	}
}

func TestPasswordReadsLine(t *testing.T) {
	withPipedInput(t, "correct horse battery\n")

	got, err := Password("Passphrase")

	if err != nil || got != "correct horse battery" {
		t.Errorf("Password() = %q, %v; want the piped line", got, err)
	}
}

func TestNewSecretReadsEntryAndConfirmation(t *testing.T) {
	out, errOut := withPipedInput(t, "s3cret pass\ns3cret pass\n")

	got, err := NewSecret("Password", nil)

	if err != nil || got != "s3cret pass" {
		t.Errorf("NewSecret() = %q, %v; want s3cret pass, nil", got, err)
	}
	if want := "Password: Confirm password: "; errOut.String() != want {
		t.Errorf("stderr = %q, want %q", errOut.String(), want)
	}
	if out.Len() != 0 {
		t.Errorf("stdout = %q, want nothing", out.String())
	}
}

func TestNewSecretAsksAgainOnMismatch(t *testing.T) {
	_, errOut := withPipedInput(t, "first\nsecond\nthird\nthird\n")

	got, err := NewSecret("Password", nil)

	if err != nil || got != "third" {
		t.Errorf("NewSecret() = %q, %v; want third, nil", got, err)
	}
	if !strings.Contains(errOut.String(), "✗ Entries don't match") {
		t.Errorf("stderr = %q, want the mismatch error", errOut.String())
	}
}

func TestNewSecretAsksAgainWhenInvalid(t *testing.T) {
	_, errOut := withPipedInput(t, "\ns3cret pass\ns3cret pass\n")

	got, err := NewSecret("Passphrase", requireNonEmpty)

	if err != nil || got != "s3cret pass" {
		t.Errorf("NewSecret() = %q, %v; want s3cret pass, nil", got, err)
	}
	if !strings.Contains(errOut.String(), "✗ Value cannot be empty") {
		t.Errorf("stderr = %q, want the validation error", errOut.String())
	}
}

func TestNewSecretReturnsEmptyWithoutConfirmation(t *testing.T) {
	_, errOut := withPipedInput(t, "\n")

	got, err := NewSecret("Password", nil)

	if err != nil || got != "" {
		t.Errorf("NewSecret() = %q, %v; want empty, nil", got, err)
	}
	if strings.Contains(errOut.String(), "Confirm") {
		t.Errorf("stderr = %q, want no confirmation prompt", errOut.String())
	}
}

func TestFormKeyMapCancelsOnEsc(t *testing.T) {
	keys := formKeyMap().Quit.Keys()

	if !slices.Contains(keys, "esc") || !slices.Contains(keys, "ctrl+c") {
		t.Errorf("Quit keys = %v, want esc and ctrl+c", keys)
	}
}

func TestInlineErrorsReadLikeError(t *testing.T) {
	validate := inlineErrors(requireNonEmpty)

	err := validate("")
	if err == nil || !strings.Contains(err.Error(), "✗") || !strings.HasSuffix(err.Error(), " Value cannot be empty") {
		t.Errorf("inline error = %v, want ✗ Value cannot be empty", err)
	}
	if err := validate("github"); err != nil {
		t.Errorf("inline error for a valid value = %v, want nil", err)
	}
}

func TestConfirm(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"y\n", true},
		{"Yes\n", true},
		{"n\n", false},
		{"\n", false},
	}
	for _, tt := range tests {
		withPipedInput(t, tt.input)
		got, err := Confirm("Remove github?")
		if err != nil || got != tt.want {
			t.Errorf("Confirm() with %q = %v, %v; want %v, nil", tt.input, got, err, tt.want)
		}
	}
}
