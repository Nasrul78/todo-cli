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
- Add, delete, and list todos
- Mark todos as complete
- Set priority levels
- Filter todos by status and priority
- Persistent storage across sessions

Usage:
  todo [command]

Commands:
  add         Add a new task
  list        List all tasks
  edit        Edit a task
  remove      Remove a task
  status      Set status for a task
  priority    Set priority for a task
  version     Print version information
  help        Help about any command

Flags:
  -h, --help   help for todo`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand()
}
