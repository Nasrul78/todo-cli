package cmd

import (
	"fmt"
	"strconv"

	"github.com/nasrul78/todo-cli/internal/store"
	"github.com/nasrul78/todo-cli/internal/todo"
	"github.com/nasrul78/todo-cli/ui"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:     "status <id> <todo|ongoing|done>",
	Aliases: []string{"st"},
	Short:   "Update a task's status",
	Args:    cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.Atoi(args[0])
		if err != nil {
			ui.RenderError("Invalid ID")
			return nil
		}

		status, err := todo.ParseStatus(args[1])
		if err != nil {
			ui.RenderError(err.Error())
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

		todos[i].Status = status

		if err := s.Save(todos); err != nil {
			return err
		}

		ui.RenderSuccess(fmt.Sprintf("Task #%d status updated to %s", id, status.String()))
		return nil
	},
}
