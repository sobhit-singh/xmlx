package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/sobhit-singh/xmlx/internal/parser"
	"github.com/sobhit-singh/xmlx/internal/ux"
	"github.com/sobhit-singh/xmlx/internal/xpath"
	"github.com/sobhit-singh/xmlx/pkg/models"
	"github.com/spf13/cobra"
)

// NewXPathCommand creates the xpath subcommand
func NewXPathCommand() *cobra.Command {
	var singleResult bool

	cmd := &cobra.Command{
		Use:   "xpath <expression> [file]",
		Short: "Evaluate XPath expression",
		Long: `XPath evaluates XPath 1.0 expressions against XML documents and returns matching nodes.

Supports:
  - Full XPath 1.0 expressions (paths, axes, predicates, functions)
  - Attribute and text selection
  - Namespace-prefixed queries (//xs:item)
  - Scalar results (count, sum, string, comparisons)
  - JSON output for programmatic use

Examples:
  xmlx xpath "//element" input.xml
  xmlx xpath "//element[@attr='value']" input.xml
  xmlx xpath "/root/item[1]/text()" input.xml
  xmlx xpath "count(//element)" input.xml
  xmlx xpath --single "//element" input.xml
  xmlx xpath --json "//element" input.xml`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			start := time.Now()
			expr := args[0]
			var path string
			if len(args) > 1 {
				path = args[1]
			}

			p := parser.NewDefaultParser()
			var doc *models.XMLDocument
			var err error
			if path == "" {
				doc, err = p.Parse(os.Stdin)
			} else {
				doc, err = p.ParseFile(path)
			}
			if err != nil {
				return fmt.Errorf("failed to parse input: %w", err)
			}

			nodes, err := xpath.Query(doc, expr)
			if err != nil {
				return err
			}
			total := len(nodes)
			if singleResult && len(nodes) > 1 {
				nodes = nodes[:1]
			}

			if globalFlags.JSONOut {
				out, merr := json.MarshalIndent(marshalNodes(nodes), "", "  ")
				if merr != nil {
					return fmt.Errorf("failed to marshal JSON: %w", merr)
				}
				fmt.Fprintln(cmd.OutOrStdout(), string(out))
				summaryf(cmd, "%s %s in %s", ux.Count(total), plural(total, "match"), ux.Cyan(ux.Duration(time.Since(start))))
				return nil
			}

			for i, n := range nodes {
				if len(nodes) > 1 {
					fmt.Fprintf(cmd.OutOrStdout(), "%s %s\n", ux.Dim(fmt.Sprintf("[%d]", i+1)), renderXPathNode(n))
				} else {
					fmt.Fprintln(cmd.OutOrStdout(), renderXPathNode(n))
				}
			}
			summaryf(cmd, "%s %s in %s", ux.Count(total), plural(total, "match"), ux.Cyan(ux.Duration(time.Since(start))))
			return nil
		},
	}

	cmd.Flags().BoolVar(&singleResult, "single", false, "Return only the first result")

	return cmd
}

// plural returns "match" or "matches" for n.
func plural(n int, word string) string {
	if n == 1 {
		return word
	}
	return word + "es"
}

// renderXPathNode renders a single XPath result node.
func renderXPathNode(n xpath.Node) string {
	switch n.Kind {
	case xpath.ElementResult:
		return renderElementPreview(n.Element)
	case xpath.TextResult, xpath.AttributeResult, xpath.CommentResult:
		return n.Value
	default:
		return n.Value
	}
}

type xpathJSONNode struct {
	Type  string `json:"type,omitempty"`
	Name  string `json:"name,omitempty"`
	Value string `json:"value,omitempty"`
}

// marshalNodes converts XPath results into JSON-serializable values.
func marshalNodes(nodes []xpath.Node) []xpathJSONNode {
	out := make([]xpathJSONNode, 0, len(nodes))
	for _, n := range nodes {
		jn := xpathJSONNode{}
		switch n.Kind {
		case xpath.ElementResult:
			jn.Type = "element"
			jn.Name = n.Element.Name
			jn.Value = n.Element.Text
		case xpath.TextResult:
			jn.Type = "text"
			jn.Value = n.Value
		case xpath.AttributeResult:
			jn.Type = "attribute"
			jn.Name = n.Name
			jn.Value = n.Value
		case xpath.CommentResult:
			jn.Type = "comment"
			jn.Value = n.Value
		default:
			jn.Type = "scalar"
			jn.Value = n.Value
		}
		out = append(out, jn)
	}
	return out
}
