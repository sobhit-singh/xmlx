package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newDiffTestModel(t *testing.T) *DiffModel {
	t.Helper()
	left, err := parseDoc(`<root><a>1</a><c/></root>`)
	require.NoError(t, err)
	right, err := parseDoc(`<root><a>2</a><b/></root>`)
	require.NoError(t, err)
	m := NewDiffModel(left, right, "left.xml", "right.xml")
	_, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 24})
	return m
}

func TestDiffModel_Changes(t *testing.T) {
	m := newDiffTestModel(t)
	assert.Greater(t, m.changes, 0)

	view := m.View()
	assert.Contains(t, view, "left.xml")
	assert.Contains(t, view, "right.xml")
	assert.Contains(t, view, "changes")
}

func TestDiffModel_Identical(t *testing.T) {
	doc, err := parseDoc(`<root><a>1</a></root>`)
	require.NoError(t, err)
	m := NewDiffModel(doc, doc, "a.xml", "b.xml")
	assert.Equal(t, 0, m.changes)
	assert.Contains(t, m.View(), "identical")
}

func TestDiffModel_Navigation(t *testing.T) {
	m := newDiffTestModel(t)
	start := m.cursor

	_, _ = m.Update(key("j"))
	assert.Equal(t, start+1, m.cursor)
	_, _ = m.Update(key("k"))
	assert.Equal(t, start, m.cursor)

	_, _ = m.Update(key("G"))
	assert.Equal(t, len(m.lines)-1, m.cursor)
	_, _ = m.Update(key("g"))
	assert.Equal(t, 0, m.cursor)
}

func TestDiffModel_NextChange(t *testing.T) {
	m := newDiffTestModel(t)
	_, _ = m.Update(key("n"))
	assert.NotEqual(t, ' ', m.lines[m.cursor].Tag)

	_, _ = m.Update(key("N"))
	assert.NotEqual(t, ' ', m.lines[m.cursor].Tag)
}

func TestDiffModel_Quit(t *testing.T) {
	m := newDiffTestModel(t)
	_, cmd := m.Update(key("q"))
	assert.NotNil(t, cmd)
}

func TestDiffModel_Help(t *testing.T) {
	m := newDiffTestModel(t)
	_, _ = m.Update(key("?"))
	assert.Contains(t, m.View(), "keys")
}
