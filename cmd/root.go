package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "task-cli",
	Short: "A CLI tool for managing tasks efficiently",
	Long: `Task-CLI is a command-line interface application designed to help users manage tasks with ease. 
It supports CRUD operations, allowing users to add, update, delete, and mark tasks as in progress or done. 
Users can also list tasks based on their status, such as all tasks, done tasks, not done tasks, and tasks in progress. 
The tasks are stored in a JSON file for persistence across sessions. 
This tool leverages the Cobra library for building the CLI interface and Viper for configuration management.`,
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
