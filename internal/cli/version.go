package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

const version = "1.0"

var versionCmd = &cobra.Command{
	Use:     "version",
	Aliases: []string{"v"},
	Short:   "Print the todo-cli version",
	Long:    `All software has versions. This one does too!`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("todo-cli v%s\n", version)
	},
}
