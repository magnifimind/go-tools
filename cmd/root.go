package cmd

import (
	"fmt"

	"github.com/magnifimind/go-utilities/gt/cmd/find"
	"github.com/spf13/cobra"
)

// Version is the application version, set by main
var Version string

var rootCmd = &cobra.Command{
	Use:   "gt",
	Short: "Go Tools - A command-line utility for common development tasks",
	Long: `gt (Go Tools) is a CLI utility that provides common development tasks
with smart ignore pattern support.

It respects ignore patterns defined in:
  - ~/.gt (global ignore patterns)
  - ./.gt (local ignore patterns in current directory)

Patterns follow .gitignore syntax:
  - Lines starting with # are comments
  - Blank lines are ignored
  - ! negates a pattern
  - / at end matches directories only
  - ** matches any number of directories
  - * matches any characters except /
  - ? matches any single character`,
	Version: Version,
}

// Execute runs the root command
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// Add subcommands
	rootCmd.AddCommand(find.Cmd)
	rootCmd.AddCommand(versionCmd)
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("gt version %s\n", Version)
	},
}
