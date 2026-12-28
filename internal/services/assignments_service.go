package services

import (
	"context"
	"fmt"

	"github.com/JacobEscoto/lazycanvas/internal/canvas"
)

// AssignmentsService exposes Canvas LMS assignment operations to the Wails frontend.
type AssignmentsService struct{}

// getAssignments fetches the assignments for courseID using the shared cached client.
func (s *AssignmentsService) getAssignments(courseID int64, forceRefresh bool) ([]*canvas.Assignment, error) {
	client, err := loadCanvasClient()
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), canvas.DefaultTimeout)
	defer cancel()

	assignments, err := client.GetAssignments(ctx, courseID, forceRefresh)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch assignments for course %d: %w", courseID, err)
	}
	return assignments, nil
}

// GetAssignments returns the assignments for a given course ID, using fresh cached data when available.
func (s *AssignmentsService) GetAssignments(courseID int64) ([]*canvas.Assignment, error) {
	return s.getAssignments(courseID, false)
}

// RefreshAssignments bypasses the local cache and fetches fresh assignments for a given course ID.
func (s *AssignmentsService) RefreshAssignments(courseID int64) ([]*canvas.Assignment, error) {
	return s.getAssignments(courseID, true)
}

// getAssignmentByID fetches details for a single assignment using the shared cached client.
func (s *AssignmentsService) getAssignmentByID(courseID, assignmentID int64, forceRefresh bool) (*canvas.Assignment, error) {
	client, err := loadCanvasClient()
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), canvas.DefaultTimeout)
	defer cancel()

	assignment, err := client.GetAssignmentByID(ctx, courseID, assignmentID, forceRefresh)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch assignment %d for course %d: %w", assignmentID, courseID, err)
	}
	return assignment, nil
}

// GetAssignmentByID returns details for a single assignment within a course, using fresh cached data when available.
func (s *AssignmentsService) GetAssignmentByID(courseID, assignmentID int64) (*canvas.Assignment, error) {
	return s.getAssignmentByID(courseID, assignmentID, false)
}

// RefreshAssignmentByID bypasses the local cache and fetches fresh details for a single assignment within a course.
func (s *AssignmentsService) RefreshAssignmentByID(courseID, assignmentID int64) (*canvas.Assignment, error) {
	return s.getAssignmentByID(courseID, assignmentID, true)
}
