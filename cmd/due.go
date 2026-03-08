package cmd

import (
	"fmt"
	"strconv"
	"time"

	"github.com/nasrul78/todo-cli/internal/store"
	"github.com/nasrul78/todo-cli/ui"
	"github.com/spf13/cobra"
)

var dueCmd = &cobra.Command{
	Use:     "due",
	Aliases: []string{"d"},
	Short:   "Set a due date on a task",
	Args:    cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.Atoi(args[0])
		if err != nil {
			ui.RenderError("Invalid ID")
			return nil
		}

		date, err := time.Parse("2006-01-02", args[1])
		if err != nil {
			ui.RenderError("Invalid date format, use YYYY-MM-DD")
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

		t.SetDueDate(&date)
		todos[i] = *t

		if err := s.Save(todos); err != nil {
			return err
		}

		ui.RenderSuccess(fmt.Sprintf("task #%d due date set to %s", t.ID, date.Format("Jan 2, 2006")))
		return nil
	},
}
