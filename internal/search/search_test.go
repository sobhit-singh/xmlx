package search

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sobhit-singh/xmlx/internal/parser"
	"github.com/sobhit-singh/xmlx/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const searchXML = `<?xml version="1.0"?>
<root>
	<item id="1" kind="Alpha">Hello World</item>
	<item id="2" kind="beta">Goodbye</item>
	<note>hello again</note>
</root>`

func parseSearch(t *testing.T) *models.XMLDocument {
	t.Helper()
	doc, err := parser.NewDefaultParser().ParseString(searchXML)
	require.NoError(t, err)
	return doc
}

func TestDoc_TextMatch(t *testing.T) {
	els, err := Doc(parseSearch(t), Options{Pattern: "hello", Text: true})
	require.NoError(t, err)
	require.Len(t, els, 2)
}

func TestDoc_AttrMatch(t *testing.T) {
	els, err := Doc(parseSearch(t), Options{Pattern: "beta", Attrs: true})
	require.NoError(t, err)
	require.Len(t, els, 1)
	assert.Equal(t, "item", els[0].Name)
}

func TestDoc_NodeNameMatch(t *testing.T) {
	els, err := Doc(parseSearch(t), Options{Pattern: "note", NodeNames: true})
	require.NoError(t, err)
	require.Len(t, els, 1)
	assert.Equal(t, "note", els[0].Name)
}

func TestDoc_DefaultIsTextOnly(t *testing.T) {
	// "item" appears in node names and in "id=1" attrs, but in no text
	els, err := Doc(parseSearch(t), Options{Pattern: "item"})
	require.NoError(t, err)
	assert.Empty(t, els)
}

func TestDoc_CaseInsensitiveByDefault(t *testing.T) {
	els, err := Doc(parseSearch(t), Options{Pattern: "HELLO", Text: true})
	require.NoError(t, err)
	require.Len(t, els, 2)
}

func TestDoc_CaseSensitive(t *testing.T) {
	els, err := Doc(parseSearch(t), Options{Pattern: "HELLO", Text: true, CaseSensitive: true})
	require.NoError(t, err)
	assert.Empty(t, els)
}

func TestDoc_Regex(t *testing.T) {
	els, err := Doc(parseSearch(t), Options{Pattern: "^hello", Text: true, Regex: true})
	require.NoError(t, err)
	require.Len(t, els, 2)
}

func TestDoc_RegexCaseInsensitive(t *testing.T) {
	els, err := Doc(parseSearch(t), Options{Pattern: "^HELLO", Text: true, Regex: true})
	require.NoError(t, err)
	require.Len(t, els, 2)
}

func TestDoc_InvalidRegex(t *testing.T) {
	_, err := Doc(parseSearch(t), Options{Pattern: "[", Text: true, Regex: true})
	assert.Error(t, err)
}

func TestDoc_NilDocument(t *testing.T) {
	els, err := Doc(nil, Options{Pattern: "x", Text: true})
	require.NoError(t, err)
	assert.Empty(t, els)
}

func TestExpandFiles_ExplicitFiles(t *testing.T) {
	dir := t.TempDir()
	f1 := filepath.Join(dir, "a.xml")
	f2 := filepath.Join(dir, "b.txt")
	require.NoError(t, os.WriteFile(f1, []byte("<root/>"), 0o644))
	require.NoError(t, os.WriteFile(f2, []byte("<root/>"), 0o644))

	files, err := expandFiles([]string{f1, f2}, false, []string{"*.xml"}, nil)
	require.NoError(t, err)
	require.Len(t, files, 2)
}

func TestExpandFiles_RecursiveGlobs(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	require.NoError(t, os.MkdirAll(sub, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "keep.xml"), []byte("<root/>"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(sub, "keep2.xml"), []byte("<root/>"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(sub, "skip.txt"), []byte("<root/>"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(sub, "excluded.xml"), []byte("<root/>"), 0o644))

	files, err := expandFiles([]string{dir}, true, []string{"*.xml"}, []string{"excluded.xml"})
	require.NoError(t, err)
	require.Len(t, files, 2)
}

func TestExpandFiles_EmptyExcludeIncludesEverything(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.xml"), []byte("<root/>"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "b.xml"), []byte("<root/>"), 0o644))

	files, err := expandFiles([]string{dir}, true, []string{"*.xml"}, []string{})
	require.NoError(t, err)
	require.Len(t, files, 2)
}

func TestExpandFiles_DirWithoutRecursive(t *testing.T) {
	dir := t.TempDir()
	_, err := expandFiles([]string{dir}, false, nil, nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "--recursive")
}

func TestExpandFiles_MissingPath(t *testing.T) {
	_, err := expandFiles([]string{filepath.Join(t.TempDir(), "nope.xml")}, false, nil, nil)
	assert.Error(t, err)
}

func TestFiles_MultiFileSearch(t *testing.T) {
	dir := t.TempDir()
	f1 := filepath.Join(dir, "one.xml")
	f2 := filepath.Join(dir, "two.xml")
	require.NoError(t, os.WriteFile(f1, []byte("<root><a>needle</a></root>"), 0o644))
	require.NoError(t, os.WriteFile(f2, []byte("<root><b>nothing</b></root>"), 0o644))

	matches, err := Files([]string{f1, f2}, Options{Pattern: "needle", Text: true}, false, nil, nil)
	require.NoError(t, err)
	require.Len(t, matches, 1)
	assert.Equal(t, f1, matches[0].File)
	assert.Equal(t, "a", matches[0].Element.Name)
}
