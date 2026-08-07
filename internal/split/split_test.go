package split

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sobhit-singh/xmlx/internal/parser"
	"github.com/sobhit-singh/xmlx/pkg/models"
)

func TestSplit_ByChunks(t *testing.T) {
	xml := `<root><a>1</a><b>2</b><c>3</c><d>4</d></root>`
	doc, err := parser.NewDefaultParser().Parse(strings.NewReader(xml))
	require.NoError(t, err)

	docs, err := Split(doc, Options{Chunks: 2})
	require.NoError(t, err)
	require.Len(t, docs, 2)
	assert.Equal(t, []string{"a", "b"}, childNames(docs[0]))
	assert.Equal(t, []string{"c", "d"}, childNames(docs[1]))
	assert.Equal(t, "root", docs[0].Root.Name)
}

func TestSplit_ByMax(t *testing.T) {
	xml := `<root><a/><b/><c/></root>`
	doc, err := parser.NewDefaultParser().Parse(strings.NewReader(xml))
	require.NoError(t, err)

	docs, err := Split(doc, Options{MaxPerChunk: 2})
	require.NoError(t, err)
	require.Len(t, docs, 2)
	assert.Equal(t, []string{"a", "b"}, childNames(docs[0]))
	assert.Equal(t, []string{"c"}, childNames(docs[1]))
}

func TestSplit_PreservesRootAttrs(t *testing.T) {
	xml := `<root id="x"><a/><b/><c/></root>`
	doc, err := parser.NewDefaultParser().Parse(strings.NewReader(xml))
	require.NoError(t, err)

	docs, err := Split(doc, Options{MaxPerChunk: 2})
	require.NoError(t, err)
	assert.Equal(t, "x", docs[0].Root.Attributes["id"])
	assert.Equal(t, "x", docs[1].Root.Attributes["id"])
}

func TestSplit_RequiresOption(t *testing.T) {
	doc, err := parser.NewDefaultParser().Parse(strings.NewReader(`<root><a/></root>`))
	require.NoError(t, err)
	_, err = Split(doc, Options{})
	assert.Error(t, err)
}

func TestSplit_NoChildren(t *testing.T) {
	doc, err := parser.NewDefaultParser().Parse(strings.NewReader(`<root></root>`))
	require.NoError(t, err)
	_, err = Split(doc, Options{Chunks: 2})
	assert.Error(t, err)
}

func childNames(doc *models.XMLDocument) []string {
	var names []string
	for _, ch := range doc.Root.Children {
		names = append(names, ch.Name)
	}
	return names
}
