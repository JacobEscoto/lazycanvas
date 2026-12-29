package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/JacobEscoto/lazycanvas/internal/printing"
	"github.com/JacobEscoto/lazycanvas/internal/updater"
	"github.com/spf13/cobra"
)

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Check for newer LazyCanvas releases",
	Long: `Checks GitHub Releases for a newer version of LazyCanvas.
Results are cached for 24 hours unless --refresh is set.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()

		info, err := updater.Check(ctx, wantsRefresh(cmd))
		if err != nil {
			return fmt.Errorf("failed to check for updates: %w", err)
		}

		if wantsJSON(cmd) {
			return printing.JSON(cmd.OutOrStdout(), info)
		}

		out := cmd.OutOrStdout()
		if info.UpdateAvailable {
			return printing.InfoMessage(out, fmt.Sprintf(
				"Update available: %s -> %s\nDownload: %s\n",
				info.CurrentVersion,
				info.LatestVersion,
				info.ReleaseURL,
			))
		}

		return printing.InfoMessage(out, fmt.Sprintf("LazyCanvas is up to date (%s).\n", info.CurrentVersion))
	},
}

func init() {
	rootCmd.AddCommand(updateCmd)
}
