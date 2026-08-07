package commands

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/sobhit-singh/xmlx/internal/formatter"
	"github.com/sobhit-singh/xmlx/internal/ux"
	"github.com/sobhit-singh/xmlx/pkg/models"
	"github.com/spf13/cobra"
)

// NewFormatCommand creates the format subcommand
func NewFormatCommand() *cobra.Command {
	var (
		indentSize int
		useTabs    bool
		inPlace    bool
		output     string
	)

	cmd := &cobra.Command{
		Use:   "format [file]",
		Short: "Pretty print XML",
		Long: `Format pretty prints and indents XML files for better readability.

Use cases:
  - Pretty print minified XML
  - Standardize indentation
  - Prepare XML for code review
  - Convert between tab and space indentation

Examples:
  xmlx format input.xml
  xmlx format -o output.xml input.xml
  xmlx format -i input.xml  # format in-place
  cat input.xml | xmlx format
  xmlx format --indent 4 input.xml`,

		RunE: func(cmd *cobra.Command, args []string) error {
			start := time.Now()
			var inputFile string
			if len(args) > 0 {
				inputFile = args[0]
			}

			opts := models.FormatOptions{
				IndentSize:       indentSize,
				UseSpaces:        !useTabs,
				PreserveEncoding: true,
			}

			fr := formatter.NewFormatter(opts)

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
			var tmpFile *os.File
			switch {
			case inPlace:
				if inputFile == "" {
					return fmt.Errorf("cannot use --in-place with stdin")
				}
				// Format to temp file, then swap
				tmpFile, err = os.CreateTemp("", "xmlx-format-*")
				if err != nil {
					return fmt.Errorf("failed to create temp file: %w", err)
				}
				defer tmpFile.Close()
				outputFile = tmpFile
			case output != "":
				outF, cerr := os.Create(output)
				if cerr != nil {
					return fmt.Errorf("failed to create output file: %w", cerr)
				}
				defer outF.Close()
				outputFile = outF
			default:
				outputFile = cmd.OutOrStdout()
			}

			// Format the XML
			cw := &countingWriter{w: outputFile}
			if err := fr.Format(input, cw); err != nil {
				return fmt.Errorf("formatting failed: %w", err)
			}

			// If in-place, swap files
			if inPlace && inputFile != "" {
				// Release the input handle first: on Windows an open file
				// cannot be removed or renamed over.
				if err := input.Close(); err != nil {
					return fmt.Errorf("failed to close input file: %w", err)
				}
				tmpPath := tmpFile.Name()
				if err := tmpFile.Close(); err != nil {
					return fmt.Errorf("failed to close temp file: %w", err)
				}
				if err := replaceFile(tmpPath, inputFile); err != nil {
					return fmt.Errorf("failed to write formatted XML: %w", err)
				}
				okf(cmd, "formatted %s in %s", inputFile, ux.Cyan(ux.Duration(time.Since(start))))
			} else {
				summaryf(cmd, "formatted %s in %s", ux.HumanBytes(cw.n), ux.Cyan(ux.Duration(time.Since(start))))
			}

			return nil
		},
	}

	cmd.Flags().IntVar(&indentSize, "indent", 2, "Number of spaces/tabs for indentation")
	cmd.Flags().BoolVar(&useTabs, "tabs", false, "Use tabs instead of spaces")
	cmd.Flags().BoolVarP(&inPlace, "in-place", "i", false, "Format file in-place")
	cmd.Flags().StringVarP(&output, "output", "o", "", "Output file (default: stdout)")

	return cmd
}
