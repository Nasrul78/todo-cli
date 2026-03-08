package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/nasrul78/todo-cli/internal/utils"
	"github.com/nasrul78/todo-cli/ui"
	"github.com/spf13/cobra"
)

var editCmd = &cobra.Command{
	Use:     "edit <id> <new description>",
	Aliases: []string{"e"},
	Short:   "Edit a task's description",
	Long:    `Replace the description of an existing task with a new one.`,
	Args:    cobra.MinimumNArgs(2),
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

		newDescription := strings.Join(args[1:], " ")
		todos[i].Edit(newDescription)

		if err := s.Save(todos); err != nil {
			return err
		}

		ui.RenderSuccess(fmt.Sprintf("Task #%d description updated to %s", id, newDescription))
		return nil
	},
}
