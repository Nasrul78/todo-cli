package cmd

import (
	"fmt"
	"strconv"

	"github.com/nasrul78/todo-cli/internal/store"
	"github.com/nasrul78/todo-cli/ui"
	"github.com/spf13/cobra"
)

var removeCmd = &cobra.Command{
	Use:     "remove <id>",
	Aliases: []string{"rm"},
	Short:   "Delete a task",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.Atoi(args[0])
		if err != nil {
			ui.RenderError("Invalid ID")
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

		todos = append(todos[:i], todos[i+1:]...)

		if err := s.Save(todos); err != nil {
			return err
		}

		ui.RenderSuccess(fmt.Sprintf("Task #%d successfully deleted", id))
		return nil
	},
}
