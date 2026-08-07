package commands

import (
	"fmt"
	"io"
	"os"

	"log/slog"

	"github.com/sobhit-singh/xmlx/pkg/logger"
	"github.com/sobhit-singh/xmlx/pkg/models"
	"github.com/spf13/cobra"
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
var log *logger.Logger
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
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			// Initialize logger based on flags
			level := slog.LevelInfo
			if globalFlags.Debug {
				level = slog.LevelDebug
			} else if globalFlags.Verbose {
				level = slog.LevelInfo
			} else if globalFlags.Quiet {
				level = slog.LevelError
			}
			log = logger.New(level)
			return nil
		},
	}

	// Global flags
	root.PersistentFlags().BoolVar(&globalFlags.Verbose, "verbose", false, "Enable verbose output")
	root.PersistentFlags().BoolVar(&globalFlags.Quiet, "quiet", false, "Suppress non-error output")
	root.PersistentFlags().BoolVar(&globalFlags.NoColor, "no-color", false, "Disable colored output")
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

	return root
}

// NewVersionCommand creates the version subcommand
func NewVersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Show version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Fprintf(cmd.OutOrStdout(), "xmlx version %s\n", Version)
		},
	}
}

func newHelpCommand(parent *cobra.Command) *cobra.Command {
	return &cobra.Command{
		Use:    "help [command]",
		Short:  "Help about any command",
		Hidden: true,
		Run: func(cmd *cobra.Command, args []string) {
			if len(args) > 0 {
				target, _, _ := parent.Find(args)
				if target != nil {
					target.Help()
					return
				}
			}
			parent.Help()
		},
	}
}

// getLogger returns the global logger
func getLogger() *logger.Logger {
	if log == nil {
		log = logger.New(slog.LevelInfo)
	}
	return log
}

// exitWithError prints an error and exits
func exitWithError(msg string, code int) {
	fmt.Fprintf(os.Stderr, "Error: %s\n", msg)
	os.Exit(code)
}

// openInput returns an io.ReadCloser for a path or stdin when empty
func openInput(path string) (io.ReadCloser, error) {
	if path == "" {
		return io.NopCloser(os.Stdin), nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	return f, nil
}

// buildOutputModel constructs a models.Output from global flags
func buildOutputModel(w io.Writer) *models.Output {
	if w == nil {
		w = os.Stdout
	}
	return &models.Output{
		Writer:       w,
		Format:       "text",
		ColorEnabled: !globalFlags.NoColor,
		Quiet:        globalFlags.Quiet,
		Verbose:      globalFlags.Verbose,
		Debug:        globalFlags.Debug,
		JSONIndent:   2,
	}
}
