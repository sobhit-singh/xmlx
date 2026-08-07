package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/sobhit-singh/xmlx/internal/extract"
	"github.com/sobhit-singh/xmlx/internal/serializer"
	"github.com/sobhit-singh/xmlx/pkg/models"
)

// NewExtractCommand creates the extract subcommand
func NewExtractCommand() *cobra.Command {
	var (
		rootName string
		output   string
		minify   bool
	)

	cmd := &cobra.Command{
		Use:   "extract <xpath> [file]",
		Short: "Extract elements matching an XPath expression",
		Long: `Extract selects elements matching an XPath expression and writes a new
document containing them under a fresh root element.

Examples:
  xmlx extract "//book" catalog.xml
  xmlx extract "//item[@id='1']" input.xml
  xmlx extract --root results "//employee" input.xml
  cat input.xml | xmlx extract "//chapter"`,
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return withParsedDoc(cmd, args[1:], func(doc *models.XMLDocument) error {
				outDoc, err := extract.Extract(doc, args[0], rootName)
				if err != nil {
					return err
				}
				if outDoc.Root == nil || len(outDoc.Root.Children) == 0 {
					return fmt.Errorf("no elements matched %q", args[0])
				}
				data, err := serializer.Serialize(outDoc.Root, serializer.Options{
					Indent:    indentFor(minify),
					SortAttrs: true,
				})
				if err != nil {
					return err
				}
				return writeOutput(cmd, append(data, '\n'), output)
			})
		},
	}

	cmd.Flags().StringVar(&rootName, "root", "root", "Name of the output root element")
	cmd.Flags().StringVarP(&output, "output", "o", "", "Output file (default: stdout)")
	cmd.Flags().BoolVar(&minify, "minify", false, "Minified output")
	return cmd
}
