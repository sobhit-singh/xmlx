package extract

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sobhit-singh/xmlx/internal/parser"
	"github.com/sobhit-singh/xmlx/internal/serializer"
)

func parse(t *testing.T, xml string) *parser.DefaultParser {
	t.Helper()
	return parser.NewDefaultParser()
}

func TestExtract(t *testing.T) {
	xml := `<catalog><book id="1"><title>A</title></book><book id="2"><title>B</title></book><magazine/></catalog>`
	doc, err := parse(t, xml).Parse(strings.NewReader(xml))
	require.NoError(t, err)

	out, err := Extract(doc, "//book", "books")
	require.NoError(t, err)
	assert.Equal(t, "books", out.Root.Name)
	assert.Len(t, out.Root.Children, 2)

	rendered, err := serializer.Serialize(out.Root, serializer.Options{})
	require.NoError(t, err)
	assert.Equal(t, `<books><book id="1"><title>A</title></book><book id="2"><title>B</title></book></books>`, string(rendered))
}

func TestExtract_Predicate(t *testing.T) {
	xml := `<root><item id="1"/><item id="2"/></root>`
	doc, err := parse(t, xml).Parse(strings.NewReader(xml))
	require.NoError(t, err)

	out, err := Extract(doc, "//item[@id='2']", "root")
	require.NoError(t, err)
	require.Len(t, out.Root.Children, 1)
	assert.Equal(t, "2", out.Root.Children[0].Attributes["id"])
}

func TestExtract_NoMatches(t *testing.T) {
	doc, err := parse(t, `<root><a/></root>`).Parse(strings.NewReader(`<root><a/></root>`))
	require.NoError(t, err)
	out, err := Extract(doc, "//nonexistent", "root")
	require.NoError(t, err)
	assert.Empty(t, out.Root.Children)
}

func TestExtract_InvalidExpr(t *testing.T) {
	doc, err := parse(t, `<root/>`).Parse(strings.NewReader(`<root/>`))
	require.NoError(t, err)
	_, err = Extract(doc, "//[", "root")
	assert.Error(t, err)
}
