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

		refresh := wantsRefresh(cmd)
		var items []*canvas.InboxItem
		if inboxUpcoming {
			items, err = client.GetUpcomingEvents(ctx, refresh)
		} else {
			items, err = client.GetInbox(ctx, refresh)
		}
		if err != nil {
			return err
		}

		t := strings.TrimSpace(strings.ToLower(inboxType))
		filtered := make([]*canvas.InboxItem, 0, len(items))
		for _, item := range items {
			if item.ReadState {
				continue
			}
			if t != "" && strings.ToLower(item.Type) != t {
				continue
			}
			filtered = append(filtered, item)
		}
		items = filtered

		if wantsJSON(cmd) {
			return printing.JSON(cmd.OutOrStdout(), items)
		}

		if len(items) == 0 {
			return printing.InfoMessage(cmd.OutOrStdout(), "Everything is up to date. Go grab a cup of coffee!")
		}
		return printing.InboxTable(cmd.OutOrStdout(), items)
	},
}

func init() {
	inboxCmd.Flags().BoolVarP(&inboxUpcoming, "upcoming", "u", false, "Show only upcoming events and assignments due soon")
	inboxCmd.Flags().StringVarP(&inboxType, "type", "t", "", "Filter by type (graded, announcement, upcoming, message, discussion)")
	_ = inboxCmd.RegisterFlagCompletionFunc("type", completeInboxTypes)
	rootCmd.AddCommand(inboxCmd)
}
