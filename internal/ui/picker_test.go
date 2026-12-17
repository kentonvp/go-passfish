package ui

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

var (
	keyUp        = tea.KeyPressMsg{Code: tea.KeyUp}
	keyDown      = tea.KeyPressMsg{Code: tea.KeyDown}
	keyEnter     = tea.KeyPressMsg{Code: tea.KeyEnter}
	keyEsc       = tea.KeyPressMsg{Code: tea.KeyEscape}
	keyBackspace = tea.KeyPressMsg{Code: tea.KeyBackspace}
	keyCtrlC     = tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	keyCtrlN     = tea.KeyPressMsg{Code: 'n', Mod: tea.ModCtrl}
	keyCtrlP     = tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl}
)

var testRows = []Row{
	{"github", "mockuser", "2h ago"},
	{"gitlab", "bob", "3d ago"},
	{"aws-prod", "root", "5w ago"},
}

// press sends keys to p in order and returns the resulting picker and the
// command from the last key.
func press(t *testing.T, p picker, keys ...tea.KeyPressMsg) (picker, tea.Cmd) {
	t.Helper()
	var cmd tea.Cmd
	for _, key := range keys {
		var model tea.Model
		model, cmd = p.Update(key)
		p = model.(picker)
	}
	return p, cmd
}

