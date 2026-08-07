package conversion

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sobhit-singh/xmlx/internal/parser"
	"github.com/sobhit-singh/xmlx/internal/serializer"
	"github.com/sobhit-singh/xmlx/pkg/models"
)

func parseXML(t *testing.T, xml string) *models.XMLDocument {
	t.Helper()
	doc, err := parser.NewDefaultParser().Parse(strings.NewReader(xml))
	require.NoError(t, err)
	return doc
}

func render(doc *models.XMLDocument) string {
	out, err := serializer.Serialize(doc.Root, serializer.Options{})
	if err != nil {
		return ""
	}
	return string(out)
}

func TestXMLToJSON(t *testing.T) {
	tests := []struct {
		name string
		xml  string
		want string
	}{
		{
			name: "leaf element",
			xml:  `<root>hello</root>`,
			want: "{\n  \"root\": \"hello\"\n}",
		},
		{
			name: "attributes and text",
			xml:  `<root id="1">hello</root>`,
			want: "{\n  \"root\": {\n    \"#text\": \"hello\",\n    \"@id\": \"1\"\n  }\n}",
		},
		{
			name: "repeated children become arrays",
			xml:  "<root><item>a</item><item>b</item></root>",
			want: "{\n  \"root\": {\n    \"item\": [\n      \"a\",\n      \"b\"\n    ]\n  }\n}",
		},
		{
			name: "nested with attributes",
			xml:  `<root><item id="1"><name>John</name></item></root>`,
			want: "{\n  \"root\": {\n    \"item\": {\n      \"@id\": \"1\",\n      \"name\": \"John\"\n    }\n  }\n}",
		},
		{
			name: "empty element is null",
			xml:  `<root><empty/></root>`,
			want: "{\n  \"root\": {\n    \"empty\": null\n  }\n}",
		},
		{
			name: "mixed content",
			xml:  "<root>a <b>c</b> d</root>",
			want: "{\n  \"root\": {\n    \"#text\": \"a  d\",\n    \"b\": \"c\"\n  }\n}",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := parseXML(t, tt.xml)
			out, err := XMLToJSON(doc)
			require.NoError(t, err)
			assert.Equal(t, tt.want, string(out))
		})
	}
}

func TestJSONToXML(t *testing.T) {
	tests := []struct {
		name string
		json string
		want string
	}{
		{
			name: "basic round trip",
			json: `{"root": "hello"}`,
			want: "<root>hello</root>",
		},
		{
			name: "attributes and children",
			json: `{"root": {"@id": "1", "name": "John", "tags": ["a", "b"]}}`,
			want: `<root id="1"><name>John</name><tags>a</tags><tags>b</tags></root>`,
		},
		{
			name: "numbers and booleans",
			json: `{"root": {"count": 3, "active": true}}`,
			want: `<root><active>true</active><count>3</count></root>`,
		},
		{
			name: "empty element from null",
			json: `{"root": {"empty": null}}`,
			want: "<root><empty/></root>",
		},
		{
			name: "nested object",
			json: `{"root": {"a": {"b": "c"}}}`,
			want: "<root><a><b>c</b></a></root>",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc, err := JSONToXML([]byte(tt.json))
			require.NoError(t, err)
			assert.Equal(t, tt.want, render(doc))
		})
	}
}

func TestJSONToXML_Errors(t *testing.T) {
	_, err := JSONToXML([]byte(`{"a": 1, "b": 2}`))
	assert.Error(t, err, "multiple root keys must fail")

	_, err = JSONToXML([]byte(`[1,2]`))
	assert.Error(t, err, "array root must fail")

	_, err = JSONToXML([]byte(`not json`))
	assert.Error(t, err, "invalid json must fail")
}

func TestXMLToYAML(t *testing.T) {
	doc := parseXML(t, `<root id="1"><name>John</name></root>`)
	out, err := XMLToYAML(doc)
	require.NoError(t, err)
	yaml := string(out)
	assert.Contains(t, yaml, "'@id': \"1\"")
	assert.Contains(t, yaml, "name: John")
}

func TestXMLToCSV(t *testing.T) {
	xml := `<catalog>
  <book id="1"><title>A</title><price>10</price></book>
  <book id="2"><title>B</title></book>
</catalog>`
	doc := parseXML(t, xml)
	out, err := XMLToCSV(doc)
	require.NoError(t, err)
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	assert.Equal(t, "id,title,price", lines[0])
	assert.Equal(t, "1,A,10", lines[1])
	assert.Equal(t, "2,B,", lines[2])
}

func TestXMLToCSV_NoRecords(t *testing.T) {
	doc := parseXML(t, `<root>text</root>`)
	_, err := XMLToCSV(doc)
	assert.Error(t, err)
}

func TestRoundTrip(t *testing.T) {
	xml := `<root id="1"><item><name>A</name><price>10</price></item><item><name>B</name><price>20</price></item></root>`
	doc := parseXML(t, xml)
	jsonBytes, err := XMLToJSON(doc)
	require.NoError(t, err)
	back, err := JSONToXML(jsonBytes)
	require.NoError(t, err)
	assert.Equal(t, xml, render(back))
}
