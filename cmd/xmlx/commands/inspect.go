package commands

import (
	"fmt"
	"os"

	"github.com/sobhit-singh/xmlx/internal/parser"
	"github.com/sobhit-singh/xmlx/pkg/models"
	"github.com/spf13/cobra"
)

// NewInspectCommand creates the inspect subcommand
func NewInspectCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "inspect [file]",
		Short: "Inspect XML document details",
		Long: `Inspect shows a quick overview of an XML document:
  - Root element name
  - Top-level children
  - Attributes on the root element
  - Total node count
  - Maximum depth
  - Colored preview of the root element

For deeper analysis (namespaces, comments, processing instructions,
encoding, file size) use the stats command.

Examples:
  xmlx inspect input.xml
  cat input.xml | xmlx inspect`,

		RunE: func(cmd *cobra.Command, args []string) error {
			var path string
			if len(args) > 0 {
				path = args[0]
			}

			p := parser.NewDefaultParser()
			var doc, err = func() (*models.XMLDocument, error) {
				if path == "" {
					return p.Parse(os.Stdin)
				}
				return p.ParseFile(path)
			}()
			if err != nil {
				return fmt.Errorf("failed to parse input: %w", err)
			}

			// Basic inspection
			w := cmd.OutOrStdout()
			fmt.Fprintf(w, "Root: %s\n", rootName(doc))
			if doc != nil && doc.Root != nil {
				fmt.Fprintf(w, "Top-level children: %d\n", len(doc.Root.Children))
				fmt.Fprintf(w, "Attributes on root: %d\n", len(doc.Root.Attributes))
				fmt.Fprintf(w, "Total nodes: %d\n", countNodes(doc.Root))
				fmt.Fprintf(w, "Max depth: %d\n", maxDepth(doc.Root))
				fmt.Fprintf(w, "Preview: %s\n", renderElementPreview(doc.Root))
			}
			return nil
		},
	}

	return cmd
}
