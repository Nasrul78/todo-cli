package ui

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/nasrul78/todo-cli/internal/todo"
)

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
		Bold(true)

	TodoStyle = lipgloss.NewStyle().
			Foreground(colorFg)

	OngoingStyle = lipgloss.NewStyle().
			Foreground(colorCyan).
			Bold(true)

	DoneStyle = lipgloss.NewStyle().
			Foreground(colorComment).
			Strikethrough(true)

	DueDateStyle = lipgloss.NewStyle().
			Foreground(colorOrange)

	MutedStyle = lipgloss.NewStyle().
			Foreground(colorComment)

	SuccessStyle = lipgloss.NewStyle().
			Foreground(colorTeal).
			Bold(true)

	ErrorStyle = lipgloss.NewStyle().
			Foreground(colorRed).
			Bold(true)

	TealStyle = lipgloss.NewStyle().
			Foreground(colorTeal).
			Bold(true)

	HeaderStyle = lipgloss.NewStyle().
			Foreground(colorFgDark).
			Bold(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderBottom(true).
			BorderForeground(colorBorder).
			MarginBottom(1)

	ColHeaderStyle = lipgloss.NewStyle().
			Foreground(colorComment).
			Bold(true)

	// cellStyle is a cached base style for table cells to avoid
	// allocating a new lipgloss.Style on every StyleFunc call.
	cellStyle = lipgloss.NewStyle()

	PriorityHighStyle   = lipgloss.NewStyle().Foreground(colorRed).Bold(true)
	PriorityMediumStyle = lipgloss.NewStyle().Foreground(colorYellow)
	PriorityLowStyle    = lipgloss.NewStyle().Foreground(colorGreen)

	StatusTodoStyle    = lipgloss.NewStyle().Foreground(colorComment)
	StatusOngoingStyle = lipgloss.NewStyle().Foreground(colorCyan).Bold(true)
	StatusDoneStyle    = lipgloss.NewStyle().Foreground(colorGreen).Bold(true)
)

// PriorityStyle returns the corresponding color style for a given priority level.
func PriorityStyle(p todo.Priority) lipgloss.Style {
	switch p {
	case todo.PriorityHigh:
		return PriorityHighStyle
	case todo.PriorityLow:
		return PriorityLowStyle
	default:
		return PriorityMediumStyle
	}
}

// StatusStyle returns the corresponding color style for a given status.
func StatusStyle(s todo.Status) lipgloss.Style {
	switch s {
	case todo.StatusOngoing:
		return StatusOngoingStyle
	case todo.StatusDone:
		return StatusDoneStyle
	default:
		return StatusTodoStyle
	}
}
