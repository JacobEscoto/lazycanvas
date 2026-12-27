package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/JacobEscoto/lazycanvas/internal/canvas"
	"github.com/JacobEscoto/lazycanvas/internal/printing"
	"github.com/spf13/cobra"
)

var (
	inboxUpcoming bool
	inboxType     string
)

var inboxCmd = &cobra.Command{
	Use:   "inbox",
	Short: "Show recent Canvas notifications and upcoming events",
	Long: `Display a unified inbox combining activity stream notifications
(graded submissions, announcements, message) and upcoming events.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newCanvasClient()
		if err != nil {
			return fmt.Errorf("error creating the client: %w", err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), canvas.DefaultTimeout)
		defer cancel()

		var items []*canvas.InboxItem
		if inboxUpcoming {
			items, err = client.GetUpcomingEvents(ctx)
		} else {
			items, err = client.GetInbox(ctx)
		}
		if err != nil {
			return err
		}

		if t := strings.TrimSpace(strings.ToLower(inboxType)); t != "" {
			filtered := make([]*canvas.InboxItem, 0, len(items))
			for _, item := range items {
				if strings.ToLower(item.Type) == t {
					filtered = append(filtered, item)
				}
			}
			items = filtered
		}

		if wantsJSON(cmd) {
			return printing.JSON(cmd.OutOrStdout(), items)
		}

		if len(items) == 0 {
			fmt.Println("No inbox items found.")
			return nil
		}
		return printing.InboxTable(cmd.OutOrStdout(), items)
	},
}

func init() {
	inboxCmd.Flags().BoolVarP(&inboxUpcoming, "upcoming", "u", false, "Show only upcoming events and assignments due soon")
	inboxCmd.Flags().StringVarP(&inboxType, "type", "t", "", "Filter by type (graded, announcement, upcoming, message, discussion)")
	rootCmd.AddCommand(inboxCmd)
}
