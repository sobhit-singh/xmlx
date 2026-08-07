package commands

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// runCmd executes xmlx with args and returns stdout (stderr is captured
// separately so machine-readable output stays clean).
func runCLI(t *testing.T, args ...string) string {
	t.Helper()
	cmd := NewRootCommand()
	var out bytes.Buffer
	var errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs(args)
	err := cmd.Execute()
	if err != nil {
		t.Fatalf("command %v failed: %v\noutput: %s", args, err, out.String())
	}
	return out.String()
}

// runCmdErr executes xmlx with args expecting failure; returns stdout + error.
func runCLIErr(t *testing.T, args ...string) (string, error) {
	t.Helper()
	cmd := NewRootCommand()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

func writeTempFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	return path
}

const convXML = `<?xml version="1.0"?>
<catalog><book id="1"><title>A</title><price>9.99</price></book><book id="2"><title>B</title><price>19.99</price></book></catalog>`

func TestConvertCommand_JSON(t *testing.T) {
	f := writeTempFile(t, "c.xml", convXML)
	out := runCLI(t, "convert", "json", f)
	var v map[string]interface{}
	require.NoError(t, json.Unmarshal([]byte(out), &v))
	catalog, ok := v["catalog"].(map[string]interface{})
	require.True(t, ok)
	books, ok := catalog["book"].([]interface{})
	require.True(t, ok)
	assert.Len(t, books, 2)
}

func TestConvertCommand_YAML(t *testing.T) {
	f := writeTempFile(t, "c.xml", convXML)
	out := runCLI(t, "convert", "yaml", f)
	assert.Contains(t, out, "catalog:")
	assert.Contains(t, out, "title: A")
}

func TestConvertCommand_CSV(t *testing.T) {
	f := writeTempFile(t, "c.xml", convXML)
	out := runCLI(t, "convert", "csv", f)
	lines := strings.Split(strings.TrimSpace(out), "\n")
	assert.Equal(t, "id,title,price", lines[0])
	assert.Equal(t, "1,A,9.99", lines[1])
}

func TestConvertCommand_XMLFromJSON(t *testing.T) {
	jsonFile := writeTempFile(t, "data.json", `{"root":{"item":[{"@id":"1","name":"x"},{"@id":"2","name":"y"}]}}`)
	out := runCLI(t, "convert", "xml", jsonFile)
	assert.Contains(t, out, "<root>")
	assert.Contains(t, out, "<item id=\"1\">")
	assert.Contains(t, out, "<name>x</name>")
}

func TestConvertCommand_InvalidFormat(t *testing.T) {
	f := writeTempFile(t, "c.xml", convXML)
	_, err := runCLIErr(t, "convert", "excel", f)
	assert.Error(t, err)
}

func TestExtractCommand(t *testing.T) {
	f := writeTempFile(t, "c.xml", convXML)
	out := runCLI(t, "extract", "//book", f)
	assert.Contains(t, out, "<book id=\"1\">")
	assert.Contains(t, out, "<book id=\"2\">")
	assert.NotContains(t, out, "catalog")
}

func TestExtractCommand_NoMatches(t *testing.T) {
	f := writeTempFile(t, "c.xml", convXML)
	_, err := runCLIErr(t, "extract", "//missing", f)
	assert.Error(t, err)
}

func TestSplitCommand(t *testing.T) {
	f := writeTempFile(t, "c.xml", convXML)
	dir := t.TempDir()
	out := runCLI(t, "split", "--chunks", "2", "--output-dir", dir, "--prefix", "part-", f)
	assert.Contains(t, out, "part-1.xml")
	assert.Contains(t, out, "part-2.xml")
	data1, err := os.ReadFile(filepath.Join(dir, "part-1.xml"))
	require.NoError(t, err)
	assert.Contains(t, string(data1), `<book id="1">`)
	data2, err := os.ReadFile(filepath.Join(dir, "part-2.xml"))
	require.NoError(t, err)
	assert.Contains(t, string(data2), `<book id="2">`)
}

func TestSplitCommand_Max(t *testing.T) {
	f := writeTempFile(t, "c.xml", convXML)
	dir := t.TempDir()
	out := runCLI(t, "split", "--max", "1", "--output-dir", dir, f)
	assert.Contains(t, out, "chunk-1.xml")
	assert.Contains(t, out, "chunk-2.xml")
}

func TestSplitCommand_NoCriteria(t *testing.T) {
	f := writeTempFile(t, "c.xml", convXML)
	_, err := runCLIErr(t, "split", f)
	assert.Error(t, err)
}

func TestMergeCommand(t *testing.T) {
	f1 := writeTempFile(t, "a.xml", `<root><a>1</a></root>`)
	f2 := writeTempFile(t, "b.xml", `<root><b>2</b></root>`)
	out := runCLI(t, "merge", f1, f2)
	assert.Contains(t, out, "<a>1</a>")
	assert.Contains(t, out, "<b>2</b>")
}

func TestMergeCommand_RootMismatch(t *testing.T) {
	f1 := writeTempFile(t, "a.xml", `<root><a>1</a></root>`)
	f2 := writeTempFile(t, "b.xml", `<other><b>2</b></other>`)
	_, err := runCLIErr(t, "merge", f1, f2)
	assert.Error(t, err)
}

func TestCleanCommand(t *testing.T) {
	f := writeTempFile(t, "dirty.xml", `<root><empty></empty><keep a="2" z="1">  text  </keep></root>`)
	out := runCLI(t, "clean", "--remove-empty", "--sort-attrs", "--trim-text", f)
	assert.Contains(t, out, `<keep a="2" z="1">text</keep>`)
	assert.NotContains(t, out, "empty")
}

func TestValidateCommand_Batch2(t *testing.T) {
	ok := writeTempFile(t, "ok.xml", `<root><a/></root>`)
	bad := writeTempFile(t, "bad.xml", `<root><a></root>`)
	out, err := runCLIErr(t, "validate", ok, bad)
	assert.Error(t, err)
	assert.Contains(t, out, "OK")
	assert.Contains(t, out, "ERROR")
	assert.Contains(t, out, "failed")
}

func TestValidateCommand_StrictDTD(t *testing.T) {
	doc := writeTempFile(t, "with.dtd", `<?xml version="1.0"?>
<!DOCTYPE root [<!ELEMENT root (a+)><!ELEMENT a EMPTY>]>
<root><a/><a/></root>`)
	out := runCLI(t, "validate", "--strict", doc)
	assert.Contains(t, out, "OK")

	badDoc := writeTempFile(t, "bad.dtd", `<?xml version="1.0"?>
<!DOCTYPE root [<!ELEMENT root (a+)><!ELEMENT a EMPTY>]>
<root><b/></root>`)
	_, err := runCLIErr(t, "validate", "--strict", badDoc)
	assert.Error(t, err)
}

func TestValidateCommand_ExternalDTD2(t *testing.T) {
	dtd := writeTempFile(t, "schema.dtd", `<!ELEMENT root (a*)><!ELEMENT a EMPTY>`)
	ok := writeTempFile(t, "ok.xml", `<root><a/><a/></root>`)
	out := runCLI(t, "validate", "--dtd", dtd, ok)
	assert.Contains(t, out, "OK")

	bad := writeTempFile(t, "bad.xml", `<root><a/><b/></root>`)
	_, err := runCLIErr(t, "validate", "--dtd", dtd, bad)
	assert.Error(t, err)
}
