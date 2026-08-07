package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/sobhit-singh/xmlx/internal/parser"
	"github.com/sobhit-singh/xmlx/internal/search"
	"github.com/sobhit-singh/xmlx/internal/ux"
	"github.com/spf13/cobra"
)

// NewSearchCommand creates the search subcommand
func NewSearchCommand() *cobra.Command {
	var (
		searchText      bool
		searchAttrs     bool
		searchNodeNames bool
		recursive       bool
		caseSensitive   bool
		regex           bool
		include         []string
		exclude         []string
	)

	cmd := &cobra.Command{
		Use:   "search <pattern> [file...]",
		Short: "Search XML content",
		Long: `Search looks for patterns in XML documents.

Can search:
  - Element text content
  - Attribute values
  - Element names
  - Using regex patterns

Searches are case-insensitive by default (use --case-sensitive to opt out).
When no file is given, input is read from stdin. Directories can be
searched with --recursive; --include/--exclude globs then filter files.

Examples:
  xmlx search "pattern" input.xml
  xmlx search --attributes "value" input.xml
  xmlx search --node-names "element" input.xml
  xmlx search --regex "^[0-9]+" input.xml
  xmlx search --recursive "pattern" .
  xmlx search --recursive --include "*.xml" --exclude "*test*" "pattern" .`,

		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			start := time.Now()
			pattern := args[0]
			paths := args[1:]

			opts := search.Options{
				Pattern:       pattern,
				Text:          searchText,
				Attrs:         searchAttrs,
				NodeNames:     searchNodeNames,
				CaseSensitive: caseSensitive,
				Regex:         regex,
			}

			var matches []search.Match
			if len(paths) == 0 {
				p := parser.NewDefaultParser()
				doc, err := p.Parse(os.Stdin)
				if err != nil {
					return fmt.Errorf("failed to parse input: %w", err)
				}
				els, err := search.Doc(doc, opts)
				if err != nil {
					return err
				}
				for _, e := range els {
					matches = append(matches, search.Match{Element: e})
				}
			} else {
				var err error
				matches, err = search.Files(paths, opts, recursive, include, exclude)
				if err != nil {
					return err
				}
			}

			multiFile := len(paths) > 1 || recursive

			if globalFlags.JSONOut {
				out := make([]map[string]string, 0, len(matches))
				for _, m := range matches {
					entry := map[string]string{
						"name": m.Element.Name,
						"text": m.Element.Text,
					}
					if multiFile {
						entry["file"] = m.File
					}
					out = append(out, entry)
				}
				enc, merr := json.MarshalIndent(out, "", "  ")
				if merr != nil {
					return fmt.Errorf("failed to marshal JSON: %w", merr)
				}
				fmt.Fprintln(cmd.OutOrStdout(), string(enc))
				return nil
			}

			for i, m := range matches {
				if multiFile {
					fmt.Fprintf(cmd.OutOrStdout(), "%s: ", m.File)
				} else if len(matches) > 1 {
					fmt.Fprintf(cmd.OutOrStdout(), "%s ", ux.Dim(fmt.Sprintf("[%d]", i+1)))
				}
				fmt.Fprintln(cmd.OutOrStdout(), renderElementPreview(m.Element))
			}
			summaryf(cmd, "%s %s in %s", ux.Count(len(matches)), plural(len(matches), "match"), ux.Cyan(ux.Duration(time.Since(start))))
			return nil
		},
	}

	cmd.Flags().BoolVar(&searchText, "text", true, "Search element text (default)")
	cmd.Flags().BoolVar(&searchAttrs, "attributes", false, "Search attribute values")
	cmd.Flags().BoolVar(&searchNodeNames, "node-names", false, "Search element names")
	cmd.Flags().BoolVar(&recursive, "recursive", false, "Search directories recursively")
	cmd.Flags().BoolVar(&caseSensitive, "case-sensitive", false, "Case-sensitive search")
	cmd.Flags().BoolVar(&regex, "regex", false, "Use regex patterns")
	cmd.Flags().StringSliceVar(&include, "include", []string{"*.xml"}, "Include glob patterns (recursive search)")
	cmd.Flags().StringSliceVar(&exclude, "exclude", []string{}, "Exclude glob patterns (recursive search)")

	return cmd
}
