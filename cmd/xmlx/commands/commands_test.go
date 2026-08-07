package commands

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// execute runs a root-command subtree with the given args and returns
// captured stdout/stderr.
func execute(t *testing.T, args ...string) (string, string) {
	t.Helper()
	root := NewRootCommand()
	var out, errOut bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&errOut)
	root.SetArgs(args)
	_ = root.Execute()
	return out.String(), errOut.String()
}

func writeTempXML(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "input.xml")
	require.NoError(t, os.WriteFile(p, []byte(content), 0o644))
	return p
}

func TestXPathCommand_BasicMatch(t *testing.T) {
	f := writeTempXML(t, `<root><item id="1">alpha</item><item id="2">beta</item></root>`)
	out, _ := execute(t, "xpath", "//item[@id='2']", f)
	assert.Contains(t, out, "beta")
	assert.NotContains(t, out, "alpha")
}

func TestXPathCommand_TextFunction(t *testing.T) {
	f := writeTempXML(t, `<root><name>John</name></root>`)
	out, _ := execute(t, "xpath", "//name/text()", f)
	assert.Contains(t, out, "John")
}

func TestXPathCommand_CountScalar(t *testing.T) {
	f := writeTempXML(t, `<root><a/><a/><a/></root>`)
	out, _ := execute(t, "xpath", "count(//a)", f)
	assert.Contains(t, out, "3")
}

func TestXPathCommand_SingleFlag(t *testing.T) {
	f := writeTempXML(t, `<root><a>x</a><a>y</a></root>`)
	out, _ := execute(t, "xpath", "--single", "//a", f)
	assert.Contains(t, out, "x")
	assert.NotContains(t, out, "y")
}

func TestXPathCommand_JSON(t *testing.T) {
	f := writeTempXML(t, `<root><a>x</a></root>`)
	out, _ := execute(t, "xpath", "--json", "//a", f)
	assert.Contains(t, out, `"name": "a"`)
	assert.Contains(t, out, `"value": "x"`)
}

func TestXPathCommand_InvalidExpressionFails(t *testing.T) {
	f := writeTempXML(t, `<root/>`)
	root := NewRootCommand()
	root.SetArgs([]string{"xpath", "//a[", f})
	err := root.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "INVALID_XPATH")
}

func TestXPathCommand_NoMatch(t *testing.T) {
	f := writeTempXML(t, `<root><a/></root>`)
	out, _ := execute(t, "xpath", "//missing", f)
	assert.Empty(t, out)
}

func TestSearchCommand_TextMatch(t *testing.T) {
	f := writeTempXML(t, `<root><a>needle</a><b>hay</b></root>`)
	out, _ := execute(t, "search", "needle", f)
	assert.Contains(t, out, "a -> needle")
	assert.NotContains(t, out, "hay")
}

func TestSearchCommand_CaseSensitiveFlag(t *testing.T) {
	f := writeTempXML(t, `<root><a>Needle</a></root>`)
	out, _ := execute(t, "search", "--case-sensitive", "needle", f)
	assert.Empty(t, out)
}

func TestSearchCommand_RecursiveMultiFile(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.xml"), []byte(`<root><x>hit</x></root>`), 0o644))
	sub := filepath.Join(dir, "sub")
	require.NoError(t, os.MkdirAll(sub, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(sub, "b.xml"), []byte(`<root><y>hit</y></root>`), 0o644))

	out, _ := execute(t, "search", "--recursive", "hit", dir)
	assert.Contains(t, out, "a.xml")
	assert.Contains(t, out, "b.xml")
}

func TestSearchCommand_JSON(t *testing.T) {
	f := writeTempXML(t, `<root><a>needle</a></root>`)
	out, _ := execute(t, "search", "--json", "needle", f)
	assert.Contains(t, out, `"name": "a"`)
}

func TestDiffCommand_Unified(t *testing.T) {
	f1 := writeTempXML(t, `<root><a>1</a></root>`)
	f2 := writeTempXML(t, `<root><a>2</a></root>`)
	out, _ := execute(t, "diff", f1, f2)
	assert.Contains(t, out, "-  <a>1</a>")
	assert.Contains(t, out, "+  <a>2</a>")
}

func TestDiffCommand_IdenticalNoOutput(t *testing.T) {
	f1 := writeTempXML(t, `<root><a>1</a></root>`)
	f2 := writeTempXML(t, "<root>\n  <a>1</a>\n</root>")
	out, _ := execute(t, "diff", f1, f2)
	assert.Empty(t, out)
}

func TestDiffCommand_JSON(t *testing.T) {
	f1 := writeTempXML(t, `<root><a>1</a></root>`)
	f2 := writeTempXML(t, `<root><a>2</a></root>`)
	out, _ := execute(t, "diff", "--format", "json", f1, f2)
	assert.Contains(t, out, `"op": "delete"`)
	assert.Contains(t, out, `"op": "insert"`)
}

func TestDiffCommand_InvalidFormat(t *testing.T) {
	f1 := writeTempXML(t, `<root/>`)
	f2 := writeTempXML(t, `<root/>`)
	root := NewRootCommand()
	root.SetArgs([]string{"diff", "--format", "bogus", f1, f2})
	err := root.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported format")
}

func TestVersionCommand(t *testing.T) {
	out, _ := execute(t, "version")
	assert.True(t, strings.HasPrefix(out, "xmlx version "))
}

