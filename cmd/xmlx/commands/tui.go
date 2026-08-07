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
	cmd := &cobra.Command{
		Use:   "tui [file]",
		Short: "Interactively explore an XML document",
		Long: `Launch an interactive terminal explorer for an XML document.

The tree view supports vim-style navigation:
  j/k          move up/down
  h/l          collapse/expand the selected element
  g/G          jump to top/bottom
  /            open the live XPath query bar (Enter or Esc to close)
  q/Ctrl+C     quit

The right-hand pane shows the selected element's attributes and text.
XPath results update as you type.

This command requires a terminal; it reads from stdin when no file is given.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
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
	return cmd
}
