package commands

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/xmlx/xmlx/internal/validator"
	"github.com/xmlx/xmlx/pkg/models"
)

// NewValidateCommand creates the validate subcommand
func NewValidateCommand() *cobra.Command {
	var strict bool

	cmd := &cobra.Command{
		Use:   "validate [file]",
		Short: "Validate well-formed XML",
		Long: `Validate checks whether XML files are well-formed.
Strict mode adds extra well-formedness checks on top of the
standard ones.

Note: XSD/DTD/RelaxNG schema validation is planned, not yet implemented.

Use cases:
  - Check XML well-formedness
  - Pre-flight validation before processing
  - Integration with CI/CD pipelines
  - Batch validation of XML files

Examples:
  xmlx validate input.xml
  xmlx validate --strict input.xml
  cat input.xml | xmlx validate
  find . -name "*.xml" -exec xmlx validate {} \;`,

		RunE: func(cmd *cobra.Command, args []string) error {
			var inputFile string
			if len(args) > 0 {
				inputFile = args[0]
			}

			opts := models.ValidateOptions{
				Strict: strict,
			}

			v := validator.NewValidator(opts)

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

			// Validate
			if strict {
				result := v.ValidateStrict(input)
				if !result.Valid {
					return fmt.Errorf("validation failed: %s", strings.Join(result.Errors, "; "))
				}
			} else {
				if err := v.Validate(input); err != nil {
					return err
				}
			}

			if !globalFlags.Quiet {
				e := cmd.ErrOrStderr()
				if !globalFlags.NoColor {
					green := "\x1b[32m"
					reset := "\x1b[0m"
					if inputFile != "" {
						fmt.Fprintf(e, "%s✓ %s is valid XML%s\n", green, inputFile, reset)
					} else {
						fmt.Fprintf(e, "%s✓ Valid XML%s\n", green, reset)
					}
				} else {
					if inputFile != "" {
						fmt.Fprintf(e, "✓ %s is valid XML\n", inputFile)
					} else {
						fmt.Fprintf(e, "✓ Valid XML\n")
					}
				}
			}

			return nil
		},
	}

	cmd.Flags().BoolVar(&strict, "strict", false, "Enable strict validation")

	return cmd
}
