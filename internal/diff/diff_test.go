package diff

import (
	"strings"
	"testing"

	"github.com/sobhit-singh/xmlx/internal/parser"
	"github.com/sobhit-singh/xmlx/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func doc(t *testing.T, xml string) *models.XMLDocument {
	t.Helper()
	d, err := parser.NewDefaultParser().ParseString(xml)
	require.NoError(t, err)
	return d
}

func TestLines_Export(t *testing.T) {
	a := doc(t, `<root><a>1</a></root>`)
	b := doc(t, `<root><a>2</a><b/></root>`)

	lines := Lines(a, b, Options{})
	assert.NotEmpty(t, lines)
	var added, removed int
	for _, l := range lines {
		switch l.Tag {
		case '+':
			added++
			assert.GreaterOrEqual(t, l.B, 0)
			assert.Equal(t, -1, l.A)
		case '-':
			removed++
			assert.GreaterOrEqual(t, l.A, 0)
			assert.Equal(t, -1, l.B)
		case ' ':
			assert.GreaterOrEqual(t, l.A, 0)
			assert.GreaterOrEqual(t, l.B, 0)
		}
	}
	assert.Greater(t, added, 0)
	assert.Greater(t, removed, 0)
}

func TestLines_Identical(t *testing.T) {
	xml := `<root><a>1</a></root>`
	lines := Lines(doc(t, xml), doc(t, xml), Options{})
	for _, l := range lines {
		assert.Equal(t, byte(' '), l.Tag)
	}
	assert.NotEmpty(t, lines)
}

func TestCanonical_Basic(t *testing.T) {
	lines := Canonical(doc(t, `<root><a>1</a><b/></root>`), Options{})
	assert.Equal(t, []string{
		"<root>",
		"  <a>1</a>",
		"  <b/>",
		"</root>",
	}, lines)
}

func TestCanonical_FormattingInsensitive(t *testing.T) {
	a := doc(t, `<root><a>1</a></root>`)
	b := doc(t, "<?xml version=\"1.0\"?>\n<root>\n  <a>1</a>\n</root>")
	assert.Equal(t, Canonical(a, Options{}), Canonical(b, Options{}))
}

func TestCanonical_SortsAttributes(t *testing.T) {
	a := doc(t, `<root z="1" a="2"><x/></root>`)
	b := doc(t, `<root a="2" z="1"><x/></root>`)
	assert.Equal(t, Canonical(a, Options{}), Canonical(b, Options{}))
}

func TestCanonical_AttributeOrderStable(t *testing.T) {
	lines := Canonical(doc(t, `<root z="1" a="2"/>`), Options{})
	assert.Equal(t, []string{`<root a="2" z="1"/>`}, lines)
}

func TestCanonical_IgnoresWhitespaceOnlyText(t *testing.T) {
	a := doc(t, `<root>  <a>x</a>  </root>`)
	b := doc(t, `<root><a>x</a></root>`)
	assert.Equal(t, Canonical(a, Options{}), Canonical(b, Options{}))
}

func TestCanonical_IgnoreWhitespaceTrimsText(t *testing.T) {
	a := doc(t, `<root><a> hello </a></root>`)
	b := doc(t, `<root><a>hello</a></root>`)
	assert.NotEqual(t, Canonical(a, Options{}), Canonical(b, Options{}))
	assert.Equal(t, Canonical(a, Options{IgnoreWhitespace: true}), Canonical(b, Options{IgnoreWhitespace: true}))
}

func TestCanonical_Comments(t *testing.T) {
	a := doc(t, `<root><!-- note --><a>x</a></root>`)
	b := doc(t, `<root><a>x</a></root>`)
	assert.NotEqual(t, Canonical(a, Options{}), Canonical(b, Options{}))
	assert.Equal(t, Canonical(a, Options{IgnoreComments: true}), Canonical(b, Options{IgnoreComments: true}))
}

func TestUnified_IdenticalDocuments(t *testing.T) {
	d := doc(t, `<root><a>1</a></root>`)
	out, err := Unified(d, d, Options{}, "a.xml", "b.xml")
	require.NoError(t, err)
	assert.Empty(t, out)
}

func TestUnified_ShowsChanges(t *testing.T) {
	a := doc(t, `<root><a>1</a><b>2</b></root>`)
	b := doc(t, `<root><a>1</a><c>3</c></root>`)
	out, err := Unified(a, b, Options{}, "a.xml", "b.xml")
	require.NoError(t, err)
	assert.Contains(t, out, "--- a.xml")
	assert.Contains(t, out, "+++ b.xml")
	assert.Contains(t, out, "-  <b>2</b>")
	assert.Contains(t, out, "+  <c>3</c>")
	assert.Contains(t, out, "@@")
}

func TestUnified_FormattingOnlyDifferenceIsEmpty(t *testing.T) {
	a := doc(t, `<root><a>1</a></root>`)
	b := doc(t, "<root>\n   <a>1</a>\n</root>")
	out, err := Unified(a, b, Options{}, "a.xml", "b.xml")
	require.NoError(t, err)
	assert.Empty(t, out)
}

func TestChanges_InsertDelete(t *testing.T) {
	a := doc(t, `<root><a>1</a></root>`)
	b := doc(t, `<root><a>1</a><b>2</b></root>`)
	changes, err := Changes(a, b, Options{})
	require.NoError(t, err)
	require.Len(t, changes, 1)
	assert.Equal(t, "insert", changes[0].Op)
	assert.Equal(t, "  <b>2</b>", changes[0].TextB)
}

func TestChanges_Replace(t *testing.T) {
	a := doc(t, `<root><a>old</a></root>`)
	b := doc(t, `<root><a>new</a></root>`)
	changes, err := Changes(a, b, Options{})
	require.NoError(t, err)
	require.Len(t, changes, 2)
	assert.Equal(t, "delete", changes[0].Op)
	assert.Equal(t, "insert", changes[1].Op)
}

func TestSideBySide_ShowsBothSides(t *testing.T) {
	a := doc(t, `<root><a>1</a><b>2</b></root>`)
	b := doc(t, `<root><a>1</a><c>3</c></root>`)
	out, err := SideBySide(a, b, Options{}, 40)
	require.NoError(t, err)
	assert.Contains(t, out, "<b>2</b>")
	assert.Contains(t, out, "<c>3</c>")
	assert.Contains(t, out, " | ")
}

func TestSideBySide_TruncatesColumns(t *testing.T) {
	a := doc(t, `<root><a>`+strings.Repeat("x", 100)+`</a></root>`)
	b := doc(t, `<root><a>`+strings.Repeat("y", 100)+`</a></root>`)
	out, err := SideBySide(a, b, Options{}, 20)
	require.NoError(t, err)
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		assert.LessOrEqual(t, len([]rune(line)), 2*20+3+1)
	}
}

func TestCanonical_NilDocument(t *testing.T) {
	assert.Nil(t, Canonical(nil, Options{}))
}
