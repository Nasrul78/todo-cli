package cli

import (
	"github.com/nasrul78/todo-cli/internal/todo"
	"github.com/nasrul78/todo-cli/internal/utils"
	"github.com/nasrul78/todo-cli/ui"
	"github.com/spf13/cobra"
)

var listStatus string

var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List all tasks",
	Long:    `List all tasks in the todo list.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		_, todos, err := utils.LoadStore()
		if err != nil {
			return err
		}

		if listStatus != "" {
			filtered := []todo.Todo{}
			for _, t := range todos {
				if t.Status.String() == listStatus {
					filtered = append(filtered, t)
				}
			}
			todos = filtered
		}

		ui.RenderTodos(todos)
		return nil
	},
}

func init() {
	listCmd.Flags().StringVarP(&listStatus, "status", "s", "", "Filter by status: todo, ongoing, done")
}
