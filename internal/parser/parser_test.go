package parser

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultParser_Parse(t *testing.T) {
	xml := `<?xml version="1.0"?>
<root>
	<element attr="value">
		<child>text</child>
	</element>
</root>`

	p := NewDefaultParser()
	doc, err := p.ParseString(xml)

	require.NoError(t, err)
	require.NotNil(t, doc)
	assert.NotNil(t, doc.Root)
	assert.Equal(t, "root", doc.Root.Name)
	assert.Len(t, doc.Root.Children, 1)
}

func TestDefaultParser_ParseInvalid(t *testing.T) {
	xml := `<?xml version="1.0"?>
<root>
	<invalid></root>`

	p := NewDefaultParser()
	_, err := p.ParseString(xml)

	assert.Error(t, err)
}

func TestDefaultParser_ParseEmpty(t *testing.T) {
	xml := `<?xml version="1.0"?><root></root>`

	p := NewDefaultParser()
	doc, err := p.ParseString(xml)

	require.NoError(t, err)
	assert.Equal(t, "root", doc.Root.Name)
	assert.Len(t, doc.Root.Children, 0)
}

func TestDefaultParser_ParseAttributes(t *testing.T) {
	xml := `<?xml version="1.0"?><root attr1="value1" attr2="value2"></root>`

	p := NewDefaultParser()
	doc, err := p.ParseString(xml)

	require.NoError(t, err)
	assert.Equal(t, "value1", doc.Root.Attributes["attr1"])
	assert.Equal(t, "value2", doc.Root.Attributes["attr2"])
}

func TestDefaultParser_ParseNested(t *testing.T) {
	xml := `<?xml version="1.0"?>
<root>
	<level1>
		<level2>
			<level3>text</level3>
		</level2>
	</level1>
</root>`

	p := NewDefaultParser()
	doc, err := p.ParseString(xml)

	require.NoError(t, err)
	assert.Equal(t, 3, doc.Root.Children[0].Children[0].Children[0].Depth)
}

func BenchmarkParse(b *testing.B) {
	p := NewDefaultParser()
	xml := benchXML(1000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := p.Parse(strings.NewReader(xml)); err != nil {
			b.Fatal(err)
		}
	}
}

func TestDefaultParser_ParseDeclaration(t *testing.T) {
	xml := `<?xml version="1.0" encoding="ISO-8859-1" standalone="yes"?><root/>`

	p := NewDefaultParser()
	doc, err := p.ParseString(xml)

	require.NoError(t, err)
	assert.Equal(t, "1.0", doc.Version)
	assert.Equal(t, "ISO-8859-1", doc.Encoding)
	assert.True(t, doc.Standalone)
}

func TestDefaultParser_ParseDeclarationDefaults(t *testing.T) {
	xml := `<root/>`

	p := NewDefaultParser()
	doc, err := p.ParseString(xml)

	require.NoError(t, err)
	assert.Equal(t, "1.0", doc.Version)
	assert.Equal(t, "UTF-8", doc.Encoding)
	assert.False(t, doc.Standalone)
}

func TestDefaultParser_ParseNamespaces(t *testing.T) {
	xml := `<?xml version="1.0"?>
<root xmlns="urn:default" xmlns:xs="http://www.w3.org/2001/XMLSchema">
	<xs:item id="1">text</xs:item>
</root>`

	p := NewDefaultParser()
	doc, err := p.ParseString(xml)

	require.NoError(t, err)
	root := doc.Root
	require.NotNil(t, root)
	assert.Equal(t, "urn:default", root.Namespaces[""])
	assert.Equal(t, "http://www.w3.org/2001/XMLSchema", root.Namespaces["xs"])

	item := root.Children[0]
	assert.Equal(t, "item", item.Name)
	assert.Equal(t, "xs", item.Prefix)
	assert.Equal(t, "http://www.w3.org/2001/XMLSchema", item.NamespaceURI)
	assert.Equal(t, "1", item.Attributes["id"])
	_, hasXMLNS := item.Attributes["xmlns"]
	assert.False(t, hasXMLNS)
}

func TestDefaultParser_ParseComments(t *testing.T) {
	xml := `<?xml version="1.0"?>
<!-- top level -->
<root>
	<!-- before child -->
	<child/>
	<!-- after child -->
</root>`

	p := NewDefaultParser()
	doc, err := p.ParseString(xml)

	require.NoError(t, err)
	require.Len(t, doc.Comments, 1)
	assert.Contains(t, doc.Comments[0], "top level")
	require.Len(t, doc.Root.Comments, 2)
	assert.Contains(t, doc.Root.Comments[0], "before child")
	assert.Contains(t, doc.Root.Comments[1], "after child")
}

func TestDefaultParser_ParseProcessingInstructions(t *testing.T) {
	xml := `<?xml version="1.0"?>
<?xml-stylesheet href="style.css" type="text/css"?>
<root/>`

	p := NewDefaultParser()
	doc, err := p.ParseString(xml)

	require.NoError(t, err)
	require.Len(t, doc.PIs, 1)
	assert.Equal(t, "xml-stylesheet", doc.PIs[0].Target)
	assert.Contains(t, doc.PIs[0].Value, "style.css")
}

func TestDefaultParser_SkipsWhitespaceText(t *testing.T) {
	xml := `<root>  <child>   </child>  </root>`

	p := NewDefaultParser()
	doc, err := p.ParseString(xml)

	require.NoError(t, err)
	assert.Equal(t, "", doc.Root.Text)
	assert.Equal(t, "", doc.Root.Children[0].Text)
}

func TestDefaultParser_PreservesMixedContentText(t *testing.T) {
	xml := `<p>Hello <b>world</b>!</p>`

	p := NewDefaultParser()
	doc, err := p.ParseString(xml)

	require.NoError(t, err)
	assert.Contains(t, doc.Root.Text, "Hello")
	assert.Contains(t, doc.Root.Text, "!")
	assert.Equal(t, "world", doc.Root.Children[0].Text)
}

func TestDefaultParser_LegacyCharset(t *testing.T) {
	// "café" in ISO-8859-1: caf\xE9
	raw := append([]byte(`<?xml version="1.0" encoding="ISO-8859-1"?><root>caf`), 0xE9)
	raw = append(raw, []byte(`</root>`)...)

	p := NewDefaultParser()
	doc, err := p.Parse(bytes.NewReader(raw))

	require.NoError(t, err)
	assert.Equal(t, "café", doc.Root.Text)
}

// benchXML builds a generated document of n records for benchmarks.
func benchXML(n int) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?><catalog>`)
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, `<book id="%d" kind="fiction"><title>Book %d</title><author><name>Author %d</name><email>a%d@example.com</email></author><price currency="USD">%d.99</price><tags><tag>fiction</tag><tag>classic</tag></tags></book>`, i, i, i, i, i)
	}
	b.WriteString(`</catalog>`)
	return b.String()
}
