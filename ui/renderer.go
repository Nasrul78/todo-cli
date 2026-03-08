package ui

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/nasrul78/todo-cli/internal/todo"
)

var statusBadge = map[todo.Status]string{
	todo.StatusToDo:    "○",
	todo.StatusOngoing: "◉",
	todo.StatusDone:    "●",
}

func RenderTodos(todos []todo.Todo) {
	if len(todos) == 0 {
		fmt.Println(MutedStyle.Render("No tasks found."))
		return
	}

	fmt.Println(HeaderStyle.Render(fmt.Sprintf(" %d task(s)", len(todos))))

	t := table.New().
		Border(lipgloss.HiddenBorder()).
		Headers("ID", "ST", "PR", "TASK", "DUE").
		StyleFunc(func(row, col int) lipgloss.Style {
			if row == 0 {
				return MutedStyle.PaddingRight(1)
			}
			return lipgloss.NewStyle().PaddingRight(1)
		})

	for _, td := range todos {
		t.Row(
			IDStyle.Render(fmt.Sprintf("#%d", td.ID)),
			StatusStyle(int(td.Status)).Render(statusBadge[td.Status]),
			PriorityStyle(int(td.Priority)).Render("●"),
			colorizeText(td),
			colorizeDue(td),
		)
	}

	fmt.Fprintln(os.Stdout, t.Render())
}

func colorizeText(td todo.Todo) string {
	switch td.Status {
	case todo.StatusDone:
		return DoneStyle.Render(td.Task)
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
	due := formatDueDate(*td.DueDate)
	if strings.Contains(due, "overdue") {
		return "⏰ " + due
	}
	return DueDateStyle.Render("⏰ " + due)
}

func RenderSuccess(msg string) {
	fmt.Println(SuccessStyle.Render("✓ " + msg))
}

func RenderError(msg string) {
	fmt.Println(ErrorStyle.Render("✗ " + msg))
}

func RenderStats(total, todoCount, ongoing, done int) {
	pct := 0
	if total > 0 {
		pct = (done * 100) / total
	}

	t := table.New().
		Border(lipgloss.HiddenBorder()).
		StyleFunc(func(row, col int) lipgloss.Style {
			return lipgloss.NewStyle().PaddingRight(1)
		})

	t.Row("total", TodoStyle.Render(fmt.Sprintf("%d", total)))
	t.Row("todo", StatusTodoStyle.Render(fmt.Sprintf("%d", todoCount)))
	t.Row("ongoing", StatusOngoingStyle.Render(fmt.Sprintf("%d", ongoing)))
	t.Row("done", StatusDoneStyle.Render(fmt.Sprintf("%d", done)))
	t.Row("complete", PriorityStyle(1).Render(fmt.Sprintf("%d%%", pct)))

	fmt.Println(HeaderStyle.Render(" Stats"))
	fmt.Fprintln(os.Stdout, t.Render())
}

func formatDueDate(dueDate time.Time) string {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	due := time.Date(dueDate.Year(), dueDate.Month(), dueDate.Day(), 0, 0, 0, 0, dueDate.Location())
	diff := int(due.Sub(today).Hours() / 24)

	switch {
	case diff < 0:
		return ErrorStyle.Render("overdue")
	case diff == 0:
		return "today"
	case diff == 1:
		return "tomorrow"
	default:
		return dueDate.Format("Jan 2")
	}
}