func TestTreeCommand_Basic(t *testing.T) {
	f := writeTempXML(t, `<root><a>1</a><b><c/></b></root>`)
	out, _ := execute(t, "tree", f)
	assert.Contains(t, out, "root")
	assert.Contains(t, out, "a")
	assert.Contains(t, out, "c")
}

func TestFormatCommand_Basic(t *testing.T) {
	f := writeTempXML(t, `<root><a>1</a></root>`)
	out, _ := execute(t, "format", f)
	assert.Contains(t, out, "<root>")
	assert.Contains(t, out, "  <a>1</a>")
}

func TestFormatCommand_InPlace(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "in.xml")
	require.NoError(t, os.WriteFile(f, []byte(`<root><a>1</a></root>`), 0o644))
	_, _ = execute(t, "format", "--in-place", f)
	got, err := os.ReadFile(f)
	require.NoError(t, err)
	assert.Contains(t, string(got), "  <a>1</a>")
}

func TestStatsCommand_Basic(t *testing.T) {
	f := writeTempXML(t, `<root a="1"><b>x</b><b>y</b></root>`)
	out, _ := execute(t, "stats", f)
	assert.Contains(t, out, "3") // 3 elements
	assert.Contains(t, out, "Elements")
	assert.Contains(t, out, "Performance")
}

func TestValidateCommand_Valid(t *testing.T) {
	f := writeTempXML(t, `<root/>`)
	_, errOut := execute(t, "validate", f)
	assert.NotContains(t, errOut, "Error")
}

func TestValidateCommand_Invalid(t *testing.T) {
	f := writeTempXML(t, `<root><unclosed></root>`)
	_, errOut := execute(t, "validate", f)
	assert.Contains(t, errOut, "Error")
}

func TestMinifyCommand_Basic(t *testing.T) {
	f := writeTempXML(t, "<root>\n  <a>1</a>\n</root>")
	out, _ := execute(t, "minify", f)
	assert.Equal(t, "<root><a>1</a></root>", out)
}

func TestInspectCommand_Basic(t *testing.T) {
	f := writeTempXML(t, `<root a="1"><b>x</b><b>y</b></root>`)
	out, _ := execute(t, "inspect", f)
	assert.Contains(t, out, "Root")
	assert.Contains(t, out, "<root>")
	assert.Contains(t, out, "Elements")
	assert.Contains(t, out, "3")
	assert.Contains(t, out, "Attributes")
	assert.Contains(t, out, "1")
	assert.Contains(t, out, "Max depth")
	assert.Contains(t, out, "Per depth")
	assert.Contains(t, out, "Preview")
}

func TestInspectCommand_Doctype(t *testing.T) {
	f := writeTempXML(t, `<?xml version="1.0"?><!DOCTYPE root [<!ELEMENT root (b*)>]><root><b>x</b></root>`)
	out, _ := execute(t, "inspect", f)
	assert.Contains(t, out, "DOCTYPE root")
	assert.Contains(t, out, "Declaration")
}

func TestInspectCommand_MissingFile(t *testing.T) {
	root := NewRootCommand()
	root.SetArgs([]string{"inspect", "does-not-exist.xml"})
	err := root.Execute()
	require.Error(t, err)
}

func TestXPathCommand_MissingFile(t *testing.T) {
	root := NewRootCommand()
	root.SetArgs([]string{"xpath", "//a", "does-not-exist.xml"})
	err := root.Execute()
	require.Error(t, err)
}

func TestSearchCommand_DirectoryWithoutRecursive(t *testing.T) {
	dir := t.TempDir()
	root := NewRootCommand()
	root.SetArgs([]string{"search", "x", dir})
	err := root.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--recursive")
}

func TestSearchCommand_InvalidRegex(t *testing.T) {
	f := writeTempXML(t, `<root/>`)
	root := NewRootCommand()
	root.SetArgs([]string{"search", "--regex", "[", f})
	err := root.Execute()
	require.Error(t, err)
}

func TestFormatCommand_InvalidXML(t *testing.T) {
	f := writeTempXML(t, `<root><unclosed></root>`)
	root := NewRootCommand()
	root.SetArgs([]string{"format", f})
	err := root.Execute()
	require.Error(t, err)
}

func TestFormatCommand_OutputFile(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "in.xml")
	out := filepath.Join(dir, "out.xml")
	require.NoError(t, os.WriteFile(f, []byte(`<root><a>1</a></root>`), 0o644))
	_, _ = execute(t, "format", "-o", out, f)
	got, err := os.ReadFile(out)
	require.NoError(t, err)
	assert.Contains(t, string(got), "  <a>1</a>")
}

func TestStatsCommand_JSON(t *testing.T) {
	f := writeTempXML(t, `<root a="1"><b>x</b></root>`)
	out, _ := execute(t, "stats", "--json", f)
	assert.Contains(t, out, `"NodeCount"`)
}

func TestStatsCommand_MissingFile(t *testing.T) {
	root := NewRootCommand()
	root.SetArgs([]string{"stats", "does-not-exist.xml"})
	err := root.Execute()
	require.Error(t, err)
}

func TestTreeCommand_DepthLimit(t *testing.T) {
	f := writeTempXML(t, `<root><a><b><c/></b></a></root>`)
	out, _ := execute(t, "tree", "--depth", "2", f)
	assert.Contains(t, out, "a")
	assert.NotContains(t, out, "c")
}

func TestDiffCommand_MissingFile(t *testing.T) {
	f := writeTempXML(t, `<root/>`)
	root := NewRootCommand()
	root.SetArgs([]string{"diff", f, "does-not-exist.xml"})
	err := root.Execute()
	require.Error(t, err)
}
