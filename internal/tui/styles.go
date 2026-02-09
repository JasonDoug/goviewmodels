package tui

import "github.com/charmbracelet/lipgloss"

var (
	ColorPrimary   = lipgloss.Color("#7D56F4")
	ColorSecondary = lipgloss.Color("#04B575")
	ColorMuted     = lipgloss.Color("#626262")
	ColorWarning   = lipgloss.Color("#FFCC00")
	ColorError     = lipgloss.Color("#FF4444")
	ColorHighlight = lipgloss.Color("#FF79C6")
	ColorWhite     = lipgloss.Color("#FFFFFF")
	ColorDim       = lipgloss.Color("#888888")
	ColorBgSelect  = lipgloss.Color("#3B3B5C")

	StyleHeader = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorPrimary).
			PaddingLeft(1)

	StyleTableHeader = lipgloss.NewStyle().
				Bold(true).
				Foreground(ColorPrimary)

	StyleTableRowSelected = lipgloss.NewStyle().
				Background(ColorBgSelect).
				Foreground(ColorWhite).
				Bold(true)

	StyleTableBase = lipgloss.NewStyle().
			Foreground(ColorWhite)

	StyleStatusBar = lipgloss.NewStyle().
			Foreground(ColorWhite).
			Background(lipgloss.Color("#333355")).
			PaddingLeft(1).
			PaddingRight(1)

	StyleHelp = lipgloss.NewStyle().
			Foreground(ColorMuted)

	StyleDetailBorder = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(ColorPrimary).
				Padding(1, 2)

	StyleDetailKey = lipgloss.NewStyle().
			Foreground(ColorSecondary).
			Bold(true).
			Width(24)

	StyleDetailValue = lipgloss.NewStyle().
				Foreground(ColorWhite)

	StyleDetailSection = lipgloss.NewStyle().
				Bold(true).
				Foreground(ColorHighlight).
				MarginTop(1)

	StyleTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorPrimary).
			Background(lipgloss.Color("#1a1a2e")).
			PaddingLeft(1).
			PaddingRight(1)

	StyleSizeSmall  = lipgloss.NewStyle().Foreground(ColorSecondary)
	StyleSizeMedium = lipgloss.NewStyle().Foreground(ColorWarning)
	StyleSizeLarge  = lipgloss.NewStyle().Foreground(ColorError)

	StyleLinked   = lipgloss.NewStyle().Foreground(ColorSecondary)
	StyleUnlinked = lipgloss.NewStyle().Foreground(ColorDim)
)

// SizeStyle returns a color style based on file size in bytes.
func SizeStyle(sizeBytes int64) lipgloss.Style {
	gb := float64(sizeBytes) / (1024 * 1024 * 1024)
	switch {
	case gb > 20:
		return StyleSizeLarge
	case gb > 5:
		return StyleSizeMedium
	default:
		return StyleSizeSmall
	}
}
