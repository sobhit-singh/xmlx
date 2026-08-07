package commands

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/sobhit-singh/xmlx/internal/parser"
	"github.com/sobhit-singh/xmlx/internal/ux"
	"github.com/sobhit-singh/xmlx/pkg/models"
	"github.com/spf13/cobra"
)

func NewInspectCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "inspect [file]",
		Short: "Show a detailed report of an XML document",
		Long: `Show a detailed report of an XML document: the declaration, DOCTYPE,
comments, processing instructions, namespaces, and the shape of the
element tree. Reads stdin when no file is given.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			start := time.Now()
			var input string
			if len(args) > 0 {
				input = args[0]
			}
			data, err := readInput(args)
			if err != nil {
				return fmt.Errorf("failed to read input: %w", err)
			}

			doc, perr := parser.NewDefaultParser().Parse(bytes.NewReader(data))
			if perr != nil {
				return fmt.Errorf("failed to parse input: %w", perr)
			}

			w := cmd.OutOrStdout()
			elapsed := time.Since(start)
			reportDoc(w, cmd, doc, input, len(data), elapsed)
			return nil
		},
	}
	return cmd
}

// reportDoc writes the full document report to w.
func reportDoc(w io.Writer, cmd *cobra.Command, doc *models.XMLDocument, input string, size int, elapsed time.Duration) {
	if doc == nil || doc.Root == nil {
		fmt.Fprintln(w, ux.Red("no document"))
		return
	}

	// Header
	title := "Document Report"
	if input != "" {
		title += " — " + input
	}
	fmt.Fprintln(w, ux.Bold(ux.Cyan(title)))
	fmt.Fprintln(w, ux.Dim(strings.Repeat("─", 48)))

	// Declaration & metadata
	decl := fmt.Sprintf(`<?xml version=%q encoding=%q`, doc.Version, doc.Encoding)
	if doc.Standalone {
		decl += ` standalone="yes"`
	}
	decl += "?>"
	fmt.Fprintf(w, "  %-14s %s\n", ux.Bold("Declaration"), decl)
	if doc.DocType != "" {
		fmt.Fprintf(w, "  %-14s %s\n", ux.Bold("Doctype"), ux.Yellow("<!"+doc.DocType+">"))
	}
	rootName := doc.Root.Name
	if doc.Root.Prefix != "" {
		rootName = doc.Root.Prefix + ":" + rootName
	}
	fmt.Fprintf(w, "  %-14s %s\n", ux.Bold("Root"), ux.Cyan("<"+rootName+">"))
	ns := namespaceSummary(doc.Root)
	if ns != "" {
		fmt.Fprintf(w, "  %-14s %s\n", ux.Bold("Namespaces"), ns)
	}
	if len(doc.Comments) > 0 {
		fmt.Fprintf(w, "  %-14s %s\n", ux.Bold("Comments"), ux.Count(len(doc.Comments))+" top-level")
	}
	if len(doc.PIs) > 0 {
		fmt.Fprintf(w, "  %-14s %s\n", ux.Bold("PIs"), ux.Count(len(doc.PIs))+" ("+strings.Join(piTargets(doc.PIs), ", ")+")")
	}
	fmt.Fprintf(w, "  %-14s %s\n", ux.Bold("Input size"), ux.HumanBytes(int64(size)))

	// Structure
	fmt.Fprintln(w)
	fmt.Fprintln(w, ux.Bold(ux.Cyan("Structure")))
	fmt.Fprintln(w, ux.Dim(strings.Repeat("─", 48)))
	fmt.Fprintf(w, "  %-14s %s\n", ux.Bold("Elements"), ux.Count(countNodes(doc.Root)))
	attrs, texts := countContent(doc.Root)
	fmt.Fprintf(w, "  %-14s %s\n", ux.Bold("Attributes"), ux.Count(attrs))
	fmt.Fprintf(w, "  %-14s %s\n", ux.Bold("Text nodes"), ux.Count(texts))
	fmt.Fprintf(w, "  %-14s %s\n", ux.Bold("Max depth"), ux.Count(maxDepth(doc.Root)+1))
	hist := docHistogram(doc.Root)
	var hb strings.Builder
	for i, c := range hist {
		if i > 0 {
			hb.WriteString(" ")
		}
		hb.WriteString(ux.Cyan(ux.Count(c)))
		if i < len(hist)-1 {
			hb.WriteString(ux.Dim("│"))
		}
	}
	fmt.Fprintf(w, "  %-14s %s\n", ux.Bold("Per depth"), hb.String())
	fmt.Fprintf(w, "  %-14s %s\n", ux.Bold("Comments"), ux.Count(countComments(doc.Root)))

	// Preview
	fmt.Fprintln(w)
	fmt.Fprintln(w, ux.Bold(ux.Cyan("Preview")))
	fmt.Fprintln(w, ux.Dim(strings.Repeat("─", 48)))
	fmt.Fprintln(w, renderElementPreview(doc.Root))

	summaryf(cmd, "inspected in %s", ux.Cyan(ux.Duration(elapsed)))
}

func namespaceSummary(root *models.Element) string {
	seen := map[string]bool{}
	var parts []string
	var walk func(e *models.Element)
	walk = func(e *models.Element) {
		for prefix, uri := range e.Namespaces {
			key := prefix + "=" + uri
			if !seen[key] {
				seen[key] = true
				label := prefix
				if label == "" {
					label = "(default)"
				}
				parts = append(parts, fmt.Sprintf("xmlns:%s=%q", label, uri))
			}
		}
		for _, ch := range e.Children {
			walk(ch)
		}
	}
	walk(root)
	if len(parts) == 0 {
		return ""
	}
	return ux.Yellow(strings.Join(parts, "  "))
}

func piTargets(pis []models.ProcessingInstruction) []string {
	out := make([]string, 0, len(pis))
	for _, pi := range pis {
		out = append(out, pi.Target)
	}
	return out
}

func countContent(root *models.Element) (attrs, texts int) {
	var walk func(e *models.Element)
	walk = func(e *models.Element) {
		attrs += len(e.Attributes)
		if strings.TrimSpace(e.Text) != "" {
			texts++
		}
		for _, ch := range e.Children {
			walk(ch)
		}
	}
	walk(root)
	return attrs, texts
}

func countComments(root *models.Element) int {
	n := 0
	var walk func(e *models.Element)
	walk = func(e *models.Element) {
		n += len(e.Comments)
		for _, ch := range e.Children {
			walk(ch)
		}
	}
	walk(root)
	return n
}
