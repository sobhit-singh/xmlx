package commands

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeTempNamedXML(t *testing.T, name, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(p, []byte(content), 0o644))
	return p
}

func TestValidateCommand_Batch(t *testing.T) {
	good := writeTempNamedXML(t, "good.xml", "<root><a/></root>")
	bad := writeTempNamedXML(t, "bad.xml", "<root><a></root>")
	out, _ := execute(t, "validate", good, bad)
	assert.Contains(t, out, "OK")
	assert.Contains(t, out, "ERROR")
	assert.Contains(t, out, "2 file(s) validated, 1 failed")
}

func TestValidateCommand_DTDInternal(t *testing.T) {
	good := writeTempNamedXML(t, "good.xml", `<!DOCTYPE catalog [
<!ELEMENT catalog (book+)>
<!ELEMENT book (title)>
<!ELEMENT title (#PCDATA)>
<!ATTLIST book id ID #REQUIRED>
]>
<catalog><book id="b1"><title>A</title></book></catalog>`)
	out, _ := execute(t, "validate", "--strict", good)
	assert.Contains(t, out, "OK")

	bad := writeTempNamedXML(t, "bad.xml", `<!DOCTYPE catalog [
<!ELEMENT catalog (book+)>
<!ELEMENT book (title)>
<!ELEMENT title (#PCDATA)>
<!ATTLIST book id ID #REQUIRED>
]>
<catalog><book><title>A</title></book></catalog>`)
	out, _ = execute(t, "validate", "--strict", bad)
	assert.Contains(t, out, "required attribute")
	assert.Contains(t, out, "1 failed")
}

func TestValidateCommand_ExternalDTD(t *testing.T) {
	dtdPath := writeTempNamedXML(t, "schema.dtd", `<!ELEMENT root (item*)><!ELEMENT item (#PCDATA)><!ATTLIST item id ID #REQUIRED>`)
	good := writeTempNamedXML(t, "good.xml", `<root><item id="a">x</item></root>`)
	out, _ := execute(t, "validate", "--dtd", dtdPath, good)
	assert.Contains(t, out, "OK")

	bad := writeTempNamedXML(t, "bad.xml", `<root><item>x</item></root>`)
	out, _ = execute(t, "validate", "--dtd", dtdPath, bad)
	assert.Contains(t, out, "required attribute")
}
