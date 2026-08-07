package commands

import (
	"fmt"
	"os"

	"github.com/sobhit-singh/xmlx/internal/parser"
	"github.com/sobhit-singh/xmlx/pkg/models"
	"github.com/spf13/cobra"
)

// NewTreeCommand creates the tree subcommand
func NewTreeCommand() *cobra.Command {
	var depth int

	cmd := &cobra.Command{
		Use:   "tree [file]",
		Short: "Render XML hierarchy as a tree",
		Long: `Tree renders the structure of XML documents as an ASCII tree.

Useful for:
  - Visualizing document structure
  - Understanding complex schemas
  - Exploring unfamiliar XML files
  - Documentation

Examples:
  xmlx tree input.xml
  xmlx tree --depth 3 input.xml
  cat input.xml | xmlx tree`,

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

			if doc == nil || doc.Root == nil {
				return nil
			}

			var walk func(e *models.Element, prefix string, level int)
			walk = func(e *models.Element, prefix string, level int) {
				if e == nil {
					return
				}
				if depth > 0 && level > depth {
					return
				}
				fmt.Fprintf(cmd.OutOrStdout(), "%s%s\n", prefix, renderElementPreview(e))
				for i, ch := range e.Children {
					sep := "├─ "
					if i == len(e.Children)-1 {
						sep = "└─ "
					}
					walk(ch, prefix+sep, level+1)
				}
			}

			walk(doc.Root, "", 1)
			return nil
		},
	}

	cmd.Flags().IntVar(&depth, "depth", 0, "Maximum tree depth (0 = unlimited)")

	return cmd
}
