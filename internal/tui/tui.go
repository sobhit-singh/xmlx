// Package tui provides an interactive terminal UI for exploring XML
// documents: a collapsible tree with vim-style navigation, a live XPath
// query bar, and an inspector showing the selected element's attributes
// and text.
package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/sobhit-singh/xmlx/internal/xpath"
	"github.com/sobhit-singh/xmlx/pkg/models"
)

// Style palette (kept consistent with the CLI's colors).
var (
	styleName     = lipgloss.NewStyle().Foreground(lipgloss.Color("62d6ff")).Bold(true)
	styleAttr     = lipgloss.NewStyle().Foreground(lipgloss.Color("c3e88d"))
	styleText     = lipgloss.NewStyle().Foreground(lipgloss.Color("f1fa8c"))
	styleDim      = lipgloss.NewStyle().Foreground(lipgloss.Color("565f89"))
	styleCursor   = lipgloss.NewStyle().Background(lipgloss.Color("3b4261"))
	styleError    = lipgloss.NewStyle().Foreground(lipgloss.Color("ff6b6b"))
	styleHeader   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("62d6ff"))
	styleSelected = lipgloss.NewStyle().Foreground(lipgloss.Color("c3e88d")).Bold(true)
)

const (
	treePaneWidth = 60
	visibleRows   = 25
)

// Model is the BubbleTea state.
type Model struct {
	doc       *models.XMLDocument
	fileName  string
	width     int
	height    int
	cursor    []int // index path from root to the selected element
	expanded  map[*models.Element]bool
	topRow    int  // first visible row in the tree pane
	xpathMode bool // xpath input bar active
	xpathExpr string
	xpathErr  string
	results   []xpath.Node
	quitting  bool
}

// NewModel creates the TUI for a parsed document. The root element is
// expanded by default.
func NewModel(doc *models.XMLDocument, fileName string) *Model {
	m := &Model{
		doc:      doc,
		fileName: fileName,
		cursor:   []int{},
		expanded: map[*models.Element]bool{},
	}
	if doc != nil && doc.Root != nil {
		m.expanded[doc.Root] = true
	}
	return m
}

// Init implements tea.Model.
func (m *Model) Init() tea.Cmd { return nil }

// Update implements tea.Model.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyMsg:
		m.handleKey(msg)
	}
	return m, nil
}

// Quitting reports whether the user requested to quit.
func (m *Model) Quitting() bool { return m.quitting }

func (m *Model) handleKey(msg tea.KeyMsg) {
	if msg.Type == tea.KeyCtrlC || (msg.Type == tea.KeyRunes && msg.Runes[0] == 'q' && !m.xpathMode) {
		m.quitting = true
		return
	}
	if msg.Type == tea.KeyEsc {
		m.xpathMode = false
		m.results = nil
		m.xpathErr = ""
		return
	}
	if m.xpathMode {
		m.handleXPathKey(msg)
		return
	}
	switch msg.Type {
	case tea.KeyUp:
		m.moveCursor(-1)
	case tea.KeyDown:
		m.moveCursor(1)
	case tea.KeyLeft:
		m.collapseCursor()
	case tea.KeyRight, tea.KeyEnter:
		m.expandCursor()
	case tea.KeyHome:
		m.moveTop()
	case tea.KeyEnd:
		m.moveBottom()
	case tea.KeyRunes:
		switch msg.Runes[0] {
		case 'k':
			m.moveCursor(-1)
		case 'j':
			m.moveCursor(1)
		case 'h':
			m.collapseCursor()
		case 'l':
			m.expandCursor()
		case 'g':
			m.moveTop()
		case 'G':
			m.moveBottom()
		case '/':
			m.xpathMode = true
		}
	}
}

func (m *Model) handleXPathKey(msg tea.KeyMsg) {
	switch msg.Type {
	case tea.KeyEnter:
		m.xpathMode = false
	case tea.KeyBackspace:
		if len(m.xpathExpr) > 0 {
			m.xpathExpr = m.xpathExpr[:len(m.xpathExpr)-1]
		}
	case tea.KeyRunes:
		m.xpathExpr += string(msg.Runes[0])
	}
	m.runXPath()
}

