package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sobhit-singh/xmlx/internal/parser"
)

const tuiXML = `<?xml version="1.0"?>
<root><a id="1"><b>bee</b></a><c><d>dee</d><d>second</d></c></root>`

func newTestModel(t *testing.T) *Model {
	t.Helper()
	doc, err := parser.NewDefaultParser().ParseString(tuiXML)
	require.NoError(t, err)
	return NewModel(doc, "test.xml")
}

func keyRune(r rune) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
}

func TestNavigation(t *testing.T) {
	m := newTestModel(t)
	// cursor starts at the root
	assert.Equal(t, []int{}, m.cursor)
	assert.Equal(t, "root", m.cursorElement().Name)

	// j moves down: root -> a
	m.Update(keyRune('j'))
	assert.Equal(t, "a", m.cursorElement().Name)

	// right expands a and moves into its first child b
	m.Update(tea.KeyMsg{Type: tea.KeyRight})
	assert.Equal(t, "b", m.cursorElement().Name)

	// k moves back to a
	m.Update(keyRune('k'))
	assert.Equal(t, "a", m.cursorElement().Name)

	// h collapses a
	m.Update(keyRune('h'))
	assert.False(t, m.expanded[m.cursorElement()])

	// j from a goes to c (a stays visible when collapsed)
	m.Update(keyRune('j'))
	assert.Equal(t, "c", m.cursorElement().Name)

	// right on c: expands it and moves to the first d
	m.Update(tea.KeyMsg{Type: tea.KeyRight})
	assert.Equal(t, "d", m.cursorElement().Name)

	// h on a leaf moves to its parent c
	m.Update(keyRune('h'))
	assert.Equal(t, "c", m.cursorElement().Name)

	// G jumps to the bottom (the second d)
	m.Update(keyRune('G'))
	assert.Equal(t, "d", m.cursorElement().Name)
	assert.Equal(t, []int{1, 1}, m.cursor)

	// k moves back up to the first d
	m.Update(keyRune('k'))
	assert.Equal(t, []int{1, 0}, m.cursor)

	// g jumps back to the root
	m.Update(keyRune('g'))
	assert.Equal(t, []int{}, m.cursor)
}

func TestXPathBar(t *testing.T) {
	m := newTestModel(t)
	m.Update(keyRune('/'))
	assert.True(t, m.xpathMode)

	for _, r := range "//d" {
		m.Update(keyRune(r))
	}
	assert.Equal(t, "//d", m.xpathExpr)
	assert.Len(t, m.results, 2)

	// results survive leaving the bar
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	assert.False(t, m.xpathMode)
	assert.Len(t, m.results, 2)

	// Esc clears the results
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	assert.Empty(t, m.results)
}

func TestXPathBarInvalid(t *testing.T) {
	m := newTestModel(t)
	m.Update(keyRune('/'))
	for _, r := range "//d[" {
		m.Update(keyRune(r))
	}
	assert.NotEmpty(t, m.xpathErr)
	assert.Empty(t, m.results)
}

func TestQuit(t *testing.T) {
	m := newTestModel(t)
	m.Update(keyRune('q'))
	assert.True(t, m.Quitting())

	m2 := newTestModel(t)
	m2.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	assert.True(t, m2.Quitting())
}

func TestView(t *testing.T) {
	m := newTestModel(t)
	m.width, m.height = 100, 40
	v := m.View()
	assert.Contains(t, v, "root")
	assert.Contains(t, v, "test.xml")
	assert.Contains(t, v, "j/k move")

	// in xpath mode the bar and results render
	m.Update(keyRune('/'))
	for _, r := range "//d" {
		m.Update(keyRune(r))
	}
	v = m.View()
	assert.Contains(t, v, "xpath> //d")
	assert.Contains(t, v, "2 match(es)")

	m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	assert.Equal(t, "", m.View())
}

func TestEmptyDocument(t *testing.T) {
	m := NewModel(nil, "")
	assert.NotPanics(t, func() {
		m.Update(keyRune('j'))
		m.View()
	})
	assert.True(t, strings.Contains(m.View(), "no document"))
}
