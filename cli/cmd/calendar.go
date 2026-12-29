package cmd

import (
	"context"
	"errors"
	"fmt"

	"github.com/JacobEscoto/lazycanvas/internal/canvas"
	"github.com/JacobEscoto/lazycanvas/internal/printing"
	"github.com/spf13/cobra"
)

var calendarDays int

var calendarCmd = &cobra.Command{
	Use:   "calendar",
	Short: "Show upcoming assignments and events",
	Long: `Show upcoming Canvas LMS deadlines sorted chronologically by due date.
Uses the local cache unless --refresh is set.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if calendarDays < 0 {
			return errors.New("--days must be zero or greater")
		}

		client, err := newCanvasClient()
		if err != nil {
			return fmt.Errorf("error creating the client: %w", err)
		}

		ctx, cancel := context.WithTimeout(context.Background(), canvas.DefaultTimeout)
		defer cancel()

		events, err := client.GetCalendarEvents(ctx, calendarDays, wantsRefresh(cmd))
		if err != nil {
			return fmt.Errorf("failed to fetch calendar events: %w", err)
		}

		if wantsJSON(cmd) {
			return printing.JSON(cmd.OutOrStdout(), events)
		}

		return printing.CalendarTable(cmd.OutOrStdout(), events)
	},
}

func init() {
	calendarCmd.Flags().IntVarP(&calendarDays, "days", "d", 14, "Show events due within the next N days (0 for all upcoming)")
	rootCmd.AddCommand(calendarCmd)
}
