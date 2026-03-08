// Package ui handles terminal rendering and styling.
package ui

import (
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/nasrul78/todo-cli/internal/todo"
)

// nowFunc is the time source, overridable in tests for deterministic output.
var nowFunc = time.Now

var statusLabel = map[todo.Status]string{
	todo.StatusToDo:    "○ todo",
	todo.StatusOngoing: "◉ ongoing",
	todo.StatusDone:    "● done",
}

var priorityLabel = map[todo.Priority]string{
	todo.PriorityLow:    "↓ low",
	todo.PriorityMedium: "→ med",
	todo.PriorityHigh:   "↑ high",
}

// RenderTodos displays a formatted table of all active and completed tasks.
func RenderTodos(todos []todo.Todo) {
	if len(todos) == 0 {
		fmt.Println(MutedStyle.Render("No tasks found."))
		return
	}

	active, done := partitionByDone(todos)
	counts := countStatuses(todos)

	fmt.Println(HeaderStyle.Render(fmt.Sprintf(
		" %d task(s)   %d todo   %d ongoing   %d done",
		len(todos), counts[todo.StatusToDo],
		counts[todo.StatusOngoing],
		counts[todo.StatusDone],
	)))

	tbl := table.New().
		Border(lipgloss.HiddenBorder()).
		Headers("ID", "ST", "PR", "TASK", "DUE").
		StyleFunc(func(row, col int) lipgloss.Style {
			if row == table.HeaderRow {
				return MutedStyle.PaddingRight(3)
			}
			return cellStyle.PaddingRight(3)
		})

	for _, td := range active {
		tbl.Row(
			IDStyle.Render(fmt.Sprintf("#%d", td.ID)),
			StatusStyle(td.Status).Render(statusLabel[td.Status]),
			PriorityStyle(td.Priority).Render(priorityLabel[td.Priority]),
			colorizeText(td),
			colorizeDue(td),
		)
	}

	if len(active) > 0 && len(done) > 0 {
		tbl.Row(
			MutedStyle.Render("──"),
			MutedStyle.Render("──────────"),
			MutedStyle.Render("────────"),
			MutedStyle.Render("────────────────"),
			MutedStyle.Render("─────────"),
		)
	}

	for _, td := range done {
		tbl.Row(
			MutedStyle.Render(fmt.Sprintf("#%d", td.ID)),
			MutedStyle.Render(statusLabel[td.Status]),
			MutedStyle.Render(priorityLabel[td.Priority]),
			DoneStyle.Render(td.Task),
			MutedStyle.Render(duePlain(td)),
		)
	}

	fmt.Fprintln(os.Stdout, tbl.Render())
}

func partitionByDone(todos []todo.Todo) (active, done []todo.Todo) {
	sorted := make([]todo.Todo, len(todos))
	copy(sorted, todos)
	sort.SliceStable(sorted, func(i, j int) bool {
		return sorted[i].Status < sorted[j].Status
	})

	for _, t := range sorted {
		if t.Status == todo.StatusDone {
			done = append(done, t)
		} else {
			active = append(active, t)
		}
	}
	return
}

func countStatuses(todos []todo.Todo) map[todo.Status]int {
	counts := map[todo.Status]int{}
	for _, t := range todos {
		counts[t.Status]++
	}
	return counts
}

func colorizeText(td todo.Todo) string {
	switch td.Status {
	case todo.StatusOngoing:
		return OngoingStyle.Render(td.Task)
	default:
		return TodoStyle.Render(td.Task)
	}
}

func colorizeDue(td todo.Todo) string {
	if td.DueDate == nil {
		return ""
	}
	return DueDateStyle.Render("⏰ " + formatDueDate(*td.DueDate))
}

func duePlain(td todo.Todo) string {
	if td.DueDate == nil {
		return ""
	}
	return "⏰ " + td.DueDate.Format("Jan 2")
}

// RenderSuccess prints a formatted success message.
func RenderSuccess(msg string) {
	fmt.Println(SuccessStyle.Render("✓ " + msg))
}

// RenderError prints a formatted error message.
func RenderError(msg string) {
	fmt.Println(ErrorStyle.Render("✗ " + msg))
}

// RenderStats displays a summary table of task completion metrics.
func RenderStats(total, todoCount, ongoing, done int) {
	pct := 0
	if total > 0 {
		pct = (done * 100) / total
	}

	tbl := table.New().
		Border(lipgloss.HiddenBorder()).
		StyleFunc(func(row, col int) lipgloss.Style {
			return cellStyle.PaddingRight(2)
		})

	tbl.Row(MutedStyle.Render("total"), TodoStyle.Render(fmt.Sprintf("%d", total)))
	tbl.Row(MutedStyle.Render("todo"), StatusTodoStyle.Render(fmt.Sprintf("%d", todoCount)))
	tbl.Row(MutedStyle.Render("ongoing"), StatusOngoingStyle.Render(fmt.Sprintf("%d", ongoing)))
	tbl.Row(MutedStyle.Render("done"), StatusDoneStyle.Render(fmt.Sprintf("%d", done)))
	tbl.Row(MutedStyle.Render("complete"), PriorityStyle(todo.PriorityHigh).Render(fmt.Sprintf("%d%%", pct)))

	fmt.Fprintln(os.Stdout, tbl.Render())
}

func formatDueDate(dueDate time.Time) string {
	now := nowFunc()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	due := time.Date(dueDate.Year(), dueDate.Month(), dueDate.Day(), 0, 0, 0, 0, dueDate.Location())
	diff := int(due.Sub(today).Hours() / 24)

	switch {
	case diff < 0:
		return ErrorStyle.Render("overdue")
	case diff == 0:
		return TealStyle.Render("today")
	case diff == 1:
		return "tomorrow"
	default:
		return dueDate.Format("Jan 2")
	}
}
