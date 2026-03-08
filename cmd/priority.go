package cmd

import (
	"fmt"
	"strconv"

	"github.com/nasrul78/todo-cli/internal/store"
	"github.com/nasrul78/todo-cli/internal/todo"
	"github.com/nasrul78/todo-cli/ui"
	"github.com/spf13/cobra"
)

var priorityCmd = &cobra.Command{
	Use:     "priority <id> <1|2|3>",
	Aliases: []string{"p"},
	Short:   "Set task priority (1=high 2=med 3=low)",
	Args:    cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.Atoi(args[0])
		if err != nil {
			ui.RenderError("Invalid ID")
			return nil
		}

		p, err := strconv.Atoi(args[1])
		if err != nil || p < 1 || p > 3 {
			ui.RenderError("Priority must be 1, 2, or 3")
			return nil
		}

		s, err := store.New()
		if err != nil {
			return err
		}

		todos, err := s.Load()
		if err != nil {
			return err
		}

		i, t := s.FindByID(todos, id)
		if t == nil {
			ui.RenderError(fmt.Sprintf("Task #%d not found", id))
			return nil
		}

		todos[i].SetPriority(todo.Priority(p))

		if err := s.Save(todos); err != nil {
			return err
		}

		ui.RenderSuccess(fmt.Sprintf("Task #%d priority set to %s", id, todo.Priority(p).String()))
		return nil
	},
}
