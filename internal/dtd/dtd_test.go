package dtd

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sobhit-singh/xmlx/internal/parser"
	"github.com/sobhit-singh/xmlx/pkg/models"
)

func parseDoc(t *testing.T, xml string) *models.XMLDocument {
	t.Helper()
	doc, err := parser.NewDefaultParser().Parse(strings.NewReader(xml))
	require.NoError(t, err)
	return doc
}

func TestParseSubset_Basic(t *testing.T) {
	g, err := ParseSubset(`
<!ELEMENT catalog (book+)>
<!ELEMENT book (title, price?)>
<!ELEMENT title (#PCDATA)>
<!ELEMENT price (#PCDATA)>
<!ATTLIST book id ID #REQUIRED>
<!ATTLIST price currency (USD|EUR) "USD">
`)
	require.NoError(t, err)
	assert.Contains(t, g.Elements, "catalog")
	assert.Contains(t, g.Elements, "book")
	assert.Contains(t, g.Elements, "title")
	attrs := g.AttLists["book"]
	require.Len(t, attrs, 1)
	assert.Equal(t, "id", attrs[0].Name)
	assert.Equal(t, "ID", attrs[0].Type)
	assert.True(t, attrs[0].Required)
	cur := g.AttLists["price"][0]
	assert.Equal(t, "ENUM", cur.Type)
	assert.Equal(t, []string{"USD", "EUR"}, cur.EnumVals)
	assert.Equal(t, "USD", cur.Default)
}

func TestParseSubset_EmptyAny(t *testing.T) {
	g, err := ParseSubset("<!ELEMENT a EMPTY><!ELEMENT b ANY><!ELEMENT c (x*)>")
	require.NoError(t, err)
	assert.True(t, g.Elements["a"].Empty)
	assert.True(t, g.Elements["b"].Any)
	assert.False(t, g.Elements["c"].Any)
}

func TestParseSubset_Errors(t *testing.T) {
	_, err := ParseSubset("<!ELEMENT a (b,>") // unterminated
	assert.Error(t, err)
	_, err = ParseSubset("<!ELEMENT a (b | c, d)>") // mixed separators
	assert.Error(t, err)
	_, err = ParseSubset("garbage")
	assert.Error(t, err)
}

func TestValidate_Valid(t *testing.T) {
	g, err := ParseSubset(`
<!ELEMENT catalog (book+)>
<!ELEMENT book (title, price?)>
<!ELEMENT title (#PCDATA)>
<!ELEMENT price (#PCDATA)>
<!ATTLIST book id ID #REQUIRED>
<!ATTLIST price currency (USD|EUR) "USD">
`)
	require.NoError(t, err)
	g.RootName = "catalog"

	doc := parseDoc(t, `<catalog><book id="b1"><title>A</title></book><book id="b2"><title>B</title><price currency="EUR">10</price></book></catalog>`)
	errs := Validate(doc, g)
	assert.Empty(t, errs)
}

func TestValidate_Errors(t *testing.T) {
	g, err := ParseSubset(`
<!ELEMENT catalog (book+)>
<!ELEMENT book (title, price?)>
<!ELEMENT title (#PCDATA)>
<!ELEMENT price (#PCDATA)>
<!ATTLIST book id ID #REQUIRED>
<!ATTLIST price currency (USD|EUR) "USD">
`)
	require.NoError(t, err)
	g.RootName = "catalog"

	// Missing required id, bad enum, wrong order, undeclared element
	doc := parseDoc(t, `<catalog>
<book id="x"><price currency="GBP">1</price></book>
<book><title>A</title><price>2</price><bogus/></book>
</catalog>`)
	errs := Validate(doc, g)
	assert.Contains(t, strings.Join(errs, "\n"), "required attribute \"id\" missing")
	assert.Contains(t, strings.Join(errs, "\n"), "invalid value \"GBP\"")
	assert.Contains(t, strings.Join(errs, "\n"), "does not match its declaration")
	assert.Contains(t, strings.Join(errs, "\n"), "bogus")
}

func TestValidate_DuplicateID(t *testing.T) {
	g, err := ParseSubset(`<!ELEMENT root (book*)><!ELEMENT book (#PCDATA)><!ATTLIST book id ID #REQUIRED>`)
	require.NoError(t, err)
	doc := parseDoc(t, `<root><book id="x">a</book><book id="x">b</book></root>`)
	errs := Validate(doc, g)
	assert.Contains(t, strings.Join(errs, "\n"), "duplicate ID \"x\"")
}

func TestValidate_RootMismatch(t *testing.T) {
	g, err := ParseSubset("<!ELEMENT root (a*)><!ELEMENT a (#PCDATA)>")
	require.NoError(t, err)
	g.RootName = "root"
	doc := parseDoc(t, `<other><a/></other>`)
	errs := Validate(doc, g)
	assert.Contains(t, strings.Join(errs, "\n"), "document root must be <root>")
}

func TestValidate_MixedAndEmpty(t *testing.T) {
	g, err := ParseSubset(`
<!ELEMENT p (#PCDATA | b | i)*>
<!ELEMENT b (#PCDATA)>
<!ELEMENT i (#PCDATA)>
<!ELEMENT hr EMPTY>
<!ELEMENT body (hr*, p*)>
`)
	require.NoError(t, err)

	doc := parseDoc(t, `<body><hr/><hr/><p>Hello <b>world</b> and <i>hi</i></p></body>`)
	assert.Empty(t, Validate(doc, g))

	bad := parseDoc(t, `<body><p><x/></p><hr>oops</hr></body>`)
	errs := Validate(bad, g)
	assert.Contains(t, strings.Join(errs, "\n"), "not allowed inside mixed")
	assert.Contains(t, strings.Join(errs, "\n"), "declared EMPTY but has content")
}

func TestValidate_RepetitionBacktracking(t *testing.T) {
	g, err := ParseSubset(`<!ELEMENT root (a*, b, a*)><!ELEMENT a EMPTY><!ELEMENT b EMPTY>`)
	require.NoError(t, err)
	doc := parseDoc(t, `<root><a/><a/><b/><a/></root>`)
	assert.Empty(t, Validate(doc, g))
	bad := parseDoc(t, `<root><a/><a/></root>`)
	assert.NotEmpty(t, Validate(bad, g))
}
