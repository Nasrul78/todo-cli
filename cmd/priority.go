package cmd

import (
	"fmt"
	"strconv"

	"github.com/nasrul78/todo-cli/internal/todo"
	"github.com/nasrul78/todo-cli/internal/utils"
	"github.com/nasrul78/todo-cli/ui"
	"github.com/spf13/cobra"
)

var priorityCmd = &cobra.Command{
	Use:     "priority <id> <1|2|3>",
	Aliases: []string{"p"},
	Short:   "Set task priority (1=high 2=med 3=low)",
	Long:    `Update the priority level of a task using 1 (high), 2 (medium), or 3 (low).`,
	Args:    cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("invalid task ID: %s", args[0])
		}

		p, err := strconv.Atoi(args[1])
		if err != nil || p < 1 || p > 3 {
			return fmt.Errorf("priority must be 1 (high), 2 (medium), or 3 (low)")
		}

		s, todos, err := utils.LoadStore()
		if err != nil {
			return err
		}

		i, t := utils.FindByID(todos, id)
		if t == nil {
			return fmt.Errorf("task #%d not found", id)
		}

		todos[i].SetPriority(todo.Priority(p))

		if err := s.Save(todos); err != nil {
			return err
		}

		ui.RenderSuccess(fmt.Sprintf("Task #%d priority set to %s", id, todo.Priority(p).String()))
		return nil
	},
}
