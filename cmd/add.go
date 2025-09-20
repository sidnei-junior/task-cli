package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new task to your task list",
	Long: `The 'add' command allows you to add a new task to your task list. 
You can provide a description and optional metadata for the task. 
This command is part of the task management CLI tool, which helps you efficiently manage your tasks.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("add called")
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}
