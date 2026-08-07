package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/sobhit-singh/xmlx/pkg/models"
)

// Update implements tea.Model.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.MouseMsg:
		return m.handleMouse(msg)

	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m *Model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if m.mode != ModeBrowse {
		return m, nil
	}
	//nolint:staticcheck // bubbletea v0.27 API (Action/Button land in v1.0)
	switch msg.Type {
	case tea.MouseWheelUp: //nolint:staticcheck
		if m.window > 0 {
			m.window--
		}
	case tea.MouseWheelDown: //nolint:staticcheck
		m.window++
	case tea.MouseLeft: //nolint:staticcheck
		// select the row under the click (approximately: row = msg.Y - header rows)
		rows := m.visibleRows()
		rowY := msg.Y - 2 // header + border
		if rowY >= 0 && rowY < len(rows) {
			m.cursor = append([]int{}, rows[rowY].path...)
			m.window = rowY
		}
	}
	return m, nil
}

func (m *Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// global keys first
	switch msg.String() {
	case "ctrl+c", "q":
		if m.mode == ModeXPath || m.mode == ModeSearch || m.mode == ModeFilePicker {
			if msg.String() == "ctrl+c" {
				m.quitting = true
				return m, tea.Quit
			}
			// q closes the overlay first
			m.mode = ModeBrowse
			m.query = ""
			return m, nil
		}
		m.quitting = true
		return m, tea.Quit
	}

	switch m.mode {
	case ModeBrowse:
		return m.handleBrowseKey(msg)
	case ModeXPath:
		return m.handleXPathKey(msg)
	case ModeSearch:
		return m.handleSearchKey(msg)
	case ModeFilePicker:
		return m.handlePickerKey(msg)
	case ModeHelp:
		if msg.String() == "esc" || msg.String() == "q" || msg.String() == "?" {
			m.mode = ModeBrowse
		}
		return m, nil
	}
	return m, nil
}

func (m *Model) handleBrowseKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	rows := m.visibleRows()
	page := (m.height - 5)
	if page < 1 {
		page = 1
	}
	switch msg.String() {
	case "j", "down", "ctrl+n":
		m.moveCursor(1, rows)
	case "k", "up", "ctrl+p":
		m.moveCursor(-1, rows)
	case "l", "right", "enter", " ":
		m.expandCursor(rows)
	case "h", "left", "backspace":
		m.collapseCursor()
	case "g", "home":
		m.jumpTo(rows, 0)
	case "G", "end":
		m.jumpTo(rows, len(rows)-1)
	case "ctrl+d", "pagedown":
		m.moveCursor(page, rows)
	case "ctrl+u", "pageup":
		m.moveCursor(-page, rows)
	case "n":
		m.mode = ModeSearch
		m.query = ""
	case "o":
		m.openPicker()
	case "?":
		m.mode = ModeHelp
	}
	if msg.Type == tea.KeyRunes && msg.String() == "/" {
		m.mode = ModeXPath
		m.query = ""
	}
	return m, nil
}

func (m *Model) handleXPathKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case msg.String() == "esc":
		m.mode = ModeBrowse
		m.query = ""
		return m, nil
	case msg.String() == "enter":
		if m.query != "" {
			m.runQuery()
		}
		m.mode = ModeBrowse
		return m, nil
	case msg.String() == "backspace":
		if len(m.query) > 0 {
			m.query = m.query[:len(m.query)-1]
			m.runQuery()
		}
		return m, nil
	case msg.Type == tea.KeyRunes && len(msg.Runes) > 0:
		m.query += string(msg.Runes)
		m.runQuery()
		return m, nil
	}
	return m, nil
}

func (m *Model) handleSearchKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case msg.String() == "esc":
		m.mode = ModeBrowse
		m.query = ""
		return m, nil
	case msg.String() == "enter":
		if m.query != "" {
			m.runSearch()
		}
		m.mode = ModeBrowse
		return m, nil
	case msg.String() == "backspace":
		if len(m.query) > 0 {
			m.query = m.query[:len(m.query)-1]
			m.runSearch()
		}
		return m, nil
	case msg.String() == "n":
		if m.query != "" {
			m.nextMatch(1)
		}
		return m, nil
	case msg.String() == "N":
		if m.query != "" {
			m.nextMatch(-1)
		}
		return m, nil
	case msg.Type == tea.KeyRunes && len(msg.Runes) > 0:
		m.query += string(msg.Runes)
		m.runSearch()
		return m, nil
	}
	return m, nil
}

// --- view ------------------------------------------------------------------