func typeText(text string) []tea.KeyPressMsg {
	var keys []tea.KeyPressMsg
	for _, r := range text {
		keys = append(keys, tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	return keys
}

func screen(p picker) string {
	return ansi.Strip(p.View().Content)
}

func titles(p picker) []string {
	var got []string
	for _, i := range p.matches {
		got = append(got, p.rows[i].Title)
	}
	return got
}

func highlighted(p picker) string {
	return p.rows[p.matches[p.cursor]].Title
}

func TestPickerListsRowsInGivenOrder(t *testing.T) {
	p := newPicker("Copy which login?", testRows, "")

	got := screen(p)

	want := strings.Join([]string{
		"  Copy which login?",
		"  ›  ",
		"  ▸ github    mockuser  2h ago",
		"    gitlab    bob       3d ago",
		"    aws-prod  root      5w ago",
		"  ↑/↓ move · enter select · esc cancel",
	}, "\n")
	if got != want {
		t.Errorf("screen =\n%s\nwant\n%s", got, want)
	}
}

func TestPickerFiltersAsYouType(t *testing.T) {
	p := newPicker("Copy which login?", testRows, "")

	p, _ = press(t, p, typeText("lab")...)
	if got := titles(p); len(got) != 1 || got[0] != "gitlab" {
		t.Errorf("after typing lab, matches = %v, want [gitlab]", got)
	}
	if !strings.Contains(screen(p), "› lab") {
		t.Errorf("screen does not show the filter:\n%s", screen(p))
	}

	p, _ = press(t, p, keyBackspace, keyBackspace, keyBackspace)
	if got := titles(p); len(got) != 3 {
		t.Errorf("after clearing the filter, matches = %v, want all 3 rows", got)
	}
}

func TestPickerAddsPastedTextToFilter(t *testing.T) {
	p, _ := press(t, newPicker("Copy which login?", testRows, ""), typeText("a")...)

	model, _ := p.Update(tea.PasteMsg{Content: "ws-prod\r\n"})
	p = model.(picker)

	if p.filter != "aws-prod" {
		t.Errorf("filter = %q, want aws-prod", p.filter)
	}
	if got := titles(p); len(got) != 1 || got[0] != "aws-prod" {
		t.Errorf("matches = %v, want [aws-prod]", got)
	}
}

func TestPickerIgnoresBlankPaste(t *testing.T) {
	model, _ := newPicker("Copy which login?", testRows, "git").Update(tea.PasteMsg{Content: " \n\t"})
	p := model.(picker)

	if p.filter != "git" {
		t.Errorf("filter = %q, want git", p.filter)
	}
}

func TestPickerFilterIgnoresCase(t *testing.T) {
	p, _ := press(t, newPicker("Copy which login?", testRows, ""), typeText("GIT")...)

	if got := titles(p); len(got) != 2 {
		t.Errorf("matches for GIT = %v, want github and gitlab", got)
	}
}

func TestPickerMovesAndStopsAtEnds(t *testing.T) {
	p := newPicker("Copy which login?", testRows, "")

	p, _ = press(t, p, keyUp)
	if got := highlighted(p); got != "github" {
		t.Errorf("after up at the top, highlighted = %q, want github", got)
	}
	p, _ = press(t, p, keyDown, keyDown, keyDown, keyDown)
	if got := highlighted(p); got != "aws-prod" {
		t.Errorf("after down past the end, highlighted = %q, want aws-prod", got)
	}
	p, _ = press(t, p, keyCtrlP)
	if got := highlighted(p); got != "gitlab" {
		t.Errorf("after ctrl+p, highlighted = %q, want gitlab", got)
	}
	p, _ = press(t, p, keyCtrlN)
	if got := highlighted(p); got != "aws-prod" {
		t.Errorf("after ctrl+n, highlighted = %q, want aws-prod", got)
	}
}

func TestPickerScrollsPastEightRows(t *testing.T) {
	var rows []Row
	for i := 1; i <= 12; i++ {
		rows = append(rows, Row{Title: fmt.Sprintf("login-%02d", i)})
	}
	p := newPicker("Copy which login?", rows, "")

	if s := screen(p); !strings.Contains(s, "login-08") || strings.Contains(s, "login-09") || !strings.Contains(s, "+4 more") {
		t.Errorf("first screen should show login-01..08 and +4 more:\n%s", s)
	}

	p, _ = press(t, p, keyDown, keyDown, keyDown, keyDown, keyDown, keyDown, keyDown, keyDown, keyDown)
	s := screen(p)
	if !strings.Contains(s, "▸ login-10") || strings.Contains(s, "login-02") || !strings.Contains(s, "login-03") || !strings.Contains(s, "+2 more") {
		t.Errorf("after 9 downs the window should be login-03..10 with login-10 highlighted and +2 more:\n%s", s)
	}

	p, _ = press(t, p, keyDown, keyDown)
	if s := screen(p); !strings.Contains(s, "▸ login-12") || strings.Contains(s, "more") {
		t.Errorf("at the bottom no rows are hidden below:\n%s", s)
	}
}

func TestPickerEnterChoosesHighlightedRow(t *testing.T) {
	p, cmd := press(t, newPicker("Copy which login?", testRows, ""), keyDown, keyEnter)

	if !p.done || p.chosen != "gitlab" || p.cancelled {
		t.Errorf("done=%v chosen=%q cancelled=%v; want done, gitlab, not cancelled", p.done, p.chosen, p.cancelled)
	}
	if cmd == nil {
		t.Error("enter returned no command, want tea.Quit")
	}
	if got := p.View().Content; got != "" {
		t.Errorf("finished picker still draws %q, want nothing", got)
	}
}

func TestPickerEscAndCtrlCCancel(t *testing.T) {
	for _, key := range []tea.KeyPressMsg{keyEsc, keyCtrlC} {
		p, cmd := press(t, newPicker("Copy which login?", testRows, ""), key)
		if !p.done || !p.cancelled || p.chosen != "" || cmd == nil {
			t.Errorf("%s: done=%v cancelled=%v chosen=%q cmd=%v; want cancelled and quitting", key.Keystroke(), p.done, p.cancelled, p.chosen, cmd)
		}
	}
}

func TestPickerWithNoMatches(t *testing.T) {
	p, _ := press(t, newPicker("Copy which login?", testRows, ""), typeText("zzz")...)

	if !strings.Contains(screen(p), `no logins match "zzz"`) {
		t.Errorf("screen does not say nothing matches:\n%s", screen(p))
	}
	p, cmd := press(t, p, keyEnter)
	if p.done || cmd != nil {
		t.Error("enter with no matches finished the picker, want it to do nothing")
	}
}

func TestPickerStartsWithFilter(t *testing.T) {
	p := newPicker("Copy which login?", testRows, "aws")

	if got := titles(p); len(got) != 1 || got[0] != "aws-prod" {
		t.Errorf("matches = %v, want [aws-prod]", got)
	}
}

func TestPickerTruncatesLongColumns(t *testing.T) {
	rows := []Row{{Title: strings.Repeat("a", 30), Detail: strings.Repeat("b", 25), Meta: "now"}}

	s := screen(newPicker("Copy which login?", rows, ""))

	if !strings.Contains(s, strings.Repeat("a", 23)+"…  "+strings.Repeat("b", 19)+"…  now") {
		t.Errorf("long title and detail are not cut to 24 and 20 cells:\n%s", s)
	}
}

func TestPickReturnsExactFilterWithoutAsking(t *testing.T) {
	out, _ := withPipedInput(t, "")

	got, err := Pick("Copy which login?", testRows, "gitlab")

	if err != nil || got != "gitlab" {
		t.Errorf("Pick() = %q, %v; want gitlab, nil", got, err)
	}
	if out.Len() != 0 {
		t.Errorf("Pick printed %q, want nothing", out.String())
	}
}

func TestPickPlainReadsName(t *testing.T) {
	out, errOut := withPipedInput(t, "gitlab\n")

	got, err := Pick("Copy which login?", testRows, "")

	if err != nil || got != "gitlab" {
		t.Errorf("Pick() = %q, %v; want gitlab, nil", got, err)
	}
	if errOut.String() != "Copy which login? " {
		t.Errorf("stderr = %q, want the prompt", errOut.String())
	}
	if out.Len() != 0 {
		t.Errorf("stdout = %q, want nothing", out.String())
	}
}

func TestPickPlainNeverEchoesUnmatchedPipedInput(t *testing.T) {
	_, errOut := withPipedInput(t, "correct horse battery\ngithub\n")

	_, err := Pick("Copy which login?", testRows, "")

	if !errors.Is(err, errUnmatchedInput) {
		t.Errorf("Pick() error = %v, want errUnmatchedInput", err)
	}
	if want := "Copy which login? "; errOut.String() != want {
		t.Errorf("stderr = %q, want only the prompt %q", errOut.String(), want)
	}
}

func TestPickPlainSuggestsAndAsksAgainAtATerminal(t *testing.T) {
	_, errOut := withPipedInput(t, "githb\ngithub\n")
	oldStdinIsTerminal := stdinIsTerminal
	stdinIsTerminal = func() bool { return true }
	t.Cleanup(func() { stdinIsTerminal = oldStdinIsTerminal })

	got, err := Pick("Copy which login?", testRows, "")

	if err != nil || got != "github" {
		t.Errorf("Pick() = %q, %v; want github, nil", got, err)
	}
	if want := "Copy which login? ✗ No login named \"githb\". Did you mean github?\nCopy which login? "; errOut.String() != want {
		t.Errorf("stderr = %q, want %q", errOut.String(), want)
	}
}

func TestPickPlainSuggestsLoginForSwappedLetters(t *testing.T) {
	_, errOut := withPipedInput(t, "github\n")

	if _, err := Pick("Copy which login?", testRows, "gihtub"); err != nil {
		t.Fatal(err)
	}
	if want := "✗ No login named \"gihtub\". Did you mean github?\n"; !strings.HasPrefix(errOut.String(), want) {
		t.Errorf("stderr = %q, want it to start with %q", errOut.String(), want)
	}
}

func TestPickPlainReportsUnknownFilter(t *testing.T) {
	_, errOut := withPipedInput(t, "github\n")

	got, err := Pick("Remove which login?", testRows, "does-not-exist")

	if err != nil || got != "github" {
		t.Errorf("Pick() = %q, %v; want github, nil", got, err)
	}
	if want := "✗ No login named \"does-not-exist\"\nRemove which login? "; errOut.String() != want {
		t.Errorf("stderr = %q, want %q", errOut.String(), want)
	}
}

func TestPickPlainFailsWhenInputEnds(t *testing.T) {
	withPipedInput(t, "")

	if _, err := Pick("Copy which login?", testRows, ""); !errors.Is(err, errNoInput) {
		t.Errorf("Pick() error = %v, want errNoInput", err)
	}
}
