package canvas

import (
	"context"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// ActionItem represents a unified, prioritized academic action item from
// Canvas LMS planner and todo endpoints.
type ActionItem struct {
	ID             int64      `json:"id"`
	AssignmentID   int64      `json:"assignment_id,omitempty"`
	CourseID       int64      `json:"course_id"`
	CourseName     string     `json:"course_name,omitempty"`
	Type           string     `json:"type"`
	Title          string     `json:"title"`
	DueAt          *time.Time `json:"due_at,omitempty"`
	PointsPossible *float64   `json:"points_possible,omitempty"`
	Status         string     `json:"status"`
	HTMLURL        string     `json:"html_url,omitempty"`
	Source         string     `json:"source"`
	Score          float64    `json:"score"`
}

type rawPlannerItem struct {
	CourseID      int64      `json:"course_id"`
	ContextName   string     `json:"context_name"`
	PlannableType string     `json:"plannable_type"`
	PlannableID   int64      `json:"plannable_id"`
	PlannableDate *time.Time `json:"plannable_date"`
	HTMLURL       string     `json:"html_url"`
	Plannable     struct {
		ID             int64      `json:"id"`
		Title          string     `json:"title"`
		DueAt          *time.Time `json:"due_at"`
		PointsPossible *float64   `json:"points_possible"`
	} `json:"plannable"`
	Submissions *rawPlannerSubmission `json:"submissions,omitempty"`
}

type rawPlannerSubmission struct {
	Submitted bool `json:"submitted"`
	Excused   bool `json:"excused"`
	Graded    bool `json:"graded"`
	Missing   bool `json:"missing"`
	Late      bool `json:"late"`
}

type rawTodoItem struct {
	Type        string      `json:"type"`
	HTMLURL     string      `json:"html_url"`
	ContextName string      `json:"context_name"`
	CourseID    int64       `json:"course_id"`
	Assignment  *Assignment `json:"assignment,omitempty"`
}

// GetPlannerItems fetches items from /planner/items.
// When startDate/endDate are non-zero, they are passed as YYYY-MM-DD filters.
func (c *Client) GetPlannerItems(ctx context.Context, startDate, endDate time.Time) ([]*ActionItem, error) {
	query := url.Values{}
	query.Set("per_page", "50")
	if !startDate.IsZero() {
		query.Set("start_date", startDate.Format("2006-01-02"))
	}
	if !endDate.IsZero() {
		query.Set("end_date", endDate.Format("2006-01-02"))
	}

	var raw []*rawPlannerItem
	if err := c.doRequest(ctx, http.MethodGet, "/planner/items", query, &raw); err != nil {
		return nil, err
	}

	items := make([]*ActionItem, 0, len(raw))
	for _, r := range raw {
		if r == nil {
			continue
		}

		due := r.Plannable.DueAt
		if due == nil {
			due = r.PlannableDate
		}

		var assignmentID int64
		if r.PlannableType == "assignment" || r.PlannableType == "quiz" || r.PlannableType == "discussion_topic" {
			assignmentID = r.Plannable.ID
			if assignmentID == 0 {
				assignmentID = r.PlannableID
			}
		}

		status := "pending"
		if r.Submissions != nil {
			switch {
			case r.Submissions.Graded:
				status = "graded"
			case r.Submissions.Submitted || r.Submissions.Excused:
				status = "submitted"
			case r.Submissions.Missing:
				status = "missing"
			}
		}

		items = append(items, &ActionItem{
			ID:             r.PlannableID,
			AssignmentID:   assignmentID,
			CourseID:       r.CourseID,
			CourseName:     strings.TrimSpace(r.ContextName),
			Type:           r.PlannableType,
			Title:          strings.TrimSpace(r.Plannable.Title),
			DueAt:          due,
			PointsPossible: r.Plannable.PointsPossible,
			Status:         status,
			HTMLURL:        r.HTMLURL,
			Source:         "planner",
		})
	}
	return items, nil
}

// GetTodoItems fetches pending actionable items from /users/self/todo.
func (c *Client) GetTodoItems(ctx context.Context) ([]*ActionItem, error) {
	var raw []*rawTodoItem
	if err := c.doRequest(ctx, http.MethodGet, "/users/self/todo", nil, &raw); err != nil {
		return nil, err
	}

	items := make([]*ActionItem, 0, len(raw))
	for _, r := range raw {
		if r == nil || r.Assignment == nil {
			continue
		}
		if r.Type == "grading" {
			continue
		}

		courseID := r.Assignment.CourseID
		if courseID == 0 {
			courseID = r.CourseID
		}
		htmlURL := r.Assignment.HTMLURL
		if htmlURL == "" {
			htmlURL = r.HTMLURL
		}

		items = append(items, &ActionItem{
			ID:             r.Assignment.ID,
			AssignmentID:   r.Assignment.ID,
			CourseID:       courseID,
			CourseName:     strings.TrimSpace(r.ContextName),
			Type:           "assignment",
			Title:          strings.TrimSpace(r.Assignment.Name),
			DueAt:          r.Assignment.DueAt,
			PointsPossible: r.Assignment.PointsPossible,
			Status:         "pending",
			HTMLURL:        htmlURL,
			Source:         "todo",
		})
	}
	return items, nil
}

// GetNextActions fetches planner and todo items, deduplicates them, computes
// weighted priority scores, and returns them sorted by priority descending
// with due date ascending as tie-breaker.
func (c *Client) GetNextActions(ctx context.Context, days int) ([]*ActionItem, error) {
	now := time.Now()
	start := now.AddDate(0, 0, -7) // catch recent missing or late submissions
	var end time.Time
	if days > 0 {
		end = now.AddDate(0, 0, days)
	}

	plannerItems, err := c.GetPlannerItems(ctx, start, end)
	if err != nil {
		return nil, err
	}

	todoItems, err := c.GetTodoItems(ctx)
	if err != nil {
		return nil, err
	}

	merged := mergeActionItems(plannerItems, todoItems)
	for _, item := range merged {
		item.Score = scoreActionItem(item, now)
	}

	sortActionItems(merged)
	return merged, nil
}

type actionKey struct {
	courseID int64
	itemID   int64
	typ      string
}

func makeActionKey(item *ActionItem) actionKey {
	if item.AssignmentID > 0 {
		return actionKey{courseID: item.CourseID, itemID: item.AssignmentID, typ: "assignment"}
	}
	return actionKey{courseID: item.CourseID, itemID: item.ID, typ: item.Type}
}

func mergeActionItems(planner, todo []*ActionItem) []*ActionItem {
	index := make(map[actionKey]*ActionItem, len(planner)+len(todo))

	for _, item := range planner {
		if item == nil {
			continue
		}
		k := makeActionKey(item)
		index[k] = item
	}

	for _, item := range todo {
		if item == nil {
			continue
		}
		k := makeActionKey(item)
		existing, ok := index[k]
		if !ok {
			index[k] = item
			continue
		}

		existing.Source = "both"
		if existing.DueAt == nil && item.DueAt != nil {
			existing.DueAt = item.DueAt
		}
		if existing.PointsPossible == nil && item.PointsPossible != nil {
			existing.PointsPossible = item.PointsPossible
		}
		if existing.CourseName == "" && item.CourseName != "" {
			existing.CourseName = item.CourseName
		}
		if existing.HTMLURL == "" && item.HTMLURL != "" {
			existing.HTMLURL = item.HTMLURL
		}
	}

	out := make([]*ActionItem, 0, len(index))
	for _, item := range index {
		out = append(out, item)
	}
	return out
}

// scoreActionItem computes a weighted priority score:
// - Status: missing (+60), pending (+30), submitted/graded (-50)
// - Due proximity: up to +50 for imminent/overdue items, decaying over 14 days
// - Points possible: capped at 100 pts, contributing up to +20
func scoreActionItem(item *ActionItem, now time.Time) float64 {
	var score float64

	switch item.Status {
	case "missing":
		score += 60
	case "pending":
		score += 30
	case "submitted", "graded":
		score -= 50
	}

	if item.DueAt != nil {
		hours := item.DueAt.Sub(now).Hours()
		switch {
		case hours <= 0:
			score += 50
		case hours <= 24:
			score += 45
		case hours <= 72:
			score += 35
		default:
			daysAway := hours / 24
			proximity := math.Max(0, 30*(1-daysAway/14.0))
			score += proximity
		}
	}

	if item.PointsPossible != nil && *item.PointsPossible > 0 {
		pts := math.Min(*item.PointsPossible, 100)
		score += (pts / 100.0) * 20
	}

	return math.Round(score*100) / 100
}

func sortActionItems(items []*ActionItem) {
	sort.Slice(items, func(i, j int) bool {
		if items[i].Score != items[j].Score {
			return items[i].Score > items[j].Score
		}
		di, dj := items[i].DueAt, items[j].DueAt
		if di == nil {
			return false
		}
		if dj == nil {
			return true
		}
		return di.Before(*dj)
	})
}
