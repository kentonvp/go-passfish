package ui

import (
	"errors"
	"strings"

	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

// maskedSecret stands in for any secret once it's entered, so the screen
// doesn't reveal its length.
const maskedSecret = "••••••••"

var errMismatch = errors.New("entries don't match")

var theme = huh.ThemeFunc(func(isDark bool) *huh.Styles {
	t := huh.ThemeBase16(isDark)
	for _, f := range []*huh.FieldStyles{&t.Focused, &t.Blurred} {
		f.Base = lipgloss.NewStyle().PaddingLeft(2)
		f.Title = boldStyle
		f.ErrorIndicator = lipgloss.NewStyle()
		f.ErrorMessage = lipgloss.NewStyle()
		f.TextInput.Prompt = accentStyle
		f.TextInput.Placeholder = faintStyle
		f.FocusedButton = lipgloss.NewStyle().Foreground(lipgloss.Black).Background(lipgloss.Blue).Padding(0, 1)
		f.BlurredButton = faintStyle.Padding(0, 1)
	}
	// huh draws validation errors in the group footer.
	t.Group.Base = lipgloss.NewStyle().PaddingLeft(2)
	return t
})

// Input asks for one line of text. validate may be nil.
func Input(title string, validate func(string) error) (string, error) {
	if !Interactive() {
		return plainInput(title, validate)
	}
	var value string
	field := textField(title, &value)
	if validate != nil {
		field.Validate(inlineErrors(validate))
	}
	if err := runForm(huh.NewGroup(field)); err != nil {
		return "", err
	}
	printAnswer(title, value)
	return value, nil
}

// Password asks for a secret without showing it.
func Password(title string) (string, error) {
	if !Interactive() {
		return readSecretLine(title + ": ")
	}
	var value string
	if err := runForm(huh.NewGroup(secretField(title, &value))); err != nil {
		return "", err
	}
	printAnswer(title, maskedSecret)
	return value, nil
}

// NewSecret asks for a secret, then asks again to confirm it, starting over
// with both entries if they differ. If validate accepts an empty entry,
// NewSecret returns "" without asking for confirmation.
func NewSecret(title string, validate func(string) error) (string, error) {
	if !Interactive() {
		return plainNewSecret(title, validate)
	}
	for {
		var value, confirmation string
		entry := secretField(title, &value)
		if validate != nil {
			entry.Validate(inlineErrors(validate))
		}
		err := runForm(
			huh.NewGroup(entry),
			huh.NewGroup(secretField(confirmTitle(title), &confirmation)).
				WithHideFunc(func() bool { return value == "" }),
		)
		if err != nil {
			return "", err
		}
		if value == "" {
			return "", nil
		}
		if confirmation == value {
			printAnswer(title, maskedSecret)
			return value, nil
		}
		Error(errMismatch)
	}
}

// Confirm asks a yes/no question. The answer defaults to No.
func Confirm(question string) (bool, error) {
	if !Interactive() {
		return plainConfirm(question)
	}
	var yes bool
	field := huh.NewConfirm().Title(question).Affirmative("Yes").Negative("No").Inline(true).Value(&yes)
	if err := runForm(huh.NewGroup(field)); err != nil {
		return false, err
	}
	answer := "No"
	if yes {
		answer = "Yes"
	}
	printAnswer(question, answer)
	return yes, nil
}

func textField(title string, value *string) *huh.Input {
	return huh.NewInput().Title(title).Prompt(" › ").Inline(true).Value(value)
}

// secretField echoes nothing while typing, as sudo and ssh do, so not even
// the length shows.
func secretField(title string, value *string) *huh.Input {
	return textField(title, value).EchoMode(huh.EchoModeNone)
}

// inlineErrors makes validate's errors read like Error's output, for huh to
// show under the field.
func inlineErrors(validate func(string) error) func(string) error {
	return func(s string) error {
		if err := validate(s); err != nil {
			return errors.New(errorStyle.Render("✗") + " " + capitalize(err.Error()))
		}
		return nil
	}
}

func confirmTitle(title string) string {
	return "Confirm " + strings.ToLower(title)
}

// runForm runs groups as one huh form. The form erases itself when done.
func runForm(groups ...*huh.Group) error {
	err := huh.NewForm(groups...).
		WithTheme(theme).
		WithKeyMap(formKeyMap()).
		WithShowHelp(false).
		WithOutput(stderr).
		Run()
	if errors.Is(err, huh.ErrUserAborted) {
		return ErrCancelled
	}
	return err
}

// formKeyMap is huh's default, except Esc cancels, as it does in the picker.
func formKeyMap() *huh.KeyMap {
	keymap := huh.NewDefaultKeyMap()
	keymap.Quit.SetKeys("ctrl+c", "esc")
	return keymap
}

func printAnswer(title, value string) {
	printLine(stderr, "  "+Bold(title)+" "+value)
}

func plainInput(title string, validate func(string) error) (string, error) {
	for {
		value, err := readLine(title + ": ")
		if err != nil {
			return "", err
		}
		if validate != nil {
			if err := validate(value); err != nil {
				Error(err)
				continue
			}
		}
		return value, nil
	}
}

func plainNewSecret(title string, validate func(string) error) (string, error) {
	for {
		value, err := readSecretLine(title + ": ")
		if err != nil {
			return "", err
		}
		if validate != nil {
			if err := validate(value); err != nil {
				Error(err)
				continue
			}
		}
		if value == "" {
			return "", nil
		}
		confirmation, err := readSecretLine(confirmTitle(title) + ": ")
		if err != nil {
			return "", err
		}
		if confirmation != value {
			Error(errMismatch)
			continue
		}
		return value, nil
	}
}

func plainConfirm(question string) (bool, error) {
	answer, err := readLine(question + " (y/N): ")
	if err != nil {
		return false, err
	}
	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "y", "yes":
		return true, nil
	}
	return false, nil
}
