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

var addCmd = &cobra.Command{
	Use:     "add <task>",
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

		text := strings.Join(args[1:], " ")

		var priority todo.Priority
		if len(args) > 2 {
			p, err := todo.ParsePriority(args[2])
			if err != nil {
				return err
			}
			priority = p
		}

		var dueDate *time.Time
		if len(args) > 3 {
			t, err := time.Parse("2006-01-02", args[3])
			if err != nil {
				return err
			}
			dueDate = &t
		}

		t := todo.New(s.NextID(todos), text, priority, dueDate)
		todos = append(todos, *t)

		if err := s.Save(todos); err != nil {
			return err
		}

		ui.RenderSuccess(fmt.Sprintf("Added task #%d: %s", t.ID, t.Task))
		return nil
	},
}
