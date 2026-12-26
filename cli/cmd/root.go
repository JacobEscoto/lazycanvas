package cmd

import (
	"errors"
	"fmt"

	"github.com/JacobEscoto/lazycanvas/internal/canvas"
	"github.com/JacobEscoto/lazycanvas/internal/config"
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

// requireConfig verifies that the local configuration file exists and returns
// an error if it is missing or cannot be checked.
func requireConfig() error {
	exists, err := config.HasConfig()
	if err != nil {
		return fmt.Errorf("failed to check configuration: %w", err)
	}
	if !exists {
		return errors.New("no configuration file found; run 'lazycanvas config init' to create one")
	}
	return nil
}

// newCanvasClient creates a Canvas LMS client, validating that a configuration exists.
func newCanvasClient() (*canvas.Client, error) {
	err := requireConfig()
	if err != nil {
		return nil, err
	}
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load configuration: %w", err)
	}
	client, err := canvas.NewClient(cfg)
	if err != nil {
		return nil, err
	}
	return client, nil
}

// wantsJSON reports whether the persistent --json flag is enabled for the command.
func wantsJSON(cmd *cobra.Command) bool {
	jsonOut, err := cmd.Flags().GetBool("json")
	return err == nil && jsonOut
}

func init() {
	rootCmd.PersistentFlags().Bool("json", false, "Output raw JSON instead of formatted tables")
}
