package commands

import (
	"bytes"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/sobhit-singh/xmlx/internal/merge"
	"github.com/sobhit-singh/xmlx/internal/parser"
	"github.com/sobhit-singh/xmlx/internal/serializer"
	"github.com/sobhit-singh/xmlx/internal/ux"
	"github.com/sobhit-singh/xmlx/pkg/models"
)

// NewMergeCommand creates the merge subcommand
func NewMergeCommand() *cobra.Command {
	var (
		output string
		minify bool
	)

	cmd := &cobra.Command{
		Use:   "merge <file1> <file2> ...",
		Short: "Merge multiple XML documents into one",
		Long: `Merge combines the children of each document's root element into a single
document under the first document's root (attributes and namespace
declarations are preserved from the first root). All documents must share
the same root element name.

Examples:
  xmlx merge part1.xml part2.xml part3.xml > combined.xml
  xmlx merge -o combined.xml *.xml`,
		Args: cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			start := time.Now()
			var inputs []*models.XMLDocument
			for _, path := range args {
				data, err := os.ReadFile(path)
				if err != nil {
					return fmt.Errorf("failed to read %s: %w", path, err)
				}
				doc, err := parser.NewDefaultParser().Parse(bytes.NewReader(data))
				if err != nil {
					return fmt.Errorf("failed to parse %s: %w", path, err)
				}
				inputs = append(inputs, doc)
			}

			merged, err := merge.Merge(inputs)
			if err != nil {
				return err
			}
			out, err := serializer.Serialize(merged.Root, serializer.Options{
				Indent:      indentFor(minify),
				SortAttrs:   true,
				Declaration: true,
				Version:     merged.Version,
				Encoding:    merged.Encoding,
			})
			if err != nil {
				return err
			}
			if werr := writeOutput(cmd, append(out, '\n'), output); werr != nil {
				return werr
			}
			summaryf(cmd, "merged %s files (%s elements) in %s", ux.Count(len(inputs)), ux.Count(len(merged.Root.Children)), ux.Cyan(ux.Duration(time.Since(start))))
			return nil
		},
	}

	cmd.Flags().StringVarP(&output, "output", "o", "", "Output file (default: stdout)")
	cmd.Flags().BoolVar(&minify, "minify", false, "Minified output")
	return cmd
}
