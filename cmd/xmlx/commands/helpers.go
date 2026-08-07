package commands

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-isatty"
	"github.com/sobhit-singh/xmlx/internal/parser"
	"github.com/sobhit-singh/xmlx/internal/ux"
	"github.com/sobhit-singh/xmlx/pkg/models"
	"github.com/spf13/cobra"
)

// colorEnabled reports whether ANSI colors should be emitted for stdout.
// Colors are disabled when --no-color is set, NO_COLOR is present in the
// environment, TERM is "dumb", or stdout is not a terminal.
func colorEnabled() bool {
	if globalFlags.NoColor {
		return false
	}
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if os.Getenv("TERM") == "dumb" {
		return false
	}
	return isatty.IsTerminal(os.Stdout.Fd())
}

// rootName returns the root element name or empty
func rootName(doc *models.XMLDocument) string {
	if doc == nil || doc.Root == nil {
		return ""
	}
	return doc.Root.Name
}

// countNodes counts nodes in a subtree
func countNodes(e *models.Element) int {
	if e == nil {
		return 0
	}
	c := 1
	for _, ch := range e.Children {
		c += countNodes(ch)
	}
	return c
}

// renderElementPreview returns a short preview string for an element
func renderElementPreview(e *models.Element) string {
	if e == nil {
		return ""
	}
	var b strings.Builder
	name := e.Name
	attrPreview := ""
	textPreview := ""
	if len(e.Attributes) > 0 {
		attrPreview = " ["
		i := 0
		for k, v := range e.Attributes {
			if i > 0 {
				attrPreview += ", "
			}
			attrPreview += fmt.Sprintf("%s=%q", k, v)
			i++
			if i >= 3 {
				break
			}
		}
		attrPreview += "]"
	}
	if len(e.Text) > 0 {
		text := strings.TrimSpace(e.Text)
		if len(text) > 40 {
			text = text[:40] + "..."
		}
		textPreview = " -> " + text
	}

	// Colorize when enabled
	if colorEnabled() {
		nameStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("62d6ff")).Bold(true)
		attrStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("c3e88d"))
		textStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("f1fa8c"))
		b.WriteString(nameStyle.Render(name))
		if attrPreview != "" {
			b.WriteString(" ")
			b.WriteString(attrStyle.Render(strings.TrimSpace(attrPreview)))
		}
		if textPreview != "" {
			b.WriteString(" ")
			b.WriteString(textStyle.Render(strings.TrimSpace(textPreview)))
		}
	} else {
		b.WriteString(e.Name)
		if attrPreview != "" {
			b.WriteString(attrPreview)
		}
		if textPreview != "" {
			b.WriteString(textPreview)
		}
	}
	return b.String()
}

// maxDepth returns the maximum depth of a subtree
func maxDepth(e *models.Element) int {
	if e == nil {
		return 0
	}
	m := e.Depth
	for _, ch := range e.Children {
		if d := maxDepth(ch); d > m {
			m = d
		}
	}
	return m
}

// replaceFile atomically replaces dst with src. On Windows, os.Rename
// cannot overwrite an existing file, so the destination is removed first.
func replaceFile(src, dst string) error {
	if err := os.Rename(src, dst); err == nil {
		return nil
	} else if runtime.GOOS != "windows" {
		return err
	}
	if rmErr := os.Remove(dst); rmErr != nil && !os.IsNotExist(rmErr) {
		return rmErr
	}
	return os.Rename(src, dst)
}

// readInput reads the file named by args[0] (or all of stdin when no file
// is given) into memory.
func readInput(args []string) ([]byte, error) {
	if len(args) > 0 {
		return os.ReadFile(args[0])
	}
	return io.ReadAll(os.Stdin)
}

// writeOutput writes data to path (when non-empty) or to the command's
// stdout, so cobra tests can capture it.
func writeOutput(cmd *cobra.Command, data []byte, path string) error {
	if path != "" {
		return os.WriteFile(path, data, 0o644)
	}
	_, err := cmd.OutOrStdout().Write(data)
	return err
}

// countingWriter counts the bytes written through it.
type countingWriter struct {
	w io.Writer
	n int64
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}

// indentFor returns the serializer indent unit for pretty (default) or
// minified output.
func indentFor(minify bool) string {
	if minify {
		return ""
	}
	return "  "
}

// summaryf writes a dim summary line to the command's stderr, keeping
// stdout machine-readable. Suppressed by --quiet and --json.
func summaryf(cmd *cobra.Command, format string, args ...interface{}) {
	if globalFlags.Quiet || globalFlags.JSONOut {
		return
	}
	fmt.Fprintf(cmd.ErrOrStderr(), ux.Dim("· ")+format+"\n", args...)
}

// okf writes a green success line to stderr (suppressed by --quiet).
func okf(cmd *cobra.Command, format string, args ...interface{}) {
	if globalFlags.Quiet {
		return
	}
	fmt.Fprintf(cmd.ErrOrStderr(), ux.Green("✓ ")+format+"\n", args...)
}

// docHistogram counts elements per depth (index 0 is the root).
func docHistogram(root *models.Element) []int {
	if root == nil {
		return nil
	}
	counts := []int{0}
	var walk func(e *models.Element, depth int)
	walk = func(e *models.Element, depth int) {
		if depth >= len(counts) {
			counts = append(counts, make([]int, depth-len(counts)+1)...)
		}
		counts[depth]++
		for _, ch := range e.Children {
			walk(ch, depth+1)
		}
	}
	walk(root, 0)
	return counts
}

// withParsedDoc reads input (file or stdin), parses it, and calls fn with
// the resulting document.
func withParsedDoc(_ *cobra.Command, args []string, fn func(*models.XMLDocument) error) error {
	data, err := readInput(args)
	if err != nil {
		return fmt.Errorf("failed to read input: %w", err)
	}
	doc, err := parser.NewDefaultParser().Parse(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("failed to parse input: %w", err)
	}
	return fn(doc)
}