// runXPath evaluates the current expression against the document and stores
// the results for live display.
func (m *Model) runXPath() {
	m.results = nil
	m.xpathErr = ""
	if m.doc == nil || m.doc.Root == nil || strings.TrimSpace(m.xpathExpr) == "" {
		return
	}
	nodes, err := xpath.Query(m.doc, m.xpathExpr)
	if err != nil {
		m.xpathErr = err.Error()
		return
	}
	m.results = nodes
}

// cursorElement returns the element under the cursor, or nil. The cursor is
// a path of child indices starting at the document root (empty = root).
func (m *Model) cursorElement() *models.Element {
	e := m.doc.Root
	for _, i := range m.cursor {
		if e == nil || i >= len(e.Children) {
			return nil
		}
		e = e.Children[i]
	}
	return e
}

// moveCursor moves the selection up or down within the visible tree.
func (m *Model) moveCursor(delta int) {
	rows := m.visibleElements()
	if len(rows) == 0 {
		return
	}
	idx := -1
	for i, r := range rows {
		if elemPathEqual(r.path, m.cursor) {
			idx = i
			break
		}
	}
	if idx < 0 {
		idx = 0
	}
	idx += delta
	if idx < 0 {
		idx = 0
	}
	if idx >= len(rows) {
		idx = len(rows) - 1
	}
	m.cursor = rows[idx].path
	m.clampTop(idx)
}

// clampTop keeps the cursor row within the visible window.
func (m *Model) clampTop(cursorRow int) {
	if cursorRow < m.topRow {
		m.topRow = cursorRow
	}
	if cursorRow >= m.topRow+visibleRows {
		m.topRow = cursorRow - visibleRows + 1
	}
}

// expandCursor expands the selected element (or moves into its first child
// when it has children and is not yet expanded).
func (m *Model) expandCursor() {
	e := m.cursorElement()
	if e == nil {
		return
	}
	if len(e.Children) > 0 {
		m.expanded[e] = true
		m.moveCursor(1)
	}
}

// collapseCursor collapses the selected element, or moves to its parent.
func (m *Model) collapseCursor() {
	e := m.cursorElement()
	if e == nil {
		return
	}
	if m.expanded[e] {
		delete(m.expanded, e)
		return
	}
	if len(m.cursor) > 0 {
		m.cursor = m.cursor[:len(m.cursor)-1]
		m.moveCursor(0)
	}
}

func (m *Model) moveTop() {
	m.cursor = []int{}
	m.topRow = 0
}

func (m *Model) moveBottom() {
	rows := m.visibleElements()
	if len(rows) > 0 {
		m.cursor = rows[len(rows)-1].path
	}
	m.topRow = len(rows) - visibleRows
	if m.topRow < 0 {
		m.topRow = 0
	}
}

// treeRow is one visible row of the flattened tree.
type treeRow struct {
	elem  *models.Element
	depth int
	path  []int
}

// visibleElements returns the flattened visible tree in document order.
func (m *Model) visibleElements() []treeRow {
	var rows []treeRow
	var walk func(e *models.Element, depth int, path []int)
	walk = func(e *models.Element, depth int, path []int) {
		rows = append(rows, treeRow{elem: e, depth: depth, path: append([]int{}, path...)})
		if !m.expanded[e] {
			return
		}
		for i, ch := range e.Children {
			walk(ch, depth+1, append(path, i))
		}
	}
	if m.doc != nil && m.doc.Root != nil {
		walk(m.doc.Root, 0, nil)
	}
	return rows
}

func elemPathEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// treeLine renders one row of the tree pane.
func (m *Model) treeLine(r treeRow) string {
	marker := "  "
	if len(r.elem.Children) > 0 {
		if m.expanded[r.elem] {
			marker = "â–¾ "
		} else {
			marker = "â–¸ "
		}
	}
	indent := strings.Repeat("  ", r.depth)
	name := styleName.Render(r.elem.Name)
	line := indent + marker + name
	if len(r.elem.Attributes) > 0 {
		attrs := make([]string, 0, len(r.elem.Attributes))
		for k, v := range r.elem.Attributes {
			attrs = append(attrs, fmt.Sprintf("%s=%q", k, v))
		}
		line += " " + styleAttr.Render("["+strings.Join(attrs, " ")+"]")
	}
	if text := strings.TrimSpace(r.elem.Text); text != "" {
		if len(text) > 24 {
			text = text[:24] + "..."
		}
		line += " " + styleText.Render("â†’ "+text)
	}
	if len(line) > treePaneWidth {
		line = line[:treePaneWidth]
	}
	return line
}

// View implements tea.Model.
func (m *Model) View() string {
	if m.quitting {
		return ""
	}
	if m.doc == nil || m.doc.Root == nil {
		return styleError.Render("no document loaded") + "\n\npress q to quit\n"
	}

	rows := m.visibleElements()
	var sb strings.Builder
	sb.WriteString(styleHeader.Render("xmlx â€” "+m.fileName) + "\n")

	cursorRow := -1
	for i, r := range rows {
		if elemPathEqual(r.path, m.cursor) {
			cursorRow = i
			break
		}
	}
	m.clampTop(cursorRow)

	end := m.topRow + visibleRows
	if end > len(rows) {
		end = len(rows)
	}
	for _, r := range rows[m.topRow:end] {
		line := m.treeLine(r)
		if elemPathEqual(r.path, m.cursor) {
			line = styleCursor.Render(line)
		}
		sb.WriteString(line + "\n")
	}

	if m.xpathMode {
		sb.WriteString(styleDim.Render("xpath> ") + m.xpathExpr + "\n")
		sb.WriteString(m.renderResults())
	} else {
		sb.WriteString(styleDim.Render(m.renderInspector()) + "\n")
		sb.WriteString(styleDim.Render("j/k move Â· h/l collapse/expand Â· / xpath Â· g/G top/bottom Â· q quit") + "\n")
	}
	return sb.String()
}

// renderInspector shows the selected element's details.
func (m *Model) renderInspector() string {
	e := m.cursorElement()
	if e == nil {
		return ""
	}
	var sb strings.Builder
	sb.WriteString(styleSelected.Render("â—‰ "+e.Name) + "\n")
	for k, v := range e.Attributes {
		fmt.Fprintf(&sb, "  %s=%q\n", styleAttr.Render(k), v)
	}
	if text := strings.TrimSpace(e.Text); text != "" {
		sb.WriteString("  text: " + styleText.Render(text) + "\n")
	}
	sb.WriteString(fmt.Sprintf("  children: %d Â· depth: %d\n", len(e.Children), len(m.cursor)))
	return sb.String()
}

// renderResults shows live XPath matches.
func (m *Model) renderResults() string {
	if m.xpathErr != "" {
		return styleError.Render("error: "+m.xpathErr) + "\n"
	}
	if strings.TrimSpace(m.xpathExpr) == "" {
		return styleDim.Render("type an XPath expressionâ€¦") + "\n"
	}
	if len(m.results) == 0 {
		return styleDim.Render("no matches") + "\n"
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "%d match(es)\n", len(m.results))
	shown := len(m.results)
	if shown > 10 {
		shown = 10
	}
	for _, n := range m.results[:shown] {
		if n.Element != nil {
			sb.WriteString("  " + styleName.Render(n.Element.Name) + "\n")
		} else {
			val := n.Value
			if len(val) > 40 {
				val = val[:40] + "..."
			}
			sb.WriteString("  " + styleText.Render(val) + "\n")
		}
	}
	if len(m.results) > shown {
		sb.WriteString(styleDim.Render(fmt.Sprintf("  â€¦ %d more", len(m.results)-shown)) + "\n")
	}
	return sb.String()
}
