package tui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPicker_Listing(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "two.xml"), []byte("<s/>"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "one.xml"), []byte("<r/>"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "skip.txt"), []byte("x"), 0o644))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "sub"), 0o755))

	m := newTestModel(t)
	m.dir = dir
	m.loadDir()

	require.Len(t, m.entries, 4)
	assert.Equal(t, "..", m.entries[0].name)
	assert.Equal(t, "sub", m.entries[1].name)
	assert.Equal(t, "one.xml", m.entries[2].name)
	assert.Equal(t, "two.xml", m.entries[3].name)
}

func TestPicker_OpenKeyFlow(t *testing.T) {
	dir := t.TempDir()
	xmlPath := filepath.Join(dir, "one.xml")
	require.NoError(t, os.WriteFile(xmlPath, []byte("<r><x/></r>"), 0o644))

	m := NewModel(parseTestDoc(t), xmlPath)

	_, _ = m.Update(key("o"))
	assert.Equal(t, ModeFilePicker, m.mode)
	require.Len(t, m.entries, 2)
	assert.Equal(t, "..", m.entries[0].name)
	assert.Equal(t, "one.xml", m.entries[1].name)

	_, _ = m.Update(key("j"))
	_, _ = m.Update(key("enter"))
	assert.Equal(t, ModeBrowse, m.mode)
	require.NotNil(t, m.doc.Root)
	assert.Equal(t, "r", m.doc.Root.Name)
	assert.Equal(t, xmlPath, m.path)
}

func TestPicker_DirNavigation(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	require.NoError(t, os.MkdirAll(sub, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(sub, "deep.xml"), []byte("<d/>"), 0o644))

	m := newTestModel(t)
	m.dir = dir
	_, _ = m.Update(key("o"))
	require.Len(t, m.entries, 2)

	_, _ = m.Update(key("j"))
	_, _ = m.Update(key("enter"))
	assert.Equal(t, sub, m.dir)
	require.Len(t, m.entries, 2)
	assert.Equal(t, "deep.xml", m.entries[1].name)

	_, _ = m.Update(key("j"))
	_, _ = m.Update(key("enter"))
	assert.Equal(t, ModeBrowse, m.mode)
	require.NotNil(t, m.doc.Root)
	assert.Equal(t, "d", m.doc.Root.Name)
}

func TestPicker_ParseErrorStaysInPicker(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "bad.xml"), []byte("<r>"), 0o644))

	m := newTestModel(t)
	m.dir = dir
	_, _ = m.Update(key("o"))
	_, _ = m.Update(key("j"))
	_, _ = m.Update(key("enter"))
	assert.Equal(t, ModeFilePicker, m.mode)
	assert.NotEmpty(t, m.statusMsg)
}

func TestPicker_EscAndQClose(t *testing.T) {
	m := newTestModel(t)
	_, _ = m.Update(key("o"))
	assert.Equal(t, ModeFilePicker, m.mode)
	_, _ = m.Update(key("esc"))
	assert.Equal(t, ModeBrowse, m.mode)

	_, _ = m.Update(key("o"))
	_, _ = m.Update(key("q"))
	assert.Equal(t, ModeBrowse, m.mode)
}

func TestPicker_ViewRendersListing(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "one.xml"), []byte("<r/>"), 0o644))

	m := NewModel(parseTestDoc(t), filepath.Join(dir, "one.xml"))
	_, _ = m.Update(key("o"))

	view := m.View()
	assert.Contains(t, view, "one.xml")
	assert.Contains(t, view, "..")
}
