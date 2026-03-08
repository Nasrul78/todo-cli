package ui

import "github.com/charmbracelet/lipgloss"

var (
	colorFg      = lipgloss.Color("#c0caf5")
	colorFgDark  = lipgloss.Color("#a9b1d6")
	colorComment = lipgloss.Color("#565f89")
	colorRed     = lipgloss.Color("#f7768e")
	colorOrange  = lipgloss.Color("#ff9e64")
	colorYellow  = lipgloss.Color("#e0af68")
	colorGreen   = lipgloss.Color("#9ece6a")
	colorTeal    = lipgloss.Color("#73daca")
	colorCyan    = lipgloss.Color("#7dcfff")
	colorBlue    = lipgloss.Color("#7aa2f7")
	colorMagenta = lipgloss.Color("#bb9af7")
	colorBorder  = lipgloss.Color("#27a1b9")

	IDStyle = lipgloss.NewStyle().
		Foreground(colorBlue).
		Bold(true).
		Width(4)

	TodoStyle = lipgloss.NewStyle().
			Foreground(colorFg)

	OngoingStyle = lipgloss.NewStyle().
			Foreground(colorCyan).
			Bold(true)

	DoneStyle = lipgloss.NewStyle().
			Foreground(colorComment).
			Strikethrough(true)

	DueDateStyle = lipgloss.NewStyle().
			Foreground(colorOrange).
			PaddingLeft(1)

	MutedStyle = lipgloss.NewStyle().
			Foreground(colorComment).
			Italic(true)

	SuccessStyle = lipgloss.NewStyle().
			Foreground(colorTeal).
			Bold(true)

	ErrorStyle = lipgloss.NewStyle().
			Foreground(colorRed).
			Bold(true)

	HeaderStyle = lipgloss.NewStyle().
			Foreground(colorFgDark).
			Bold(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderBottom(true).
			BorderForeground(colorBorder).
			MarginBottom(1)

	PriorityHighStyle   = lipgloss.NewStyle().Foreground(colorRed).Bold(true)
	PriorityMediumStyle = lipgloss.NewStyle().Foreground(colorYellow)
	PriorityLowStyle    = lipgloss.NewStyle().Foreground(colorGreen)

	StatusTodoStyle    = lipgloss.NewStyle().Foreground(colorComment).Bold(true)
	StatusOngoingStyle = lipgloss.NewStyle().Foreground(colorCyan).Bold(true)
	StatusDoneStyle    = lipgloss.NewStyle().Foreground(colorGreen).Bold(true)
)

func PriorityStyle(p int) lipgloss.Style {
	switch p {
	case 1:
		return PriorityHighStyle
	case 3:
		return PriorityLowStyle
	default:
		return PriorityMediumStyle
	}
}

func StatusStyle(s int) lipgloss.Style {
	switch s {
	case 1:
		return StatusTodoStyle
	case 2:
		return StatusOngoingStyle
	default:
		return StatusDoneStyle
	}
}
