package commands

import (
	"github.com/spf13/cobra"

	"github.com/sobhit-singh/xmlx/internal/cleaner"
	"github.com/sobhit-singh/xmlx/internal/serializer"
	"github.com/sobhit-singh/xmlx/pkg/models"
)

// NewCleanCommand creates the clean subcommand
func NewCleanCommand() *cobra.Command {
	var (
		removeEmpty bool
		trimText    bool
		sortAttrs   bool
		minify      bool
		output      string
	)

	cmd := &cobra.Command{
		Use:   "clean [file]",
		Short: "Clean and normalize XML documents",
		Long: `Clean normalizes an XML document: removes empty elements, trims text
whitespace, and emits attributes in sorted order.

Examples:
  xmlx clean --remove-empty input.xml
  xmlx clean --trim-text --sort-attrs input.xml
  cat input.xml | xmlx clean --remove-empty --trim-text`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return withParsedDoc(cmd, args, func(doc *models.XMLDocument) error {
				cleaned := cleaner.Clean(doc, cleaner.Options{
					RemoveEmpty: removeEmpty,
					TrimText:    trimText,
				})
				data, err := serializer.Serialize(cleaned.Root, serializer.Options{
					Indent:    indentFor(minify),
					SortAttrs: sortAttrs,
				})
				if err != nil {
					return err
				}
				return writeOutput(cmd, append(data, '\n'), output)
			})
		},
	}

	cmd.Flags().BoolVar(&removeEmpty, "remove-empty", false, "Remove elements with no content")
	cmd.Flags().BoolVar(&trimText, "trim-text", false, "Trim whitespace around element text")
	cmd.Flags().BoolVar(&sortAttrs, "sort-attrs", false, "Sort attributes alphabetically")
	cmd.Flags().BoolVar(&minify, "minify", false, "Minified output")
	cmd.Flags().StringVarP(&output, "output", "o", "", "Output file (default: stdout)")
	return cmd
}
