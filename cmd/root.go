package cmd

import (
	"fmt"
	"os"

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
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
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
