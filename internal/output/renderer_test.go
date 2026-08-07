package output

import (
	"bytes"
	"strings"
	"testing"

	"github.com/sobhit-singh/xmlx/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestRenderer(format string, quiet bool) (*Renderer, *bytes.Buffer) {
	buf := &bytes.Buffer{}
	r := NewRenderer(&models.Output{
		Writer:       buf,
		Format:       format,
		ColorEnabled: true,
		JSONIndent:   2,
		Quiet:        quiet,
	})
	return r, buf
}

func TestRenderTable_Text(t *testing.T) {
	r, buf := newTestRenderer("text", false)
	err := r.RenderTable([]string{"Name", "Value"}, [][]string{{"a", "1"}, {"b", "2"}})
	require.NoError(t, err)
	out := buf.String()
	assert.Contains(t, out, "NAME")
	assert.Contains(t, out, "a")
	assert.Contains(t, out, "2")
}

func TestRenderTable_JSON(t *testing.T) {
	r, buf := newTestRenderer("json", false)
	err := r.RenderTable([]string{"Name", "Value"}, [][]string{{"a", "1"}})
	require.NoError(t, err)
	assert.JSONEq(t, `[{"Name": "a", "Value": "1"}]`, buf.String())
}

func TestRenderTable_QuietSuppresses(t *testing.T) {
	r, buf := newTestRenderer("text", true)
	require.NoError(t, r.RenderTable([]string{"H"}, [][]string{{"x"}}))
	assert.Empty(t, buf.String())
}

func TestRenderJSON(t *testing.T) {
	r, buf := newTestRenderer("text", false)
	require.NoError(t, r.RenderJSON(map[string]int{"n": 5}))
	assert.Contains(t, buf.String(), `"n": 5`)
}

func TestRenderJSON_QuietSuppresses(t *testing.T) {
	r, buf := newTestRenderer("text", true)
	require.NoError(t, r.RenderJSON(map[string]int{"n": 5}))
	assert.Empty(t, buf.String())
}

func TestRenderText(t *testing.T) {
	r, buf := newTestRenderer("text", false)
	require.NoError(t, r.RenderText("hello"))
	assert.Equal(t, "hello\n", buf.String())
}

func TestRenderStats_Text(t *testing.T) {
	r, buf := newTestRenderer("text", false)
	err := r.RenderStats(&models.XMLStats{NodeCount: 7, Encoding: "UTF-8"})
	require.NoError(t, err)
	assert.Contains(t, buf.String(), "Elements")
	assert.Contains(t, buf.String(), "7")
	assert.Contains(t, buf.String(), "Encoding")
	assert.Contains(t, buf.String(), "Throughput")
}

func TestRenderStats_JSON(t *testing.T) {
	r, buf := newTestRenderer("json", false)
	err := r.RenderStats(&models.XMLStats{NodeCount: 7, Encoding: "UTF-8"})
	require.NoError(t, err)
	assert.Contains(t, buf.String(), `"NodeCount": 7`)
}

func TestNewRenderer_NilDefaultsToDiscard(t *testing.T) {
	r := NewRenderer(nil)
	require.NoError(t, r.RenderText("gone"))
}

func TestRenderTable_RowShorterThanHeaders(t *testing.T) {
	r, buf := newTestRenderer("json", false)
	err := r.RenderTable([]string{"A", "B", "C"}, [][]string{{"1"}})
	require.NoError(t, err)
	assert.Contains(t, strings.TrimSpace(buf.String()), `"A": "1"`)
}
