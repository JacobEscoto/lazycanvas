package cmd

import (
	"context"
	"errors"
	"fmt"

	"github.com/JacobEscoto/lazycanvas/internal/canvas"
	"github.com/JacobEscoto/lazycanvas/internal/printing"
	"github.com/spf13/cobra"
)

var (
	nextDays  int
	nextLimit int
)

var nextCmd = &cobra.Command{
	Use:   "next",
	Short: "Show prioritized next actions",
	Long: `Show unified planner and todo items prioritized by status, due date
proximity, and points possible. Uses the local cache unless --refresh is set.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if nextDays < 0 {
			return errors.New("--days must be zero or greater")
		}
		if nextLimit < 0 {
			return errors.New("--limit must be zero or greater")
		}

		client, err := newCanvasClient()
		if err != nil {
			return fmt.Errorf("error creating the client: %w", err)
		}

		ctx, cancel := context.WithTimeout(context.Background(), canvas.DefaultTimeout)
		defer cancel()

		items, err := client.GetNextActions(ctx, nextDays, wantsRefresh(cmd))
		if err != nil {
			return fmt.Errorf("failed to fetch next actions: %w", err)
		}

		if nextLimit > 0 && len(items) > nextLimit {
			items = items[:nextLimit]
		}

		if wantsJSON(cmd) {
			return printing.JSON(cmd.OutOrStdout(), items)
		}

		return printing.NextActionsTable(cmd.OutOrStdout(), items)
	},
}

func init() {
	nextCmd.Flags().IntVarP(&nextDays, "days", "d", 14, "Include items due within the next N days (0 for all)")
	nextCmd.Flags().IntVarP(&nextLimit, "limit", "l", 0, "Show at most N items (0 for all)")
	rootCmd.AddCommand(nextCmd)
}
