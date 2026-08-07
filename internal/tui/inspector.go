package tui

import (
	"fmt"
	"strings"

	"github.com/sobhit-singh/xmlx/internal/xpath"
	"github.com/sobhit-singh/xmlx/pkg/models"
)

// renderInspector draws the right-hand details pane for the selected element
// (plus live XPath results when the query bar is active).
func (m *Model) renderInspector(height int) string {
	e := m.cursorElement()
	if e == nil {
		return dimStyle.Render("nothing selected")
	}

	var sb strings.Builder
	name := e.Name
	if e.Prefix != "" {
		name = e.Prefix + ":" + name
	}
	fmt.Fprintf(&sb, "%s\n", elemStyle.Render(name))
	fmt.Fprintf(&sb, "%s %s\n", labelStyle.Render("path"), dimStyle.Render(pathOf(e)))
	fmt.Fprintf(&sb, "%s %s\n", labelStyle.Render("depth"), dimStyle.Render(fmt.Sprintf("%d · %d of %d siblings", len(m.cursor), e.Index+1, siblingCount(e))))
	fmt.Fprintf(&sb, "%s %s\n", labelStyle.Render("children"), dimStyle.Render(fmt.Sprintf("%d", len(e.Children))))

	if e.NamespaceURI != "" {
		fmt.Fprintf(&sb, "%s %s\n", labelStyle.Render("namespace"), dimStyle.Render(e.NamespaceURI))
	}
	if len(e.Namespaces) > 0 {
		var ns []string
		for p, u := range e.Namespaces {
			ns = append(ns, fmt.Sprintf("%s=%s", p, u))
		}
		fmt.Fprintf(&sb, "%s %s\n", labelStyle.Render("xmlns"), dimStyle.Render(strings.Join(ns, " ")))
	}

	if len(e.Attributes) > 0 {
		sb.WriteString("\n" + labelStyle.Render("attributes") + "\n")
		for n, v := range e.Attributes {
			fmt.Fprintf(&sb, "  %s %s\n", attrStyle.Render(n+"="), textStyle.Render(fmt.Sprintf("%q", v)))
		}
	}
	if len(e.Comments) > 0 {
		fmt.Fprintf(&sb, "\n%s %s\n", labelStyle.Render("comments"), dimStyle.Render(fmt.Sprintf("%d", len(e.Comments))))
	}
	if strings.TrimSpace(e.Text) != "" {
		fmt.Fprintf(&sb, "\n%s\n  %s\n", labelStyle.Render("text"), textStyle.Render(textSnippet(e.Text, 60)))
	}

	if m.mode == ModeXPath && m.query != "" {
		sb.WriteString("\n" + labelStyle.Render("xpath") + "\n")
		if m.xpathErr != nil {
			fmt.Fprintf(&sb, "  %s\n", errStyle.Render(m.xpathErr.Error()))
		} else {
			n := len(m.matches)
			msg := fmt.Sprintf("  %s %s", matchStyle.Render(fmt.Sprintf("%d", n)), dimStyle.Render(plural(n, "match")))
			if m.xpathDur > 0 {
				msg += dimStyle.Render(fmt.Sprintf(" in %s", m.xpathDur.Round(100*1000)))
			}
			sb.WriteString(msg + "\n")
			if len(m.matches) > 0 {
				sb.WriteString("\n")
				for i, mt := range m.matches {
					if i >= 8 {
						sb.WriteString(dimStyle.Render(fmt.Sprintf("  … %d more\n", len(m.matches)-8)))
						break
					}
					sb.WriteString(fmt.Sprintf("  %s %s\n", dimStyle.Render(fmt.Sprintf("%d.", i+1)), elemStyle.Render(matchLabel(mt))))
				}
			}
		}
	}

	if m.mode == ModeSearch && m.query != "" {
		sb.WriteString("\n" + labelStyle.Render("search") + "\n")
		n := len(m.searchMatches)
		msg := fmt.Sprintf("  %s %s", matchStyle.Render(fmt.Sprintf("%d", n)), dimStyle.Render(plural(n, "match")))
		if m.searchIdx >= 0 && n > 0 {
			msg += dimStyle.Render(fmt.Sprintf(" · %d/%d", m.searchIdx+1, n))
		}
		sb.WriteString(msg + "\n")
	}

	lines := strings.Split(sb.String(), "\n")
	if len(lines) > height {
		return strings.Join(lines[:height], "\n")
	}
	return sb.String()
}

func siblingCount(e *models.Element) int {
	if e == nil || e.Parent == nil {
		return 1
	}
	return len(e.Parent.Children)
}

func plural(n int, s string) string {
	if n == 1 {
		return s
	}
	return s + "s"
}

// matchLabel renders a short human label for an xpath result node.
func matchLabel(n xpath.Node) string {
	switch n.Kind {
	case xpath.ElementResult:
		if n.Element != nil {
			return "<" + n.Element.Name + ">"
		}
		return "<element>"
	case xpath.AttributeResult:
		return "@" + n.Name
	case xpath.TextResult:
		return textSnippet(n.Value, 24)
	case xpath.CommentResult:
		return "<!--…-->"
	default:
		return textSnippet(n.Value, 24)
	}
}
