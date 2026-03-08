package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/nasrul78/todo-cli/internal/store"
	"github.com/nasrul78/todo-cli/ui"
	"github.com/spf13/cobra"
)

var editCmd = &cobra.Command{
	Use:     "edit <id> <new description>",
	Aliases: []string{"e"},
	Short:   "Edit a task's description",
	Args:    cobra.MinimumNArgs(2),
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

		newDescription := strings.Join(args[1:], " ")
		todos[i].Edit(newDescription)

		if err := s.Save(todos); err != nil {
			return err
		}

		ui.RenderSuccess(fmt.Sprintf("Task #%d description updated to %s", id, newDescription))
		return nil
	},
}
