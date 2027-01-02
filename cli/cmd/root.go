package cmd

import (
	"errors"
	"fmt"

	"github.com/JacobEscoto/lazycanvas/internal/cache"
	"github.com/JacobEscoto/lazycanvas/internal/canvas"
	"github.com/JacobEscoto/lazycanvas/internal/config"
	"github.com/JacobEscoto/lazycanvas/internal/updater"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "lzc",
	Short: "LazyCanvas is a fast CLI for organizing your studies with Canvas LMS.",
	Long: `LazyCanvas helps you get organized and boost your productivity in your studies using Canvas LMS.
Manage your local configuration, inspect active courses, and track upcoming assignments without leaving your shell.`,
	Version:      updater.Version,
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
		return errors.New("no configuration file found; run 'lzc config init' to create one")
	}
	return nil
}

// newCanvasClient validates the local configuration and returns a Canvas API
// client wrapped with the local JSON cache. If the cache directory cannot be
// initialized, caching is disabled gracefully instead of failing the command.
func newCanvasClient() (*canvas.CachedClient, error) {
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
	store, err := cache.New(cfg.InstituteURL)
	if err != nil {
		store = nil
	}
	return canvas.NewCachedClient(client, store), nil
}

// wantsJSON reports whether the persistent --json flag is enabled for the command.
func wantsJSON(cmd *cobra.Command) bool {
	jsonOut, err := cmd.Flags().GetBool("json")
	return err == nil && jsonOut
}

// wantsRefresh reports whether the persistent --refresh flag is enabled for the command.
func wantsRefresh(cmd *cobra.Command) bool {
	refresh, err := cmd.Flags().GetBool("refresh")
	return err == nil && refresh
}

func init() {
	rootCmd.PersistentFlags().Bool("json", false, "Output raw JSON instead of formatted tables")
	rootCmd.PersistentFlags().Bool("refresh", false, "Bypass the local cache and fetch fresh data from Canvas")
}
