package commands

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/sobhit-singh/xmlx/internal/diff"
	"github.com/sobhit-singh/xmlx/internal/parser"
	"github.com/sobhit-singh/xmlx/internal/ux"
	"github.com/spf13/cobra"
)

// NewDiffCommand creates the diff subcommand
func NewDiffCommand() *cobra.Command {
	var (
		ignoreWhitespace bool
		ignoreComments   bool
		outputFormat     string
	)

	cmd := &cobra.Command{
		Use:   "diff <file1> <file2>",
		Short: "Compare XML files semantically",
		Long: `Diff compares two XML files semantically.

Comparison is done on a canonical, formatting-insensitive form of each
document: attributes are sorted, whitespace-only text is ignored, and
indentation is regenerated from structure. Differences in the original
file formatting therefore never produce output.

Options:
  --ignore-whitespace   also trim leading/trailing whitespace in text
  --ignore-comments     ignore comment differences

Formats:
  unified       standard diff -u output (default)
  side-by-side  two-column view
  json          machine-readable list of changes

Examples:
  xmlx diff file1.xml file2.xml
  xmlx diff --ignore-whitespace file1.xml file2.xml
  xmlx diff --format json file1.xml file2.xml
  xmlx diff --format side-by-side file1.xml file2.xml`,

		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			start := time.Now()
			left := args[0]
			right := args[1]

			p := parser.NewDefaultParser()
			ldoc, err := p.ParseFile(left)
			if err != nil {
				return fmt.Errorf("failed to parse %s: %w", left, err)
			}
			rdoc, err := p.ParseFile(right)
			if err != nil {
				return fmt.Errorf("failed to parse %s: %w", right, err)
			}

			opts := diff.Options{
				IgnoreWhitespace: ignoreWhitespace,
				IgnoreComments:   ignoreComments,
			}

			switch outputFormat {
			case "unified":
				out, derr := diff.Unified(ldoc, rdoc, opts, left, right)
				if derr != nil {
					return derr
				}
				if out != "" {
					fmt.Fprint(cmd.OutOrStdout(), out)
					summaryf(cmd, "%s in %s", ux.Yellow("files differ"), ux.Cyan(ux.Duration(time.Since(start))))
				} else {
					summaryf(cmd, "%s in %s", ux.Green("files are identical"), ux.Cyan(ux.Duration(time.Since(start))))
				}
			case "side-by-side":
				out, derr := diff.SideBySide(ldoc, rdoc, opts, 40)
				if derr != nil {
					return derr
				}
				if strings.TrimSpace(out) != "" {
					fmt.Fprint(cmd.OutOrStdout(), out)
					summaryf(cmd, "%s in %s", ux.Yellow("files differ"), ux.Cyan(ux.Duration(time.Since(start))))
				} else {
					summaryf(cmd, "%s in %s", ux.Green("files are identical"), ux.Cyan(ux.Duration(time.Since(start))))
				}
			case "json":
				changes, derr := diff.Changes(ldoc, rdoc, opts)
				if derr != nil {
					return derr
				}
				enc, merr := json.MarshalIndent(changes, "", "  ")
				if merr != nil {
					return fmt.Errorf("failed to marshal JSON: %w", merr)
				}
				fmt.Fprintln(cmd.OutOrStdout(), string(enc))
				added, removed := countChanges(changes)
				summaryf(cmd, "%s lines changed (+%s, -%s) in %s",
					ux.Count(len(changes)),
					ux.Green(ux.Count(added)),
					ux.Red(ux.Count(removed)),
					ux.Cyan(ux.Duration(time.Since(start))))
			default:
				return fmt.Errorf("unsupported format %q (use unified, side-by-side or json)", outputFormat)
			}

			return nil
		},
	}

	cmd.Flags().BoolVar(&ignoreWhitespace, "ignore-whitespace", false, "Trim whitespace in text before comparing")
	cmd.Flags().BoolVar(&ignoreComments, "ignore-comments", false, "Ignore comment differences")
	cmd.Flags().StringVar(&outputFormat, "format", "unified", "Output format: unified, side-by-side, json")

	return cmd
}

// countChanges splits changes into added and removed line counts.
func countChanges(changes []diff.Change) (added, removed int) {
	for _, c := range changes {
		switch c.Op {
		case "insert":
			added++
		case "delete":
			removed++
		case "replace":
			added++
			removed++
		}
	}
	return added, removed
}
