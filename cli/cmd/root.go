package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "lazycanvas",
	Short: "LazyCanvas is a fast CLI for organizing your studies with Canvas LMS.",
	Long: `LazyCanvas helps you get organized and boost your productivity in your studies using Canvas LMS.
Manage your local configuration, inspect active courses, and track upcoming assignments without leaving your shell.`,
	Version:      "0.1.0",
	SilenceUsage: true,
}

func Execute() error {
	return rootCmd.Execute()
}
