package commands

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sobhit-singh/xmlx/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRootName(t *testing.T) {
	assert.Equal(t, "", rootName(nil))
	assert.Equal(t, "", rootName(&models.XMLDocument{}))
	assert.Equal(t, "root", rootName(&models.XMLDocument{Root: &models.Element{Name: "root"}}))
}

func TestCountNodes(t *testing.T) {
	assert.Equal(t, 0, countNodes(nil))

	root := &models.Element{Name: "root"}
	child := &models.Element{Name: "child"}
	grandchild := &models.Element{Name: "gc"}
	child.Children = []*models.Element{grandchild}
	root.Children = []*models.Element{child}
	assert.Equal(t, 3, countNodes(root))
}

func TestMaxDepth(t *testing.T) {
	assert.Equal(t, 0, maxDepth(nil))

	root := &models.Element{Name: "root", Depth: 1}
	child := &models.Element{Name: "child", Depth: 2}
	root.Children = []*models.Element{child}
	assert.Equal(t, 2, maxDepth(root))
}

func TestRenderElementPreview(t *testing.T) {
	globalFlags.NoColor = true
	defer func() { globalFlags.NoColor = false }()

	assert.Equal(t, "", renderElementPreview(nil))

	elem := &models.Element{
		Name:       "item",
		Attributes: map[string]string{"id": "1", "kind": "a"},
		Text:       "  hello world  ",
	}
	out := renderElementPreview(elem)
	assert.Contains(t, out, "item")
	assert.Contains(t, out, `id="1"`)
	assert.Contains(t, out, "hello world")
}

func TestRenderElementPreviewTruncatesLongText(t *testing.T) {
	globalFlags.NoColor = true
	defer func() { globalFlags.NoColor = false }()

	long := make([]byte, 100)
	for i := range long {
		long[i] = 'x'
	}
	out := renderElementPreview(&models.Element{Name: "e", Text: string(long)})
	assert.Contains(t, out, "...")
}

func TestReplaceFile(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.txt")
	dst := filepath.Join(dir, "dst.txt")

	require.NoError(t, os.WriteFile(src, []byte("new"), 0o644))
	require.NoError(t, os.WriteFile(dst, []byte("old"), 0o644))

	require.NoError(t, replaceFile(src, dst))
	content, err := os.ReadFile(dst)
	require.NoError(t, err)
	assert.Equal(t, "new", string(content))
	_, err = os.Stat(src)
	assert.True(t, os.IsNotExist(err), "source should be moved")
}

func TestReplaceFileMissingSource(t *testing.T) {
	dir := t.TempDir()
	err := replaceFile(filepath.Join(dir, "nope.txt"), filepath.Join(dir, "dst.txt"))
	assert.Error(t, err)
}
