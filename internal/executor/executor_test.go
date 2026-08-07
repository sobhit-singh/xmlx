package executor

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetStats(t *testing.T) {
	xml := `<?xml version="1.0"?>
<root>
	<element attr="value">text</element>
	<element>more text</element>
</root>`

	stats, err := GetStats(strings.NewReader(xml))

	require.NoError(t, err)
	assert.Greater(t, stats.NodeCount, 0)
	assert.Greater(t, stats.AttributeCount, 0)
	assert.Greater(t, stats.MaxDepth, 0)
}

func BenchmarkGetStats(b *testing.B) {
	xml := `<?xml version="1.0"?>
<root>
	<element attr="value">text</element>
	<element>more text</element>
</root>`

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := GetStats(strings.NewReader(xml)); err != nil {
			b.Fatal(err)
		}
	}
}

func TestGetStats_NamespaceCount(t *testing.T) {
	xml := `<?xml version="1.0"?>
<root xmlns="urn:default" xmlns:xs="http://www.w3.org/2001/XMLSchema">
	<xs:item attr="v">text</xs:item>
</root>`

	stats, err := GetStats(strings.NewReader(xml))

	require.NoError(t, err)
	assert.Equal(t, 2, stats.NamespaceCount)
	assert.Equal(t, 1, stats.AttributeCount)
	assert.Equal(t, 2, stats.NodeCount)
}

func TestGetStats_CommentsAndPIs(t *testing.T) {
	xml := `<?xml version="1.0"?>
<?xml-stylesheet href="style.css"?>
<root>
	<!-- a comment -->
	<child/>
</root>`

	stats, err := GetStats(strings.NewReader(xml))

	require.NoError(t, err)
	assert.Equal(t, 1, stats.CommentCount)
	assert.Equal(t, 1, stats.ProcessingInstructions)
}

func TestGetStats_EncodingFromDeclaration(t *testing.T) {
	xml := `<?xml version="1.0" encoding="ISO-8859-1"?><root/>`

	stats, err := GetStats(strings.NewReader(xml))

	require.NoError(t, err)
	assert.Equal(t, "ISO-8859-1", stats.Encoding)
}

func TestGetStats_CDATA(t *testing.T) {
	xml := `<?xml version="1.0"?>
<root>
	<![CDATA[raw <b>content</b>]]>
	<child/>
</root>`

	stats, err := GetStats(strings.NewReader(xml))

	require.NoError(t, err)
	assert.Equal(t, 1, stats.CDATACount)
}

func TestGetStats_FileSize(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "stats-*.xml")
	require.NoError(t, err)
	defer f.Close()

	content := `<?xml version="1.0"?><root><child/></root>`
	_, err = f.WriteString(content)
	require.NoError(t, err)
	require.NoError(t, f.Sync())

	stats, err := GetStats(f)

	require.NoError(t, err)
	assert.Equal(t, int64(len(content)), stats.FileSize)
}

func TestGetStats_Invalid(t *testing.T) {
	_, err := GetStats(strings.NewReader("<root><broken></root>"))
	assert.Error(t, err)
}
