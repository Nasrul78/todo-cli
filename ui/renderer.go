package ui

import (
	"fmt"
	"strings"
	"time"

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

	for _, t := range todos {
		fmt.Println(RenderTodo(t))
	}
}

func RenderTodo(t todo.Todo) string {
	var sb strings.Builder

	sb.WriteString(IDStyle.Render(fmt.Sprintf("#%d", t.ID)))

	badge := statusBadge[t.Status]
	sb.WriteString(" " + StatusStyle(int(t.Status)).Render(badge) + " ")

	PriorityDot := PriorityStyle(int(t.Priority)).Render("●")
	sb.WriteString(PriorityDot + " ")

	switch t.Status {
	case todo.StatusDone:
		sb.WriteString(DoneStyle.Render(t.Task))
	case todo.StatusOngoing:
		sb.WriteString(OngoingStyle.Render(t.Task))
	default:
		sb.WriteString(TodoStyle.Render(t.Task))
	}

	if t.DueDate != nil {
		sb.WriteString(DueDateStyle.Render(" ⏰ " + formatDueDate(*t.DueDate)))
	}

	return sb.String()
}

func RenderSuccess(msg string) {
	fmt.Println(SuccessStyle.Render("✓ " + msg))
}

func RenderError(msg string) {
	fmt.Println(ErrorStyle.Render("✗ " + msg))
}

func RenderStats(total, todo_, ongoing, done int) {
	pct := 0
	if total > 0 {
		pct = (done * 100) / total
	}

	fmt.Println(HeaderStyle.Render(" Stats"))
	fmt.Printf("  %s  total\n", TodoStyle.Render(fmt.Sprintf("%d", total)))
	fmt.Printf("  %s  todo\n", TodoStyle.Render(fmt.Sprintf("%d", todo_)))
	fmt.Printf("  %s  ongoing\n", OngoingStyle.Render(fmt.Sprintf("%d", ongoing)))
	fmt.Printf("  %s  done\n", DoneStyle.Render(fmt.Sprintf("%d", done)))
	fmt.Printf("  %s  complete\n", PriorityStyle(1).Render(fmt.Sprintf("%d%%", pct)))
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
