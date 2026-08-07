package commands

import (
	"fmt"
	"os"

	"github.com/sobhit-singh/xmlx/internal/executor"
	"github.com/sobhit-singh/xmlx/internal/output"
	"github.com/sobhit-singh/xmlx/pkg/models"
	"github.com/spf13/cobra"
)

// NewStatsCommand creates the stats subcommand
func NewStatsCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stats [file]",
		Short: "Display XML statistics",
		Long: `Stats displays comprehensive statistics about XML files including:
  - File size
  - Encoding (from the XML declaration)
  - Node count
  - Attribute count
  - Namespace declarations
  - Comment count
  - CDATA sections
  - Processing instructions
  - Maximum depth
  - Parse time

Use cases:
  - Profile XML documents
  - Understand document structure
  - Benchmark parsing performance
  - Monitor file sizes

Examples:
  xmlx stats input.xml
  xmlx stats --json input.xml
  cat input.xml | xmlx stats`,

		RunE: func(cmd *cobra.Command, args []string) error {
			var inputFile string
			if len(args) > 0 {
				inputFile = args[0]
			}

			exec := executor.NewExecutor()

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

			// Get stats
			stats, err := exec.GetStats(input)
			if err != nil {
				return fmt.Errorf("failed to get stats: %w", err)
			}

			// Render output
			outputConfig := &models.Output{
				Writer:       cmd.OutOrStdout(),
				Format:       "text",
				ColorEnabled: !globalFlags.NoColor,
				Quiet:        globalFlags.Quiet,
				Verbose:      globalFlags.Verbose,
				Debug:        globalFlags.Debug,
				JSONIndent:   2,
			}

			if globalFlags.JSONOut {
				outputConfig.Format = "json"
			}

			renderer := output.NewRenderer(outputConfig)
			return renderer.RenderStats(stats)
		},
	}

	return cmd
}
