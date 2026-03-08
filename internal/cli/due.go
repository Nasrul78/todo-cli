package cli

import (
	"fmt"
	"strconv"
	"time"

	"github.com/nasrul78/todo-cli/internal/utils"
	"github.com/nasrul78/todo-cli/ui"
	"github.com/spf13/cobra"
)

var dueCmd = &cobra.Command{
	Use:     "due <id> <YYYY-MM-DD>",
	Aliases: []string{"d"},
	Short:   "Set a due date on a task",
	Long:    `Assign or update a deadline for a task using the YYYY-MM-DD format.`,
	Args:    cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("invalid task ID: %s", args[0])
		}

		date, err := time.Parse("2006-01-02", args[1])
		if err != nil {
			return fmt.Errorf("invalid date format, use YYYY-MM-DD")
		}

		s, todos, err := utils.LoadStore()
		if err != nil {
			return err
		}

		i, t := utils.FindByID(todos, id)
		if t == nil {
			return fmt.Errorf("task #%d not found", id)
		}

		t.SetDueDate(&date)
		todos[i] = *t

		if err := s.Save(todos); err != nil {
			return err
		}

		ui.RenderSuccess(fmt.Sprintf("Task #%d due date set to %s", id, date.Format("Jan 2, 2006")))
		return nil
	},
}
