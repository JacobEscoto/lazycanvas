package services

import (
	"context"
	"fmt"

	"github.com/JacobEscoto/lazycanvas/internal/canvas"
)

// InboxService exposes Canvas LMS notifications and upcoming events to the Wails frontend.
type InboxService struct{}

// getInbox fetches combined activity stream notifications and upcoming events
// using the shared cached client.
func (s *InboxService) getInbox(forceRefresh bool) ([]*canvas.InboxItem, error) {
	client, err := LoadCanvasClient()
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), canvas.DefaultTimeout)
	defer cancel()

	items, err := client.GetInbox(ctx, forceRefresh)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch inbox: %w", err)
	}
	return items, nil
}

// GetInbox returns combined activity stream notifications and upcoming events, using fresh cached data when available.
func (s *InboxService) GetInbox() ([]*canvas.InboxItem, error) {
	return s.getInbox(false)
}

// RefreshInbox bypasses the local cache and fetches fresh inbox notifications and upcoming events.
func (s *InboxService) RefreshInbox() ([]*canvas.InboxItem, error) {
	return s.getInbox(true)
}

// getUpcomingEvents fetches upcoming events and assignments due soon using the
// shared cached client.
func (s *InboxService) getUpcomingEvents(forceRefresh bool) ([]*canvas.InboxItem, error) {
	client, err := LoadCanvasClient()
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), canvas.DefaultTimeout)
	defer cancel()

	items, err := client.GetUpcomingEvents(ctx, forceRefresh)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch upcoming events: %w", err)
	}
	return items, nil
}

// GetUpcomingEvents returns only upcoming events and assignments due soon, using fresh cached data when available.
func (s *InboxService) GetUpcomingEvents() ([]*canvas.InboxItem, error) {
	return s.getUpcomingEvents(false)
}

// RefreshUpcomingEvents bypasses the local cache and fetches fresh upcoming events and assignments due soon.
func (s *InboxService) RefreshUpcomingEvents() ([]*canvas.InboxItem, error) {
	return s.getUpcomingEvents(true)
}
