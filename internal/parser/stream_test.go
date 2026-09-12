package parser

import (
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sobhit-singh/xmlx/pkg/models"
)

func records(t *testing.T, doc, selector string) []*models.Element {
	t.Helper()
	rs, err := Records(strings.NewReader(doc), selector)
	require.NoError(t, err)
	var out []*models.Element
	for {
		rec, err := rs.Next()
		if err == io.EOF {
			break
		}
		require.NoError(t, err)
		out = append(out, rec)
	}
	return out
}

func TestRecordsBasicCapture(t *testing.T) {
	doc := `<?xml version="1.0"?><log><event id="1"><msg>hello</msg></event><noise/><event id="2">text</event></log>`
	recs := records(t, doc, "/log/event")
	require.Len(t, recs, 2)

	assert.Equal(t, "event", recs[0].Name)
	assert.Equal(t, "1", recs[0].Attributes["id"])
	require.Len(t, recs[0].Children, 1)
	assert.Equal(t, "msg", recs[0].Children[0].Name)
	assert.Equal(t, "hello", recs[0].Children[0].Text)
	assert.Nil(t, recs[0].Parent)
	assert.Equal(t, 0, recs[0].Depth)

	assert.Equal(t, "2", recs[1].Attributes["id"])
	assert.Equal(t, "text", recs[1].Text)
}

func TestRecordsHeaderAndChain(t *testing.T) {
	doc := `<?xml version="1.0" encoding="ISO-8859-1"?><!DOCTYPE log><root a="b" xmlns:x="urn:x"><log><event/></log></root>`
	rs, err := Records(strings.NewReader(doc), "/root/log/event")
	require.NoError(t, err)

	hdr, err := rs.Header()
	require.NoError(t, err)
	assert.Equal(t, "1.0", hdr.Version)
	assert.Equal(t, "ISO-8859-1", hdr.Encoding)
	assert.Equal(t, "DOCTYPE log", hdr.DocType)
	require.NotNil(t, hdr.Root)
	assert.Equal(t, "root", hdr.Root.Name)
	assert.Equal(t, "b", hdr.Root.Attributes["a"])

	// Chain holds ancestors strictly between root and record level.
	chain := rs.Chain()
	require.Len(t, chain, 1)
	assert.Equal(t, "log", chain[0].Name)

	rec, err := rs.Next()
	require.NoError(t, err)
	assert.Equal(t, "event", rec.Name)
	rec, err = rs.Next()
	assert.Equal(t, io.EOF, err)
	assert.Nil(t, rec)
}

func TestRecordsNamespaceInheritance(t *testing.T) {
	doc := `<wrap xmlns:ns="urn:test" xmlns="urn:def"><events>` +
		`<ns:event><child>v</child></ns:event>` +
		`</events></wrap>`
	recs := records(t, doc, "/wrap/events/event")
	require.Len(t, recs, 1)
	rec := recs[0]

	assert.Equal(t, "event", rec.Name)
	assert.Equal(t, "urn:test", rec.NamespaceURI)
	assert.Equal(t, "ns", rec.Prefix)
	// Inherited declarations merged onto record root.
	assert.Equal(t, "urn:test", rec.Namespaces["ns"])
	// Descendant prefix resolution within the record's own scope.
	require.Len(t, rec.Children, 1)
	assert.Equal(t, "", rec.Children[0].Prefix)
}

func TestRecordsLocalDeclOverridesInherited(t *testing.T) {
	doc := `<a xmlns:p="urn:outer"><bs><p:b xmlns:p="urn:inner">x</p:b><p:b>y</p:b></bs></a>`
	recs := records(t, doc, "/a/bs/b")
	require.Len(t, recs, 2)
	assert.Equal(t, "urn:inner", recs[0].Namespaces["p"])
	assert.Equal(t, "urn:outer", recs[1].Namespaces["p"])
}

func TestRecordsMixedContentAndComments(t *testing.T) {
	doc := `<l><e>alpha<c/>beta<!--note-->gamma</e></l>`
	recs := records(t, doc, "/l/e")
	require.Len(t, recs, 1)
	assert.Equal(t, "alphabetagamma", recs[0].Text)
	assert.Equal(t, []string{"note"}, recs[0].Comments)
	require.Len(t, recs[0].Children, 1)
}

func TestRecordsSelfClosing(t *testing.T) {
	recs := records(t, `<r><e/><f/><e k="v"/></r>`, "/r/e")
	require.Len(t, recs, 2)
	assert.Equal(t, "v", recs[1].Attributes["k"])
}

func TestRecordsNoMatch(t *testing.T) {
	doc := `<a><b/></a>`
	rs, err := Records(strings.NewReader(doc), "/a/zzz")
	require.NoError(t, err)
	hdr, err := rs.Header()
	require.NoError(t, err)
	assert.NotNil(t, hdr.Root)
	rec, err := rs.Next()
	assert.Equal(t, io.EOF, err)
	assert.Nil(t, rec)
}

func TestRecordsEmptyDocument(t *testing.T) {
	for _, doc := range []string{"", "   "} {
		rs, err := Records(strings.NewReader(doc), "/x/y")
		require.NoError(t, err)
		hdr, err := rs.Header()
		require.NoError(t, err)
		assert.Nil(t, hdr.Root)
		rec, err := rs.Next()
		assert.Equal(t, io.EOF, err)
		assert.Nil(t, rec)
	}
}

func TestRecordsInvalidSelectors(t *testing.T) {
	for _, sel := range []string{"", "log/event", "/log/", "/log/e[1]", "/log/*", "//e", "/log/@attr"} {
		_, err := Records(strings.NewReader("<a/>"), sel)
		assert.Error(t, err, "selector %q should be rejected", sel)
	}
}

func TestRecordsRootSelectorRejected(t *testing.T) {
	rs, err := Records(strings.NewReader(`<log><event/></log>`), "/log")
	require.NoError(t, err)
	_, err = rs.Header()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "document root")
}

func TestRecordsParseError(t *testing.T) {
	rs, err := Records(strings.NewReader(`<a><b></a>`), "/a/b")
	require.NoError(t, err)
	_, err = rs.Header()
	require.Error(t, err)
}

func TestRecordsManySiblingsStableIteration(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("<log>")
	for i := 0; i < 100; i++ {
		sb.WriteString(`<event n="` + string(rune('a'+i%26)) + `"><m>t</m></event>`)
	}
	sb.WriteString("</log>")
	recs := records(t, sb.String(), "/log/event")
	assert.Len(t, recs, 100)
	for i, r := range recs {
		assert.Equal(t, "event", r.Name)
		assert.Equal(t, 0, r.Depth)
		if i > 0 {
			assert.Nil(t, r.Parent)
		}
	}
}
