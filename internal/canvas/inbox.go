package canvas

import (
	"context"
	"net/http"
	"net/url"
	"sort"
	"time"
)

// InboxItem represents a unified notification or upcoming event for the student inbox.
type InboxItem struct {
	ID        int64      `json:"id"`
	Type      string     `json:"type"`
	Title     string     `json:"title"`
	Message   string     `json:"message,omitempty"`
	CourseID  int64      `json:"course_id,omitempty"`
	Timestamp *time.Time `json:"timestamp,omitempty"`
	HTMLURL   string     `json:"html_url,omitempty"`
	ReadState bool       `json:"read_state"`
	Score     *float64   `json:"score,omitempty"`
	Grade     string     `json:"grade,omitempty"`
}

type activityStreamItem struct {
	ID        int64      `json:"id"`
	Title     string     `json:"title"`
	Message   string     `json:"message"`
	Type      string     `json:"type"`
	ReadState bool       `json:"read_state"`
	CourseID  int64      `json:"course_id"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
	HTMLURL   string     `json:"html_url"`

	// specific fields to graded/submission items
	Score         *float64 `json:"score"`
	Grade         string   `json:"grade"`
	AssignmentID  int64    `json:"assignment_id"`
	WorkflowState string   `json:"workflow_state"`
}

type upcomingEvent struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Type        string     `json:"type"`
	StartAt     *time.Time `json:"start_at"`
	EndAt       *time.Time `json:"end_at"`
	ContextCode string     `json:"context_code"`
	HTMLURL     string     `json:"html_url"`
	Assignment  *struct {
		ID       int64      `json:"id"`
		CourseID int64      `json:"course_id"`
		DueAt    *time.Time `json:"due_at"`
	} `json:"assignment,omitempty"`
}

// GetActivityStream fetches recent activity notifications for the authenticated user.
func (c *Client) GetActivityStream(ctx context.Context) ([]*InboxItem, error) {
	query := url.Values{}
	query.Set("per_page", "30")

	var raw []*activityStreamItem
	if err := c.doRequest(ctx, http.MethodGet, "/users/self/activity_stream", query, &raw); err != nil {
		return nil, err
	}

	items := make([]*InboxItem, 0, len(raw))
	for _, r := range raw {
		if r == nil {
			continue
		}
		ts := r.UpdatedAt
		if ts == nil {
			ts = r.CreatedAt
		}
		items = append(items, &InboxItem{
			ID:        r.ID,
			Type:      normalizeStreamType(r.Type),
			Title:     r.Title,
			Message:   r.Message,
			CourseID:  r.CourseID,
			Timestamp: ts,
			HTMLURL:   r.HTMLURL,
			ReadState: r.ReadState,
			Score:     r.Score,
			Grade:     r.Grade,
		})
	}
	return items, nil
}

// GetUpcomingEvents fetches upcoming calendar events and assignments due soon.
func (c *Client) GetUpcomingEvents(ctx context.Context) ([]*InboxItem, error) {
	var raw []*upcomingEvent
	if err := c.doRequest(ctx, http.MethodGet, "/users/self/upcoming_events", nil, &raw); err != nil {
		return nil, err
	}

	items := make([]*InboxItem, 0, len(raw))
	for _, r := range raw {
		if r == nil {
			continue
		}
		var courseID int64
		ts := r.StartAt
		if r.Assignment != nil {
			courseID = r.Assignment.CourseID
			if r.Assignment.DueAt != nil {
				ts = r.Assignment.DueAt
			}
		}

		items = append(items, &InboxItem{
			ID:        r.ID,
			Type:      "upcoming",
			Title:     r.Title,
			Message:   r.Description,
			CourseID:  courseID,
			Timestamp: ts,
			HTMLURL:   r.HTMLURL,
			ReadState: false,
		})
	}
	return items, nil
}

// GetInbox combines recent activity stream notifications and upcoming events,
// sorted by timestamp descending.
func (c *Client) GetInbox(ctx context.Context) ([]*InboxItem, error) {
	stream, err := c.GetActivityStream(ctx)
	if err != nil {
		return nil, err
	}
	upcoming, err := c.GetUpcomingEvents(ctx)
	if err != nil {
		return nil, err
	}

	combined := make([]*InboxItem, 0, len(stream)+len(upcoming))
	combined = append(combined, stream...)
	combined = append(combined, upcoming...)

	sort.Slice(combined, func(i, j int) bool {
		ti, tj := combined[i].Timestamp, combined[j].Timestamp
		if ti == nil {
			return false
		}
		if tj == nil {
			return true
		}
		return ti.After(*tj)
	})
	return combined, nil
}

func normalizeStreamType(t string) string {
	switch t {
	case "Submission":
		return "graded"
	case "Announcement":
		return "announcement"
	case "Message", "Conversation":
		return "message"
	case "DiscussionTopic":
		return "discussion"
	default:
		return "notification"
	}
}
