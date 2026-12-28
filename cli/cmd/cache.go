package cmd

import (
	"errors"
	"fmt"

	"github.com/JacobEscoto/lazycanvas/internal/printing"
	"github.com/spf13/cobra"
)

var cacheCmd = &cobra.Command{
	Use:   "cache",
	Short: "Manage the local LazyCanvas cache",
	Long:  `Inspect or clear caches Canvas LMS responses stored on disk for the configured instance.`,
}

var cacheClearCmd = &cobra.Command{
	Use:   "clear",
	Short: "Delete all cached Canvas responses",
	Long:  `Remove the local cache directory for your configured Canvas LMS instance so the next command fetches fresh data.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newCanvasClient()
		if err != nil {
			return fmt.Errorf("error creating the client: %w", err)
		}
		if client.Store() == nil {
			return errors.New("local cache is unavailable")
		}
		if err := client.ClearCache(); err != nil {
			return fmt.Errorf("failed to clear cache: %w", err)
		}
		if wantsJSON(cmd) {
			return printing.JSON(cmd.OutOrStdout(), map[string]any{
				"cleared": true,
				"message": "Cache cleared successfully.",
			})
		}

		return printing.SuccessMessage(cmd.OutOrStdout(), "Cache cleared successfully.")
	},
}

func init() {
	cacheCmd.AddCommand(cacheClearCmd)
	rootCmd.AddCommand(cacheCmd)
}
