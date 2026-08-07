package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/sobhit-singh/xmlx/internal/xpath"
	"github.com/sobhit-singh/xmlx/pkg/models"
)

// Mode is the active interaction mode.
type Mode int

const (
	ModeBrowse Mode = iota
	ModeXPath
	ModeSearch
	ModeHelp
	ModeFilePicker
)

// Model is the BubbleTea explorer for XML documents.
type Model struct {
	doc      *models.XMLDocument
	path     string
	fileSize int64
	total    int // element count

	cursor   []int
	expanded map[*models.Element]bool
	window   int

	width  int
	height int

	mode          Mode
	query         string
	xpathErr      error
	xpathDur      time.Duration
	matches       []xpath.Node
	matchSet      map[*models.Element]bool
	searchMatches []*models.Element
	searchSet     map[*models.Element]bool
	searchIdx     int

	dir     string      // current directory for the file picker
	entries []fileEntry // picker listing
	pickIdx int

	quitting    bool
	err         error
	statusMsg   string
	statusUntil time.Time
}

// NewModel creates an explorer for doc, labeled with path.
func NewModel(doc *models.XMLDocument, path string) *Model {
	m := &Model{
		width:  80,
		height: 24,
	}
	m.loadDoc(doc, path)
	return m
}

// loadDoc swaps in a new document and resets all navigation state.
func (m *Model) loadDoc(doc *models.XMLDocument, path string) {
	m.doc = doc
	m.path = path
	m.cursor = nil
	m.expanded = map[*models.Element]bool{}
	m.matchSet = map[*models.Element]bool{}
	m.searchSet = map[*models.Element]bool{}
	m.matches = nil
	m.searchMatches = nil
	m.query = ""
	m.searchIdx = -1
	m.window = 0
	m.fileSize = 0
	m.total = 0
	if doc != nil && doc.Root != nil {
		m.expanded[doc.Root] = true
		m.total = countElements(doc.Root)
	}
	if fi, err := os.Stat(path); err == nil {
		m.fileSize = fi.Size()
	}
	m.dir = filepath.Dir(path)
}

// Init implements tea.Model.
func (m *Model) Init() tea.Cmd { return nil }

// cursorElement resolves the cursor path to an element.
func (m *Model) cursorElement() *models.Element {
	if m.doc == nil || m.doc.Root == nil {
		return nil
	}
	e := m.doc.Root
	for _, i := range m.cursor {
		if i >= len(e.Children) {
			return e
		}
		e = e.Children[i]
	}
	return e
}

func (m *Model) marked(e *models.Element) bool {
	return m.matchSet[e] || m.searchSet[e]
}

func (m *Model) searchActive() bool {
	return m.query != ""
}

func countElements(e *models.Element) int {
	if e == nil {
		return 0
	}
	n := 1
	for _, ch := range e.Children {
		n += countElements(ch)
	}
	return n
}

// --- navigation -----------------------------------------------------------

func (m *Model) moveCursor(delta int, rows []row) {
	if len(rows) == 0 {
		return
	}
	idx := m.cursorRow(rows)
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
	m.cursor = append([]int{}, rows[idx].path...)
}

func (m *Model) expandCursor(rows []row) {
	e := m.cursorElement()
	if e == nil || len(e.Children) == 0 {
		return
	}
	wasExpanded := m.expanded[e]
	m.expanded[e] = true
	if !wasExpanded {
		// rows were computed before the expansion - recompute so the
		// cursor can descend into the newly visible children
		rows = m.visibleRows()
	}
	m.moveCursor(1, rows)
}

func (m *Model) collapseCursor() {
	e := m.cursorElement()
	if e == nil {
		return
	}
	if len(e.Children) > 0 && m.expanded[e] {
		m.expanded[e] = false
		return
	}
	// move to parent
	if len(m.cursor) > 0 {
		m.cursor = m.cursor[:len(m.cursor)-1]
	}
}

func (m *Model) jumpTo(rows []row, idx int) {
	if len(rows) == 0 {
		return
	}
	if idx < 0 {
		idx = 0
	}
	if idx >= len(rows) {
		idx = len(rows) - 1
	}
	m.cursor = append([]int{}, rows[idx].path...)
}

func (m *Model) nextMatch(delta int) {
	if len(m.searchMatches) == 0 {
		m.statusFlash("no matches")
		return
	}
	rows := m.visibleRows()
	idx := m.searchIdx + delta
	if idx < 0 {
		idx = len(m.searchMatches) - 1
	}
	if idx >= len(m.searchMatches) {
		idx = 0
	}
	m.searchIdx = idx
	el := m.searchMatches[idx]
	// expand ancestors and jump
	var expandUp func(e *models.Element) bool
	expandUp = func(e *models.Element) bool {
		if e == nil {
			return false
		}
		if e == m.doc.Root {
			m.expanded[e] = true
			return true
		}
		if !expandUp(e.Parent) {
			return false
		}
		m.expanded[e] = true
		return true
	}
	if el != nil && el != m.doc.Root {
		expandUp(el.Parent)
		m.expanded[el] = true
	}
	for i, r := range rows {
		if r.elem == el {
			m.cursor = append([]int{}, r.path...)
			m.window = i
			return
		}
	}
}

func (m *Model) statusFlash(s string) {
	m.statusMsg = s
	m.statusUntil = time.Now().Add(2 * time.Second)
}

// --- query evaluation -----------------------------------------------------

func (m *Model) runQuery() {
	m.xpathErr = nil
	start := time.Now()
	nodes, err := xpath.Query(m.doc, m.query)
	m.xpathDur = time.Since(start)
	if err != nil {
		m.xpathErr = err
		m.matches = nil
		m.matchSet = map[*models.Element]bool{}
		return
	}
	m.matches = nodes
	m.matchSet = map[*models.Element]bool{}
	for _, n := range nodes {
		if n.Kind == xpath.ElementResult && n.Element != nil {
			m.matchSet[n.Element] = true
		}
	}
	if len(m.matches) > 0 {
		m.statusFlash(fmt.Sprintf("xpath: %d matches", len(m.matches)))
	}
}

func (m *Model) runSearch() {
	term := strings.ToLower(m.query)
	m.searchMatches = nil
	m.searchSet = map[*models.Element]bool{}
	m.searchIdx = -1
	if term == "" || m.doc == nil || m.doc.Root == nil {
		return
	}
	var walk func(e *models.Element)
	walk = func(e *models.Element) {
		matches := strings.Contains(strings.ToLower(e.Name), term)
		for _, v := range e.Attributes {
			if strings.Contains(strings.ToLower(v), term) {
				matches = true
			}
		}
		if !matches && strings.Contains(strings.ToLower(e.Text), term) {
			matches = true
		}
		if matches {
			m.searchMatches = append(m.searchMatches, e)
			m.searchSet[e] = true
			m.markAncestors(e)
		}
		for _, ch := range e.Children {
			walk(ch)
		}
	}
	walk(m.doc.Root)
	if len(m.searchMatches) > 0 {
		m.searchIdx = 0
		m.nextMatch(0)
	}
}

// markAncestors keeps the parent chain of matched elements visible in the
// filtered tree.
func (m *Model) markAncestors(e *models.Element) {
	for p := e; p != nil; p = p.Parent {
		if _, ok := m.searchSet[p]; !ok {
			m.searchSet[p] = true
		}
	}
}
