package commands

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"github.com/sobhit-singh/xmlx/internal/parser"
	"github.com/sobhit-singh/xmlx/internal/tui"
)

// NewTUICommand creates the interactive XML explorer command.
func NewTUICommand() *cobra.Command {
	var diffMode bool

	cmd := &cobra.Command{
		Use:   "tui [file]",
		Short: "Interactively explore an XML document",
		Long: `Launch an interactive terminal explorer for an XML document.

The tree view supports vim-style navigation:
  j/k          move up/down
  h/l          collapse/expand the selected element
  g/G          jump to top/bottom
  /            open the live XPath query bar (Enter or Esc to close)
  n            search within the document
  o            open another XML file from the current directory
  q/Ctrl+C     quit

The right-hand pane shows the selected element's attributes and text.
XPath results update as you type.

With --diff, two files are compared side by side instead:
  j/k          move up/down
  n/N          jump to next/previous change
  g/G          jump to top/bottom
  q/Ctrl+C     quit

This command requires a terminal; it reads from stdin when no file is given.`,
		Args: func(_ *cobra.Command, args []string) error {
			if diffMode {
				if len(args) != 2 {
					return fmt.Errorf("tui --diff requires exactly two files")
				}
				return nil
			}
			if len(args) > 1 {
				return fmt.Errorf("accepts at most 1 argument")
			}
			return nil
		},
		RunE: func(_ *cobra.Command, args []string) error {
			if diffMode {
				return runDiffTUI(args[0], args[1])
			}
			var input *os.File
			name := "stdin"
			if len(args) > 0 {
				f, err := os.Open(args[0])
				if err != nil {
					return fmt.Errorf("failed to open input file: %w", err)
				}
				defer f.Close()
				input = f
				name = args[0]
			} else {
				input = os.Stdin
			}

			doc, err := parser.NewDefaultParser().Parse(input)
			if err != nil {
				return fmt.Errorf("failed to parse input: %w", err)
			}

			program := tea.NewProgram(tui.NewModel(doc, name), tea.WithInput(os.Stdin), tea.WithOutput(os.Stdout))
			if _, err := program.Run(); err != nil {
				return fmt.Errorf("tui error: %w", err)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&diffMode, "diff", false, "Compare two files side by side (requires exactly two files)")
	return cmd
}

func runDiffTUI(leftPath, rightPath string) error {
	p := parser.NewDefaultParser()
	left, err := p.ParseFile(leftPath)
	if err != nil {
		return fmt.Errorf("failed to parse %s: %w", leftPath, err)
	}
	right, err := p.ParseFile(rightPath)
	if err != nil {
		return fmt.Errorf("failed to parse %s: %w", rightPath, err)
	}
	program := tea.NewProgram(tui.NewDiffModel(left, right, leftPath, rightPath), tea.WithInput(os.Stdin), tea.WithOutput(os.Stdout))
	if _, err := program.Run(); err != nil {
		return fmt.Errorf("tui error: %w", err)
	}
	return nil
}
