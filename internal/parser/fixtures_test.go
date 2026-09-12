package parser

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sobhit-singh/xmlx/pkg/models"
)

// TestParseFixtures parses the shared testdata/ fixtures and checks a few
// structural facts per file, keeping the fixture directory exercised.
func TestParseFixtures(t *testing.T) {
	cases := []struct {
		file  string
		root  string
		check func(t *testing.T, doc *models.XMLDocument)
	}{
		{file: "namespaces.xml", root: "root", check: func(t *testing.T, doc *models.XMLDocument) {
			r := doc.Root
			assert.Len(t, r.Namespaces, 3)
			lib := r.Children[0]
			assert.Equal(t, "books", lib.Prefix)
			assert.Equal(t, "http://example.com/books", lib.NamespaceURI)
			require.Len(t, lib.Children, 1)
			assert.Equal(t, "The Great Gatsby", lib.Children[0].Children[0].Text)
		}},
		{file: "cdata-sections.xml", root: "codeSnippets", check: func(t *testing.T, doc *models.XMLDocument) {
			r := doc.Root
			assert.Equal(t, "http://sample-files.com/samples/xml/cdata", r.Namespaces[""])
			assert.Contains(t, r.Attributes["description"], "CDATA")
			require.NotEmpty(t, r.Children)
			snippet := r.Children[0]
			assert.Equal(t, "description", snippet.Children[0].Name)
			assert.Equal(t, "code", snippet.Children[1].Name)
			assert.Contains(t, snippet.Children[1].Text, "<!DOCTYPE html>")
		}},
		{file: "mixed-content.xml", root: "article", check: func(t *testing.T, doc *models.XMLDocument) {
			title := doc.Root.Children[0]
			assert.Equal(t, "Understanding XML Mixed Content", title.Text)
			content := doc.Root.Children[2]
			assert.Equal(t, "content", content.Name)
			assert.Contains(t, content.Text, "This article explains")
			assert.Contains(t, content.Text, "However, it can be more challenging")
			assert.Equal(t, "mixed content", content.Children[0].Text)
		}},
		{file: "complex-nested.xml", root: "library", check: func(t *testing.T, doc *models.XMLDocument) {
			r := doc.Root
			require.Len(t, r.Children, 3)
			first := r.Children[0]
			assert.Equal(t, "book", first.Name)
			assert.Equal(t, "fiction", first.Attributes["category"])
			assert.Equal(t, "978-1234567890", first.Attributes["isbn"])
			assert.Equal(t, "The Great Novel", first.Children[0].Text)
			// library > book > author > name > first
			assert.Equal(t, "first", first.Children[1].Children[0].Children[0].Name)
		}},
	}

	for _, tc := range cases {
		t.Run(tc.file, func(t *testing.T) {
			doc, err := NewDefaultParser().ParseFile(filepath.Join("..", "..", "testdata", tc.file))
			require.NoError(t, err)
			require.NotNil(t, doc.Root)
			assert.Equal(t, tc.root, doc.Root.Name)
			tc.check(t, doc)
		})
	}
}
