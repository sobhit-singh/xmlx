package merge

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sobhit-singh/xmlx/internal/parser"
	"github.com/sobhit-singh/xmlx/internal/serializer"
	"github.com/sobhit-singh/xmlx/pkg/models"
)

func parse(t *testing.T, xml string) *models.XMLDocument {
	t.Helper()
	doc, err := parser.NewDefaultParser().Parse(strings.NewReader(xml))
	require.NoError(t, err)
	return doc
}

func TestMerge(t *testing.T) {
	a := parse(t, `<root id="x"><a>1</a></root>`)
	b := parse(t, `<root><b>2</b></root>`)
	c := parse(t, `<root><c>3</c></root>`)

	out, err := Merge([]*models.XMLDocument{a, b, c})
	require.NoError(t, err)
	assert.Equal(t, "root", out.Root.Name)
	assert.Equal(t, "x", out.Root.Attributes["id"])
	require.Len(t, out.Root.Children, 3)

	rendered, err := serializer.Serialize(out.Root, serializer.Options{})
	require.NoError(t, err)
	assert.Equal(t, `<root id="x"><a>1</a><b>2</b><c>3</c></root>`, string(rendered))
}

func TestMerge_RootMismatch(t *testing.T) {
	a := parse(t, `<root><a/></root>`)
	b := parse(t, `<other><b/></other>`)
	_, err := Merge([]*models.XMLDocument{a, b})
	assert.Error(t, err)
}

func TestMerge_Empty(t *testing.T) {
	_, err := Merge(nil)
	assert.Error(t, err)
}
