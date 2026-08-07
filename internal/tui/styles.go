package tui

import (
	"github.com/charmbracelet/lipgloss"
)

// color palette — readable on light and dark terminals.
var (
	accent  = lipgloss.Color("39") // bright blue
	accent2 = lipgloss.Color("45") // lighter blue
	green   = lipgloss.Color("42")
	yellow  = lipgloss.Color("228")
	red     = lipgloss.Color("203")
	gray    = lipgloss.Color("243")
	white   = lipgloss.Color("255")

	// Styled boxes.
	headerStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("27")).
			Foreground(white).
			Bold(true).
			Padding(0, 1)
	statusStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("236")).
			Foreground(lipgloss.Color("252")).
			Padding(0, 1)
	modeStyle = lipgloss.NewStyle().
			Background(accent).
			Foreground(lipgloss.Color("0")).
			Bold(true).
			Padding(0, 1)
	queryStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("235")).
			Foreground(white).
			Padding(0, 1)

	treeBox = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(accent).
		BorderTop(true).BorderBottom(true).BorderLeft(true).BorderRight(true).
		Padding(0, 1)
	inspectorBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(green).
			BorderTop(true).BorderBottom(true).BorderLeft(true).BorderRight(true).
			Padding(0, 1)
	helpBox = lipgloss.NewStyle().
		Border(lipgloss.DoubleBorder()).
		BorderForeground(accent2).
		Padding(1, 3).
		Width(52)
	diffBox = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(red).
		BorderTop(true).BorderBottom(true).BorderLeft(true).BorderRight(true).
		Padding(0, 1)
	pickerBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(yellow).
			BorderTop(true).BorderBottom(true).BorderLeft(true).BorderRight(true).
			Padding(0, 1)

	// Text styles.
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(white)
	elemStyle  = lipgloss.NewStyle().Bold(true).Foreground(accent2)
	attrStyle  = lipgloss.NewStyle().Foreground(green)
	textStyle  = lipgloss.NewStyle().Foreground(yellow)
	dimStyle   = lipgloss.NewStyle().Foreground(gray)
	selStyle   = lipgloss.NewStyle().Background(lipgloss.Color("24")).Foreground(white).Bold(true)
	matchStyle = lipgloss.NewStyle().Foreground(red).Bold(true)
	labelStyle = lipgloss.NewStyle().Foreground(gray).Bold(true)
	errStyle   = lipgloss.NewStyle().Foreground(red)
	keyStyle   = lipgloss.NewStyle().Foreground(accent2).Bold(true)

	diffAdd = lipgloss.NewStyle().Foreground(green)
	diffDel = lipgloss.NewStyle().Foreground(red)
)
