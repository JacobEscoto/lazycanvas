package services

import (
	"context"
	"fmt"

	"github.com/JacobEscoto/lazycanvas/internal/canvas"
)

// CalendarService exposes upcoming Canvas LMS deadlines to the Wails frontend.
type CalendarService struct{}

// getEvents fetches upcoming calendar events using the shared cached client.
func (s *CalendarService) getEvents(days int, forceRefresh bool) ([]*canvas.CalendarEvent, error) {
	client, err := loadCanvasClient()
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), canvas.DefaultTimeout)
	defer cancel()

	events, err := client.GetCalendarEvents(ctx, days, forceRefresh)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch calendar events: %w", err)
	}
	return events, nil
}

// GetUpcomingEvents returns upcoming calendar events using fresh cached data
// when available. Pass days <= 0 to return all upcoming items.
func (s *CalendarService) GetUpcomingEvents(days int) ([]*canvas.CalendarEvent, error) {
	return s.getEvents(days, false)
}

// RefreshUpcomingEvents bypasses the local cache and fetches fresh upcoming
// calendar events from Canvas.
func (s *CalendarService) RefreshUpcomingEvents(days int) ([]*canvas.CalendarEvent, error) {
	return s.getEvents(days, true)
}
