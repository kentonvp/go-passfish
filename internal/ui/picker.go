package ui

import (
	"errors"
	"fmt"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Row is one choice in the picker.
type Row struct {
	Title  string // shown first; Pick returns it
	Detail string
	Meta   string // shown faint
}

const (
	maxVisibleRows = 8
	maxTitleWidth  = 24
	maxDetailWidth = 20
	suggestions    = 3
)

var cursorStyle = lipgloss.NewStyle().Reverse(true)

// Pick lets the user choose one of rows, filtering by title as they type, and
// returns the chosen row's Title. filter pre-fills the filter; if it equals a
// row's Title exactly, Pick returns that title without asking.
func Pick(title string, rows []Row, filter string) (string, error) {
	if match, ok := rowTitled(rows, filter); ok {
		return match, nil
	}
	if !Interactive() {
		return pickPlain(title, rows, filter)
	}

	final, err := tea.NewProgram(newPicker(title, rows, filter), tea.WithOutput(stderr)).Run()
	if errors.Is(err, tea.ErrInterrupted) {
		return "", ErrCancelled
	}
	if err != nil {
		return "", err
	}
	p := final.(picker)
	if p.cancelled {
		return "", ErrCancelled
	}
	return p.chosen, nil
}

type picker struct {
	title       string
	rows        []Row
	filter      string
	matches     []int // indexes into rows, best match first
	cursor      int   // index into matches
	offset      int   // first visible match
	titleWidth  int
	detailWidth int
	chosen      string
	cancelled   bool
	done        bool
}

func newPicker(title string, rows []Row, filter string) picker {
	p := picker{title: title, rows: rows, filter: filter}
	for _, row := range rows {
		p.titleWidth = max(p.titleWidth, min(lipgloss.Width(row.Title), maxTitleWidth))
		p.detailWidth = max(p.detailWidth, min(lipgloss.Width(row.Detail), maxDetailWidth))
	}
	p.refilter()
	return p
}

func (p picker) Init() tea.Cmd {
	return nil
}

func (p picker) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if paste, ok := msg.(tea.PasteMsg); ok {
		p.typeText(pastedName(paste.Content))
		return p, nil
	}
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return p, nil
	}
	switch key.Keystroke() {
	case "ctrl+c", "esc":
		p.cancelled, p.done = true, true
		return p, tea.Quit
	case "enter":
		if len(p.matches) == 0 {
			return p, nil
		}
		p.chosen, p.done = p.rows[p.matches[p.cursor]].Title, true
		return p, tea.Quit
	case "up", "ctrl+p":
		p.move(-1)
	case "down", "ctrl+n":
		p.move(1)
	case "backspace":
		if p.filter != "" {
			runes := []rune(p.filter)
			p.filter = string(runes[:len(runes)-1])
			p.refilter()
		}
	default:
		p.typeText(key.Text)
	}
	return p, nil
}

func (p picker) View() tea.View {
	// An empty final frame erases the picker, leaving only what the caller
	// prints next.
	if p.done {
		return tea.NewView("")
	}

	var b strings.Builder
	b.WriteString("  " + Bold(p.title) + "\n")
	b.WriteString("  " + accentStyle.Render("›") + " " + p.filter + cursorStyle.Render(" ") + "\n")
	if len(p.matches) == 0 {
		b.WriteString("  " + Faint(fmt.Sprintf("no logins match %q", p.filter)) + "\n")
	}
	end := min(len(p.matches), p.offset+maxVisibleRows)
	for i := p.offset; i < end; i++ {
		b.WriteString(p.renderRow(p.rows[p.matches[i]], i == p.cursor) + "\n")
	}
	if hidden := len(p.matches) - end; hidden > 0 {
		b.WriteString("    " + Faint(fmt.Sprintf("+%d more", hidden)) + "\n")
	}
	b.WriteString("  " + Faint("↑/↓ move · enter select · esc cancel"))
	return tea.NewView(b.String())
}

func (p picker) renderRow(row Row, selected bool) string {
	title := padRight(ansi.Truncate(row.Title, maxTitleWidth, "…"), p.titleWidth)
	detail := padRight(ansi.Truncate(row.Detail, maxDetailWidth, "…"), p.detailWidth)
	marker := "  "
	if selected {
		marker = accentStyle.Render("▸") + " "
		title = Bold(title)
	}
	return "  " + marker + title + "  " + detail + "  " + Faint(row.Meta)
}

func (p *picker) typeText(text string) {
	if text != "" {
		p.filter += text
		p.refilter()
	}
}

// pastedName drops the line break that usually comes with a copied name, and
// any other control characters, which the filter can't show.
func pastedName(content string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, strings.TrimSpace(content))
}

func (p *picker) refilter() {
	p.matches = matchTitles(p.rows, p.filter)
	p.cursor, p.offset = 0, 0
}

func (p *picker) move(delta int) {
	if len(p.matches) == 0 {
		return
	}
	p.cursor = max(0, min(len(p.matches)-1, p.cursor+delta))
	if p.cursor < p.offset {
		p.offset = p.cursor
	}
	if p.cursor >= p.offset+maxVisibleRows {
		p.offset = p.cursor - maxVisibleRows + 1
	}
}

var errUnmatchedInput = errors.New("no login matches the name read from input")

// pickPlain asks for a title by name, for when input isn't a terminal. filter
// came from the command line, so a miss on it is quoted back with suggestions.
func pickPlain(title string, rows []Row, filter string) (string, error) {
	if filter != "" {
		Error(noRowNamed(filter, rows))
	}
	for {
		answer, err := readLine(title + " ")
		if err != nil {
			return "", err
		}
		if match, ok := rowTitled(rows, answer); ok {
			return match, nil
		}
		// A piped line may be a secret meant for a later prompt, such as the
		// passphrase, so it is never quoted back and the next line is never
		// taken as another name.
		if !stdinIsTerminal() {
			return "", errUnmatchedInput
		}
		Error(noRowNamed(answer, rows))
	}
}

func rowTitled(rows []Row, title string) (string, bool) {
	for _, row := range rows {
		if row.Title == title {
			return row.Title, true
		}
	}
	return "", false
}

func noRowNamed(name string, rows []Row) error {
	var suggested []string
	for _, i := range matchTitles(rows, name) {
		if len(suggested) == suggestions {
			break
		}
		suggested = append(suggested, rows[i].Title)
	}
	if len(suggested) == 0 {
		return fmt.Errorf("no login named %q", name)
	}
	return fmt.Errorf("no login named %q. Did you mean %s?", name, strings.Join(suggested, ", "))
}

func padRight(s string, width int) string {
	return s + strings.Repeat(" ", max(0, width-lipgloss.Width(s)))
}
