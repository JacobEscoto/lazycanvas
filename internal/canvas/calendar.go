package canvas

import (
	"context"
	"sort"
	"strings"
	"time"
)

// CalendarEvent represents an upcoming assignment or event due soon.
type CalendarEvent struct {
	ID        int64      `json:"id"`
	Title     string     `json:"title"`
	Type      string     `json:"type"`
	DueAt     *time.Time `json:"due_at,omitempty"`
	Timestamp string     `json:"timestamp"`
	HTMLURL   string     `json:"html_url,omitempty"`
	Message   string     `json:"message,omitempty"`
}

// GetCalendarEvents returns upcoming events from the cached Canvas client,
// sorted chronologically by due date. When days > 0, only events occurring
// up to now + days are included.
func (c *CachedClient) GetCalendarEvents(ctx context.Context, days int, forceRefresh bool) ([]*CalendarEvent, error) {
	items, err := c.GetUpcomingEvents(ctx, forceRefresh)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	var cutoff time.Time
	if days > 0 {
		cutoff = now.AddDate(0, 0, days)
	}

	events := make([]*CalendarEvent, 0, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}

		due := item.Timestamp
		if days > 0 && due != nil && due.After(cutoff) {
			continue
		}

		timestamp := ""
		if due != nil {
			timestamp = due.Format(time.RFC3339)
		}

		events = append(events, &CalendarEvent{
			ID:        item.ID,
			Title:     strings.TrimSpace(item.Title),
			Type:      item.Type,
			DueAt:     due,
			Timestamp: timestamp,
			HTMLURL:   item.HTMLURL,
			Message:   item.Message,
		})
	}

	sort.Slice(events, func(i, j int) bool {
		if events[i].DueAt == nil {
			return false
		}
		if events[j].DueAt == nil {
			return true
		}
		return events[i].DueAt.Before(*events[j].DueAt)
	})

	return events, nil
}
