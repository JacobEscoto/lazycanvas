// Package canvas makes
package canvas

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

type Course struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	Code          string `json:"course_code"`
	WorkflowState string `json:"workflow_state"`
	Description   string `json:"public_description,omitempty"`
}

// GetCourses returns the courses to which the user/student is subscribed.
func (c *Client) GetCourses(ctx context.Context) ([]*Course, error) {
	query := url.Values{}
	query.Set("enrollment_state", "active")
	query.Set("per_page", "50")

	var courses []*Course
	if err := c.doRequest(ctx, http.MethodGet, "/courses", query, &courses); err != nil {
		return nil, err
	}
	return courses, nil
}

// GetCourseByID returns the specific course information by ID.
func (c *Client) GetCourseByID(ctx context.Context, id int64) (*Course, error) {
	if id <= 0 {
		return nil, errors.New("the course ID cannot be negative or equal to zero")
	}

	courseEndpoint := fmt.Sprintf("/courses/%d", id)
	var course Course
	if err := c.doRequest(ctx, http.MethodGet, courseEndpoint, nil, &course); err != nil {
		return nil, err
	}
	return &course, nil
}
