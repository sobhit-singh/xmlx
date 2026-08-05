package commands

import (
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-isatty"
	"github.com/xmlx/xmlx/pkg/models"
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
