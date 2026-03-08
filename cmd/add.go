package cmd

import (
	"fmt"
	"strings"
	"time"

	"github.com/nasrul78/todo-cli/internal/store"
	"github.com/nasrul78/todo-cli/internal/todo"
	"github.com/nasrul78/todo-cli/ui"
	"github.com/spf13/cobra"
)

var (
	addPriority int
	addDueDate  string
)

var addCmd = &cobra.Command{
	Use:     "add <task> [priority] [due_date]",
	Aliases: []string{"a"},
	Short:   "Add a new task",
	Long:    `Add a new task to the todo list.`,
	Args:    cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := store.New()
		if err != nil {
			return err
		}

		todos, err := s.Load()
		if err != nil {
			return err
		}

		task := strings.Join(args[0:], " ")
		t := todo.New(s.NextID(todos), task)

		if addPriority >= 1 && addPriority <= 3 {
			t.SetPriority(todo.Priority(addPriority))
		}

		if addDueDate != "" {
			date, err := time.Parse("2006-01-02", addDueDate)
			if err != nil {
				ui.RenderError("Invalid date format, use YYYY-MM-DD")
				return nil
			}
			t.SetDueDate(&date)
		}

		todos = append(todos, *t)

		if err := s.Save(todos); err != nil {
			return err
		}

		ui.RenderSuccess(fmt.Sprintf("Added task #%d: %s", t.ID, t.Task))
		return nil
	},
}

func init() {
	addCmd.Flags().IntVarP(&addPriority, "priority", "p", 2, "Priority: 1=high 2=med 3=low")
	addCmd.Flags().StringVarP(&addDueDate, "due", "d", "", "Due date (YYYY-MM-DD)")
}
