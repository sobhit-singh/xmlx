package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/sobhit-singh/xmlx/internal/parser"
	"github.com/sobhit-singh/xmlx/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testXML = `<root id="1">
  <a><b>x</b><b>y</b></a>
  <c>text</c>
  <c>more</c>
</root>`

func parseTestDoc(t *testing.T) *models.XMLDocument {
	t.Helper()
	doc, err := parseDoc(testXML)
	require.NoError(t, err)
	return doc
}

func parseDoc(xml string) (*models.XMLDocument, error) {
	return parser.NewDefaultParser().Parse(strings.NewReader(xml))
}

// helper: build a model with a fixed size and send keys.
func newTestModel(t *testing.T) *Model {
	m := NewModel(parseTestDoc(t), "test.xml")
	_, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	return m
}

func key(s string) tea.Msg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func TestModel_InitialState(t *testing.T) {
	m := newTestModel(t)
	assert.Nil(t, m.cursor) // root
	assert.Equal(t, "root", m.cursorElement().Name)
	assert.Equal(t, 6, m.total)
	v := m.View()
	assert.Contains(t, v, "test.xml")
	assert.Contains(t, v, "6 elements")
	assert.Contains(t, v, "root")
}

func TestModel_Navigation(t *testing.T) {
	m := newTestModel(t)
	// j: root -> a
	_, _ = m.Update(key("j"))
	assert.Equal(t, "a", m.cursorElement().Name)
	// enter expands a and moves to first child
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	assert.Equal(t, "b", m.cursorElement().Name)
	// k: back to a
	_, _ = m.Update(key("k"))
	assert.Equal(t, "a", m.cursorElement().Name)
	// h: collapse a (has children)
	_, _ = m.Update(key("h"))
	assert.False(t, m.expanded[m.cursorElement()])
	// j: a -> c
	_, _ = m.Update(key("j"))
	assert.Equal(t, "c", m.cursorElement().Name)
	// G: bottom
	_, _ = m.Update(key("G"))
	assert.Equal(t, "more", m.cursorElement().Text)
	// g: top
	_, _ = m.Update(key("g"))
	assert.Equal(t, "root", m.cursorElement().Name)
}

func TestModel_ExpandToggle(t *testing.T) {
	m := newTestModel(t)
	a := m.doc.Root.Children[0]
	_, _ = m.Update(key("j")) // a
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	assert.True(t, m.expanded[a])                   // a expanded
	assert.Equal(t, "b", m.cursorElement().Name)    // cursor descended
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // enter on leaf does nothing
	assert.Equal(t, "b", m.cursorElement().Name)
}

func TestModel_XPathMode(t *testing.T) {
	m := newTestModel(t)
	_, _ = m.Update(key("/"))
	assert.Equal(t, ModeXPath, m.mode)
	// type a query
	_, _ = m.Update(key("c"))
	_, _ = m.Update(key("o"))
	_, _ = m.Update(key("u"))
	_, _ = m.Update(key("n"))
	_, _ = m.Update(key("t"))
	_, _ = m.Update(key("("))
	_, _ = m.Update(key("/"))
	_, _ = m.Update(key("/"))
	_, _ = m.Update(key("c"))
	_, _ = m.Update(key(")"))
	require.NoError(t, m.xpathErr)
	// count(//c) is a scalar result: one node carrying the value "2"
	require.Len(t, m.matches, 1)
	assert.Equal(t, "2", m.matches[0].Value)
	// enter applies and returns to browse
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	assert.Equal(t, ModeBrowse, m.mode)
}

func TestModel_XPathInvalid(t *testing.T) {
	m := newTestModel(t)
	_, _ = m.Update(key("/"))
	_, _ = m.Update(key("["))
	assert.Error(t, m.xpathErr)
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	assert.Equal(t, ModeBrowse, m.mode)
}

func TestModel_SearchMode(t *testing.T) {
	m := newTestModel(t)
	_, _ = m.Update(key("n"))
	assert.Equal(t, ModeSearch, m.mode)
	_, _ = m.Update(key("c")) // matches both <c> elements
	require.Len(t, m.searchMatches, 2)
	assert.Equal(t, ModeSearch, m.mode)
	// n: next match
	_, _ = m.Update(key("n"))
	assert.Equal(t, 1, m.searchIdx)
	// apply with enter -> filtered browse view
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	assert.Equal(t, ModeBrowse, m.mode)
	rows := m.visibleRows()
	assert.Len(t, rows, 3) // root + 2 <c> elements
}

func TestModel_HelpMode(t *testing.T) {
	m := newTestModel(t)
	_, _ = m.Update(key("?"))
	assert.Equal(t, ModeHelp, m.mode)
	v := m.View()
	assert.Contains(t, v, "keys")
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	assert.Equal(t, ModeBrowse, m.mode)
}

func TestModel_Quit(t *testing.T) {
	m := newTestModel(t)
	cmd, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	assert.NotNil(t, cmd) // tea.Quit
}

func TestModel_ViewPanes(t *testing.T) {
	m := newTestModel(t)
	// root selected: has id="1" so the inspector shows attributes
	v := m.View()
	assert.Contains(t, v, "a")
	assert.Contains(t, v, "path")
	assert.Contains(t, v, "attributes")
	assert.Contains(t, v, "id")
}

func TestModel_ViewNoColors(t *testing.T) {
	// View should render something even at tiny sizes
	m := newTestModel(t)
	_, _ = m.Update(tea.WindowSizeMsg{Width: 40, Height: 10})
	v := m.View()
	assert.NotEmpty(t, v)
	assert.True(t, strings.Contains(v, "root") || strings.Contains(v, "xmlx"))
}

func TestModel_MouseScroll(t *testing.T) {
	m := newTestModel(t)
	// expand everything so there are many rows
	m.expanded[m.doc.Root] = true
	m.expanded[m.doc.Root.Children[0]] = true
	_, _ = m.Update(tea.MouseMsg{Type: tea.MouseWheelDown}) //nolint:staticcheck
	_, _ = m.Update(tea.MouseMsg{Type: tea.MouseWheelDown}) //nolint:staticcheck
	assert.True(t, m.window > 0)
	_, _ = m.Update(tea.MouseMsg{Type: tea.MouseWheelUp}) //nolint:staticcheck
	assert.LessOrEqual(t, m.window, 1)
}
