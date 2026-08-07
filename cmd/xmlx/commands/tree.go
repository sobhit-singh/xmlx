package commands

import (
	"fmt"
	"os"
	"time"

	"github.com/sobhit-singh/xmlx/internal/parser"
	"github.com/sobhit-singh/xmlx/internal/ux"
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
			start := time.Now()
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

			w := cmd.OutOrStdout()
			total := countNodes(doc.Root)
			maxD := maxDepth(doc.Root) + 1

			var walk func(e *models.Element, cont string, isLast bool, level int)
			walk = func(e *models.Element, cont string, isLast bool, level int) {
				if e == nil {
					return
				}
				if depth > 0 && level > depth {
					return
				}
				branch := ""
				if level > 1 {
					branch = ux.Dim("├─ ")
					if isLast {
						branch = ux.Dim("└─ ")
					}
				}
				label := renderElementPreview(e)
				if len(e.Children) > 0 {
					label += " " + ux.Dim(fmt.Sprintf("(%s)", ux.Count(len(e.Children))))
				}
				fmt.Fprintf(w, "%s%s%s\n", cont, branch, label)
				for i, ch := range e.Children {
					last := i == len(e.Children)-1
					guide := "   "
					if !last {
						guide = "│  "
					}
					if level == 1 {
						guide = ""
					}
					walk(ch, cont+guide, last, level+1)
				}
			}

			walk(doc.Root, "", true, 1)
			fmt.Fprintf(w, "%s\n", ux.Dim(fmt.Sprintf("└ %s elements · depth %s · %s",
				ux.Count(total), ux.Count(maxD), ux.Duration(time.Since(start)))))
			return nil
		},
	}

	cmd.Flags().IntVar(&depth, "depth", 0, "Maximum tree depth (0 = unlimited)")

	return cmd
}
