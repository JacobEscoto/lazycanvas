package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/JacobEscoto/lazycanvas/internal/printing"
	"github.com/JacobEscoto/lazycanvas/internal/updater"
	"github.com/spf13/cobra"
)

var updateCheckOnly bool

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Check for and install newer LazyCanvas CLI releases",
	Long: `Checks GitHub Releases for a newer version of lzc, verifies its SHA-256
checksum against SHA256SUMS, and replaces the current binary atomically.
Use --check to only check for updates without installing them.
Results are cached for 24 hours unless --refresh is set.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		checkCtx, checkCancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer checkCancel()

		forceRefresh := wantsRefresh(cmd) || !updateCheckOnly
		info, err := updater.Check(checkCtx, forceRefresh)
		if err != nil {
			return fmt.Errorf("failed to check for updates: %w", err)
		}

		if wantsJSON(cmd) {
			return printing.JSON(cmd.OutOrStdout(), info)
		}

		out := cmd.OutOrStdout()
		if updateCheckOnly || !info.UpdateAvailable {
			if wantsJSON(cmd) {
				return printing.JSON(out, info)
			}
			if info.UpdateAvailable {
				return printing.InfoMessage(out, fmt.Sprintf(
					"Update available: %s -> %s\nDownload: %s\n",
					info.CurrentVersion,
					info.LatestVersion,
					info.ReleaseURL,
				))
			}
			return printing.InfoMessage(out, fmt.Sprintf("LazyCanvas is up to date (%s).\n", info.CurrentVersion))
		}

		if !wantsJSON(cmd) {
			_ = printing.InfoMessage(out, fmt.Sprintf(
				"Downloading update: %s -> %s...",
				info.CurrentVersion,
				info.LatestVersion,
			))
		}

		applyCtx, applyCancel := context.WithTimeout(context.Background(), 2*time.Minute+30*time.Second)
		defer applyCancel()

		result, err := updater.Apply(applyCtx, updater.TargetCLI, nil)
		if err != nil {
			return fmt.Errorf("failed to apply update: %w", err)
		}

		if wantsJSON(cmd) {
			return printing.JSON(out, result)
		}

		return printing.SuccessMessage(out, fmt.Sprintf(
			"Updated lzc: %s -> %s (%s)",
			result.PreviousVersion,
			result.NewVersion,
			result.TargetPath,
		))
	},
}

func init() {
	updateCmd.Flags().BoolVar(&updateCheckOnly, "check", false, "Only check for updates without installing them")
	rootCmd.AddCommand(updateCmd)
}
