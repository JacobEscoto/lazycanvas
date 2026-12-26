package canvas

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type Assignment struct {
	ID                      int64       `json:"id"`
	CourseID                int64       `json:"course_id"`
	Name                    string      `json:"name"`
	Description             string      `json:"description,omitempty"`
	DueAt                   *time.Time  `json:"due_at"`
	PointsPossible          *float64    `json:"points_possible"`
	HasSubmittedSubmissions bool        `json:"has_submitted_submissions"`
	AllowedExtensions       []string    `json:"allowed_extensions"`
	SubmissionTypes         []string    `json:"submission_types"`
	Submission              *Submission `json:"submission,omitempty"`
	HTMLURL                 string      `json:"html_url"`
	WorkflowState           string      `json:"workflow_state"`
}

type Submission struct {
	WorkflowState string     `json:"workflow_state"`
	Score         *float64   `json:"score"`
	SubmittedAt   *time.Time `json:"submitted_at"`
	Late          bool       `json:"late"`
	Missing       bool       `json:"missing"`
}

// GetAssignments returns all assignments for a specific course.
func (c *Client) GetAssignments(ctx context.Context, courseID int64) ([]*Assignment, error) {
	if courseID <= 0 {
		return nil, errors.New("the course ID cannot be negative or equal to zero")
	}
	query := url.Values{}
	query.Set("per_page", "50")
	query.Add("include[]", "submission")

	var assignments []*Assignment
	endpoint := fmt.Sprintf("/courses/%d/assignments", courseID)
	if err := c.doRequest(ctx, http.MethodGet, endpoint, query, &assignments); err != nil {
		return nil, err
	}
	return assignments, nil
}

// GetAssignmentByID returns the specific assignment provided by
// the course, along with its unique ID.
func (c *Client) GetAssignmentByID(ctx context.Context, courseID, assignmentID int64) (*Assignment, error) {
	if courseID <= 0 {
		return nil, errors.New("the course ID cannot be negative or equal to zero")
	}
	if assignmentID <= 0 {
		return nil, errors.New("the assignment ID cannot be negative or equal to zero")
	}

	query := url.Values{}
	query.Add("include[]", "submission")

	endpoint := fmt.Sprintf("/courses/%d/assignments/%d", courseID, assignmentID)
	var assignment Assignment
	if err := c.doRequest(ctx, http.MethodGet, endpoint, query, &assignment); err != nil {
		return nil, err
	}
	return &assignment, nil
}
