package xpath

import (
	"fmt"
	"strings"
	"testing"

	"github.com/sobhit-singh/xmlx/internal/parser"
	"github.com/sobhit-singh/xmlx/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testXML = `<?xml version="1.0"?>
<root xmlns="urn:default" xmlns:xs="http://www.w3.org/2001/XMLSchema">
	<item id="1" kind="a"><name>first</name><price>10</price></item>
	<item id="2" kind="b"><name>second</name><price>25.50</price></item>
	<item id="3" kind="a"><name>third</name><price>7.99</price></item>
	<!-- a comment -->
	<xs:special attr="v">nested</xs:special>
</root>`

func parse(t *testing.T) *models.XMLDocument {
	t.Helper()
	doc, err := parser.NewDefaultParser().ParseString(testXML)
	require.NoError(t, err)
	return doc
}

func TestQuery_SimpleName(t *testing.T) {
	nodes, err := Query(parse(t), "//item")
	require.NoError(t, err)
	require.Len(t, nodes, 3)
	for _, n := range nodes {
		assert.Equal(t, ElementResult, n.Kind)
		require.NotNil(t, n.Element)
		assert.Equal(t, "item", n.Element.Name)
	}
}

func TestQuery_AbsolutePath(t *testing.T) {
	nodes, err := Query(parse(t), "/root/item[1]/name")
	require.NoError(t, err)
	require.Len(t, nodes, 1)
	assert.Equal(t, "first", nodes[0].Element.Text)
}

func TestQuery_PredicateAttribute(t *testing.T) {
	nodes, err := Query(parse(t), "//item[@id='2']")
	require.NoError(t, err)
	require.Len(t, nodes, 1)
	assert.Equal(t, "second25.50", textContent(nodes[0].Element))

	nodes, err = Query(parse(t), "//item[@kind='a']")
	require.NoError(t, err)
	require.Len(t, nodes, 2)
}

func TestQuery_PositionPredicate(t *testing.T) {
	nodes, err := Query(parse(t), "//item[1]")
	require.NoError(t, err)
	require.Len(t, nodes, 1)
	assert.Equal(t, "first10", textContent(nodes[0].Element))

	nodes, err = Query(parse(t), "//item[last()]")
	require.NoError(t, err)
	require.Len(t, nodes, 1)
	assert.Equal(t, "third7.99", textContent(nodes[0].Element))
}

func TestQuery_TextFunction(t *testing.T) {
	nodes, err := Query(parse(t), "//item/name/text()")
	require.NoError(t, err)
	require.Len(t, nodes, 3)
	for _, n := range nodes {
		assert.Equal(t, TextResult, n.Kind)
	}
	assert.Equal(t, "first", nodes[0].Value)
	assert.Equal(t, "second", nodes[1].Value)
}

func TestQuery_AttributeSelection(t *testing.T) {
	nodes, err := Query(parse(t), "//item/@id")
	require.NoError(t, err)
	require.Len(t, nodes, 3)
	for _, n := range nodes {
		assert.Equal(t, AttributeResult, n.Kind)
		assert.Equal(t, "id", n.Name)
	}
	assert.Equal(t, "1", nodes[0].Value)
	assert.Equal(t, "3", nodes[2].Value)
}

func TestQuery_Count(t *testing.T) {
	nodes, err := Query(parse(t), "count(//item)")
	require.NoError(t, err)
	require.Len(t, nodes, 1)
	assert.Equal(t, ScalarResult, nodes[0].Kind)
	assert.Equal(t, "3", nodes[0].Value)
}

func TestQuery_Sum(t *testing.T) {
	nodes, err := Query(parse(t), "sum(//item/price)")
	require.NoError(t, err)
	require.Len(t, nodes, 1)
	assert.Equal(t, ScalarResult, nodes[0].Kind)
	assert.Equal(t, "43.49", nodes[0].Value)
}

func TestQuery_StringFunction(t *testing.T) {
	nodes, err := Query(parse(t), "string(//item[1]/name)")
	require.NoError(t, err)
	require.Len(t, nodes, 1)
	assert.Equal(t, ScalarResult, nodes[0].Kind)
	assert.Equal(t, "first", nodes[0].Value)
}

func TestQuery_Comparison(t *testing.T) {
	nodes, err := Query(parse(t), "//item[price > 10]")
	require.NoError(t, err)
	require.Len(t, nodes, 1)
	assert.Equal(t, "second25.50", textContent(nodes[0].Element))

	nodes, err = Query(parse(t), "count(//item) = 3")
	require.NoError(t, err)
	require.Len(t, nodes, 1)
	assert.Equal(t, ScalarResult, nodes[0].Kind)
	assert.Equal(t, "true", nodes[0].Value)
}

func TestQuery_ParentAndAncestor(t *testing.T) {
	nodes, err := Query(parse(t), "//name/..")
	require.NoError(t, err)
	require.Len(t, nodes, 3)
	assert.Equal(t, "item", nodes[0].Element.Name)

	nodes, err = Query(parse(t), "//name/ancestor::root")
	require.NoError(t, err)
	require.Len(t, nodes, 1)
	assert.Equal(t, "root", nodes[0].Element.Name)
}

func TestQuery_WildcardAndUnion(t *testing.T) {
	nodes, err := Query(parse(t), "//root/*")
	require.NoError(t, err)
	// 3 items + 1 special
	require.Len(t, nodes, 4)

	nodes, err = Query(parse(t), "//name | //price")
	require.NoError(t, err)
	require.Len(t, nodes, 6)
}

func TestQuery_NamespacePrefix(t *testing.T) {
	nodes, err := Query(parse(t), "//xs:special")
	require.NoError(t, err)
	require.Len(t, nodes, 1)
	assert.Equal(t, "special", nodes[0].Element.Name)
	assert.Equal(t, "nested", nodes[0].Element.Text)
}

func TestQuery_Comment(t *testing.T) {
	nodes, err := Query(parse(t), "//comment()")
	require.NoError(t, err)
	require.Len(t, nodes, 1)
	assert.Equal(t, CommentResult, nodes[0].Kind)
	assert.Contains(t, nodes[0].Value, "a comment")
}

func TestQuery_NoMatch(t *testing.T) {
	nodes, err := Query(parse(t), "//nonexistent")
	require.NoError(t, err)
	assert.Empty(t, nodes)
}

func TestQuery_InvalidExpression(t *testing.T) {
	_, err := Query(parse(t), "//item[")
	assert.Error(t, err)
}

func TestQuery_EmptyExpression(t *testing.T) {
	_, err := Query(parse(t), "")
	assert.Error(t, err)
}

func TestQuery_NilDocument(t *testing.T) {
	nodes, err := Query(nil, "//item")
	require.NoError(t, err)
	assert.Empty(t, nodes)
}

func TestQuery_ConsecutiveTextContent(t *testing.T) {
	doc, err := parser.NewDefaultParser().ParseString(`<p>Hello <b>world</b>!</p>`)
	require.NoError(t, err)

	nodes, err := Query(doc, "//p/text()")
	require.NoError(t, err)
	require.Len(t, nodes, 1)
	assert.Equal(t, TextResult, nodes[0].Kind)
	assert.Contains(t, nodes[0].Value, "Hello")
}

func BenchmarkQuery(b *testing.B) {
	var xml strings.Builder
	xml.WriteString(`<catalog>`)
	for i := 0; i < 1000; i++ {
		fmt.Fprintf(&xml, `<book id="%d" kind="fiction"><title>Book %d</title><price>%d.99</price></book>`, i, i, i)
	}
	xml.WriteString(`</catalog>`)
	doc, err := parser.NewDefaultParser().ParseString(xml.String())
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Query(doc, "//book[@kind='fiction']/title"); err != nil {
			b.Fatal(err)
		}
	}
}
