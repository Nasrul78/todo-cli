package cmd

import (
	"fmt"
	"strings"
	"time"

	"github.com/nasrul78/todo-cli/internal/todo"
	"github.com/nasrul78/todo-cli/internal/utils"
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
		s, todos, err := utils.LoadStore()
		if err != nil {
			return err
		}

		task := strings.Join(args[0:], " ")
		t := todo.New(utils.NextID(todos), task)

		if addPriority >= 1 && addPriority <= 3 {
			t.SetPriority(todo.Priority(addPriority))
		}

		if addDueDate != "" {
			date, err := time.Parse("2006-01-02", addDueDate)
			if err != nil {
				return fmt.Errorf("invalid date format, use YYYY-MM-DD")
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
