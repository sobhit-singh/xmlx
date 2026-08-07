package cleaner

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sobhit-singh/xmlx/internal/parser"
	"github.com/sobhit-singh/xmlx/internal/serializer"
)

func TestClean_RemoveEmpty(t *testing.T) {
	xml := `<root><keep>text</keep><empty/><nested><also/></nested><attr a="1"/></root>`
	doc, err := parser.NewDefaultParser().Parse(strings.NewReader(xml))
	require.NoError(t, err)

	out := Clean(doc, Options{RemoveEmpty: true})
	rendered, err := serializer.Serialize(out.Root, serializer.Options{})
	require.NoError(t, err)
	assert.Equal(t, `<root><keep>text</keep><attr a="1"/></root>`, string(rendered))
}

func TestClean_TrimText(t *testing.T) {
	xml := `<root>  hello  <a>  x  </a></root>`
	doc, err := parser.NewDefaultParser().Parse(strings.NewReader(xml))
	require.NoError(t, err)

	out := Clean(doc, Options{TrimText: true})
	assert.Equal(t, "hello", out.Root.Text)
	assert.Equal(t, "x", out.Root.Children[0].Text)
}

func TestClean_DoesNotMutateOriginal(t *testing.T) {
	xml := `<root>  hello  <a>  x  </a></root>`
	doc, err := parser.NewDefaultParser().Parse(strings.NewReader(xml))
	require.NoError(t, err)

	Clean(doc, Options{TrimText: true})
	assert.Equal(t, "  hello  ", doc.Root.Text)
}
