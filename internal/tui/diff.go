package tui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/sobhit-singh/xmlx/internal/diff"
	"github.com/sobhit-singh/xmlx/pkg/models"
)

// DiffModel is the interactive side-by-side diff viewer.
type DiffModel struct {
	leftPath  string
	rightPath string
	lines     []diff.Line
	changes   int

	cursor int
	window int

	width    int
	height   int
	quitting bool
	help     bool

	statusMsg   string
	statusUntil time.Time
}

// NewDiffModel creates a diff viewer for two documents.
func NewDiffModel(left, right *models.XMLDocument, leftPath, rightPath string) *DiffModel {
	m := &DiffModel{
		leftPath:  leftPath,
		rightPath: rightPath,
		lines:     diff.Lines(left, right, diff.Options{}),
		width:     80,
		height:    24,
	}
	for _, l := range m.lines {
		if l.Tag != ' ' {
			m.changes++
		}
	}
	return m
}

// Init implements tea.Model.
func (m *DiffModel) Init() tea.Cmd { return nil }

// Update implements tea.Model.
func (m *DiffModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m *DiffModel) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	page := m.height - 4
	if page < 1 {
		page = 1
	}
	switch msg.String() {
	case "q", "ctrl+c":
		m.quitting = true
		return m, tea.Quit
	case "?":
		m.help = !m.help
	case "j", "down", "ctrl+n":
		m.cursor++
	case "k", "up", "ctrl+p":
		m.cursor--
	case "g", "home":
		m.cursor = 0
	case "G", "end":
		m.cursor = len(m.lines) - 1
	case "ctrl+d", "pagedown":
		m.cursor += page
	case "ctrl+u", "pageup":
		m.cursor -= page
	case "n":
		m.nextChange(1)
	case "N":
		m.nextChange(-1)
	}
	m.clamp()
	return m, nil
}

func (m *DiffModel) clamp() {
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor >= len(m.lines) {
		m.cursor = len(m.lines) - 1
	}
}

// nextChange moves the cursor to the next (delta=1) or previous (delta=-1)
// changed line, wrapping around.
func (m *DiffModel) nextChange(delta int) {
	if m.changes == 0 {
		m.statusFlash("no changes")
		return
	}
	n := len(m.lines)
	for i := 1; i <= n; i++ {
		idx := ((m.cursor+delta*i)%n + n) % n
		if m.lines[idx].Tag != ' ' {
			m.cursor = idx
			return
		}
	}
}

func (m *DiffModel) statusFlash(s string) {
	m.statusMsg = s
	m.statusUntil = time.Now().Add(2 * time.Second)
}

// View implements tea.Model.
func (m *DiffModel) View() string {
	if m.quitting {
		return ""
	}
	width := m.width
	if width < 40 {
		width = 40
	}
	height := m.height
	if height < 8 {
		height = 8
	}

	header := m.renderHeader(width)
	body := diffBox.Width(width - 2).Render(m.renderRows(height - 5))
	out := header + "\n" + body + "\n" + m.renderStatus(width)
	if m.help {
		out = m.renderHelp(width)
	}
	return out
}

func (m *DiffModel) renderHeader(width int) string {
	left := titleStyle.Render("xmlx diff")
	if m.leftPath != "" {
		left += "  " + dimStyle.Render(m.leftPath+" ↔ "+m.rightPath)
	}
	if m.changes > 0 {
		left += "  " + matchStyle.Render(fmt.Sprintf("%d changes", m.changes))
	} else {
		left += "  " + dimStyle.Render("identical")
	}
	return headerStyle.Width(width - 2).Render(left)
}

func (m *DiffModel) renderRows(height int) string {
	if len(m.lines) == 0 {
		return dimStyle.Render("both documents are empty")
	}
	ensureWindow(&m.window, m.cursor, height)
	end := m.window + height
	if end > len(m.lines) {
		end = len(m.lines)
	}
	cellW := (m.width - 3) / 2
	rows := make([]string, 0, end-m.window)
	for i := m.window; i < end; i++ {
		rows = append(rows, m.renderRow(m.lines[i], cellW, i == m.cursor))
	}
	return strings.Join(rows, "\n")
}

func (m *DiffModel) renderRow(l diff.Line, cellW int, selected bool) string {
	numW := 4
	textW := cellW - numW - 2
	if textW < 10 {
		textW = 10
	}

	var left, right string
	ls, rs := dimStyle, dimStyle
	switch l.Tag {
	case '-':
		left, ls = l.Text, diffDel
	case '+':
		right, rs = l.Text, diffAdd
	default:
		left, right = l.Text, l.Text
	}

	leftNum, rightNum := "", ""
	if l.A >= 0 {
		leftNum = strconv.Itoa(l.A + 1)
	}
	if l.B >= 0 {
		rightNum = strconv.Itoa(l.B + 1)
	}

	cell := func(num, text string, st lipgloss.Style) string {
		return st.Render(fmt.Sprintf("%"+strconv.Itoa(numW)+"s│ %s", num, truncatePad(text, textW)))
	}
	row := cell(leftNum, left, ls) + " │ " + cell(rightNum, right, rs)
	if selected {
		return selStyle.Render(row)
	}
	return row
}

func (m *DiffModel) renderStatus(width int) string {
	left := ""
	switch {
	case m.statusMsg != "" && time.Now().Before(m.statusUntil):
		left = m.statusMsg
	case m.changes == 0:
		left = "files are identical"
	default:
		left = fmt.Sprintf("%d changes · j/k move · n/N next change · g/G top/bottom · ? help · q quit", m.changes)
	}
	left = dimStyle.Render(left)
	left = lipgloss.NewStyle().Width(width - 2).Render(left)
	return statusStyle.Render(left)
}

func (m *DiffModel) renderHelp(_ int) string {
	rows := [][2]string{
		{"j / k", "move up / down"},
		{"n / N", "next / previous change"},
		{"g / G", "jump to top / bottom"},
		{"PgUp / PgDn", "page up / down"},
		{"?", "toggle this help"},
		{"q / Ctrl+C", "quit"},
	}
	var sb strings.Builder
	sb.WriteString(titleStyle.Render(" xmlx diff — keys ") + "\n\n")
	for _, r := range rows {
		sb.WriteString(fmt.Sprintf("%-18s%s\n", keyStyle.Render(r[0]), dimStyle.Render(r[1])))
	}
	sb.WriteString("\n" + diffDel.Render("red") + dimStyle.Render(" = removed · ") + diffAdd.Render("green") + dimStyle.Render(" = added"))
	return helpBox.Render(sb.String())
}

// truncatePad truncates s to w runes (with an ellipsis) or pads to w.
func truncatePad(s string, w int) string {
	r := []rune(s)
	if len(r) > w {
		return string(r[:w-1]) + "…"
	}
	return s + strings.Repeat(" ", w-len(r))
}
