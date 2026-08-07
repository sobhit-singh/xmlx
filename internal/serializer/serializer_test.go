package serializer

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sobhit-singh/xmlx/pkg/models"
)

func elem(name string, attrs map[string]string, text string, children ...*models.Element) *models.Element {
	return &models.Element{Name: name, Attributes: attrs, Text: text, Children: children}
}

func TestSerialize_Minified(t *testing.T) {
	root := elem("root", nil, "", elem("a", nil, "1"), elem("b", nil, "2"))
	out, err := Serialize(root, Options{})
	require.NoError(t, err)
	assert.Equal(t, "<root><a>1</a><b>2</b></root>", string(out))
}

func TestSerialize_Pretty(t *testing.T) {
	root := elem("root", nil, "", elem("a", nil, "1"), elem("b", nil, "2"))
	out, err := Serialize(root, Options{Indent: "  "})
	require.NoError(t, err)
	assert.Equal(t, "<root>\n  <a>1</a>\n  <b>2</b>\n</root>", string(out))
}

func TestSerialize_SelfCloseEmpty(t *testing.T) {
	root := elem("root", nil, "", elem("empty", nil, ""))
	out, err := Serialize(root, Options{})
	require.NoError(t, err)
	assert.Equal(t, "<root><empty/></root>", string(out))
}

func TestSerialize_Escapes(t *testing.T) {
	root := elem("root", map[string]string{"a": `x"&<y`}, "a<b>&c")
	out, err := Serialize(root, Options{})
	require.NoError(t, err)
	assert.Equal(t, `<root a="x&#34;&amp;&lt;y">a&lt;b&gt;&amp;c</root>`, string(out))
}

func TestSerialize_SortedAttrs(t *testing.T) {
	root := elem("root", map[string]string{"z": "1", "a": "2"}, "")
	out, err := Serialize(root, Options{SortAttrs: true})
	require.NoError(t, err)
	assert.Equal(t, `<root a="2" z="1"/>`, string(out))
}

func TestSerialize_Namespaces(t *testing.T) {
	root := &models.Element{
		Name:       "schema",
		Prefix:     "xs",
		Namespaces: map[string]string{"xs": "http://www.w3.org/2001/XMLSchema"},
		Children:   []*models.Element{elem("element", nil, "")},
	}
	out, err := Serialize(root, Options{})
	require.NoError(t, err)
	assert.Equal(t, `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema"><element/></xs:schema>`, string(out))
}

func TestSerialize_Comments(t *testing.T) {
	root := &models.Element{Name: "root", Comments: []string{" a comment "}}
	out, err := Serialize(root, Options{IncludeComments: true})
	require.NoError(t, err)
	assert.Contains(t, string(out), "<!-- a comment -->")
}

func TestSerialize_Declaration(t *testing.T) {
	root := elem("root", nil, "x")
	out, err := Serialize(root, Options{Declaration: true, Version: "1.0", Encoding: "UTF-8"})
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(string(out), `<?xml version="1.0" encoding="UTF-8"?>`))
}
