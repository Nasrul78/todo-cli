package cli

import (
	"fmt"
	"strconv"

	"github.com/nasrul78/todo-cli/internal/utils"
	"github.com/nasrul78/todo-cli/ui"
	"github.com/spf13/cobra"
)

var removeCmd = &cobra.Command{
	Use:     "remove <id>",
	Aliases: []string{"rm"},
	Short:   "Delete a task",
	Long:    `Permanently delete a task from the todo list by its ID.`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("invalid task ID: %s", args[0])
		}

		s, todos, err := utils.LoadStore()
		if err != nil {
			return err
		}

		i, t := utils.FindByID(todos, id)
		if t == nil {
			return fmt.Errorf("task #%d not found", id)
		}

		todos = append(todos[:i], todos[i+1:]...)

		if err := s.Save(todos); err != nil {
			return err
		}

		ui.RenderSuccess(fmt.Sprintf("Task #%d successfully deleted", id))
		return nil
	},
}
