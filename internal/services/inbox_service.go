package services

import (
	"context"
	"fmt"

	"github.com/JacobEscoto/lazycanvas/internal/canvas"
)

// InboxService exposes Canvas LMS notifications and upcoming events to the Wails frontend.
type InboxService struct{}

// GetInbox returns combined activity stream notifications and upcoming events.
func (s *InboxService) GetInbox() ([]*canvas.InboxItem, error) {
	client, err := loadCanvasClient()
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), canvas.DefaultTimeout)
	defer cancel()

	items, err := client.GetInbox(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch inbox: %w", err)
	}
	return items, nil
}

// GetUpcomingEvents returns only upcoming events and assignments due soon.
func (s *InboxService) GetUpcomingEvents() ([]*canvas.InboxItem, error) {
	client, err := loadCanvasClient()
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), canvas.DefaultTimeout)
	defer cancel()

	items, err := client.GetUpcomingEvents(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch upcoming events: %w", err)
	}
	return items, nil
}