// View implements tea.Model.
func (m *Model) View() string {
	if m.quitting {
		return ""
	}
	if m.err != nil {
		return errStyle.Render("error: "+m.err.Error()) + "\n"
	}

	height := m.height
	if height < 8 {
		height = 8
	}
	width := m.width
	if width < 40 {
		width = 40
	}

	header := m.renderHeader(width)
	bodyH := height - 3 // header + status bar
	queryH := 0
	if m.mode == ModeXPath || m.mode == ModeSearch {
		bodyH--
		queryH = 1
	}

	rows := m.visibleRows()
	treeW := width * 55 / 100
	if width < 80 {
		treeW = width
	}

	var body string
	if m.mode == ModeFilePicker {
		body = pickerBox.Width(width - 2).Render(m.renderPicker(bodyH - 2))
	} else {
		tree := treeBox.Width(treeW - 2).Render(m.renderTree(rows, bodyH-2))
		var right string
		if width >= 80 {
			inspW := width - treeW - 3
			right = inspectorBox.Width(inspW - 2).Render(m.renderInspector(bodyH - 2))
		}
		if width >= 80 {
			body = lipgloss.JoinHorizontal(lipgloss.Top, tree, right)
		} else {
			body = tree
		}
	}
	// ensure body height is bounded
	bodyLines := strings.Count(body, "\n") + 1
	if bodyLines > bodyH {
		body = strings.Join(strings.Split(body, "\n")[:bodyH], "\n")
	}

	out := header + "\n" + body + "\n"
	if queryH > 0 {
		out += m.renderQueryBar(width) + "\n"
	}
	out += m.renderStatusBar(width)

	if m.mode == ModeHelp {
		out = m.renderHelp(width)
	}
	return out
}

func (m *Model) renderHeader(_ int) string {
	var parts []string
	parts = append(parts, titleStyle.Render("xmlx"))
	if m.path != "" {
		parts = append(parts, dimStyle.Render(m.path))
	}
	if m.doc != nil && m.doc.Root != nil {
		parts = append(parts, dimStyle.Render(fmt.Sprintf("%d elements", m.total)))
		parts = append(parts, dimStyle.Render(fmt.Sprintf("depth %d", maxDepth(m.doc.Root))))
	}
	if m.fileSize > 0 {
		parts = append(parts, dimStyle.Render(humanBytes(m.fileSize)))
	}
	return headerStyle.Render(strings.Join(parts, "  ·  "))
}

func maxDepth(e *models.Element) int {
	if e == nil {
		return 0
	}
	d := 0
	for _, ch := range e.Children {
		if cd := maxDepth(ch); cd > d {
			d = cd
		}
	}
	return d + 1
}

func humanBytes(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%d B", n)
	}
}

func (m *Model) renderQueryBar(_ int) string {
	var label string
	if m.mode == ModeXPath {
		label = modeStyle.Render(" xpath ")
	} else {
		label = modeStyle.Render(" search ")
	}
	bar := queryStyle.Render(label + " " + m.query + "▸")
	return bar
}

func (m *Model) renderStatusBar(width int) string {
	left := ""
	if m.statusMsg != "" && time.Now().Before(m.statusUntil) {
		left = m.statusMsg
	} else if m.mode == ModeFilePicker {
		left = m.pickerHint()
	} else {
		keys := "↑↓/j k move · →/l expand · ←/h collapse · g/G top/bottom · / xpath · n search · o open · ? help · q quit"
		if m.mode == ModeSearch && m.query != "" {
			keys = fmt.Sprintf("%d/%d match · n/N next/prev · Enter apply · Esc clear", m.searchIdx+1, len(m.searchMatches))
		}
		left = keys
	}
	left = dimStyle.Render(left)
	left = lipgloss.NewStyle().Width(width - 2).Render(left)
	return statusStyle.Render(left)
}

// --- help ------------------------------------------------------------------

func (m *Model) renderHelp(_ int) string {
	rows := [][2]string{
		{"↑ ↓ / j k", "move cursor"},
		{"→ / l / Enter", "expand element"},
		{"← / h", "collapse / move up"},
		{"g / G", "jump to top / bottom"},
		{"PgUp / PgDn", "page up / down"},
		{"/", "live XPath query bar"},
		{"n", "search (substring filter)"},
		{"n / N", "next / previous match"},
		{"?", "toggle this help"},
		{"q / Ctrl+C", "quit"},
	}
	var sb strings.Builder
	sb.WriteString(titleStyle.Render(" xmlx explorer — keys ") + "\n\n")
	for _, r := range rows {
		sb.WriteString(fmt.Sprintf("%-18s%s\n", keyStyle.Render(r[0]), dimStyle.Render(r[1])))
	}
	sb.WriteString("\n" + dimStyle.Render("XPath is evaluated live as you type; Enter keeps the view."))
	return helpBox.Render(sb.String())
}
