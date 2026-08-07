package commands

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/sobhit-singh/xmlx/internal/formatter"
	"github.com/sobhit-singh/xmlx/internal/ux"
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
			start := time.Now()
			var inputFile string
			if len(args) > 0 {
				inputFile = args[0]
			}

			var inputSize int64
			frmt := formatter.NewFormatter(models.FormatOptions{})

			// Open input
			var input io.Reader
			if inputFile != "" {
				f, oerr := os.Open(inputFile)
				if oerr != nil {
					return fmt.Errorf("failed to open input file: %w", oerr)
				}
				defer f.Close()
				if st, serr := f.Stat(); serr == nil {
					inputSize = st.Size()
				}
				input = f
			} else {
				data, rerr := io.ReadAll(os.Stdin)
				if rerr != nil {
					return fmt.Errorf("failed to read input: %w", rerr)
				}
				inputSize = int64(len(data))
				input = bytes.NewReader(data)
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
			cw := &countingWriter{w: outputFile}
			if err := frmt.Minify(input, cw); err != nil {
				return fmt.Errorf("minification failed: %w", err)
			}

			elapsed := time.Since(start)
			switch {
			case output != "":
				okf(cmd, "minified %s in %s", output, ux.Cyan(ux.Duration(elapsed)))
			case inputSize > 0 && cw.n < inputSize:
				saved := int64(float64(inputSize-cw.n) / float64(inputSize) * 100)
				summaryf(cmd, "minified %s → %s (-%d%%) in %s",
					ux.HumanBytes(inputSize), ux.Green(ux.HumanBytes(cw.n)), saved, ux.Cyan(ux.Duration(elapsed)))
			default:
				summaryf(cmd, "minified %s in %s", ux.HumanBytes(cw.n), ux.Cyan(ux.Duration(elapsed)))
			}

			return nil
		},
	}

	cmd.Flags().StringVarP(&output, "output", "o", "", "Output file (default: stdout)")

	return cmd
}
