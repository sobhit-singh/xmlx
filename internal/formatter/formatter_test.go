package formatter

import (
	"bytes"
	"strings"
	"testing"

	"github.com/sobhit-singh/xmlx/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFormatter_Format(t *testing.T) {
	input := `<?xml version="1.0"?><root><element>text</element></root>`

	opts := models.FormatOptions{IndentSize: 2, UseSpaces: true}
	f := NewFormatter(opts)

	var output bytes.Buffer
	err := f.Format(strings.NewReader(input), &output)

	require.NoError(t, err)
	result := output.String()
	assert.Contains(t, result, "<?xml")
	assert.Contains(t, result, "<root>")
}

func TestFormatter_Minify(t *testing.T) {
	input := `<?xml version="1.0"?>
<root>
	<element>
		text
	</element>
</root>`

	f := NewFormatter(models.FormatOptions{})

	var output bytes.Buffer
	err := f.Minify(strings.NewReader(input), &output)

	require.NoError(t, err)
	result := output.String()
	// Should not contain excessive whitespace
	assert.NotContains(t, result, "\n\t")
}

func BenchmarkFormat(b *testing.B) {
	input := `<?xml version="1.0"?><root><element>text</element></root>`
	opts := models.FormatOptions{IndentSize: 2, UseSpaces: true}
	f := NewFormatter(opts)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var output bytes.Buffer
		if err := f.Format(strings.NewReader(input), &output); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMinify(b *testing.B) {
	input := `<?xml version="1.0"?>
<root>
	<element>
		text
	</element>
</root>`
	f := NewFormatter(models.FormatOptions{})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var output bytes.Buffer
		if err := f.Minify(strings.NewReader(input), &output); err != nil {
			b.Fatal(err)
		}
	}
}

func TestFormatter_FormatSkipsWhitespaceText(t *testing.T) {
	input := `<?xml version="1.0"?>
<root>
	<element attr="1">
		<child>text</child>
	</element>
</root>`

	opts := models.FormatOptions{IndentSize: 2, UseSpaces: true}
	f := NewFormatter(opts)

	var output bytes.Buffer
	err := f.Format(strings.NewReader(input), &output)

	require.NoError(t, err)
	result := output.String()
	// The encoder's own indentation must not be doubled by preserved
	// source whitespace, and tabs must not be re-emitted as entities.
	assert.NotContains(t, result, "&#x9;")
	assert.Contains(t, result, "<root>\n  <element")
}

func TestFormatter_FormatPreservesMixedContentText(t *testing.T) {
	input := `<p>Hello <b>world</b>!</p>`

	f := NewFormatter(models.FormatOptions{IndentSize: 2, UseSpaces: true})

	var output bytes.Buffer
	err := f.Format(strings.NewReader(input), &output)

	require.NoError(t, err)
	assert.Contains(t, output.String(), "Hello ")
	assert.Contains(t, output.String(), "!")
}
