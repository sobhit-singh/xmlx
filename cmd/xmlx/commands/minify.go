package commands

import (
	"fmt"
	"io"
	"os"

	"github.com/sobhit-singh/xmlx/internal/formatter"
	"github.com/sobhit-singh/xmlx/pkg/models"
	"github.com/spf13/cobra"
)

// NewMinifyCommand creates the minify subcommand
func NewMinifyCommand() *cobra.Command {
	var output string

	cmd := &cobra.Command{
		Use:   "minify [file]",
		Short: "Remove unnecessary whitespace",
		Long: `Minify removes whitespace-only text (indentation, line breaks)
from XML files while preserving XML correctness. Comments are kept.

Use cases:
  - Reduce XML file size
  - Prepare XML for transmission
  - Reduce storage space
  - Normalize formatting before hashing or comparison

Examples:
  xmlx minify input.xml > output.xml
  xmlx minify -o output.xml input.xml
  cat input.xml | xmlx minify`,

		RunE: func(cmd *cobra.Command, args []string) error {
			var inputFile string
			if len(args) > 0 {
				inputFile = args[0]
			}

			frmt := formatter.NewFormatter(models.FormatOptions{})

			// Open input
			var input *os.File
			var err error
			if inputFile != "" {
				input, err = os.Open(inputFile)
				if err != nil {
					return fmt.Errorf("failed to open input file: %w", err)
				}
				defer input.Close()
			} else {
				input = os.Stdin
			}

			// Prepare output
			var outputFile io.Writer
			if output != "" {
				outF, cerr := os.Create(output)
				if cerr != nil {
					return fmt.Errorf("failed to create output file: %w", cerr)
				}
				defer outF.Close()
				outputFile = outF
			} else {
				outputFile = cmd.OutOrStdout()
			}

			// Minify the XML
			if err := frmt.Minify(input, outputFile); err != nil {
				return fmt.Errorf("minification failed: %w", err)
			}

			if !globalFlags.Quiet && output != "" {
				if !globalFlags.NoColor {
					fmt.Fprintf(os.Stderr, "\x1b[32m✓ Minified: %s\x1b[0m\n", output)
				} else {
					fmt.Fprintf(os.Stderr, "Minified: %s\n", output)
				}
			}

			return nil
		},
	}

	cmd.Flags().StringVarP(&output, "output", "o", "", "Output file (default: stdout)")

	return cmd
}
