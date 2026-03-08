// package cli implements the CLI commands.
package cli

import (
	"os"

	"github.com/nasrul78/todo-cli/ui"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "todo",
	Short: "A fast, minimal todo CLI for developers",
	Long: `
A fast, minimal todo CLI for developers.

Features:
- Add, edit, delete, and list todos
- Set tasks to different statuses (todo, ongoing, done)
- Set tasks to different priorities (high, medium, low)
- Set due dates for tasks
- Persistent storage across sessions`,
	SilenceErrors: true,
	SilenceUsage:  true,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		ui.RenderError(err.Error())
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(
		addCmd,
		dueCmd,
		editCmd,
		listCmd,
		priorityCmd,
		removeCmd,
		statusCmd,
		versionCmd,
	)
}
