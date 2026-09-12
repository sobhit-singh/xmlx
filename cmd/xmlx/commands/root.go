package commands

import (
	"bytes"
	"fmt"
	"strings"
	"text/template"

	"github.com/spf13/cobra"

	"github.com/sobhit-singh/xmlx/internal/ux"
)

// GlobalFlags holds global command flags
type GlobalFlags struct {
	Verbose  bool
	Quiet    bool
	NoColor  bool
	JSONOut  bool
	Debug    bool
	LogLevel string
}

var globalFlags GlobalFlags
var Version = "0.1.0"

// NewRootCommand creates the root cobra command
func NewRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:   "xmlx",
		Short: "The Ultimate XML Toolkit",
		Long: `xmlx is a production-grade command-line toolkit for working with XML files.
It's designed to be the equivalent of jq for XML.

Features:
  - Format and minify XML
  - Validate well-formed XML
  - Search and extract data with XPath
  - Compare XML files semantically
  - View XML structure as a tree
  - Generate statistics about XML files
  - And much more!

Examples:
  xmlx format input.xml > output.xml
  xmlx validate input.xml
  xmlx xpath "//element[@attr='value']" input.xml
  cat input.xml | xmlx minify`,
		Version:      Version,
		SilenceUsage: true,
	}

	// Global flags
	root.PersistentFlags().BoolVar(&globalFlags.Verbose, "verbose", false, "Enable verbose output")
	root.PersistentFlags().BoolVar(&globalFlags.Quiet, "quiet", false, "Suppress non-error output")
	root.PersistentFlags().BoolVar(&globalFlags.NoColor, "no-color", false, "Disable colored output")

	// Mirror --no-color into the ux package so ux-styled output (summaries,
	// tree, inspect, stats, help) honors the flag, not just render previews.
	root.PersistentPreRun = func(_ *cobra.Command, _ []string) {
		ux.SetNoColor(globalFlags.NoColor)
	}
	root.PersistentFlags().BoolVar(&globalFlags.JSONOut, "json", false, "Output as JSON")
	root.PersistentFlags().BoolVar(&globalFlags.Debug, "debug", false, "Enable debug output")

	// Add subcommands
	root.AddCommand(NewVersionCommand())
	root.AddCommand(NewFormatCommand())
	root.AddCommand(NewMinifyCommand())
	root.AddCommand(NewValidateCommand())
	root.AddCommand(NewStatsCommand())
	root.AddCommand(NewTreeCommand())
	root.AddCommand(NewXPathCommand())
	root.AddCommand(NewSearchCommand())
	root.AddCommand(NewDiffCommand())
	root.AddCommand(NewInspectCommand())
	root.AddCommand(NewConvertCommand())
	root.AddCommand(NewExtractCommand())
	root.AddCommand(NewSplitCommand())
	root.AddCommand(NewMergeCommand())
	root.AddCommand(NewCleanCommand())
	root.AddCommand(NewTUICommand())

	// Add hidden help command for better UX
	root.AddCommand(newHelpCommand(root))

	// Styled help: render the standard help through the colorizer.
	root.SetHelpFunc(func(cmd *cobra.Command, _ []string) {
		tpl, err := template.New("help").Funcs(helpTemplateFuncs).Parse(cmd.HelpTemplate())
		if err != nil {
			_ = cmd.Help()
			return
		}
		var buf bytes.Buffer
		if err := tpl.Execute(&buf, cmd); err != nil {
			_ = cmd.Help()
			return
		}
		fmt.Fprint(cmd.OutOrStdout(), colorizeHelp(buf.String()))
	})

	return root
}

// helpTemplateFuncs provides the template functions cobra's help template
// relies on (cobra's own func map is unexported).
var helpTemplateFuncs = template.FuncMap{
	"trimTrailingWhitespaces": func(s string) string { return strings.TrimRight(s, " \t\n") },
	"rpad": func(s string, padding int) string {
		if padding <= len(s) {
			return s
		}
		return s + strings.Repeat(" ", padding-len(s))
	},
}

// helpHeaders are the section headers the colorizer bolds.
var helpHeaders = map[string]bool{
	"Usage:":               true,
	"Aliases:":             true,
	"Examples:":            true,
	"Available Commands:":  true,
	"Additional Commands:": true,
	"Flags:":               true,
	"Global Flags:":        true,
	"Help Options:":        true,
	"Inherited Flags:":     true,
	"Long:":                true,
	"Completion Options:":  true,
}

// colorizeHelp bolds section headers and command names in help output.
// The textual structure is preserved, so parsers (gendocs) only need to
// strip ANSI escapes.
func colorizeHelp(s string) string {
	lines := strings.Split(s, "\n")
	inCommands := false
	for i, ln := range lines {
		trimmed := strings.TrimSpace(ln)
		switch {
		case helpHeaders[trimmed]:
			lines[i] = ux.Bold(ux.Cyan(ln))
			inCommands = trimmed == "Available Commands:" || trimmed == "Additional Commands:"
		case inCommands && strings.HasPrefix(ln, "  ") && !strings.HasPrefix(trimmed, "-"):
			// command lines: bold the command name column
			fields := strings.SplitN(ln, " ", 2)
			if len(fields) == 2 {
				lines[i] = ux.Bold(fields[0]) + fields[1]
			}
		}
	}
	return strings.Join(lines, "\n")
}

// NewVersionCommand creates the version subcommand
func NewVersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Show version information",
		Run: func(cmd *cobra.Command, _ []string) {
			fmt.Fprintf(cmd.OutOrStdout(), "xmlx version %s\n", Version)
		},
	}
}

func newHelpCommand(parent *cobra.Command) *cobra.Command {
	return &cobra.Command{
		Use:    "help [command]",
		Short:  "Help about any command",
		Hidden: true,
		Run: func(_ *cobra.Command, args []string) {
			if len(args) > 0 {
				target, _, _ := parent.Find(args)
				if target != nil {
					_ = target.Help()
					return
				}
			}
			_ = parent.Help()
		},
	}
}
