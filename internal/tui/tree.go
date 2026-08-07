package tui

import (
	"fmt"
	"strings"

	"github.com/sobhit-singh/xmlx/pkg/models"
)

// row is one visible line of the tree: a path of child indices from the
// document root plus enough context to draw branch guides.
type row struct {
	path   []int
	elem   *models.Element
	depth  int
	guides []bool // for each ancestor depth: is that ancestor the last child?
	last   bool   // is this row the last child of its parent?
	marked bool   // xpath or search match
}

// visibleRows flattens the document tree honoring expansion state and the
// active search filter (when searching, only matching elements and their
// ancestors are shown).
func (m *Model) visibleRows() []row {
	if m.doc == nil || m.doc.Root == nil {
		return nil
	}
	var rows []row
	var walk func(e *models.Element, path []int, guides []bool, depth int, isLast bool)
	walk = func(e *models.Element, path []int, guides []bool, depth int, isLast bool) {
		if m.searchActive() && !m.searchSet[e] {
			return
		}
		rows = append(rows, row{
			path:   append([]int{}, path...),
			elem:   e,
			depth:  depth,
			guides: append([]bool{}, guides...),
			last:   isLast,
			marked: m.marked(e),
		})
		if !m.expanded[e] || len(e.Children) == 0 {
			return
		}
		for i, ch := range e.Children {
			walk(ch, append(path, i), append(guides, isLast), depth+1, i == len(e.Children)-1)
		}
	}
	walk(m.doc.Root, nil, nil, 0, true)
	return rows
}

// cursorRow returns the row matching the cursor path, or -1.
func (m *Model) cursorRow(rows []row) int {
	for i, r := range rows {
		if pathsEqual(r.path, m.cursor) {
			return i
		}
	}
	return -1
}

func pathsEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// ensureVisible scrolls the window so the cursor row is on screen.
func (m *Model) ensureVisible(idx, height int) {
	ensureWindow(&m.window, idx, height)
}

// ensureWindow clamps window so that idx is within [window, window+height).
func ensureWindow(window *int, idx, height int) {
	if idx < *window {
		*window = idx
	}
	if idx >= *window+height {
		*window = idx - height + 1
	}
	if *window < 0 {
		*window = 0
	}
}

// branchPrefix draws the guide characters for a row.
func branchPrefix(r row) string {
	var sb strings.Builder
	for _, ancestorLast := range r.guides {
		if ancestorLast {
			sb.WriteString("  ")
		} else {
			sb.WriteString("│ ")
		}
	}
	if r.last {
		sb.WriteString("└─")
	} else {
		sb.WriteString("├─")
	}
	return sb.String()
}

// marker returns the expand/collapse glyph for an element.
func marker(e *models.Element, expanded bool) string {
	if len(e.Children) == 0 {
		return "·"
	}
	if expanded {
		return "▼"
	}
	return "▶"
}

// attrsSnippet renders the first attribute pair of an element.
func attrsSnippet(e *models.Element) string {
	if len(e.Attributes) == 0 {
		return ""
	}
	// deterministic order for a stable display
	name := ""
	val := ""
	for n, v := range e.Attributes {
		name, val = n, v
		break
	}
	s := fmt.Sprintf(" %s=%q", name, val)
	if len(e.Attributes) > 1 {
		s += fmt.Sprintf(" +%d", len(e.Attributes)-1)
	}
	return s
}

// textSnippet renders a truncated single-line text preview.
func textSnippet(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if len(s) > maxLen {
		s = s[:maxLen] + "…"
	}
	return fmt.Sprintf(" %q", s)
}

// renderTreeRow draws one tree line (no windowing; caller slices).
func renderTreeRow(r row, expanded bool, selected bool) string {
	prefix := dimStyle.Render(branchPrefix(r))
	glyph := dimStyle.Render(marker(r.elem, expanded))

	name := r.elem.Name
	if r.elem.Prefix != "" {
		name = r.elem.Prefix + ":" + name
	}
	nameS := elemStyle.Render(name)

	var line strings.Builder
	line.WriteString(prefix)
	line.WriteString(" " + glyph + " " + nameS)
	line.WriteString(attrsSnippet(r.elem))
	line.WriteString(textSnippet(r.elem.Text, 28))

	if len(r.elem.Children) > 0 && !expanded {
		line.WriteString(dimStyle.Render(fmt.Sprintf(" ×%d", len(r.elem.Children))))
	}
	if r.marked {
		line.WriteString(matchStyle.Render(" ◆"))
	}

	out := line.String()
	if selected {
		return selStyle.Render(out)
	}
	return out
}

// renderTree renders the visible window of the tree.
func (m *Model) renderTree(rows []row, height int) string {
	if len(rows) == 0 {
		if m.searchActive() {
			return dimStyle.Render("no matches")
		}
		return dimStyle.Render("empty document")
	}
	cur := m.cursorRow(rows)
	if cur < 0 {
		cur = 0
	}
	m.ensureVisible(cur, height)
	end := m.window + height
	if end > len(rows) {
		end = len(rows)
	}
	lines := make([]string, 0, end-m.window)
	for i := m.window; i < end; i++ {
		lines = append(lines, renderTreeRow(rows[i], m.expanded[rows[i].elem], i == cur))
	}
	return strings.Join(lines, "\n")
}

// pathOf builds a human-readable element path from the cursor.
func pathOf(e *models.Element) string {
	if e == nil {
		return "/"
	}
	var parts []string
	for c := e; c != nil; c = c.Parent {
		if c.Name != "" {
			parts = append(parts, c.Name)
		}
	}
	// reverse
	for i, j := 0, len(parts)-1; i < j; i, j = i+1, j-1 {
		parts[i], parts[j] = parts[j], parts[i]
	}
	if len(parts) == 0 {
		return "/"
	}
	return "/" + strings.Join(parts, "/")
}
